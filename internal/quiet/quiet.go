// Package quiet rend le Pi silencieux et réactif : courbe de ventilateur douce, disques
// durs mis en veille quand ils ne servent pas, processeur qui ne tourne pas à fond pour
// rien, et tâches de fond (mises à jour, sauvegardes) en priorité basse.
//
// Tout est réversible : désactiver le mode remet les réglages d'origine.
package quiet

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/azmoweb/azmoos/internal/config"
)

// Marqueurs du bloc géré par Azmo OS dans config.txt.
const (
	blockBegin   = "# >>> Azmo OS : mode silencieux (géré automatiquement, ne pas modifier) >>>"
	blockEnd     = "# <<< Azmo OS : mode silencieux <<<"
	disabledMark = "#azmoos# " // ligne d'origine mise en commentaire par Azmo OS
)

// Courbe du ventilateur officiel du Pi 5 (°C × 1000, vitesse 0-255). Par défaut le
// firmware démarre le ventilateur dès 50 °C. Ici il reste coupé tant que le Pi est
// frais (moins de 60 °C), puis rattrape la courbe d'origine : à partir de 75 °C il tourne
// à fond, exactement comme sans le mode silencieux. Le silence ne coûte donc rien
// quand le Pi chauffe.
var pi5Curve = []string{
	"dtparam=fan_temp0=60000", "dtparam=fan_temp0_hyst=5000", "dtparam=fan_temp0_speed=75",
	"dtparam=fan_temp1=65000", "dtparam=fan_temp1_hyst=5000", "dtparam=fan_temp1_speed=125",
	"dtparam=fan_temp2=70000", "dtparam=fan_temp2_hyst=5000", "dtparam=fan_temp2_speed=175",
	"dtparam=fan_temp3=75000", "dtparam=fan_temp3_hyst=5000", "dtparam=fan_temp3_speed=255",
}

// Ventilateur « gpio-fan » (boîtier officiel du Pi 4…) : marche/arrêt à un seuil
// (arrêt 10 °C plus bas). 65 °C laisse 15 °C de marge avant le ralentissement du Pi.
const gpioFanTemp = 65000

var gpioFanRe = regexp.MustCompile(`^\s*dtoverlay=gpio-fan\b.*$`)

// Status décrit l'état du mode silencieux.
type Status struct {
	Settings     config.Quiet `json:"settings"`
	Fan          string       `json:"fan"`      // managed, unmanaged, none, off
	FanLevel     int          `json:"fanLevel"` // % de la vitesse maximale, -1 si inconnu
	Disks        []string     `json:"disks"`    // disques durs mis en veille
	DiskTool     bool         `json:"diskTool"`
	Governor     string       `json:"governor"`
	Background   bool         `json:"background"`
	RebootNeeded bool         `json:"rebootNeeded"`
	Hot          bool         `json:"hot"` // protection contre la surchauffe active
	TempC        float64      `json:"tempC"`
}

type Manager struct {
	Config *config.Store
	Family string // pi5, pi4…
	Root   string // « / » sur le Pi ; un dossier temporaire dans les tests
	// Run exécute une commande (hdparm) ; remplaçable dans les tests.
	Run func(name string, args ...string) error

	// OnHot est appelé quand la protection contre la surchauffe s'active ou se lève.
	OnHot func(hot bool, tempC float64)

	mu       sync.Mutex
	hot      bool
	warm     int
	disks    map[string]int // disque → minutes de veille appliquées
	reboot   bool
	fanState string
}

func (m *Manager) path(p string) string { return filepath.Join(m.root(), p) }
func (m *Manager) root() string {
	if m.Root == "" {
		return "/"
	}
	return m.Root
}

func (m *Manager) run(name string, args ...string) error {
	if m.Run != nil {
		return m.Run(name, args...)
	}
	return exec.Command(name, args...).Run()
}

// Settings renvoie les réglages (actif par défaut).
func (m *Manager) Settings() config.Quiet {
	q := config.DefaultQuiet()
	m.Config.View(func(c *config.Config) {
		if c.Quiet != nil {
			q = *c.Quiet
		}
	})
	return q
}

// LowPriority indique si les tâches de fond doivent tourner en priorité basse.
func (m *Manager) LowPriority() bool {
	q := m.Settings()
	return q.Enabled && q.Background
}

// Save enregistre les réglages puis les applique.
func (m *Manager) Save(q config.Quiet) error {
	if q.DiskIdle < 5 || q.DiskIdle > 120 {
		return errors.New("délai de mise en veille invalide (5 à 120 minutes)")
	}
	if err := m.Config.Update(func(c *config.Config) error { c.Quiet = &q; return nil }); err != nil {
		return err
	}
	m.Apply()
	return nil
}

// Loop applique les réglages au démarrage puis toutes les 10 minutes (nouveaux disques).
func (m *Manager) Loop() {
	time.Sleep(30 * time.Second)
	for {
		m.Apply()
		time.Sleep(10 * time.Minute)
	}
}

// Apply met le système en accord avec les réglages. Sans effet sur ce qui ne change pas.
func (m *Manager) Apply() {
	q := m.Settings()
	m.governor(q.Enabled)
	m.applyDisks(q.Enabled && q.Disks, q.DiskIdle)
	if changed, err := m.applyFan(q.Enabled && q.Fan); err == nil && changed {
		m.mu.Lock()
		m.reboot = !m.reboot // revenir à l'état de départ n'exige plus de redémarrage
		m.mu.Unlock()
	}
}

// ---------- Processeur ----------

// governor évite le mode « performance » (fréquence maximale en permanence, plus de
// chaleur, plus de bruit). schedutil et ondemand montent en fréquence dès qu'il y a du
// travail : aucune perte de réactivité.
func (m *Manager) governor(quiet bool) {
	if !quiet {
		return
	}
	dirs, _ := filepath.Glob(m.path("/sys/devices/system/cpu/cpu[0-9]*/cpufreq"))
	for _, d := range dirs {
		cur := readTrim(filepath.Join(d, "scaling_governor"))
		if cur != "performance" {
			continue
		}
		avail := " " + readTrim(filepath.Join(d, "scaling_available_governors")) + " "
		for _, g := range []string{"schedutil", "ondemand"} {
			if strings.Contains(avail, " "+g+" ") {
				_ = os.WriteFile(filepath.Join(d, "scaling_governor"), []byte(g), 0o644)
				break
			}
		}
	}
}

func (m *Manager) currentGovernor() string {
	return readTrim(m.path("/sys/devices/system/cpu/cpu0/cpufreq/scaling_governor"))
}

// ---------- Disques ----------

// spindownValue convertit des minutes en valeur « hdparm -S ».
func spindownValue(min int) int {
	switch {
	case min <= 0:
		return 0
	case min <= 20:
		return min * 12 // unités de 5 secondes
	default:
		n := (min + 29) / 30 // unités de 30 minutes, de 241 à 251
		if n > 11 {
			n = 11
		}
		return 240 + n
	}
}

// rotatingDisks liste les disques durs à plateaux (les SSD et cartes SD ne font pas de bruit).
func (m *Manager) rotatingDisks() []string {
	var out []string
	devs, _ := filepath.Glob(m.path("/sys/block/sd*"))
	for _, d := range devs {
		if readTrim(filepath.Join(d, "queue/rotational")) == "1" {
			out = append(out, filepath.Base(d))
		}
	}
	sort.Strings(out)
	return out
}

func (m *Manager) hasHdparm() bool {
	if m.Run != nil {
		return true
	}
	_, err := exec.LookPath("hdparm")
	return err == nil
}

func (m *Manager) applyDisks(on bool, minutes int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.disks == nil {
		m.disks = map[string]int{}
	}
	if !m.hasHdparm() {
		return
	}
	present := map[string]bool{}
	for _, d := range m.rotatingDisks() {
		present[d] = true
		want := 0
		if on {
			want = minutes
		}
		if cur, done := m.disks[d]; done && cur == want {
			continue
		}
		if _, done := m.disks[d]; !done && want == 0 {
			continue // jamais touché : rien à défaire
		}
		if m.run("hdparm", "-S", strconv.Itoa(spindownValue(want)), "/dev/"+d) == nil {
			if want == 0 {
				delete(m.disks, d)
			} else {
				m.disks[d] = want
			}
		}
	}
	for d := range m.disks {
		if !present[d] {
			delete(m.disks, d) // disque débranché
		}
	}
}

// ---------- Ventilateur ----------

func (m *Manager) configTxt() string {
	for _, p := range []string{"/boot/firmware/config.txt", "/boot/config.txt"} {
		if _, err := os.Stat(m.path(p)); err == nil {
			return m.path(p)
		}
	}
	return ""
}

// stripBlock retire le bloc Azmo OS et réactive les lignes d'origine mises en commentaire.
func stripBlock(lines []string) []string {
	var out []string
	in := false
	for _, l := range lines {
		switch {
		case strings.TrimSpace(l) == blockBegin:
			in = true
		case strings.TrimSpace(l) == blockEnd:
			in = false
		case in:
		case strings.HasPrefix(l, disabledMark):
			out = append(out, strings.TrimPrefix(l, disabledMark))
		default:
			out = append(out, l)
		}
	}
	for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
		out = out[:len(out)-1]
	}
	return out
}

// quietConfig calcule le contenu de config.txt avec ou sans la courbe silencieuse.
// Renvoie aussi l'état du ventilateur : managed, unmanaged (rien à piloter) ou off.
func quietConfig(content, family string, on bool) (string, string) {
	lines := stripBlock(strings.Split(strings.TrimRight(content, "\n"), "\n"))
	if !on {
		return strings.Join(lines, "\n") + "\n", "off"
	}
	var block []string
	switch family {
	case "pi5":
		block = pi5Curve
	default:
		// Ventilateur gpio-fan déjà déclaré : on relève son seuil de déclenchement.
		for i, l := range lines {
			if gpioFanRe.MatchString(l) {
				nl := regexp.MustCompile(`,temp=\d+`).ReplaceAllString(strings.TrimSpace(l), "")
				block = append(block, fmt.Sprintf("%s,temp=%d", nl, gpioFanTemp))
				lines[i] = disabledMark + l
			}
		}
	}
	if len(block) == 0 {
		return strings.Join(lines, "\n") + "\n", "unmanaged"
	}
	out := append(lines, "", blockBegin, "[all]")
	out = append(out, block...)
	out = append(out, blockEnd)
	return strings.Join(out, "\n") + "\n", "managed"
}

// applyFan écrit config.txt (sauvegarde, écriture atomique). Renvoie true si le
// fichier a changé : la nouvelle courbe s'applique au prochain redémarrage.
func (m *Manager) applyFan(on bool) (bool, error) {
	path := m.configTxt()
	if path == "" {
		m.setFanState("none")
		return false, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	next, state := quietConfig(string(b), m.Family, on)
	m.setFanState(state)
	if next == string(b) || (state == "unmanaged" && !strings.Contains(string(b), blockBegin)) {
		return false, nil
	}
	if _, err := os.Stat(path + ".azmoos-bak"); os.IsNotExist(err) {
		_ = os.WriteFile(path+".azmoos-bak", b, 0o644)
	}
	tmp := path + ".azmoos-tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return false, err
	}
	if _, err := f.WriteString(next); err != nil {
		f.Close()
		os.Remove(tmp)
		return false, err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return false, err
	}
	f.Close()
	if st, err := os.Stat(path); err == nil {
		_ = os.Chmod(tmp, st.Mode().Perm())
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return false, err
	}
	return true, nil
}

func (m *Manager) setFanState(s string) {
	m.mu.Lock()
	m.fanState = s
	m.mu.Unlock()
}

// fanLevel lit la vitesse actuelle du ventilateur (pwm-fan, gpio-fan), ou -1.
func (m *Manager) fanLevel() (int, bool) {
	devs, _ := filepath.Glob(m.path("/sys/class/thermal/cooling_device*"))
	for _, d := range devs {
		if !strings.Contains(readTrim(filepath.Join(d, "type")), "fan") {
			continue
		}
		cur, err1 := strconv.Atoi(readTrim(filepath.Join(d, "cur_state")))
		max, err2 := strconv.Atoi(readTrim(filepath.Join(d, "max_state")))
		if err1 == nil && err2 == nil && max > 0 {
			return cur * 100 / max, true
		}
		return -1, true
	}
	return -1, false
}

// Status décrit ce qui est appliqué.
func (m *Manager) Status() Status {
	q := m.Settings()
	m.mu.Lock()
	st := Status{Settings: q, Fan: m.fanState, RebootNeeded: m.reboot, Background: q.Enabled && q.Background, Hot: m.hot}
	for d := range m.disks {
		st.Disks = append(st.Disks, d)
	}
	m.mu.Unlock()
	sort.Strings(st.Disks)
	if st.Disks == nil {
		st.Disks = []string{}
	}
	st.DiskTool = m.hasHdparm()
	st.Governor = m.currentGovernor()
	st.FanLevel, _ = m.fanLevel()
	if st.Fan == "" {
		st.Fan = "none"
	}
	if t, err := strconv.ParseFloat(readTrim(m.path("/sys/class/thermal/thermal_zone0/temp")), 64); err == nil {
		st.TempC = t / 1000
	}
	return st
}

func readTrim(p string) string {
	b, _ := os.ReadFile(p)
	return strings.TrimSpace(string(b))
}

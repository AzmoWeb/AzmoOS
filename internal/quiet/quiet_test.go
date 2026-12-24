package quiet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azmoweb/azmoos/internal/config"
)

func write(t *testing.T, root, p, content string) {
	t.Helper()
	full := filepath.Join(root, p)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newManager(t *testing.T, family string) (*Manager, string, *[]string) {
	root := t.TempDir()
	cfg, err := config.Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var calls []string
	m := &Manager{Config: cfg, Family: family, Root: root, Run: func(name string, args ...string) error {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return nil
	}}
	return m, root, &calls
}

const piConfig = "# config Raspberry Pi\ndtparam=audio=on\n\n[pi4]\narm_boost=1\n"

func TestPi5FanCurveIsReversible(t *testing.T) {
	m, root, _ := newManager(t, "pi5")
	write(t, root, "/boot/firmware/config.txt", piConfig)
	m.Apply() // actif par défaut
	b, _ := os.ReadFile(filepath.Join(root, "/boot/firmware/config.txt"))
	if !strings.Contains(string(b), "dtparam=fan_temp0=60000") || !strings.Contains(string(b), blockBegin+"\n[all]") {
		t.Fatalf("courbe silencieuse absente ou hors de [all] :\n%s", b)
	}
	if !m.Status().RebootNeeded || m.Status().Fan != "managed" {
		t.Fatalf("état : %+v", m.Status())
	}
	if bak, _ := os.ReadFile(filepath.Join(root, "/boot/firmware/config.txt.azmoos-bak")); string(bak) != piConfig {
		t.Fatal("sauvegarde de config.txt manquante")
	}
	m.Apply() // idempotent
	b2, _ := os.ReadFile(filepath.Join(root, "/boot/firmware/config.txt"))
	if string(b2) != string(b) {
		t.Fatal("deux applications successives ne doivent rien changer")
	}
	q := config.DefaultQuiet()
	q.Enabled = false
	if err := m.Save(q); err != nil {
		t.Fatal(err)
	}
	b3, _ := os.ReadFile(filepath.Join(root, "/boot/firmware/config.txt"))
	if string(b3) != piConfig {
		t.Fatalf("désactiver doit rendre config.txt d'origine :\n%q", b3)
	}
	if m.Status().RebootNeeded {
		t.Fatal("revenu à l'état de départ : plus de redémarrage nécessaire")
	}
}

func TestPi4GpioFan(t *testing.T) {
	m, root, _ := newManager(t, "pi4")
	orig := piConfig + "[all]\ndtoverlay=gpio-fan,gpiopin=14,temp=55000\n"
	write(t, root, "/boot/firmware/config.txt", orig)
	m.Apply()
	b, _ := os.ReadFile(filepath.Join(root, "/boot/firmware/config.txt"))
	s := string(b)
	if !strings.Contains(s, "#azmoos# dtoverlay=gpio-fan,gpiopin=14,temp=55000") || !strings.Contains(s, "dtoverlay=gpio-fan,gpiopin=14,temp=65000") {
		t.Fatalf("seuil du ventilateur non relevé :\n%s", s)
	}
	q := config.DefaultQuiet()
	q.Fan = false
	_ = m.Save(q)
	if b, _ := os.ReadFile(filepath.Join(root, "/boot/firmware/config.txt")); string(b) != orig {
		t.Fatalf("réglage d'origine non restauré :\n%s", b)
	}
	// Sans ventilateur déclaré, on ne touche à rien.
	m2, root2, _ := newManager(t, "pi4")
	write(t, root2, "/boot/firmware/config.txt", piConfig)
	m2.Apply()
	if b, _ := os.ReadFile(filepath.Join(root2, "/boot/firmware/config.txt")); string(b) != piConfig || m2.Status().Fan != "unmanaged" {
		t.Fatalf("config.txt modifié sans ventilateur pilotable : %s", b)
	}
}

func TestDisksAndGovernor(t *testing.T) {
	m, root, calls := newManager(t, "pi4")
	write(t, root, "/sys/block/sda/queue/rotational", "1\n") // disque dur
	write(t, root, "/sys/block/sdb/queue/rotational", "0\n") // SSD : silencieux
	write(t, root, "/sys/devices/system/cpu/cpu0/cpufreq/scaling_governor", "performance\n")
	write(t, root, "/sys/devices/system/cpu/cpu0/cpufreq/scaling_available_governors", "conservative ondemand userspace powersave performance schedutil\n")
	m.Apply()
	if len(*calls) != 1 || (*calls)[0] != "hdparm -S 240 /dev/sda" {
		t.Fatalf("mise en veille du disque dur seulement (20 min) : %v", *calls)
	}
	if g := m.Status().Governor; g != "schedutil" {
		t.Fatalf("le processeur ne doit pas rester en « performance » : %s", g)
	}
	m.Apply()
	if len(*calls) != 1 {
		t.Fatalf("pas de nouvel appel si rien ne change : %v", *calls)
	}
	q := config.DefaultQuiet()
	q.Disks = false
	_ = m.Save(q)
	if (*calls)[len(*calls)-1] != "hdparm -S 0 /dev/sda" {
		t.Fatalf("désactiver doit annuler la veille : %v", *calls)
	}
	if err := m.Save(config.Quiet{Enabled: true, DiskIdle: 1}); err == nil {
		t.Fatal("délai invalide accepté")
	}
}

func TestSpindownValue(t *testing.T) {
	for min, want := range map[int]int{0: 0, 10: 120, 20: 240, 30: 241, 60: 242, 120: 244} {
		if got := spindownValue(min); got != want {
			t.Errorf("%d min → %d, attendu %d", min, got, want)
		}
	}
}

func TestLowPriority(t *testing.T) {
	m, _, _ := newManager(t, "pi5")
	if !m.LowPriority() {
		t.Fatal("tâches de fond en priorité basse par défaut")
	}
	q := config.DefaultQuiet()
	q.Enabled = false
	_ = m.Save(q)
	if m.LowPriority() {
		t.Fatal("mode désactivé : priorité normale")
	}
}

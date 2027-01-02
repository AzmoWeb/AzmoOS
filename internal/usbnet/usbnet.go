// Package usbnet partage la connexion du Pi avec un ordinateur branché sur son port
// USB-C (Pi 4, Pi 5) ou USB OTG (Zero 2) : le Pi se présente comme une carte réseau,
// NetworkManager donne une adresse au PC et partage la connexion (NAT). Si le bloqueur
// de pubs est installé, le PC l'utilise comme DNS : il est filtré sans réglage.
package usbnet

import (
	_ "embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/azmoweb/azmoos/internal/config"
)

//go:embed gadget.sh
var gadgetScript string

const (
	blockBegin  = "# >>> Azmo OS : partage de connexion USB (géré automatiquement, ne pas modifier) >>>"
	blockEnd    = "# <<< Azmo OS : partage de connexion USB <<<"
	scriptPath  = "/usr/local/sbin/azmoos-usb-gadget"
	unitPath    = "/etc/systemd/system/azmoos-usb-gadget.service"
	dnsmasqConf = "/etc/NetworkManager/dnsmasq-shared.d/azmoos-usb.conf"
	unitName    = "azmoos-usb-gadget.service"
)

const unit = `[Unit]
Description=Azmo OS : partage de connexion par USB
After=sys-kernel-config.mount systemd-modules-load.service
Before=NetworkManager.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=` + scriptPath + `

[Install]
WantedBy=multi-user.target
`

// Interfaces créées par le script : usb0 (Windows) et usb1 (Mac, Linux).
var links = []struct{ Name, Conn, Addr string }{
	{"usb0", "azmoos-usb0", "10.55.0.1/24"},
	{"usb1", "azmoos-usb1", "10.55.1.1/24"},
}

// Supported indique si le modèle sait se faire passer pour une carte réseau USB.
func Supported(family string) bool {
	return family == "pi4" || family == "pi5" || family == "pizero2"
}

type Manager struct {
	Config *config.Store
	Family string
	Root   string // « / » sur le Pi ; dossier temporaire dans les tests
	// Run exécute une commande (systemctl, nmcli) ; remplaçable dans les tests.
	Run func(name string, args ...string) error
	// PiHole indique si le bloqueur de pubs tourne (le PC l'utilise alors comme DNS).
	PiHole func() bool
}

// Status décrit le partage.
type Status struct {
	Supported    bool   `json:"supported"`
	Enabled      bool   `json:"enabled"`
	RebootNeeded bool   `json:"rebootNeeded"` // activé mais pas encore pris en compte par le Pi
	Active       bool   `json:"active"`       // carte réseau USB présente
	Connected    bool   `json:"connected"`    // un ordinateur est branché (lien actif)
	Filtered     bool   `json:"filtered"`     // le PC passe par le bloqueur de pubs
	PowerLow     bool   `json:"powerLow"`     // sous-tension détectée (port du PC trop faible)
	Family       string `json:"family"`
}

func (m *Manager) path(p string) string {
	if m.Root == "" {
		return p
	}
	return filepath.Join(m.Root, p)
}

func (m *Manager) run(name string, args ...string) error {
	if m.Run != nil {
		return m.Run(name, args...)
	}
	return exec.Command(name, args...).Run()
}

func (m *Manager) enabled() bool {
	var on bool
	m.Config.View(func(c *config.Config) { on = c.USBNet != nil && c.USBNet.Enabled })
	return on
}

func (m *Manager) configTxt() string {
	for _, p := range []string{"/boot/firmware/config.txt", "/boot/config.txt"} {
		if _, err := os.Stat(m.path(p)); err == nil {
			return m.path(p)
		}
	}
	return ""
}

// withBlock ajoute ou retire le bloc Azmo OS de config.txt (contenu d'origine rendu
// tel quel quand on le retire).
func withBlock(content string, on bool) string {
	var out []string
	in := false
	for _, l := range strings.Split(strings.TrimRight(content, "\n"), "\n") {
		switch {
		case strings.TrimSpace(l) == blockBegin:
			in = true
		case strings.TrimSpace(l) == blockEnd:
			in = false
		case !in:
			out = append(out, l)
		}
	}
	for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
		out = out[:len(out)-1]
	}
	if on {
		out = append(out, "", blockBegin, "[all]", "dtoverlay=dwc2,dr_mode=peripheral", blockEnd)
	}
	return strings.Join(out, "\n") + "\n"
}

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".azmoos-tmp"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// overlayActive indique si le Pi a démarré avec le contrôleur USB en mode périphérique.
func (m *Manager) overlayActive() bool {
	entries, _ := os.ReadDir(m.path("/sys/class/udc"))
	return len(entries) > 0
}

// dnsConf : avec le bloqueur, le DNS du PC est le Pi (Pi-hole répond sur toutes les
// interfaces) et le dnsmasq de NetworkManager ne fait que le DHCP, pour ne pas prendre
// le port 53 ; sinon NetworkManager s'occupe de tout.
func (m *Manager) dnsConf() string {
	if m.PiHole != nil && m.PiHole() {
		return "# Géré par Azmo OS : le PC utilise le bloqueur de pubs du Pi comme DNS.\nport=0\ndhcp-option=option:dns-server,0.0.0.0\n"
	}
	return "# Géré par Azmo OS.\n"
}

// SetEnabled active ou retire le partage. Un redémarrage du Pi est nécessaire pour que le
// port USB change de rôle.
func (m *Manager) SetEnabled(on bool) error {
	if on && !Supported(m.Family) {
		return errors.New("ce modèle de Raspberry Pi ne sait pas partager sa connexion par USB (Pi 4, Pi 5 ou Zero 2 nécessaire)")
	}
	cfgPath := m.configTxt()
	if on && cfgPath == "" {
		return errors.New("config.txt introuvable : ce n'est pas un Raspberry Pi ?")
	}
	if cfgPath != "" {
		b, err := os.ReadFile(cfgPath)
		if err != nil {
			return err
		}
		if next := withBlock(string(b), on); next != string(b) {
			if _, err := os.Stat(cfgPath + ".azmoos-bak"); os.IsNotExist(err) {
				_ = os.WriteFile(cfgPath+".azmoos-bak", b, 0o644)
			}
			mode := os.FileMode(0o644)
			if st, err := os.Stat(cfgPath); err == nil {
				mode = st.Mode().Perm()
			}
			if err := writeAtomic(cfgPath, []byte(next), mode); err != nil {
				return err
			}
		}
	}
	if on {
		if err := writeAtomic(m.path(scriptPath), []byte(gadgetScript), 0o755); err != nil {
			return err
		}
		if err := writeAtomic(m.path(unitPath), []byte(unit), 0o644); err != nil {
			return err
		}
		if err := writeAtomic(m.path(dnsmasqConf), []byte(m.dnsConf()), 0o644); err != nil {
			return err
		}
		_ = m.run("systemctl", "daemon-reload")
		if err := m.run("systemctl", "enable", unitName); err != nil {
			return errors.New("impossible d'activer le service de partage USB")
		}
		for _, l := range links {
			_ = m.run("nmcli", "connection", "delete", l.Conn) // repartir d'une connexion propre
			if err := m.run("nmcli", "connection", "add", "type", "ethernet", "ifname", l.Name, "con-name", l.Conn,
				"ipv4.method", "shared", "ipv4.addresses", l.Addr, "ipv6.method", "disabled", "connection.autoconnect", "yes"); err != nil {
				return errors.New("NetworkManager n'a pas accepté la connexion " + l.Conn)
			}
		}
		if m.overlayActive() {
			_ = m.run("systemctl", "start", unitName) // déjà en mode périphérique : effet immédiat
		}
	} else {
		_ = m.run("systemctl", "disable", "--now", unitName)
		for _, l := range links {
			_ = m.run("nmcli", "connection", "delete", l.Conn)
		}
		for _, p := range []string{scriptPath, unitPath, dnsmasqConf} {
			_ = os.Remove(m.path(p))
		}
		_ = m.run("systemctl", "daemon-reload")
	}
	return m.Config.Update(func(c *config.Config) error { c.USBNet = &config.USBNet{Enabled: on}; return nil })
}

// Refresh met à jour le DNS donné au PC quand le bloqueur apparaît ou disparaît.
func (m *Manager) Refresh() {
	if !m.enabled() {
		return
	}
	want := m.dnsConf()
	b, _ := os.ReadFile(m.path(dnsmasqConf))
	if string(b) == want {
		return
	}
	if writeAtomic(m.path(dnsmasqConf), []byte(want), 0o644) == nil {
		for _, l := range links {
			_ = m.run("nmcli", "connection", "up", l.Conn) // relance le dnsmasq de cette connexion
		}
	}
}

func readTrim(p string) string {
	b, _ := os.ReadFile(p)
	return strings.TrimSpace(string(b))
}

// Status décrit l'état actuel. throttled est la valeur de vcgencmd get_throttled.
func (m *Manager) Status(throttled string) Status {
	st := Status{Supported: Supported(m.Family), Enabled: m.enabled(), Family: m.Family}
	if !st.Enabled {
		return st
	}
	for _, l := range links {
		dev := m.path("/sys/class/net/" + l.Name)
		if _, err := os.Stat(dev); err == nil {
			st.Active = true
			if readTrim(dev+"/carrier") == "1" {
				st.Connected = true
			}
		}
	}
	st.RebootNeeded = !st.Active && !m.overlayActive()
	st.Filtered = m.PiHole != nil && m.PiHole()
	if v, err := strconv.ParseUint(strings.TrimPrefix(throttled, "0x"), 16, 32); err == nil && v&0x1 != 0 {
		st.PowerLow = true
	}
	return st
}

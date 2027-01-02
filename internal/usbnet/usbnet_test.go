package usbnet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azmoweb/azmoos/internal/config"
)

const bootCfg = "# config\ndtparam=audio=on\n\n[pi4]\narm_boost=1\n"

func setup(t *testing.T, family string) (*Manager, string, *[]string, *bool) {
	t.Helper()
	root := t.TempDir()
	cfg, err := config.Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Join(root, "boot/firmware"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "boot/firmware/config.txt"), []byte(bootCfg), 0o644)
	var calls []string
	pihole := false
	m := &Manager{Config: cfg, Family: family, Root: root,
		Run:    func(n string, a ...string) error { calls = append(calls, n+" "+strings.Join(a, " ")); return nil },
		PiHole: func() bool { return pihole }}
	return m, root, &calls, &pihole
}

func read(t *testing.T, root, p string) string {
	b, _ := os.ReadFile(filepath.Join(root, p))
	return string(b)
}

func TestEnableAndDisable(t *testing.T) {
	m, root, calls, pihole := setup(t, "pi4")
	*pihole = true
	if err := m.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	if c := read(t, root, "boot/firmware/config.txt"); !strings.Contains(c, blockBegin+"\n[all]\ndtoverlay=dwc2,dr_mode=peripheral") {
		t.Fatalf("config.txt :\n%s", c)
	}
	if s := read(t, root, scriptPath); !strings.Contains(s, "rndis.usb0") || !strings.Contains(s, "ecm.usb1") || !strings.Contains(s, "5162001") {
		t.Fatal("script du gadget USB incomplet")
	}
	if st, _ := os.Stat(filepath.Join(root, scriptPath)); st.Mode().Perm()&0o100 == 0 {
		t.Fatal("le script doit être exécutable")
	}
	if u := read(t, root, unitPath); !strings.Contains(u, "ExecStart="+scriptPath) {
		t.Fatal("service systemd incomplet")
	}
	if d := read(t, root, dnsmasqConf); !strings.Contains(d, "port=0") || !strings.Contains(d, "dns-server,0.0.0.0") {
		t.Fatalf("avec le bloqueur, le PC doit l'utiliser comme DNS : %q", d)
	}
	all := strings.Join(*calls, "\n")
	for _, want := range []string{"systemctl enable " + unitName, "ifname usb0 con-name azmoos-usb0 ipv4.method shared ipv4.addresses 10.55.0.1/24",
		"ifname usb1 con-name azmoos-usb1 ipv4.method shared ipv4.addresses 10.55.1.1/24"} {
		if !strings.Contains(all, want) {
			t.Fatalf("commande manquante (%s) :\n%s", want, all)
		}
	}
	if st := m.Status(""); !st.Enabled || !st.RebootNeeded || st.Active || !st.Filtered {
		t.Fatalf("état après activation : %+v", st)
	}
	// Carte USB présente et PC branché.
	_ = os.MkdirAll(filepath.Join(root, "sys/class/net/usb0"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "sys/class/net/usb0/carrier"), []byte("1\n"), 0o644)
	if st := m.Status("0x50005"); !st.Active || !st.Connected || st.RebootNeeded || !st.PowerLow {
		t.Fatalf("état branché : %+v", st)
	}
	// Bloqueur désinstallé : le PC reçoit le DNS de NetworkManager.
	*pihole = false
	m.Refresh()
	if d := read(t, root, dnsmasqConf); strings.Contains(d, "port=0") {
		t.Fatalf("sans bloqueur, pas de port=0 : %q", d)
	}
	// Désactivation : config.txt d'origine, fichiers retirés.
	if err := m.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	if c := read(t, root, "boot/firmware/config.txt"); c != bootCfg {
		t.Fatalf("config.txt non restauré :\n%q", c)
	}
	for _, p := range []string{scriptPath, unitPath, dnsmasqConf} {
		if _, err := os.Stat(filepath.Join(root, p)); err == nil {
			t.Fatalf("%s doit être supprimé", p)
		}
	}
	if !strings.Contains(strings.Join(*calls, "\n"), "connection delete azmoos-usb1") {
		t.Fatal("les connexions NetworkManager doivent être supprimées")
	}
}

func TestUnsupportedModel(t *testing.T) {
	m, root, _, _ := setup(t, "pi3")
	if err := m.SetEnabled(true); err == nil {
		t.Fatal("un Pi 3 ne sait pas faire carte réseau USB : refus attendu")
	}
	if c := read(t, root, "boot/firmware/config.txt"); c != bootCfg {
		t.Fatal("config.txt ne doit pas être modifié sur un modèle non pris en charge")
	}
}

package quiet

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOverheatGuard(t *testing.T) {
	m, root, _ := newManager(t, "pi5")
	write(t, root, "/sys/class/thermal/cooling_device0/type", "pwm-fan\n")
	write(t, root, "/sys/class/thermal/cooling_device0/max_state", "4\n")
	write(t, root, "/sys/class/thermal/cooling_device0/cur_state", "1\n")
	var events []bool
	m.OnHot = func(hot bool, _ float64) { events = append(events, hot) }
	temp := func(c int) { write(t, root, "/sys/class/thermal/thermal_zone0/temp", itoa(c*1000)+"\n") }

	// Un pic bref ne déclenche rien : il faut une minute au-dessus de 78 °C.
	temp(79)
	m.checkHeat()
	temp(60)
	m.checkHeat()
	for i := 0; i < 3; i++ {
		temp(79)
		m.checkHeat()
	}
	if m.Hot() {
		t.Fatal("trois relevés chauds ne suffisent pas (pic bref)")
	}
	m.checkHeat()
	if !m.Hot() || len(events) != 1 || !events[0] {
		t.Fatalf("protection attendue après une minute au-dessus de 78 °C : %v", events)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "/sys/class/thermal/cooling_device0/cur_state")); string(b) != "4" {
		t.Fatalf("le ventilateur doit tourner à fond : %q", b)
	}
	if !m.Status().Hot {
		t.Fatal("l'état doit signaler la protection")
	}
	// Hystérésis : à 74 °C on reste protégé, on ne relâche que sous 70 °C.
	temp(74)
	m.checkHeat()
	if !m.Hot() {
		t.Fatal("pas de relâchement avant 70 °C")
	}
	temp(68)
	m.checkHeat()
	if m.Hot() || len(events) != 2 || events[1] {
		t.Fatalf("retour à la normale attendu sous 70 °C : %v", events)
	}
	// Au-delà de 83 °C, protection immédiate, même mode silencieux désactivé.
	q := m.Settings()
	q.Enabled = false
	_ = m.Save(q)
	temp(84)
	m.checkHeat()
	if !m.Hot() {
		t.Fatal("protection immédiate à 84 °C, même mode silencieux désactivé")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

package quiet

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Protection contre la surchauffe. Elle fonctionne toujours, même quand le mode
// silencieux est désactivé : au-delà de HotTemp pendant une minute (ou tout de suite à
// CriticalTemp), le ventilateur passe à fond et les tâches lourdes programmées
// (mises à jour, sauvegardes) attendent que le Pi soit redescendu sous CoolTemp.
const (
	HotTemp      = 78.0
	CriticalTemp = 83.0
	CoolTemp     = 70.0
	heatSamples  = 4 // relevés consécutifs (toutes les 15 s) avant d'agir
)

// Hot indique si la protection contre la surchauffe est active.
func (m *Manager) Hot() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.hot
}

// HeatLoop surveille la température toutes les 15 secondes (bloquant).
func (m *Manager) HeatLoop() {
	for {
		m.checkHeat()
		time.Sleep(15 * time.Second)
	}
}

func (m *Manager) temperature() float64 {
	t, err := strconv.ParseFloat(readTrim(m.path("/sys/class/thermal/thermal_zone0/temp")), 64)
	if err != nil {
		return 0
	}
	return t / 1000
}

// checkHeat fait un relevé et active ou lève la protection (avec hystérésis).
func (m *Manager) checkHeat() {
	t := m.temperature()
	if t <= 0 {
		return
	}
	m.mu.Lock()
	changed := false
	switch {
	case !m.hot && (t >= CriticalTemp || (t >= HotTemp && m.warm+1 >= heatSamples)):
		m.hot, m.warm, changed = true, 0, true
	case !m.hot && t >= HotTemp:
		m.warm++
	case !m.hot:
		m.warm = 0
	case t < CoolTemp:
		m.hot, changed = false, true
	}
	hot, cb := m.hot, m.OnHot
	m.mu.Unlock()
	if hot {
		m.fanMax() // réaffirmé à chaque relevé tant que le Pi est chaud
	}
	if changed && cb != nil {
		cb(hot, t)
	}
}

// fanMax pousse les ventilateurs pilotables à leur vitesse maximale. Le noyau reprend
// la main tout seul une fois la température redescendue.
func (m *Manager) fanMax() {
	devs, _ := filepath.Glob(m.path("/sys/class/thermal/cooling_device*"))
	for _, d := range devs {
		if !strings.Contains(readTrim(filepath.Join(d, "type")), "fan") {
			continue
		}
		if max := readTrim(filepath.Join(d, "max_state")); max != "" {
			_ = os.WriteFile(filepath.Join(d, "cur_state"), []byte(max), 0o644)
		}
	}
}

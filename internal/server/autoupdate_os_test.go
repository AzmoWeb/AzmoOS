package server

import (
	"testing"
	"time"

	"github.com/azmoweb/azmoos/internal/config"
	"github.com/azmoweb/azmoos/internal/events"
	"github.com/azmoweb/azmoos/internal/notify"
)

func TestShouldApply(t *testing.T) {
	day := func(h int) time.Time { return time.Date(2026, 12, 5, h, 30, 0, 0, time.Local) }
	if !shouldApply(day(4), day(1)) {
		t.Fatal("la nuit, la mise à jour doit s'installer")
	}
	if shouldApply(day(15), day(14)) {
		t.Fatal("en journée, on attend la nuit")
	}
	if !shouldApply(day(15), day(15).Add(-49*time.Hour)) {
		t.Fatal("Pi éteint la nuit : installer après deux jours d'attente")
	}
	for v, want := range map[string]bool{"v0.5.1": true, "v1.0.0": true, "dev": false, "v0.5.0-3-gabc": false, "abc123": false} {
		if releaseBuild(v) != want {
			t.Errorf("releaseBuild(%q) = %v", v, !want)
		}
	}
}

func TestAnnounceVersion(t *testing.T) {
	dir := t.TempDir()
	cfg, _ := config.Load(dir)
	s := &Server{Version: "v0.5.0", Config: cfg, Events: events.Open(dir), Notify: notify.New(cfg)}
	s.announceVersion() // premier démarrage : rien à annoncer
	if items, _ := s.Notify.List(); len(items) != 0 {
		t.Fatalf("pas de notification au premier démarrage : %v", items)
	}
	s.Version = "v0.5.1"
	s.announceVersion()
	items, _ := s.Notify.List()
	if len(items) != 1 || s.setting(SettingLastVersion) != "v0.5.1" {
		t.Fatalf("la mise à jour doit être annoncée une fois : %v", items)
	}
	s.announceVersion()
	if items, _ := s.Notify.List(); len(items) != 1 {
		t.Fatal("pas de deuxième annonce pour la même version")
	}
}

func TestOSAutoUpdateSetting(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	a := newClient(t, ts)
	a.do("POST", "/api/setup", map[string]string{"username": "azmo", "display": "Azmo", "password": "motdepasse1"}, true)
	if _, u := a.do("GET", "/api/updates", nil, false); u["auto"] != true {
		t.Fatalf("activée par défaut : %v", u["auto"])
	}
	a.do("POST", "/api/updates/auto", map[string]bool{"enabled": false}, true)
	if _, u := a.do("GET", "/api/updates", nil, false); u["auto"] != false {
		t.Fatalf("désactivation : %v", u["auto"])
	}
}

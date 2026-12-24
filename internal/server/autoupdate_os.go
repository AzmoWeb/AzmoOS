package server

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/azmoweb/azmoos/internal/auth"
	"github.com/azmoweb/azmoos/internal/events"
	"github.com/azmoweb/azmoos/internal/notify"
)

// Mise à jour automatique d'Azmo OS : quand une nouvelle version est publiée sur GitHub,
// chaque Pi la télécharge, vérifie son empreinte SHA-256 et l'installe la nuit.
const (
	SettingOSAutoUpdate = "os_autoupdate" // « off » la désactive ; activée par défaut
	SettingLastVersion  = "last_version"  // dernière version démarrée (pour annoncer une mise à jour)
)

func (s *Server) autoUpdateOS() bool { return s.setting(SettingOSAutoUpdate) != "off" }

// tooHot : pas de mise à jour pendant une surchauffe, on attend que le Pi refroidisse.
func (s *Server) tooHot() bool { return s.Quiet != nil && s.Quiet.Hot() }

// releaseBuild indique si ce binaire vient d'une version publiée (pas d'une compilation locale).
func releaseBuild(v string) bool {
	return strings.HasPrefix(v, "v") && !strings.Contains(v, "-") && strings.Count(v, ".") == 2
}

// shouldApply : on installe la nuit (3 h - 6 h), ou à n'importe quelle heure si la mise à
// jour attend depuis plus de deux jours (Pi éteint la nuit).
func shouldApply(now, pendingSince time.Time) bool {
	h := now.Hour()
	return (h >= 3 && h < 6) || now.Sub(pendingSince) > 48*time.Hour
}

// announceVersion prévient l'administrateur quand Azmo OS vient de changer de version.
func (s *Server) announceVersion() {
	prev := s.setting(SettingLastVersion)
	if prev == s.Version {
		return
	}
	_ = s.setSetting(SettingLastVersion, s.Version)
	if prev == "" || !releaseBuild(s.Version) {
		return
	}
	s.Events.Add(events.Info, "system", "", "", fmt.Sprintf("Azmo OS mis à jour : %s → %s", prev, s.Version))
	if s.Notify != nil {
		lang := s.Notify.Settings().Lang
		s.Notify.Raise("", "updates", notify.Info, notify.T(lang, "Azmo OS est à jour", "Azmo OS is up to date"),
			fmt.Sprintf(notify.T(lang, "Ton Pi est passé de %s à %s. Recharge la page pour voir les nouveautés.", "Your Pi moved from %s to %s. Reload the page to see what's new."), prev, s.Version))
	}
}

// UpdateLoop vérifie les nouvelles versions toutes les 6 heures et, si la mise à jour
// automatique est active, les installe (bloquant).
func (s *Server) UpdateLoop() {
	s.announceVersion()
	time.Sleep(time.Minute)
	var lastCheck, pendingSince, lastAttempt time.Time
	for {
		if time.Since(lastCheck) >= 6*time.Hour {
			s.Updater.Check()
			lastCheck = time.Now()
		}
		info := s.Updater.Info()
		switch {
		case !info.Available || info.Latest == nil:
			pendingSince = time.Time{}
		default:
			if pendingSince.IsZero() {
				pendingSince = time.Now()
			}
			if s.autoUpdateOS() && releaseBuild(s.Version) && shouldApply(time.Now(), pendingSince) && !s.tooHot() &&
				time.Since(lastAttempt) > 6*time.Hour && !s.Jobs.Running("updater:azmoos") {
				lastAttempt = time.Now()
				s.Events.Add(events.Info, "system", "", "", "Mise à jour automatique d'Azmo OS vers "+info.Latest.Version)
				if err := s.Updater.Apply(restartSoon); err != nil {
					log.Printf("mise à jour automatique : %v", err)
				}
			}
		}
		time.Sleep(10 * time.Minute)
	}
}

func (s *Server) routesOSUpdate(handle routeFn) {
	handle("POST /api/updates/auto", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if !decode(w, r, &req) {
			return
		}
		v := "on"
		if !req.Enabled {
			v = "off"
		}
		if err := s.setSetting(SettingOSAutoUpdate, v); err != nil {
			fail(w, 500, err)
			return
		}
		if req.Enabled {
			s.log(r, events.Info, "system", "Mise à jour automatique d'Azmo OS activée")
		} else {
			s.log(r, events.Warning, "system", "Mise à jour automatique d'Azmo OS désactivée")
		}
		ok(w)
	})
}

package server

import (
	"fmt"
	"net/http"

	"github.com/azmoweb/azmoos/internal/auth"
	"github.com/azmoweb/azmoos/internal/config"
	"github.com/azmoweb/azmoos/internal/events"
	"github.com/azmoweb/azmoos/internal/notify"
)

func (s *Server) routesQuiet(handle routeFn) {
	if s.Quiet == nil {
		return
	}
	handle("GET /api/quiet", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.Quiet.Status())
	})
	handle("PUT /api/quiet", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		var req config.Quiet
		if !decode(w, r, &req) {
			return
		}
		if err := s.Quiet.Save(req); err != nil {
			fail(w, 400, err)
			return
		}
		if req.Enabled {
			s.log(r, events.Info, "system", "Mode silencieux activé")
		} else {
			s.log(r, events.Info, "system", "Mode silencieux désactivé")
		}
		writeJSON(w, 200, s.Quiet.Status())
	})
}

// HeatAlert prévient quand la protection contre la surchauffe s'active ou se lève.
func (s *Server) HeatAlert(hot bool, tempC float64) {
	if !hot {
		s.Events.Add(events.Info, "system", "", "", fmt.Sprintf("Protection contre la surchauffe levée (%.0f °C)", tempC))
		if s.Notify != nil {
			s.Notify.Resolve("heat-guard")
		}
		return
	}
	s.Events.Add(events.Warning, "system", "", "", fmt.Sprintf("Protection contre la surchauffe activée (%.0f °C)", tempC))
	if s.Notify == nil {
		return
	}
	lang := s.Notify.Settings().Lang
	s.Notify.Raise("heat-guard", "temperature", notify.Critical,
		notify.T(lang, "Protection contre la surchauffe", "Overheating protection"),
		fmt.Sprintf(notify.T(lang,
			"Ton Pi est monté à %.0f °C : le ventilateur tourne à fond et les mises à jour et sauvegardes programmées attendent qu'il redescende sous 70 °C. Vérifie que rien ne bouche l'aération.",
			"Your Pi reached %.0f °C: the fan is at full speed and scheduled updates and backups wait until it is back below 70 °C. Check that nothing blocks the airflow."), tempC))
}

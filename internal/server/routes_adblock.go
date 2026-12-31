package server

import (
	"net/http"

	"github.com/azmoweb/azmoos/internal/adblock"
	"github.com/azmoweb/azmoos/internal/auth"
	"github.com/azmoweb/azmoos/internal/events"
	"github.com/azmoweb/azmoos/internal/store"
)

// NewAdBlock prépare le bloqueur de pubs (Pi-hole piloté par Azmo OS).
func (s *Server) NewAdBlock() *adblock.Manager {
	return &adblock.Manager{
		Config:  s.Config,
		Install: func(compose string) error { return s.Store.Install(adblock.AppID, compose, nil) },
		Exists:  func() bool { return s.Store.IsInstalled(adblock.AppID) },
		Running: func() bool {
			list, err := s.Docker.List()
			if err != nil {
				return false
			}
			for _, c := range list {
				if c.Project == store.ProjectPrefix+adblock.AppID && c.State == "running" {
					return true
				}
			}
			return false
		},
		Render:   func(tpl string) string { return s.Store.Render(tpl, adblock.AppID) },
		APIBase:  "http://127.0.0.1:8081/api",
		DNSAddr:  "127.0.0.1:53",
		PortFree: adblock.DefaultPortFree,
		Router:   adblock.DetectRouter,
		Start:    func() error { return s.Store.Control(adblock.AppID, "start") },
	}
}

func (s *Server) routesAdBlock(handle routeFn) {
	if s.AdBlock == nil {
		return
	}
	handle("GET /api/adblock", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.AdBlock.Status())
	})
	handle("POST /api/adblock/enable", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		if err := s.AdBlock.Enable(); err != nil {
			fail(w, 400, err)
			return
		}
		s.log(r, events.Info, "apps", "Bloqueur de pubs en cours d'installation")
		ok(w)
	})
	handle("POST /api/adblock/pause", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Seconds int `json:"seconds"`
		}
		if !decode(w, r, &req) {
			return
		}
		if req.Seconds < 0 || req.Seconds > 24*3600 {
			fail(w, 400, errString("durée de pause invalide"))
			return
		}
		if err := s.AdBlock.Pause(req.Seconds); err != nil {
			fail(w, 502, err)
			return
		}
		if req.Seconds == 0 {
			s.log(r, events.Info, "apps", "Bloqueur de pubs réactivé")
		} else {
			s.log(r, events.Info, "apps", "Bloqueur de pubs mis en pause")
		}
		ok(w)
	})
	handle("POST /api/adblock/adult", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if !decode(w, r, &req) {
			return
		}
		if err := s.AdBlock.SetAdult(req.Enabled); err != nil {
			fail(w, 400, err)
			return
		}
		if req.Enabled {
			s.log(r, events.Info, "security", "Filtre des contenus pour adultes activé")
		} else {
			s.log(r, events.Warning, "security", "Désactivation du filtre des contenus pour adultes demandée (effective dans 24 h)")
		}
		writeJSON(w, 200, s.AdBlock.Status())
	})
	handle("POST /api/adblock/home", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if !decode(w, r, &req) {
			return
		}
		if err := s.AdBlock.SetHome(req.Enabled); err != nil {
			fail(w, 400, err)
			return
		}
		if req.Enabled {
			s.log(r, events.Info, "network", "Anti-pub : mode toute la maison activé (le Pi distribue aussi les adresses)")
		} else {
			s.log(r, events.Info, "network", "Anti-pub : mode toute la maison désactivé")
		}
		writeJSON(w, 200, s.AdBlock.Status())
	})
	handle("POST /api/adblock/adopt", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Password string `json:"password"`
		}
		if !decode(w, r, &req) {
			return
		}
		if err := s.AdBlock.Adopt(req.Password); err != nil {
			fail(w, 400, err)
			return
		}
		ok(w)
	})
}

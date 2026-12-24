package server

import (
	"net/http"

	"github.com/azmoweb/azmoos/internal/auth"
	"github.com/azmoweb/azmoos/internal/config"
	"github.com/azmoweb/azmoos/internal/events"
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

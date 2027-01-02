package server

import (
	"net/http"
	"time"

	"github.com/azmoweb/azmoos/internal/auth"
	"github.com/azmoweb/azmoos/internal/events"
	"github.com/azmoweb/azmoos/internal/usbnet"
)

// NewUSBNet prépare le partage de connexion par USB.
func (s *Server) NewUSBNet() *usbnet.Manager {
	return &usbnet.Manager{
		Config: s.Config,
		Family: s.Hardware.Family,
		PiHole: func() bool { return s.AdBlock != nil && s.AdBlock.Exists() && s.AdBlock.Running() },
	}
}

// USBNetLoop garde le DNS donné au PC à jour (bloqueur installé ou retiré).
func (s *Server) USBNetLoop() {
	for {
		time.Sleep(5 * time.Minute)
		s.USBNet.Refresh()
	}
}

func (s *Server) routesUSBNet(handle routeFn) {
	if s.USBNet == nil {
		return
	}
	handle("GET /api/network/usb", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.USBNet.Status(s.Monitor.Snapshot().Throttled))
	})
	handle("PUT /api/network/usb", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if !decode(w, r, &req) {
			return
		}
		if err := s.USBNet.SetEnabled(req.Enabled); err != nil {
			fail(w, 400, err)
			return
		}
		if req.Enabled {
			s.log(r, events.Info, "network", "Partage de connexion par USB activé")
		} else {
			s.log(r, events.Info, "network", "Partage de connexion par USB désactivé")
		}
		writeJSON(w, 200, s.USBNet.Status(s.Monitor.Snapshot().Throttled))
	})
}

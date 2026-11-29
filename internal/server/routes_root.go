package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/azmoweb/azmoos/internal/auth"
	"github.com/azmoweb/azmoos/internal/config"
	"github.com/azmoweb/azmoos/internal/events"
	"github.com/azmoweb/azmoos/internal/files"
)

// Mode root : comme « sudo -i » dans un terminal. Un administrateur retape son mot de
// passe (et son code de double authentification) pour accéder à tout le système de
// fichiers pendant 15 minutes, uniquement depuis la session où il l'a déverrouillé.

const rootTTL = 15 * time.Minute

var (
	rootMu     sync.Mutex
	rootGrants = map[string]time.Time{} // jeton de session → fin du mode root
	systemFS   = files.New("/")
)

func rootUntil(token string) (time.Time, bool) {
	rootMu.Lock()
	defer rootMu.Unlock()
	until, ok := rootGrants[token]
	if ok && time.Now().After(until) {
		delete(rootGrants, token)
		return time.Time{}, false
	}
	return until, ok
}

func isRoot(r *http.Request) bool { return r.URL.Query().Get("scope") == "root" }

// fsFor choisit /DATA, ou / si la requête demande le mode root et qu'il est déverrouillé.
func (s *Server) fsFor(w http.ResponseWriter, r *http.Request) (*files.FS, bool) {
	if !isRoot(r) {
		return s.Files, true
	}
	id := auth.From(r.Context())
	if id == nil || id.Role != config.RoleAdmin {
		fail(w, 403, errString("accès root réservé aux administrateurs"))
		return nil, false
	}
	if _, ok := rootUntil(id.Token); !ok {
		fail(w, 403, errString("mode root verrouillé : entre ton mot de passe pour le déverrouiller"))
		return nil, false
	}
	return systemFS, true
}

// fileLog journalise une modification ; en mode root, c'est un avertissement de sécurité.
func (s *Server) fileLog(r *http.Request, msg string) {
	if isRoot(r) {
		s.log(r, events.Warning, "security", "Mode root · "+msg)
		return
	}
	s.log(r, events.Info, "files", msg)
}

func (s *Server) routesRoot(handle routeFn) {
	status := func(w http.ResponseWriter, r *http.Request) {
		id := auth.From(r.Context())
		until, active := rootUntil(id.Token)
		var u int64
		if active {
			u = until.Unix()
		}
		writeJSON(w, 200, map[string]any{"active": active, "until": u, "totp": s.Auth.TOTPEnabled(id.Username), "minutes": int(rootTTL.Minutes())})
	}
	handle("GET /api/files/root", auth.PermAdmin, status)
	handle("POST /api/files/root", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		ip := auth.ClientIP(r)
		if !s.Auth.Allowed(ip) {
			fail(w, 429, auth.ErrLocked)
			return
		}
		var req struct {
			Password string `json:"password"`
			Code     string `json:"code"`
		}
		if !decode(w, r, &req) {
			return
		}
		id := auth.From(r.Context())
		good := s.Auth.Check(id.Username, req.Password)
		if good && s.Auth.TOTPEnabled(id.Username) {
			good, _ = s.Auth.VerifySecondFactor(id.Username, req.Code)
		}
		if !good {
			s.Auth.Failed(ip)
			s.log(r, events.Warning, "security", "Mode root refusé : mot de passe incorrect")
			fail(w, 401, errString("mot de passe incorrect"))
			return
		}
		s.Auth.Succeeded(ip)
		rootMu.Lock()
		rootGrants[id.Token] = time.Now().Add(rootTTL)
		rootMu.Unlock()
		s.log(r, events.Warning, "security", "Mode root activé : accès à tout le système de fichiers")
		status(w, r)
	})
	handle("DELETE /api/files/root", auth.PermAdmin, func(w http.ResponseWriter, r *http.Request) {
		rootMu.Lock()
		delete(rootGrants, auth.From(r.Context()).Token)
		rootMu.Unlock()
		s.log(r, events.Info, "security", "Mode root désactivé")
		ok(w)
	})

	// Éditeur de texte (dans /DATA, ou partout en mode root).
	handle("GET /api/files/text", auth.PermFilesRead, func(w http.ResponseWriter, r *http.Request) {
		fs, okFS := s.fsFor(w, r)
		if !okFS {
			return
		}
		tf, err := fs.ReadText(r.URL.Query().Get("path"))
		if err != nil {
			fail(w, 400, err)
			return
		}
		writeJSON(w, 200, tf)
	})
	handle("PUT /api/files/text", auth.PermFilesWrite, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Path    string `json:"path"`
			Content string `json:"content"`
			ModTime string `json:"modTime"`
			Create  bool   `json:"create"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, files.MaxText*2)).Decode(&req); err != nil {
			fail(w, 400, errString("requête invalide"))
			return
		}
		fs, okFS := s.fsFor(w, r)
		if !okFS {
			return
		}
		expect, _ := strconv.ParseInt(req.ModTime, 10, 64)
		tf, err := fs.WriteText(req.Path, req.Content, expect, req.Create)
		if err != nil {
			code := 400
			if errors.Is(err, files.ErrConflict) {
				code = 409
			}
			fail(w, code, err)
			return
		}
		s.fileLog(r, "Fichier modifié : "+tf.Path)
		writeJSON(w, 200, tf)
	})
}

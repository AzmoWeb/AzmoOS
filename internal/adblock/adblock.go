// Package adblock installe et pilote un bloqueur de publicités pour toute la maison :
// Pi-hole, un serveur DNS qui refuse de résoudre les adresses des régies publicitaires
// et des pisteurs. Une fois la box (ou chaque appareil) réglée pour utiliser le Pi comme
// DNS, les pubs disparaissent des sites, des applications et des télés connectées.
//
// Limite connue : les pubs de YouTube viennent des mêmes adresses que les vidéos, aucun
// bloqueur DNS ne peut les retirer.
package adblock

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/azmoweb/azmoos/internal/config"
)

// AppID est l'identifiant de Pi-hole dans l'App Store.
const AppID = "pihole"

// Listes ajoutées à celle d'origine de Pi-hole : HaGeZi Pro (pubs, pisteurs, arnaques,
// très peu de faux positifs, couvre aussi les régies françaises).
var ExtraLists = []string{
	"https://cdn.jsdelivr.net/gh/hagezi/dns-blocklists@latest/domains/pro.txt",
}

// Serveurs DNS utilisés derrière Pi-hole : Quad9 (filtrage des sites malveillants,
// pas de revente des données).
const upstreams = "9.9.9.9;149.112.112.112"

const composeTpl = `services:
  pihole:
    image: pihole/pihole:latest
    container_name: pihole
    restart: unless-stopped
    environment:
      - TZ={{TZ}}
      - FTLCONF_webserver_api_password=%s
      - FTLCONF_dns_listeningMode=all
      - FTLCONF_dns_upstreams=` + upstreams + `
    ports:
      - "53:53/tcp"
      - "53:53/udp"
      - "8081:80"
    volumes:
      - {{APPDATA}}/etc-pihole:/etc/pihole
`

// Installer installe une app avec un fichier compose donné (remplaçable dans les tests).
type Installer func(compose string) error

type Manager struct {
	Config  *config.Store
	Install Installer               // installe Pi-hole avec ce compose
	Exists  func() bool             // Pi-hole est-il installé ?
	Running func() bool             // son conteneur tourne-t-il ?
	Render  func(tpl string) string // remplace {{TZ}}, {{APPDATA}}…
	APIBase string                  // http://127.0.0.1:8081/api
	DNSAddr string                  // 127.0.0.1:53
	// PortFree vérifie que le port DNS est libre avant l'installation.
	PortFree func() error
	// Start redémarre le conteneur Pi-hole (mode toute la maison) ; peut être nil.
	Start func() error
	// HomeNet détecte le réseau local (DetectHomeNet sur le Pi) ; remplaçable dans les tests.
	HomeNet func() (*HomeNet, error)
	// Router détecte la box (DetectRouter sur le Pi) ; peut être nil.
	Router func() string
	// Retry : intervalle entre deux essais pendant le démarrage de Pi-hole (5 s par défaut).
	Retry time.Duration

	once      sync.Once
	hc        *http.Client
	mu        sync.Mutex
	sid       string
	phase     string // "", installing, configuring, ready, error
	adultBusy bool
	msg       string
}

func (m *Manager) client() *http.Client {
	m.once.Do(func() { m.hc = &http.Client{Timeout: 15 * time.Second} })
	return m.hc
}

// Compose renvoie le fichier compose de Pi-hole avec ce mot de passe.
func Compose(password string) string { return fmt.Sprintf(composeTpl, password) }

func randomPassword() string {
	const chars = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 20)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		b[i] = chars[n.Int64()]
	}
	return string(b)
}

// setPassword change le mot de passe sans toucher aux autres réglages (filtre adulte…).
func setPassword(c *config.Config, pw string) {
	if c.AdBlock == nil {
		c.AdBlock = &config.AdBlock{}
	}
	c.AdBlock.Password = pw
}

func (m *Manager) password() string {
	var p string
	m.Config.View(func(c *config.Config) {
		if c.AdBlock != nil {
			p = c.AdBlock.Password
		}
	})
	return p
}

func (m *Manager) setPhase(phase, msg string) {
	m.mu.Lock()
	m.phase, m.msg = phase, msg
	m.mu.Unlock()
}

// DefaultPortFree essaie d'ouvrir le port 53 (TCP et UDP) puis le referme.
func DefaultPortFree() error {
	l, err := net.Listen("tcp", ":53")
	if err != nil {
		return errors.New("le port 53 est déjà utilisé : un autre serveur DNS tourne sur ce Pi")
	}
	l.Close()
	u, err := net.ListenPacket("udp", ":53")
	if err != nil {
		return errors.New("le port 53 est déjà utilisé : un autre serveur DNS tourne sur ce Pi")
	}
	u.Close()
	return nil
}

// Enable installe Pi-hole préconfiguré, puis ajoute les listes de blocage en arrière-plan.
func (m *Manager) Enable() error {
	m.mu.Lock()
	busy := m.phase == "installing" || m.phase == "configuring"
	m.mu.Unlock()
	if busy {
		return errors.New("l'installation du bloqueur est déjà en cours")
	}
	if m.Exists() {
		return errors.New("Pi-hole est déjà installé")
	}
	if m.PortFree != nil {
		if err := m.PortFree(); err != nil {
			return err
		}
	}
	pw := randomPassword()
	if err := m.Config.Update(func(c *config.Config) error { setPassword(c, pw); c.AdBlock.Home = false; return nil }); err != nil {
		return err
	}
	m.mu.Lock()
	m.sid = ""
	m.mu.Unlock()
	if err := m.Install(m.Render(Compose(pw))); err != nil {
		return err
	}
	m.setPhase("installing", "")
	go m.configure(5 * time.Minute)
	return nil
}

// configure attend que Pi-hole réponde, ajoute les listes et met à jour la base de blocage.
func (m *Manager) configure(wait time.Duration) {
	deadline := time.Now().Add(wait)
	for {
		if err := m.auth(); err == nil {
			break
		}
		if time.Now().After(deadline) {
			m.setPhase("error", "Pi-hole ne répond pas : regarde ses journaux dans Mes applications.")
			return
		}
		retry := m.Retry
		if retry == 0 {
			retry = 5 * time.Second
		}
		time.Sleep(retry)
	}
	m.setPhase("configuring", "")
	for _, l := range ExtraLists {
		body := map[string]any{"address": l, "comment": "Ajoutée par Azmo OS", "groups": []int{0}, "enabled": true}
		_ = m.api("POST", "/lists?type=block", body, nil) // déjà présente : sans gravité
	}
	slow := &http.Client{Timeout: 10 * time.Minute}
	if err := m.apiWith(slow, "POST", "/action/gravity", nil, nil); err != nil {
		m.setPhase("error", "Les listes de blocage n'ont pas pu être téléchargées : "+err.Error())
		return
	}
	if st, err := m.stats(); err == nil && st.Domains == 0 {
		m.setPhase("error", "Les listes de blocage n'ont pas pu être téléchargées (le Pi a-t-il accès à internet ?). Pi-hole réessaiera tout seul chaque semaine ; tu peux aussi relancer « Mettre à jour la gravité » dans Pi-hole.")
		return
	}
	m.setPhase("ready", "")
}

// ---------- API de Pi-hole (v6) ----------

func (m *Manager) auth() error {
	pw := m.password()
	if pw == "" {
		return errors.New("mot de passe Pi-hole inconnu")
	}
	var out struct {
		Session struct {
			Valid bool   `json:"valid"`
			SID   string `json:"sid"`
		} `json:"session"`
	}
	if err := m.raw(m.client(), "POST", "/auth", map[string]string{"password": pw}, &out, ""); err != nil {
		return err
	}
	if !out.Session.Valid {
		return errors.New("mot de passe Pi-hole refusé")
	}
	m.mu.Lock()
	m.sid = out.Session.SID
	m.mu.Unlock()
	return nil
}

func (m *Manager) api(method, path string, body, out any) error {
	return m.apiWith(m.client(), method, path, body, out)
}

// apiWith appelle l'API avec la session ; se reconnecte une fois si elle a expiré.
func (m *Manager) apiWith(hc *http.Client, method, path string, body, out any) error {
	for attempt := 0; attempt < 2; attempt++ {
		m.mu.Lock()
		sid := m.sid
		m.mu.Unlock()
		if sid == "" {
			if err := m.auth(); err != nil {
				return err
			}
			m.mu.Lock()
			sid = m.sid
			m.mu.Unlock()
		}
		err := m.raw(hc, method, path, body, out, sid)
		if errors.Is(err, errUnauthorized) && attempt == 0 {
			m.mu.Lock()
			m.sid = ""
			m.mu.Unlock()
			continue
		}
		return err
	}
	return errUnauthorized
}

var errUnauthorized = errors.New("session Pi-hole refusée")

func (m *Manager) raw(hc *http.Client, method, path string, body, out any, sid string) error {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, m.APIBase+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if sid != "" {
		req.Header.Set("X-FTL-SID", sid)
	}
	resp, err := hc.Do(req)
	if err != nil {
		return errors.New("Pi-hole ne répond pas")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return errUnauthorized
	}
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("Pi-hole a répondu %d : %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// ---------- État, pause ----------

// Stats résume l'activité du bloqueur.
type Stats struct {
	Total          int     `json:"total"`
	Blocked        int     `json:"blocked"`
	Percent        float64 `json:"percent"`
	Domains        int     `json:"domains"`
	Clients        int     `json:"clients"`
	Blocking       bool    `json:"blocking"`
	PausedForSecs  float64 `json:"pausedFor"`
	BlockingStatus string  `json:"blockingStatus"`
}

// Status décrit le bloqueur pour l'interface.
type Status struct {
	Installed bool   `json:"installed"`
	Running   bool   `json:"running"`
	Managed   bool   `json:"managed"` // installé par l'assistant (mot de passe connu)
	Phase     string `json:"phase"`
	Message   string `json:"message,omitempty"`
	Stats     *Stats `json:"stats,omitempty"`
	DNSWorks  bool   `json:"dnsWorks"` // le Pi bloque une adresse publicitaire ET résout un site normal
	Internet  bool   `json:"internet"` // le Pi résout un site normal (accès internet de Pi-hole)
	PiIP      string `json:"piIP"`
	Router    string `json:"router"`     // box détectée : livebox, freebox, sfr, bbox ou ""
	Adult     bool   `json:"adult"`      // filtre des contenus pour adultes actif
	AdultOff  int64  `json:"adultOffAt"` // désactivation programmée (date), 0 sinon
	AdultBusy bool   `json:"adultBusy"`  // filtre en cours d'application
	Home      bool   `json:"home"`       // mode toute la maison actif
	Leases    int    `json:"leases"`     // appareils qui ont une adresse donnée par le Pi
}

func (m *Manager) stats() (*Stats, error) {
	var sum struct {
		Queries struct {
			Total   int     `json:"total"`
			Blocked int     `json:"blocked"`
			Percent float64 `json:"percent_blocked"`
		} `json:"queries"`
		Clients struct {
			Active int `json:"active"`
		} `json:"clients"`
		Gravity struct {
			Domains int `json:"domains_being_blocked"`
		} `json:"gravity"`
	}
	if err := m.api("GET", "/stats/summary", nil, &sum); err != nil {
		return nil, err
	}
	var bl struct {
		Blocking string   `json:"blocking"`
		Timer    *float64 `json:"timer"`
	}
	if err := m.api("GET", "/dns/blocking", nil, &bl); err != nil {
		return nil, err
	}
	st := &Stats{Total: sum.Queries.Total, Blocked: sum.Queries.Blocked, Percent: sum.Queries.Percent,
		Domains: sum.Gravity.Domains, Clients: sum.Clients.Active, Blocking: bl.Blocking == "enabled", BlockingStatus: bl.Blocking}
	if bl.Timer != nil {
		st.PausedForSecs = *bl.Timer
	}
	return st, nil
}

// Status interroge Pi-hole (si installé et démarré) et teste le blocage.
func (m *Manager) Status() Status {
	m.mu.Lock()
	st := Status{Phase: m.phase, Message: m.msg}
	m.mu.Unlock()
	st.Installed = m.Exists()
	st.Managed = st.Installed && m.password() != ""
	st.PiIP = LANAddress()
	st.Adult, st.AdultOff = m.adultSettings()
	st.Home = m.homeOn()
	m.mu.Lock()
	st.AdultBusy = m.adultBusy
	m.mu.Unlock()
	if m.Router != nil {
		st.Router = m.Router()
	}
	if !st.Installed {
		return st
	}
	st.Running = m.Running()
	if !st.Running {
		return st
	}
	if st.Managed {
		if s, err := m.stats(); err == nil {
			st.Stats = s
			if st.Phase == "" {
				st.Phase = "ready"
			}
		} else if st.Message == "" {
			st.Message = err.Error()
		}
	}
	if st.Home && st.Managed {
		st.Leases = m.homeLeases()
	}
	st.Internet = m.resolves("example.com")
	st.DNSWorks = st.Internet && m.blocks("doubleclick.net")
	return st
}

// Adopt relie à Azmo OS un Pi-hole installé avant l'assistant, avec son mot de passe.
func (m *Manager) Adopt(password string) error {
	if !m.Exists() {
		return errors.New("Pi-hole n'est pas installé")
	}
	old := m.password()
	if err := m.Config.Update(func(c *config.Config) error { setPassword(c, password); return nil }); err != nil {
		return err
	}
	m.mu.Lock()
	m.sid = ""
	m.mu.Unlock()
	if err := m.auth(); err != nil {
		_ = m.Config.Update(func(c *config.Config) error { setPassword(c, old); return nil })
		return errors.New("mot de passe Pi-hole refusé")
	}
	return nil
}

// Pause suspend le blocage (0 = reprendre). Utile quand un site refuse de s'afficher.
func (m *Manager) Pause(seconds int) error {
	if on, _ := m.adultSettings(); on && seconds > 0 {
		return errors.New("pas de pause tant que le filtre des contenus pour adultes est actif : autorise plutôt le site bloqué par erreur dans Pi-hole")
	}
	body := map[string]any{"blocking": seconds == 0}
	if seconds > 0 {
		body["timer"] = seconds
	}
	return m.api("POST", "/dns/blocking", body, nil)
}

func (m *Manager) lookup(domain string) ([]string, error) {
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		d := net.Dialer{Timeout: 2 * time.Second}
		return d.DialContext(ctx, "udp", m.DNSAddr)
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	return r.LookupHost(ctx, domain)
}

// resolves indique si le Pi trouve l'adresse d'un site normal (donc qu'il joint internet).
func (m *Manager) resolves(domain string) bool {
	ips, err := m.lookup(domain)
	if err != nil {
		return false
	}
	for _, ip := range ips {
		if ip != "0.0.0.0" && ip != "::" {
			return true
		}
	}
	return false
}

// blocks demande au Pi l'adresse d'un domaine publicitaire : bloqué si la réponse est
// 0.0.0.0 ou vide. À croiser avec resolves : un Pi sans internet ne trouve rien du tout.
func (m *Manager) blocks(domain string) bool {
	ips, err := m.lookup(domain)
	if err != nil {
		var de *net.DNSError
		return errors.As(err, &de) && de.IsNotFound
	}
	for _, ip := range ips {
		if ip != "0.0.0.0" && ip != "::" {
			return false
		}
	}
	return true
}

// LANAddress renvoie l'adresse IPv4 du Pi sur le réseau local (celle à donner à la box).
func LANAddress() string {
	ifs, _ := net.Interfaces()
	for _, prefer := range []string{"eth", "en", "wl"} {
		for _, i := range ifs {
			if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || !strings.HasPrefix(i.Name, prefer) {
				continue
			}
			addrs, _ := i.Addrs()
			for _, a := range addrs {
				if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
					return n.IP.String()
				}
			}
		}
	}
	return ""
}

package adblock

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/azmoweb/azmoos/internal/config"
)

// Filtre des contenus pour adultes, pour toute la connexion :
//   - liste HaGeZi NSFW (pornographie, sex-shops, contenus explicites) ;
//   - liste des serveurs de « DNS sécurisé » (DoH), qui permettraient au navigateur de
//     passer par-dessus le filtre, et le domaine témoin qui coupe le DoH de Firefox ;
//   - recherche sécurisée forcée sur Google, YouTube (mode restreint modéré) et Bing,
//     avec les adresses que ces services publient pour cet usage.
//
// Pour aider contre une addiction : pas de pause tant que le filtre est actif, et le
// désactiver ne prend effet qu'après AdultCooldown (annulable pendant ce délai).

var AdultLists = []string{
	"https://cdn.jsdelivr.net/gh/hagezi/dns-blocklists@latest/domains/nsfw.txt",
	"https://cdn.jsdelivr.net/gh/hagezi/dns-blocklists@latest/domains/doh.txt",
}

// dohCanary : quand ce domaine ne répond pas, Firefox n'active pas son DNS sécurisé.
const dohCanary = "use-application-dns.net"

// AdultCooldown : délai avant qu'une demande de désactivation prenne effet.
const AdultCooldown = 24 * time.Hour

// safeSearchHosts : enregistrements locaux qui forcent la recherche sécurisée.
var safeSearchHosts = func() []string {
	var out []string
	add := func(v4, v6 string, names ...string) {
		for _, n := range names {
			out = append(out, v4+" "+n)
			if v6 != "" {
				out = append(out, v6+" "+n)
			}
		}
	}
	// forcesafesearch.google.com
	add("216.239.38.120", "2001:4860:4802:32::78", "google.com", "www.google.com", "google.fr", "www.google.fr")
	// restrictmoderate.youtube.com
	add("216.239.38.119", "2001:4860:4802:32::77", "www.youtube.com", "m.youtube.com", "youtubei.googleapis.com",
		"youtube.googleapis.com", "www.youtube-nocookie.com")
	// strict.bing.com
	add("204.79.197.220", "", "bing.com", "www.bing.com")
	return out
}()

const adultComment = "Azmo OS : filtre adulte"

func (m *Manager) adultSettings() (on bool, offAt int64) {
	m.Config.View(func(c *config.Config) {
		if c.AdBlock != nil {
			on, offAt = c.AdBlock.Adult, c.AdBlock.AdultOffAt
		}
	})
	return
}

// SetAdult active le filtre tout de suite, ou programme sa désactivation dans 24 h.
func (m *Manager) SetAdult(on bool) error {
	if m.password() == "" || !m.Exists() {
		return errors.New("active d'abord le bloqueur de pubs")
	}
	cur, offAt := m.adultSettings()
	switch {
	case on:
		if err := m.Config.Update(func(c *config.Config) error {
			c.AdBlock.Adult, c.AdBlock.AdultOffAt = true, 0
			return nil
		}); err != nil {
			return err
		}
		if !cur {
			go m.applyAdult(true)
		}
	case cur && offAt == 0:
		return m.Config.Update(func(c *config.Config) error {
			c.AdBlock.AdultOffAt = time.Now().Add(AdultCooldown).Unix()
			return nil
		})
	}
	return nil
}

// AdultLoop applique la désactivation à l'échéance et vérifie, au démarrage puis
// toutes les heures, que les listes et le filtre sont en place (Pi-hole réinstallé…).
func (m *Manager) AdultLoop() {
	time.Sleep(time.Minute)
	last := time.Time{}
	for {
		m.homeWatch()
		on, offAt := m.adultSettings()
		switch {
		case on && offAt > 0 && time.Now().Unix() >= offAt:
			_ = m.Config.Update(func(c *config.Config) error {
				c.AdBlock.Adult, c.AdBlock.AdultOffAt = false, 0
				return nil
			})
			m.applyAdult(false)
		case time.Since(last) > time.Hour && m.password() != "" && m.Exists() && m.Running():
			// Vérification régulière : listes de pubs (installations faites avec une
			// ancienne version incluses) et, s'il est actif, filtre adulte.
			last = time.Now()
			m.applyAdult(on)
		}
		time.Sleep(time.Minute)
	}
}

// applyAdult met Pi-hole en accord avec les réglages : listes de pubs toujours,
// filtre adulte selon on (sans rien refaire d'inutile).
func (m *Manager) applyAdult(on bool) {
	m.mu.Lock()
	if m.adultBusy {
		m.mu.Unlock()
		return
	}
	m.adultBusy = true
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.adultBusy = false
		m.mu.Unlock()
	}()

	changed := false
	present := map[string]bool{}
	var lists struct {
		Lists []struct {
			Address string `json:"address"`
		} `json:"lists"`
	}
	if err := m.api("GET", "/lists?type=block", nil, &lists); err == nil {
		for _, l := range lists.Lists {
			present[l.Address] = true
		}
	}
	for _, l := range ExtraLists { // listes de pubs : toujours présentes
		if !present[l] && m.api("POST", "/lists?type=block", map[string]any{"address": l, "comment": "Ajoutée par Azmo OS", "groups": []int{0}, "enabled": true}, nil) == nil {
			changed = true
		}
	}
	for _, l := range AdultLists {
		switch {
		case on && !present[l]:
			if m.api("POST", "/lists?type=block", map[string]any{"address": l, "comment": adultComment, "groups": []int{0}, "enabled": true}, nil) == nil {
				changed = true
			}
		case !on && present[l]:
			if m.api("DELETE", "/lists/"+url.PathEscape(l)+"?type=block", nil, nil) == nil {
				changed = true
			}
		}
	}
	if on {
		_ = m.api("POST", "/domains/deny/exact", map[string]any{"domain": dohCanary, "comment": adultComment}, nil) // déjà présent : sans gravité
	} else {
		_ = m.api("DELETE", "/domains/deny/exact/"+url.PathEscape(dohCanary), nil, nil)
	}
	m.syncHosts(on)
	if changed {
		slow := &http.Client{Timeout: 10 * time.Minute}
		_ = m.apiWith(slow, "POST", "/action/gravity", nil, nil)
	}
}

// syncHosts ajoute ou retire les enregistrements de recherche sécurisée, en gardant
// ceux que la personne a créés elle-même dans Pi-hole.
func (m *Manager) syncHosts(on bool) {
	var cfg struct {
		Config struct {
			DNS struct {
				Hosts []string `json:"hosts"`
			} `json:"dns"`
		} `json:"config"`
	}
	if err := m.api("GET", "/config/dns/hosts", nil, &cfg); err != nil {
		return
	}
	cur := cfg.Config.DNS.Hosts
	next := make([]string, 0, len(cur)+len(safeSearchHosts))
	for _, h := range cur {
		if !slices.Contains(safeSearchHosts, h) {
			next = append(next, h)
		}
	}
	if on {
		next = append(next, safeSearchHosts...)
	}
	if slices.Equal(cur, next) {
		return
	}
	body := map[string]any{"config": map[string]any{"dns": map[string]any{"hosts": next}}}
	_ = m.api("PATCH", "/config", body, nil)
}

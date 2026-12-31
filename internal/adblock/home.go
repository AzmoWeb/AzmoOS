package adblock

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/azmoweb/azmoos/internal/config"
)

// Mode « toute la maison, avec secours automatique ».
//
// La box continue de distribuer les adresses (DHCP) ; Pi-hole en distribue aussi, dans
// une plage à part pour ne jamais créer de conflit, et répond plus vite. Les appareils
// qui prennent l'offre du Pi reçoivent le Pi comme DNS : pubs et contenus filtrés, sans
// rien régler sur eux. Les baux sont courts (HomeLease) : si le Pi s'éteint, chaque
// appareil revient tout seul vers la box en quelques minutes.
//
// Limites : quelques appareils peuvent garder l'offre de la box (pas de filtre pour eux),
// et la box peut annoncer son propre DNS en IPv6.

// HomeLease est la durée des baux donnés par le Pi.
const HomeLease = "5m"

// Plage distribuée par le Pi dans un réseau /24 (la Livebox utilise .10 à .150).
const homeStart, homeEnd = 200, 249

// HomeNet décrit le réseau local tel que le Pi le distribue.
type HomeNet struct {
	PiIP    string
	Router  string
	Start   string
	End     string
	Netmask string
}

// homeNetFor calcule la plage à partir de l'adresse du Pi et de la passerelle.
func homeNetFor(ip net.IP, mask net.IPMask, gw string) (*HomeNet, error) {
	ones, bits := mask.Size()
	ip4 := ip.To4()
	if ip4 == nil || bits != 32 || ones != 24 {
		return nil, errors.New("ce mode demande un réseau local classique en /24 (adresses 192.168.x.y)")
	}
	if g := net.ParseIP(gw); g == nil || !(&net.IPNet{IP: ip4.Mask(mask), Mask: mask}).Contains(g) {
		return nil, errors.New("passerelle (box) introuvable sur le réseau local")
	}
	if int(ip4[3]) >= homeStart && int(ip4[3]) <= homeEnd {
		return nil, fmt.Errorf("l'adresse du Pi (%s) est dans la plage réservée au Pi (.%d à .%d) : fixe-lui une autre adresse dans la box", ip4, homeStart, homeEnd)
	}
	base := fmt.Sprintf("%d.%d.%d.", ip4[0], ip4[1], ip4[2])
	return &HomeNet{PiIP: ip4.String(), Router: gw, Start: base + fmt.Sprint(homeStart), End: base + fmt.Sprint(homeEnd), Netmask: "255.255.255.0"}, nil
}

// DetectHomeNet lit l'adresse du Pi et la passerelle par défaut.
func DetectHomeNet() (*HomeNet, error) {
	b, err := os.ReadFile("/proc/net/route")
	if err != nil {
		return nil, err
	}
	gw := gatewayFromRoute(string(b))
	ifs, _ := net.Interfaces()
	for _, prefer := range []string{"eth", "en", "wl"} {
		for _, i := range ifs {
			if i.Flags&net.FlagUp == 0 || !strings.HasPrefix(i.Name, prefer) {
				continue
			}
			addrs, _ := i.Addrs()
			for _, a := range addrs {
				if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
					return homeNetFor(n.IP, n.Mask, gw)
				}
			}
		}
	}
	return nil, errors.New("adresse du Pi sur le réseau local introuvable")
}

// homeCompose : Pi-hole sur le réseau de l'hôte (obligatoire pour le DHCP), interface
// web sur 8081 pour laisser les ports 80 et 443 à Azmo OS, serveur NTP coupé.
const homeComposeTpl = `services:
  pihole:
    image: pihole/pihole:latest
    container_name: pihole
    restart: unless-stopped
    network_mode: host
    cap_add:
      - NET_ADMIN
    environment:
      - TZ={{TZ}}
      - FTLCONF_webserver_api_password=%s
      - FTLCONF_webserver_port=8081
      - FTLCONF_dns_listeningMode=all
      - FTLCONF_dns_upstreams=` + upstreams + `
      - FTLCONF_ntp_ipv4_active=false
      - FTLCONF_ntp_ipv6_active=false
      - FTLCONF_ntp_sync_active=false
      - FTLCONF_dhcp_active=true
      - FTLCONF_dhcp_start=%s
      - FTLCONF_dhcp_end=%s
      - FTLCONF_dhcp_router=%s
      - FTLCONF_dhcp_netmask=%s
      - FTLCONF_dhcp_leaseTime=` + HomeLease + `
      - FTLCONF_dhcp_rapidCommit=true
      - FTLCONF_dhcp_ipv6=false
    volumes:
      - {{APPDATA}}/etc-pihole:/etc/pihole
`

// HomeCompose renvoie le compose de Pi-hole en mode toute la maison.
func HomeCompose(password string, n *HomeNet) string {
	return fmt.Sprintf(homeComposeTpl, password, n.Start, n.End, n.Router, n.Netmask)
}

func (m *Manager) homeOn() bool {
	var on bool
	m.Config.View(func(c *config.Config) { on = c.AdBlock != nil && c.AdBlock.Home })
	return on
}

// SetHome active ou coupe le mode toute la maison (Pi-hole est recréé, mot de passe,
// listes et filtre adulte conservés).
func (m *Manager) SetHome(on bool) error {
	pw := m.password()
	if pw == "" || !m.Exists() {
		return errors.New("active d'abord le bloqueur de pubs")
	}
	compose := Compose(pw)
	if on {
		detect := m.HomeNet
		if detect == nil {
			detect = DetectHomeNet
		}
		n, err := detect()
		if err != nil {
			return err
		}
		compose = HomeCompose(pw, n)
	}
	if err := m.Install(m.Render(compose)); err != nil {
		return err
	}
	return m.Config.Update(func(c *config.Config) error { c.AdBlock.Home = on; return nil })
}

// HomeWatch redémarre Pi-hole s'il s'est arrêté pendant le mode toute la maison
// (la box prend le relais en attendant, rien n'est coupé).
func (m *Manager) homeWatch() {
	if m.homeOn() && m.Exists() && !m.Running() && m.Start != nil {
		_ = m.Start()
	}
}

// homeLeases compte les appareils qui ont une adresse donnée par le Pi.
func (m *Manager) homeLeases() int {
	var out struct {
		Leases []struct {
			Expires int64 `json:"expires"`
		} `json:"leases"`
	}
	if err := m.api("GET", "/dhcp/leases", nil, &out); err != nil {
		return 0
	}
	n := 0
	now := time.Now().Unix()
	for _, l := range out.Leases {
		if l.Expires == 0 || l.Expires > now {
			n++
		}
	}
	return n
}

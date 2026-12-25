package adblock

import (
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Détection de la box : on lit la passerelle par défaut, puis la page d'accueil de son
// interface web. Sert seulement à ouvrir le bon guide dans l'interface.
var (
	routerOnce  sync.Once
	routerCache string
)

// gatewayFromRoute lit la passerelle par défaut dans le contenu de /proc/net/route.
func gatewayFromRoute(table string) string {
	for _, l := range strings.Split(table, "\n")[1:] {
		f := strings.Fields(l)
		if len(f) < 3 || f[1] != "00000000" { // destination 0.0.0.0 = route par défaut
			continue
		}
		b, err := hex.DecodeString(f[2])
		if err != nil || len(b) != 4 {
			continue
		}
		ip := make(net.IP, 4)
		binary.LittleEndian.PutUint32(ip, binary.BigEndian.Uint32(b))
		if !ip.IsUnspecified() {
			return ip.String()
		}
	}
	return ""
}

var (
	reLivebox = regexp.MustCompile(`\blivebox\b`)
	reFreebox = regexp.MustCompile(`\bfreebox\b`)
	reBbox    = regexp.MustCompile(`\bbbox\b|bouygues`)
	reSFR     = regexp.MustCompile(`\bsfr\b|neufbox`)
)

// routerFromPage reconnaît la box d'après le contenu de sa page d'accueil (mots entiers,
// pour ne pas confondre avec du code ou une couleur « orange »).
func routerFromPage(page string) string {
	p := strings.ToLower(page)
	switch {
	case reLivebox.MatchString(p):
		return "livebox"
	case reFreebox.MatchString(p):
		return "freebox"
	case reBbox.MatchString(p):
		return "bbox"
	case reSFR.MatchString(p):
		return "sfr"
	}
	return ""
}

// DetectRouter renvoie livebox, freebox, sfr, bbox ou "" (inconnu). Le résultat est
// gardé en mémoire : la box ne change pas pendant que le service tourne.
func DetectRouter() string {
	routerOnce.Do(func() {
		b, err := os.ReadFile("/proc/net/route")
		if err != nil {
			return
		}
		gw := gatewayFromRoute(string(b))
		if gw == "" {
			return
		}
		c := &http.Client{Timeout: 3 * time.Second}
		resp, err := c.Get("http://" + gw + "/")
		if err != nil {
			return
		}
		defer resp.Body.Close()
		page, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
		routerCache = routerFromPage(string(page) + " " + resp.Header.Get("Server"))
	})
	return routerCache
}

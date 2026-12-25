package adblock

import (
	"encoding/binary"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/azmoweb/azmoos/internal/config"
)

// fakeDNS répond 0.0.0.0 pour doubleclick.net (bloqué) et 93.184.216.34 pour le reste.
func fakeDNS(t *testing.T) string {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	go func() {
		buf := make([]byte, 512)
		for {
			n, addr, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			q := buf[:n]
			// nom de la question
			i, labels := 12, []string{}
			for i < len(q) && q[i] != 0 {
				l := int(q[i])
				labels = append(labels, string(q[i+1:i+1+l]))
				i += l + 1
			}
			qtype := binary.BigEndian.Uint16(q[i+1:])
			name := strings.Join(labels, ".")
			resp := append([]byte{}, q[:i+5]...)
			resp[2], resp[3] = 0x81, 0x80
			binary.BigEndian.PutUint16(resp[6:], 0)
			if qtype == 1 { // A
				ip := net.IPv4(93, 184, 216, 34).To4()
				if name == "doubleclick.net" {
					ip = net.IPv4zero.To4()
				}
				binary.BigEndian.PutUint16(resp[6:], 1)
				resp = append(resp, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4)
				resp = append(resp, ip...)
			}
			_, _ = pc.WriteTo(resp, addr)
		}
	}()
	return pc.LocalAddr().String()
}

// fakePihole imite l'API v6 de Pi-hole.
type fakePihole struct {
	mu       sync.Mutex
	password string
	lists    []string
	gravity  int
	blocking string
	timer    *float64
}

func (f *fakePihole) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.URL.Path == "/api/auth" {
			var b struct{ Password string }
			_ = json.NewDecoder(r.Body).Decode(&b)
			_ = json.NewEncoder(w).Encode(map[string]any{"session": map[string]any{"valid": b.Password == f.password, "sid": "sid-ok"}})
			return
		}
		if r.Header.Get("X-FTL-SID") != "sid-ok" {
			w.WriteHeader(401)
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /api/lists":
			var b struct{ Address string }
			_ = json.NewDecoder(r.Body).Decode(&b)
			f.lists = append(f.lists, b.Address)
			w.WriteHeader(201)
		case "POST /api/action/gravity":
			f.gravity++
		case "GET /api/stats/summary":
			_, _ = w.Write([]byte(`{"queries":{"total":1200,"blocked":300,"percent_blocked":25.0},"clients":{"active":4},"gravity":{"domains_being_blocked":250000}}`))
		case "GET /api/dns/blocking":
			_ = json.NewEncoder(w).Encode(map[string]any{"blocking": f.blocking, "timer": f.timer})
		case "POST /api/dns/blocking":
			var b struct {
				Blocking bool
				Timer    *float64
			}
			_ = json.NewDecoder(r.Body).Decode(&b)
			f.blocking, f.timer = map[bool]string{true: "enabled", false: "disabled"}[b.Blocking], b.Timer
		default:
			t.Errorf("appel inattendu : %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	})
}

func newTest(t *testing.T) (*Manager, *fakePihole, *[]string, *bool) {
	cfg, err := config.Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fp := &fakePihole{blocking: "enabled"}
	srv := httptest.NewServer(fp.handler(t))
	t.Cleanup(srv.Close)
	var installed []string
	exists := false
	m := &Manager{
		Config:  cfg,
		Install: func(c string) error { installed = append(installed, c); exists = true; return nil },
		Exists:  func() bool { return exists },
		Running: func() bool { return exists },
		Render: func(s string) string {
			return strings.NewReplacer("{{TZ}}", "Europe/Paris", "{{APPDATA}}", "/DATA/AppData/pihole").Replace(s)
		},
		APIBase: srv.URL + "/api",
		Retry:   10 * time.Millisecond,
		DNSAddr: fakeDNS(t),
	}
	return m, fp, &installed, &exists
}

func TestEnableConfiguresPihole(t *testing.T) {
	m, fp, installed, _ := newTest(t)
	if err := m.Enable(); err != nil {
		t.Fatal(err)
	}
	pw := m.password()
	if len(pw) < 16 {
		t.Fatalf("mot de passe trop court : %q", pw)
	}
	fp.mu.Lock()
	fp.password = pw // Pi-hole démarre avec le mot de passe du compose
	fp.mu.Unlock()
	c := (*installed)[0]
	for _, want := range []string{"FTLCONF_webserver_api_password=" + pw, "FTLCONF_dns_listeningMode=all", "53:53/udp", "/DATA/AppData/pihole/etc-pihole", "TZ=Europe/Paris"} {
		if !strings.Contains(c, want) {
			t.Fatalf("compose incomplet (%s) :\n%s", want, c)
		}
	}
	for i := 0; i < 300 && m.Status().Phase != "ready"; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	fp.mu.Lock()
	defer fp.mu.Unlock()
	if fp.gravity != 1 || len(fp.lists) != len(ExtraLists) {
		t.Fatalf("listes : %v, gravité : %d", fp.lists, fp.gravity)
	}
	fp.mu.Unlock()
	st := m.Status()
	fp.mu.Lock()
	if st.Phase != "ready" || !st.Managed || st.Stats == nil || st.Stats.Blocked != 300 || st.Stats.Clients != 4 || !st.Stats.Blocking {
		t.Fatalf("état : %+v %+v", st, st.Stats)
	}
	if !st.DNSWorks {
		t.Fatal("doubleclick.net répond 0.0.0.0 : le blocage doit être détecté")
	}
	if err := m.Enable(); err == nil {
		t.Fatal("deuxième installation acceptée")
	}
}

func TestPauseAndResume(t *testing.T) {
	m, fp, _, exists := newTest(t)
	*exists = true
	fp.password = "secret"
	_ = m.Adopt("secret")
	if err := m.Pause(300); err != nil {
		t.Fatal(err)
	}
	if fp.blocking != "disabled" || fp.timer == nil || *fp.timer != 300 {
		t.Fatalf("pause : %s %v", fp.blocking, fp.timer)
	}
	if err := m.Pause(0); err != nil || fp.blocking != "enabled" {
		t.Fatalf("reprise : %s %v", fp.blocking, err)
	}
}

func TestAdoptAndSessionRenewal(t *testing.T) {
	m, fp, _, exists := newTest(t)
	*exists = true
	fp.password = "azmoos"
	if err := m.Adopt("mauvais"); err == nil {
		t.Fatal("mauvais mot de passe accepté")
	}
	if m.password() != "" {
		t.Fatal("un mot de passe refusé ne doit pas être gardé")
	}
	if err := m.Adopt("azmoos"); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.sid = "expiree" // session expirée côté Pi-hole
	m.mu.Unlock()
	if _, err := m.stats(); err != nil {
		t.Fatalf("la session doit se renouveler toute seule : %v", err)
	}
}

// Un Pi-hole sans internet répond « introuvable » pour tout : ce n'est pas un blocage.
func TestNoInternetIsNotBlocking(t *testing.T) {
	m, fp, _, exists := newTest(t)
	*exists = true
	fp.password = "x"
	_ = m.Adopt("x")
	pc, _ := net.ListenPacket("udp", "127.0.0.1:0")
	defer pc.Close()
	go func() { // répond NXDOMAIN à tout
		buf := make([]byte, 512)
		for {
			n, addr, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			r := append([]byte{}, buf[:n]...)
			r[2], r[3] = 0x81, 0x83
			_, _ = pc.WriteTo(r, addr)
		}
	}()
	m.DNSAddr = pc.LocalAddr().String()
	st := m.Status()
	if st.DNSWorks || st.Internet {
		t.Fatalf("sans internet, le blocage ne doit pas être annoncé comme fonctionnel : %+v", st)
	}
}

func TestNotBlockedWhenDNSAnswersNormally(t *testing.T) {
	m, _, _, _ := newTest(t)
	if m.blocks("example.com") {
		t.Fatal("un domaine normal ne doit pas être vu comme bloqué")
	}
}

func TestRouterDetection(t *testing.T) {
	table := "Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\t\tMTU\tWindow\tIRTT\n" +
		"eth0\t0001A8C0\t00000000\t0001\t0\t0\t0\t00FFFFFF\t0\t0\t0\n" +
		"eth0\t00000000\t0101A8C0\t0003\t0\t0\t0\t00000000\t0\t0\t0\n"
	if gw := gatewayFromRoute(table); gw != "192.168.1.1" {
		t.Fatalf("passerelle : %q", gw)
	}
	for page, want := range map[string]string{
		"<title>Livebox</title>":                "livebox",
		"<title>Freebox OS</title>":             "freebox",
		"Bienvenue sur votre Bbox":              "bbox",
		"<title>SFR Box</title>":                "sfr",
		"<title>Router login</title>":           "",
		"<html>Orange Livebox 6 sign-in</html>": "livebox",
	} {
		if got := routerFromPage(page); got != want {
			t.Errorf("%q → %q, attendu %q", page, got, want)
		}
	}
}

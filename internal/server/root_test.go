package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRootMode(t *testing.T) {
	ts := newTestServer(t)
	defer ts.Close()
	a := newClient(t, ts)
	a.do("POST", "/api/setup", map[string]string{"username": "azmo", "display": "Azmo", "password": "motdepasse1"}, true)

	// Verrouillé par défaut : / n'est pas accessible.
	if code, _ := a.do("GET", "/api/files?scope=root&path=/", nil, false); code != 403 {
		t.Fatalf("mode root actif sans mot de passe : %d", code)
	}
	if _, st := a.do("GET", "/api/files/root", nil, false); st["active"] != false {
		t.Fatalf("état : %v", st)
	}
	if code, _ := a.do("POST", "/api/files/root", map[string]string{"password": "mauvais"}, true); code != 401 {
		t.Fatalf("mauvais mot de passe accepté : %d", code)
	}
	code, st := a.do("POST", "/api/files/root", map[string]string{"password": "motdepasse1"}, true)
	if code != 200 || st["active"] != true || st["until"].(float64) == 0 {
		t.Fatalf("déverrouillage : %d %v", code, st)
	}
	// Tout le système est visible, et un fichier hors de /DATA se modifie.
	if code, list := a.doList("GET", "/api/files?scope=root&path=/"); code != 200 || len(list) == 0 {
		t.Fatalf("liste de / : %d %v", code, list)
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "service.conf")
	_ = os.WriteFile(target, []byte("port=1\n"), 0o640)
	code, tf := a.do("GET", "/api/files/text?scope=root&path="+target, nil, false)
	if code != 200 || tf["content"] != "port=1\n" {
		t.Fatalf("lecture root : %d %v", code, tf)
	}
	if code, _ := a.do("PUT", "/api/files/text?scope=root", map[string]any{"path": target, "content": "port=2\n", "modTime": tf["modTime"]}, true); code != 200 {
		t.Fatalf("écriture root : %d", code)
	}
	if b, _ := os.ReadFile(target); string(b) != "port=2\n" {
		t.Fatalf("contenu : %q", b)
	}
	if code, _ := a.do("PUT", "/api/files/text?scope=root", map[string]any{"path": target, "content": "x", "modTime": tf["modTime"]}, true); code != 409 {
		t.Fatalf("conflit attendu : %d", code)
	}
	// Le mode root est lié à la session : un autre appareil reste verrouillé.
	b := newClient(t, ts)
	b.do("POST", "/api/login", map[string]string{"username": "azmo", "password": "motdepasse1"}, true)
	if code, _ := b.do("GET", "/api/files/text?scope=root&path="+target, nil, false); code != 403 {
		t.Fatalf("autre session : %d", code)
	}
	// Quitter le mode root.
	a.do("DELETE", "/api/files/root", nil, true)
	if code, _ := a.do("GET", "/api/files/text?scope=root&path="+target, nil, false); code != 403 {
		t.Fatalf("après verrouillage : %d", code)
	}
	// Un membre ne peut jamais l'activer.
	a.do("POST", "/api/users", map[string]any{"username": "leo", "display": "Léo", "password": "motdepasse2", "role": "member", "perms": []string{"files.read", "files.write"}}, true)
	c := newClient(t, ts)
	c.do("POST", "/api/login", map[string]string{"username": "leo", "password": "motdepasse2"}, true)
	if code, _ := c.do("POST", "/api/files/root", map[string]string{"password": "motdepasse2"}, true); code != 403 {
		t.Fatalf("membre : %d", code)
	}
	if code, _ := c.do("GET", "/api/files?scope=root&path=/", nil, false); code != 403 {
		t.Fatalf("membre, liste de / : %d", code)
	}
}

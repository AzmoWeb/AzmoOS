package recovery

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type fakeAccounts struct {
	admin, password string
	totpOff         bool
}

func (f *fakeAccounts) FirstAdmin() string { return f.admin }
func (f *fakeAccounts) SetPassword(u, p, _ string) error {
	if u != f.admin {
		return errors.New("inconnu")
	}
	f.password = p
	return nil
}
func (f *fakeAccounts) DisableTOTP(string) error { f.totpOff = true; return nil }

func setup(t *testing.T, content string) (*Resetter, string, *fakeAccounts, map[string]string) {
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, "boot/firmware"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, "etc"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "etc/passwd"), []byte("root:x:0:0:root:/root:/bin/bash\nmalo:x:1000:1000:,,,:/home/malo:/bin/bash\n"), 0o644)
	if content != "" {
		_ = os.WriteFile(filepath.Join(root, "boot/firmware", FileName), []byte(content), 0o644)
	}
	acc := &fakeAccounts{admin: "azmo"}
	linux := map[string]string{}
	r := &Resetter{Root: root, Accounts: acc, ChangeLinux: func(u, p string) error { linux[u] = p; return nil }}
	return r, root, acc, linux
}

func TestResetFromSDCard(t *testing.T) {
	// Fichier créé avec le Bloc-notes de Windows : BOM et fin de ligne \r\n.
	r, root, acc, linux := setup(t, "\ufeffNouveau-Mot-2027\r\n")
	res := r.Run()
	if !res.Found || res.Err != nil || res.AzmoUser != "azmo" || res.LinuxUser != "malo" {
		t.Fatalf("résultat : %+v", res)
	}
	if acc.password != "Nouveau-Mot-2027" || linux["malo"] != "Nouveau-Mot-2027" || !acc.totpOff {
		t.Fatalf("Azmo %q, Linux %q, 2FA coupée %v", acc.password, linux["malo"], acc.totpOff)
	}
	if _, err := os.Stat(filepath.Join(root, "boot/firmware", FileName)); err == nil {
		t.Fatal("le fichier doit être effacé (mot de passe en clair sur la carte)")
	}
	if res := r.Run(); res.Found {
		t.Fatal("une seule application")
	}
}

func TestResetRejectsShortPassword(t *testing.T) {
	r, root, acc, linux := setup(t, "court\n")
	res := r.Run()
	if res.Err == nil || acc.password != "" || len(linux) != 0 {
		t.Fatalf("un mot de passe trop court ne doit rien changer : %+v", res)
	}
	if _, err := os.Stat(filepath.Join(root, "boot/firmware", FileName)); err == nil {
		t.Fatal("le fichier doit être effacé même en cas d'erreur")
	}
}

func TestNoFileNoChange(t *testing.T) {
	r, _, acc, _ := setup(t, "")
	if res := r.Run(); res.Found || acc.password != "" {
		t.Fatalf("sans fichier, rien : %+v", res)
	}
}

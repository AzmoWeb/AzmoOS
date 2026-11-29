package files

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestTextEditing(t *testing.T) {
	root := t.TempDir()
	f := New(root)
	_ = os.WriteFile(filepath.Join(root, "notes.txt"), []byte("bonjour\n"), 0o600)
	_ = os.WriteFile(filepath.Join(root, "image.bin"), []byte{0x89, 'P', 'N', 'G', 0, 1, 2}, 0o644)

	tf, err := f.ReadText("/notes.txt")
	if err != nil || tf.Content != "bonjour\n" {
		t.Fatalf("lecture : %v %v", tf, err)
	}
	if _, err := f.ReadText("/image.bin"); err != ErrNotText {
		t.Fatalf("un fichier binaire doit être refusé : %v", err)
	}
	// Enregistrement : contenu remplacé, droits conservés.
	saved, err := f.WriteText("/notes.txt", "bonsoir\n", nano(tf.ModTime), false)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "notes.txt")); string(b) != "bonsoir\n" {
		t.Fatalf("contenu : %q", b)
	}
	if st, _ := os.Stat(filepath.Join(root, "notes.txt")); st.Mode().Perm() != 0o600 {
		t.Fatalf("droits perdus : %v", st.Mode())
	}
	// Une ancienne version ne peut pas écraser la nouvelle.
	if _, err := f.WriteText("/notes.txt", "vieux", nano(tf.ModTime)-1, false); err != ErrConflict {
		t.Fatalf("conflit attendu : %v", err)
	}
	if _, err := f.WriteText("/notes.txt", "x", nano(saved.ModTime), true); err != ErrExists {
		t.Fatalf("création sur un fichier existant : %v", err)
	}
	if err := f.Touch("/", "nouveau.conf"); err != nil {
		t.Fatal(err)
	}
	// Un lien symbolique reste un lien : on modifie sa cible.
	_ = os.Symlink("notes.txt", filepath.Join(root, "lien.txt"))
	if _, err := f.WriteText("/lien.txt", "via le lien\n", 0, false); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(filepath.Join(root, "lien.txt")); fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("le lien symbolique a été remplacé par un fichier")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "notes.txt")); string(b) != "via le lien\n" {
		t.Fatalf("cible non modifiée : %q", b)
	}
	if _, err := f.WriteText("/../../etc/passwd", "x", 0, false); err == nil || strings.Contains(err.Error(), "passwd") {
		t.Fatalf("sortie de la racine : %v", err)
	}
	if _, err := f.WriteText("/gros.txt", strings.Repeat("a", MaxText+1), 0, true); err != ErrTooBig {
		t.Fatalf("taille : %v", err)
	}
}

func TestSystemRoot(t *testing.T) {
	f := New("/")
	p, err := f.Resolve("/etc/hostname")
	if err != nil || p != "/etc/hostname" {
		t.Fatalf("résolution à la racine du système : %q %v", p, err)
	}
	list, err := f.List("/")
	if err != nil || len(list) == 0 || list[0].Path[0] != '/' {
		t.Fatalf("liste de / : %v %v", list, err)
	}
	if err := f.Delete("/etc"); err == nil {
		t.Fatal("un dossier système de premier niveau ne doit pas pouvoir être supprimé")
	}
}

func nano(s string) int64 { n, _ := strconv.ParseInt(s, 10, 64); return n }

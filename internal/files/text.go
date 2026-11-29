package files

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"unicode/utf8"
)

// MaxText est la taille maximale d'un fichier ouvert dans l'éditeur.
const MaxText = 2 << 20

var (
	ErrNotText  = errors.New("ce fichier n'est pas un fichier texte : il ne peut pas être modifié ici")
	ErrTooBig   = errors.New("fichier trop gros pour l'éditeur (2 Mo maximum)")
	ErrConflict = errors.New("le fichier a été modifié entre-temps : recharge-le avant d'enregistrer")
	ErrExists   = errors.New("un élément du même nom existe déjà")
)

// TextFile est un fichier ouvert dans l'éditeur.
type TextFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"` // nanosecondes (en texte : trop grand pour un nombre JavaScript)
	Mode    string `json:"mode"`
}

// ReadText lit un fichier texte (UTF-8, sans octet nul, 2 Mo maximum).
func (f *FS) ReadText(rel string) (*TextFile, error) {
	p, err := f.Resolve(rel)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(p)
	if err != nil {
		return nil, errors.New("fichier introuvable")
	}
	if st.IsDir() {
		return nil, errors.New("c'est un dossier")
	}
	if st.Size() > MaxText {
		return nil, ErrTooBig
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	head := b
	if len(head) > 8192 {
		head = head[:8192]
	}
	if bytes.IndexByte(head, 0) >= 0 || !utf8.Valid(b) {
		return nil, ErrNotText
	}
	return &TextFile{Path: f.rel(p), Content: string(b), Size: st.Size(), ModTime: strconv.FormatInt(st.ModTime().UnixNano(), 10), Mode: st.Mode().Perm().String()}, nil
}

// WriteText enregistre un fichier texte de façon atomique, en gardant ses droits et
// son propriétaire. expect (nanosecondes, 0 = ignoré) protège contre l'écrasement
// d'une modification faite ailleurs. create crée un nouveau fichier (erreur s'il existe).
func (f *FS) WriteText(rel, content string, expect int64, create bool) (*TextFile, error) {
	if len(content) > MaxText {
		return nil, ErrTooBig
	}
	if !utf8.ValidString(content) {
		return nil, ErrNotText
	}
	p, err := f.Resolve(rel)
	if err != nil {
		return nil, err
	}
	if !validName(filepath.Base(p)) || p == f.root {
		return nil, errors.New("nom invalide")
	}
	shown := f.rel(p)
	// On écrit la cible réelle, pour ne pas remplacer un lien symbolique par un fichier.
	if real, err := filepath.EvalSymlinks(p); err == nil {
		p = real
	}
	mode, uid, gid := os.FileMode(0o644), -1, -1
	st, err := os.Stat(p)
	switch {
	case err == nil && create:
		return nil, ErrExists
	case err == nil:
		if st.IsDir() {
			return nil, errors.New("c'est un dossier")
		}
		if expect != 0 && st.ModTime().UnixNano() != expect {
			return nil, ErrConflict
		}
		mode = st.Mode().Perm()
		if sys, ok := st.Sys().(*syscall.Stat_t); ok {
			uid, gid = int(sys.Uid), int(sys.Gid)
		}
	case !create:
		return nil, errors.New("fichier introuvable")
	default:
		// Nouveau fichier : même propriétaire que le dossier qui le contient.
		if dst, err := os.Stat(filepath.Dir(p)); err == nil {
			if sys, ok := dst.Sys().(*syscall.Stat_t); ok {
				uid, gid = int(sys.Uid), int(sys.Gid)
			}
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), "."+filepath.Base(p)+".azmo-edit-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return nil, err
	}
	if uid >= 0 {
		_ = os.Lchown(tmp.Name(), uid, gid) // échoue sans les droits root : on garde alors le propriétaire courant
	}
	if err := os.Rename(tmp.Name(), p); err != nil {
		return nil, err
	}
	nst, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	return &TextFile{Path: shown, Content: content, Size: nst.Size(), ModTime: strconv.FormatInt(nst.ModTime().UnixNano(), 10), Mode: nst.Mode().Perm().String()}, nil
}

// Touch est un raccourci pour créer un fichier vide.
func (f *FS) Touch(dir, name string) error {
	if !validName(name) {
		return errors.New("nom invalide")
	}
	_, err := f.WriteText(dir+"/"+name, "", 0, true)
	return err
}

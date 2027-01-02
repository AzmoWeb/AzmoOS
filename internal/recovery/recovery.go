// Package recovery permet de reprendre la main sur un Pi dont on a oublié les mots de
// passe : un fichier azmoos-reset.txt posé sur la partition de démarrage de la carte SD
// (lisible depuis n'importe quel ordinateur, lecteur « bootfs ») contient le nouveau mot
// de passe. Au démarrage, Azmo OS l'applique au premier compte administrateur d'Azmo OS
// et au compte Linux principal (UID 1000), coupe la double authentification de ce compte
// et efface le fichier.
//
// C'est sûr : avoir la carte SD en main donne de toute façon accès à tout le Pi.
package recovery

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// FileName est le nom du fichier à créer sur la partition de démarrage.
const FileName = "azmoos-reset.txt"

// Accounts est la partie de l'authentification utilisée ici.
type Accounts interface {
	FirstAdmin() string
	SetPassword(username, password, keepToken string) error
	DisableTOTP(username string) error
}

// Result décrit ce qui a été fait.
type Result struct {
	Found     bool
	AzmoUser  string // compte Azmo OS réinitialisé
	LinuxUser string // compte Linux réinitialisé
	Err       error
}

type Resetter struct {
	Root     string // « / » sur le Pi ; dossier temporaire dans les tests
	Accounts Accounts
	// ChangeLinux change le mot de passe d'un compte Linux ; remplaçable dans les tests.
	ChangeLinux func(user, password string) error
}

func (r *Resetter) path(p string) string {
	if r.Root == "" {
		return p
	}
	return filepath.Join(r.Root, p)
}

// resetFile renvoie le chemin du fichier s'il existe.
func (r *Resetter) resetFile() string {
	for _, dir := range []string{"/boot/firmware", "/boot"} {
		p := r.path(filepath.Join(dir, FileName))
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// readPassword lit la première ligne non vide (Windows ajoute parfois un BOM et des \r).
func readPassword(p string) (string, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	s := strings.TrimPrefix(string(b), "\ufeff")
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			if !utf8.ValidString(l) {
				return "", errors.New("le fichier doit être enregistré en UTF-8")
			}
			return l, nil
		}
	}
	return "", errors.New("le fichier est vide : écris le nouveau mot de passe sur la première ligne")
}

// mainLinuxUser renvoie le compte Linux d'UID 1000 (celui créé à l'installation du Pi).
func (r *Resetter) mainLinuxUser() string {
	f, err := os.Open(r.path("/etc/passwd"))
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.Split(sc.Text(), ":")
		if len(p) > 3 && p[2] == "1000" {
			return p[0]
		}
	}
	return ""
}

// DefaultChangeLinux passe par chpasswd (le mot de passe n'apparaît pas dans la liste
// des processus).
func DefaultChangeLinux(user, password string) error {
	cmd := exec.Command("chpasswd")
	cmd.Stdin = strings.NewReader(user + ":" + password + "\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		return errors.New(strings.TrimSpace(string(out)))
	}
	return nil
}

// Run applique le fichier s'il existe, puis l'efface dans tous les cas (un mot de passe
// ne doit pas rester en clair sur la carte).
func (r *Resetter) Run() Result {
	p := r.resetFile()
	if p == "" {
		return Result{}
	}
	res := Result{Found: true}
	defer os.Remove(p)
	pw, err := readPassword(p)
	if err != nil {
		res.Err = err
		return res
	}
	if len(pw) < 8 {
		res.Err = errors.New("mot de passe trop court (8 caractères minimum) : rien n'a été changé")
		return res
	}
	if u := r.Accounts.FirstAdmin(); u != "" {
		if err := r.Accounts.SetPassword(u, pw, ""); err != nil {
			res.Err = err
			return res
		}
		_ = r.Accounts.DisableTOTP(u)
		res.AzmoUser = u
	}
	change := r.ChangeLinux
	if change == nil {
		change = DefaultChangeLinux
	}
	if u := r.mainLinuxUser(); u != "" {
		if err := change(u, pw); err == nil {
			res.LinuxUser = u
		} else if res.Err == nil {
			res.Err = err
		}
	}
	return res
}

// azmod est le démon principal d'Azmo OS — Made by Azmo.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/azmoweb/azmoos/internal/appupdate"
	"github.com/azmoweb/azmoos/internal/auth"
	"github.com/azmoweb/azmoos/internal/backup"
	"github.com/azmoweb/azmoos/internal/backupsched"
	"github.com/azmoweb/azmoos/internal/config"
	"github.com/azmoweb/azmoos/internal/docker"
	"github.com/azmoweb/azmoos/internal/events"
	"github.com/azmoweb/azmoos/internal/files"
	"github.com/azmoweb/azmoos/internal/jobs"
	"github.com/azmoweb/azmoos/internal/notify"
	"github.com/azmoweb/azmoos/internal/quiet"
	"github.com/azmoweb/azmoos/internal/recovery"
	"github.com/azmoweb/azmoos/internal/server"
	"github.com/azmoweb/azmoos/internal/shares"
	"github.com/azmoweb/azmoos/internal/storage"
	"github.com/azmoweb/azmoos/internal/store"
	"github.com/azmoweb/azmoos/internal/system"
	"github.com/azmoweb/azmoos/internal/terminal"
	"github.com/azmoweb/azmoos/internal/tlsmgr"
	"github.com/azmoweb/azmoos/internal/updater"
	"github.com/azmoweb/azmoos/internal/watch"
	"github.com/azmoweb/azmoos/web"
)

var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "user" {
		os.Exit(runUser(os.Args[2:]))
	}
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Azmo OS %s — Made by Azmo\n\nUsage :\n  azmod [options]        lance le serveur\n  azmod user …           gère les comptes (azmod user help)\n\nOptions :\n", version)
		flag.PrintDefaults()
	}
	addr := flag.String("addr", ":80", "adresse d'écoute")
	httpsAddr := flag.String("https-addr", ":443", "adresse d'écoute HTTPS (quand le HTTPS local est activé)")
	dataDir := flag.String("data", "/DATA", "dossier des données utilisateur")
	confDir := flag.String("config", "/etc/azmoos", "dossier de configuration")
	webDir := flag.String("web", "/usr/share/azmoos/web", "interface web (si absente : version embarquée)")
	sock := flag.String("docker", "/var/run/docker.sock", "socket Docker")
	repo := flag.String("repo", "AzmoWeb/AzmoOS", "dépôt GitHub des mises à jour")
	showVersion := flag.Bool("version", false, "affiche la version")
	flag.Parse()

	if *showVersion {
		fmt.Println("Azmo OS", version)
		return
	}
	// Chemins absolus obligatoires : ils sont écrits dans les fichiers docker-compose.
	for _, p := range []*string{dataDir, confDir, webDir} {
		if abs, err := filepath.Abs(*p); err == nil {
			*p = abs
		}
	}
	// Dossiers utilisateur : créés pour l'utilisateur des apps (1000) afin qu'elles puissent y écrire.
	for _, d := range []string{"", "AppData", "Media", "Media/Movies", "Media/TV", "Media/Music", "Photos", "Downloads", "Documents", "Backups", "Disks"} {
		p := *dataDir + "/" + d
		if _, err := os.Stat(p); os.IsNotExist(err) {
			if os.MkdirAll(p, 0o755) == nil && d != "" && d != "AppData" && d != "Disks" {
				_ = os.Chown(p, store.AppUID, store.AppGID)
			}
		}
	}
	cfg, err := config.Load(*confDir)
	if err != nil {
		log.Fatalf("configuration : %v", err)
	}
	evlog := events.Open(*confDir)
	runner := jobs.NewRunner()
	runner.OnFinish = func(j jobs.Job) {
		lvl, verb := events.Info, "terminée"
		if j.Status == "error" {
			lvl, verb = events.Error, "en échec"
		}
		evlog.Add(lvl, category(j.Kind), "", "", fmt.Sprintf("Tâche %s « %s » %s", j.Action, j.Target, verb))
	}
	st, err := store.New(*dataDir, runner)
	if err != nil {
		log.Fatalf("app store : %v", err)
	}

	var webFS fs.FS = web.FS()
	if info, err := os.Stat(*webDir + "/index.html"); err == nil && !info.IsDir() {
		webFS = os.DirFS(*webDir)
		log.Printf("interface web : %s", *webDir)
	}
	_, portStr, _ := net.SplitHostPort(*addr)
	port, _ := strconv.Atoi(portStr)
	if port == 0 {
		port = 80
	}

	hw := system.DetectHardware()
	srv := &server.Server{
		Version:  version,
		WebPort:  port,
		Config:   cfg,
		Auth:     auth.New(cfg),
		Events:   evlog,
		Jobs:     runner,
		Docker:   docker.New(*sock),
		Store:    st,
		Files:    files.New(*dataDir),
		Storage:  storage.New(*dataDir, runner),
		Shares:   shares.New(cfg, *dataDir),
		Backup:   &backup.Manager{ConfDir: *confDir, AppsDir: st.AppsDir(), DataDir: *dataDir, Version: version},
		Updater:  updater.New(*repo, version, *webDir, runner),
		Monitor:  system.NewMonitor(*dataDir),
		Hardware: hw,
		Web:      webFS,
	}
	srv.Notify = notify.New(cfg)
	// Mots de passe oubliés : fichier azmoos-reset.txt posé sur la carte SD.
	if res := (&recovery.Resetter{Accounts: srv.Auth}).Run(); res.Found {
		if res.Err != nil {
			evlog.Add(events.Error, "security", "", "", "Réinitialisation par la carte SD impossible : "+res.Err.Error())
		} else {
			evlog.Add(events.Warning, "security", "", "", fmt.Sprintf("Mots de passe réinitialisés depuis la carte SD (Azmo OS : %s, Linux : %s)", res.AzmoUser, res.LinuxUser))
			lang := srv.Notify.Settings().Lang
			srv.Notify.Raise("", "security", notify.Warning, notify.T(lang, "Mots de passe réinitialisés", "Passwords reset"),
				fmt.Sprintf(notify.T(lang, "Les mots de passe du compte Azmo OS « %s » et du compte Linux « %s » ont été changés depuis la carte SD. La double authentification de ce compte est coupée : réactive-la dans Sécurité.",
					"The passwords of Azmo OS account “%s” and Linux account “%s” were changed from the SD card. Two-factor authentication for this account is off: turn it back on in Security."), res.AzmoUser, res.LinuxUser))
		}
	}
	srv.Terminal = &terminal.Manager{Max: 5}
	srv.TLS = tlsmgr.New(*confDir)
	srv.HTTPSAddr = *httpsAddr
	srv.Sched = &backupsched.Scheduler{Config: cfg, Backup: srv.Backup, Jobs: runner, Events: evlog, Notify: srv.Notify,
		DataDir: *dataDir, RcloneConfig: filepath.Join(*confDir, "rclone.conf")}
	go srv.Sched.Loop()
	srv.AppUpd = &appupdate.Scheduler{Config: cfg, Apps: st, Events: evlog, Notify: srv.Notify}
	go srv.AppUpd.Loop()
	// Mode silencieux (ventilateur doux, disques en veille, tâches de fond discrètes) et
	// protection contre la surchauffe, toujours active.
	srv.Quiet = &quiet.Manager{Config: cfg, Family: hw.Family}
	srv.Quiet.OnHot = srv.HeatAlert
	runner.LowPriority = srv.Quiet.LowPriority
	srv.Sched.Hot = srv.Quiet.Hot
	srv.AppUpd.Hot = srv.Quiet.Hot
	go srv.Quiet.Loop()
	go srv.Quiet.HeatLoop()
	srv.AdBlock = srv.NewAdBlock()
	go srv.AdBlock.AdultLoop()
	srv.USBNet = srv.NewUSBNet()
	go srv.USBNetLoop()
	go (&watch.Watcher{Notify: srv.Notify, Monitor: srv.Monitor, Docker: srv.Docker, Store: st, Jobs: runner, Updater: srv.Updater}).Run()

	// Nouvelles versions : vérification toutes les 6 h, installation automatique la nuit.
	go srv.UpdateLoop()

	evlog.Add(events.Info, "system", "", "", "Azmo OS "+version+" démarré sur "+hw.Model)
	h := srv.Handler()
	srv.HTTPSHandler = h
	if err := srv.StartHTTPS(h); err != nil {
		log.Printf("HTTPS non démarré : %v", err)
	}
	hs := &http.Server{Addr: *addr, Handler: srv.Redirect(h), ReadHeaderTimeout: 10 * time.Second}
	log.Printf("Azmo OS %s — Made by Azmo — %s (%s, %d Mo, profil %s) — écoute sur %s", version, hw.Model, hw.Arch, hw.RAMMB, hw.Profile, *addr)
	log.Fatal(hs.ListenAndServe())
}

// category associe un type de tâche à une catégorie du journal.
func category(kind string) string {
	switch kind {
	case "app":
		return "apps"
	case "storage":
		return "storage"
	}
	return "system"
}

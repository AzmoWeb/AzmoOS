# Journal des versions

## v0.5.6

- **Mot de passe oublié, réinitialisation par la carte SD** : un fichier `azmoos-reset.txt` posé dans le lecteur
  « bootfs » de la carte SD (depuis n'importe quel ordinateur) remplace au démarrage le mot de passe du compte
  administrateur d'Azmo OS et du compte Linux principal, coupe la double authentification de ce compte et s'efface.
  Lien « Mot de passe oublié ? » sur la page de connexion.
- **Partage de connexion par USB** (*Réseau*) : branché sur le port USB-C du Pi (Pi 4, Pi 5) ou USB OTG (Zero 2),
  le Pi devient la carte réseau d'un ordinateur et lui partage sa connexion (Windows sans pilote grâce aux
  descripteurs Microsoft, Mac et Linux en ECM). L'ordinateur passe aussi par le bloqueur de pubs s'il est installé.
  Alerte si le port du PC n'alimente pas assez le Pi. Réversible, `config.txt` sauvegardé.

## v0.5.5

- **Anti-pub, toute la maison automatiquement** : le Pi distribue lui aussi les adresses du réseau (DHCP), plus vite
  que la box, dans une plage à part (.200 à .249) : les appareils qui se connectent sont filtrés sans rien régler,
  et rien n'est à changer sur la box. **Secours automatique** : baux de 5 minutes, la box continue de distribuer les
  adresses, donc si le Pi s'éteint chaque appareil revient vers elle tout seul. Pi-hole relancé automatiquement s'il
  s'arrête. Pi-hole passe sur le réseau de l'hôte avec son interface sur le port 8081 (80 et 443 restent à Azmo OS).

## v0.5.4

- **Filtre des contenus pour adultes** (Anti-pub) : sites pornographiques, sex-shops et contenus explicites bloqués
  pour toute la connexion (liste HaGeZi NSFW), recherche sécurisée forcée sur Google, YouTube et Bing, contournement
  par le « DNS sécurisé » des navigateurs bloqué. Pour aider à tenir : pas de pause tant qu'il est actif, et sa
  désactivation ne prend effet qu'après 24 heures (annulable).
- Corrigé : les listes de blocage ajoutées par Azmo OS étaient refusées par Pi-hole (format de l'API) ; le Pi les
  ajoute maintenant tout seul, y compris sur les installations faites en v0.5.2 / v0.5.3.
- Corrigé : après un changement de nom du Pi, le certificat HTTPS local était refusé par les navigateurs, même en
  passant par l'adresse IP. Le certificat ne contient plus que ce que l'autorité du Pi peut garantir, et se refait
  tout seul au redémarrage.

## v0.5.3

- Anti-pub : la page **détecte la box** (Livebox, Freebox, SFR, Bbox) et ouvre directement le bon guide, avec un
  nouvel onglet **Livebox (Orange)** : la Livebox ne permettant pas de changer le DNS, il explique comment fixer
  l'adresse du Pi et régler chaque appareil. Le choix d'onglet est retenu.

## v0.5.2

- **Anti-pub pour toute la maison** : nouvelle page qui installe Pi-hole préconfiguré en un clic (mot de passe généré,
  listes HaGeZi Pro en plus de la liste d'origine, DNS Quad9), avec statistiques, test de blocage réel (un site
  publicitaire bloqué ET un site normal résolu), pause 5 / 30 min, guide Freebox / autres box / appareil par appareil,
  et explication honnête sur YouTube. Un Pi-hole déjà installé peut être relié avec son mot de passe.

## v0.5.1

- **Azmo OS se met à jour tout seul** : vérification toutes les 6 heures, installation la nuit (3 h - 6 h, ou après
  deux jours d'attente si le Pi est éteint la nuit), empreinte SHA-256 vérifiée, notification au redémarrage.
  Activé par défaut, désactivable dans *Mises à jour*.
- **Protection contre la surchauffe**, toujours active : au-delà de 78 °C pendant une minute (ou 83 °C d'un coup),
  ventilateur à fond, mises à jour et sauvegardes programmées reportées jusqu'à 70 °C, notification.
- **Mode silencieux** (activé par défaut, désactivable) : ventilateur coupé tant que le Pi est frais mais à fond dès
  75 °C comme d'origine (Pi 5, et Pi 4 avec `gpio-fan` à 65 °C), disques durs USB en veille après 20 minutes, tâches de fond en priorité basse, processeur jamais
  bloqué en mode « performance ». Réversible, `config.txt` sauvegardé ; `hdparm` ajouté à l'installation.
- Bureau : la tuile « Ajouter une app » est la première de la grille.

## v0.5.0 — « Pro »

- **Nouvelle apparence, plus sobre et professionnelle** : palette graphite neutre avec un seul accent bleu,
  police Inter, coins moins arrondis, plus de dégradés ni d'effets de lueur, emojis retirés de l'interface,
  icônes de sections en couleurs unies, fonds d'écran discrets, terminal aux couleurs assorties.
- **Mode root (comme `sudo -i`)** : un administrateur retape son mot de passe (et son code 2FA) pour accéder à tout
  le système de fichiers pendant 15 minutes, sur cet appareil seulement ; bandeau d'avertissement, chaque action
  journalisée, dossiers système de premier niveau protégés contre la suppression.
- **Éditeur de fichiers texte** dans le navigateur : numéros de ligne, Ctrl+S, droits et propriétaire conservés,
  liens symboliques respectés, protection contre l'écrasement d'une modification faite ailleurs ; bouton « Nouveau fichier ».
- **App Store : 84 applications** (contre 25) : suite *arr (Sonarr, Radarr, Lidarr, Readarr, Bazarr, Prowlarr…),
  Emby, Audiobookshelf, Kavita, Komga, PhotoPrism, Stirling PDF, Mealie, n8n, Netdata, Zigbee2MQTT, ESPHome,
  Homebridge, WordPress… ; nouvelles catégories Productivité et Supervision ; clés secrètes générées pour chaque installation.
- Corrigé : la page **Mises à jour** pouvait s'afficher toute noire. Une page qui plante affiche désormais
  le message d'erreur et un bouton « Recharger » au lieu d'un écran vide.
- Corrigé : les textes de l'écran d'accueil de l'assistant n'étaient pas traduits en anglais.
- Documentation : procédure de mise à jour d'un Pi déjà installé.
- **HTTPS sur iPhone** : nouveau profil Apple (`/api/https/azmoos.mobileconfig`) qui fait apparaître « Profil téléchargé »
  dans les Réglages ; le certificat est maintenant ouvert (et plus seulement enregistré dans Fichiers), et reste
  téléchargeable en HTTP même quand la redirection vers HTTPS est active. Guide iPhone et Mac mis à jour.
- Publication : une version peut maintenant être publiée depuis GitHub Actions (« Run workflow », champ *release*), sans pousser de tag.

## v0.4.0 — « À ta façon »

- **Widgets personnalisables** : bouton « Personnaliser » sur le bureau pour ajouter, retirer et déplacer les widgets
  (flèches ou glisser-déposer). Deux nouveaux widgets : **Applications** (en marche / arrêtées) et **Pense-bête**
  (notes enregistrées sur le Pi). Disposition enregistrée par compte.
- **Mises à jour automatiques des applications** : chaque jour ou chaque semaine à l'heure choisie, Azmo OS télécharge
  les nouvelles images Docker et recrée les conteneurs seulement si une nouvelle version existe. Les apps arrêtées
  restent arrêtées, chaque app peut être exclue, un historique et une notification résument le passage.
  Les erreurs courantes (limite de Docker Hub, pas d'Internet, disque plein) sont expliquées simplement.

## v0.3.0 — « Sérénité »

- **Nouvelle interface « bureau »** : fond d'écran (8 fonds Azmo ou ta propre photo), barre du haut en verre dépoli
  avec recherche instantanée (`/` ou Ctrl+K), lanceur de sections, widgets (horloge, santé, jauges, stockage, réseau),
  grandes icônes d'applications, et chaque section qui s'ouvre comme une fenêtre par-dessus le bureau.

- **Terminal web** : la ligne de commande dans le navigateur (PTY + WebSocket implémentés sans dépendance),
  barre de touches pour mobile, réservé aux administrateurs, désactivable, chaque session journalisée.
- **Double authentification (TOTP)** : QR code, 8 codes de secours à usage unique, protection contre la réutilisation
  d'un code, réinitialisation par un administrateur ou `azmod user 2fa-off`.
- **HTTPS local** : autorité de certification propre au Pi, **limitée aux noms et réseaux locaux** (contrainte de nom),
  certificat renouvelé automatiquement quand l'IP change, redirection HTTP → HTTPS, guide d'installation par système.
- **Notifications** : surveillance de la température, de l'alimentation, du stockage, de la mémoire, des apps qui plantent,
  des mises à jour, des tentatives d'intrusion et des sauvegardes ; envoi sur téléphone via ntfy, Discord ou Telegram ;
  pas de répétition tant que le problème dure.
- **Sauvegardes planifiées** : quotidiennes ou hebdomadaires, vers un dossier (disque USB, partage) ou le cloud avec rclone,
  rattrapage si le Pi était éteint, conservation des N dernières, restauration depuis la liste.
- **Interface en anglais** : ~800 textes et 114 messages serveur traduits, catalogue d'apps bilingue, détection automatique,
  langue enregistrée par compte ; `npm run i18n:check` (vérifié en CI) empêche d'oublier une traduction.
- Corrigé : la pastille de la cloche bloquait le clic.

## v0.2.0 — « Humain »

- **Nouveau logo « le A-serveur »** et identité visuelle complète (`branding/`) : logotypes, monochromes, favicon, image de partage, fond d'écran, icônes pour l'écran d'accueil des téléphones.

- **Installation en une commande par SSH** qui pose les questions (nom, utilisateur, mot de passe, nom du Pi) : on se connecte directement sur l'IP locale.
- Commandes `azmod user list|add|passwd|delete`, prises en compte à chaud par le service.

- Nouvelle interface **React + TypeScript**, design chaleureux, thème sombre/clair, mobile.
- **Assistant de premier démarrage** (compte, nom du Pi, fuseau, Wi-Fi) et point d'accès Wi-Fi de secours.
- **Multi-utilisateurs** avec rôles et permissions, sessions par appareil.
- **Disques & clés USB** : détection, montage, éjection, formatage, montage au démarrage.
- **NAS** : partages Samba avec comptes réseau.
- **Réseau** : Wi-Fi, IP fixe / DHCP.
- **Sécurité** : pare-feu ufw, SSH, anti force brute.
- **Sauvegarde / restauration** de la configuration et des apps.
- **Mises à jour** d'Azmo OS (vérifiées SHA-256) et du système.
- **Journal** des événements.
- **Adaptation au matériel** : profils léger / standard / performance, compatibilité des apps.
- Conteneurs : ressources, volumes, images, ménage.
- 25 applications au catalogue (ajout de Tailscale, Immich, Paperless-ngx ; retrait de File Browser, archivé par ses auteurs).
- Icônes du catalogue : passage au dépôt maintenu homarr-labs/dashboard-icons.
- Correctif : les dossiers des apps sont créés pour l'utilisateur 1000 (plantages de certaines apps).

## v0.1.0

- Première version : tableau de bord, App Store, fichiers, conteneurs.

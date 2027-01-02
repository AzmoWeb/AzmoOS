# Guide d'utilisation

## Le bureau

En te connectant, tu arrives sur ton **bureau** :

- **à gauche**, les widgets : l'heure, l'état de ton Pi en une phrase (*« Tout roule ✨ »*, *« Il commence à faire chaud »*…),
  les jauges du processeur et de la mémoire, la température, le stockage et le réseau ;
- **à droite**, tes applications sous forme de grandes icônes : un clic ouvre l'application, le bouton **⋮** (au survol)
  propose arrêter, redémarrer, mettre à jour, journaux… La pastille verte ou rouge indique si elle tourne ;
- **en haut**, la barre de recherche (raccourci `/` ou `Ctrl+K`) trouve une app, une section ou une app de l'App Store ;
  le bouton ▦ ouvre le **lanceur** avec toutes les sections ; la cloche 🔔 affiche les notifications ; ton avatar
  donne accès aux réglages, au fond d'écran, au thème et à la déconnexion.

Chaque section (Fichiers, App Store, Sécurité…) s'ouvre comme une **fenêtre** par-dessus le bureau : « ‹ Bureau » ou ✕ pour revenir.

**Changer le fond d'écran** : avatar → *Fond d'écran*, puis choisis un des 8 fonds Azmo ou envoie ta propre photo
(JPEG, PNG ou WebP, 12 Mo maximum). Ton choix suit ton compte sur tous tes appareils.

**Personnaliser les widgets** : clique sur **Personnaliser** sous les widgets.

- ✕ retire un widget, ⌃ et ⌄ le déplacent (avec une souris, tu peux aussi le glisser-déposer) ;
- **Ajouter un widget** propose ceux qui ne sont pas affichés : *Horloge*, *Système*, *Stockage*, *Réseau*,
  *Applications* (combien tournent, lesquelles sont arrêtées) et *Pense-bête* (des notes enregistrées sur ton Pi,
  visibles par toi seul·e) ;
- **Par défaut** remet la disposition d'origine, **Terminé** quitte le mode édition.

Chaque compte a son propre bureau : ce que tu changes ne modifie pas celui des autres.

## Installer une application

1. Va dans **App Store**.
2. Choisis une catégorie ou cherche (« films », « photos », « VPN »…).
3. Clique sur une app : description, mémoire conseillée, port, conseils.
4. **Installer**. Le téléchargement peut prendre quelques minutes ; une notification te prévient.
5. Clique ensuite sur la carte de l'app dans **Mes applications** pour l'ouvrir.

> 💡 *Configuration avancée* permet de modifier ports, dossiers ou mots de passe avant l'installation.

### Gérer une application

Le menu **⋮** d'une carte : Ouvrir, Détails et ressources (CPU, mémoire, ports, volumes),
Arrêter/Démarrer, Redémarrer, Mettre à jour, Désinstaller.
L'onglet **Journaux** affiche les messages de l'app ; **Configuration** permet d'éditer son
`docker-compose.yml`.

La désinstallation **conserve les données** dans `/DATA/AppData/<app>` : réinstaller l'app la
retrouve telle quelle.

### Application personnalisée

*Mes applications → App personnalisée* : colle n'importe quel `docker-compose.yml`.

## Fichiers

Explorateur de `/DATA` : envoi par glisser-déposer (avec barre de progression), téléchargement,
aperçu, renommage, déplacement, suppression. Raccourcis vers Films, Séries, Musique, Photos, Documents…

### Modifier un fichier texte

Clique sur un fichier texte (`.txt`, `.conf`, `.yml`, `.env`, `.sh`, `.json`…) : il s'ouvre dans l'**éditeur**,
avec numéros de ligne. **Ctrl+S** enregistre, **Échap** ferme. Les droits et le propriétaire du fichier sont conservés,
et si le fichier a été modifié ailleurs pendant que tu l'avais ouvert, Azmo OS refuse d'écraser l'autre version.
**Nouveau fichier** crée un fichier vide et l'ouvre directement.

### Mode root : accéder à tout le système (comme `sudo -i`)

Par défaut, le gestionnaire de fichiers est limité à `/DATA`. Pour toucher aux fichiers du système
(`/etc`, `/home`, `/opt`, `/var/log`, `/boot/firmware`…), un **administrateur** peut passer en root :

1. Dans **Fichiers**, clique sur l'onglet **Système (/) · root**.
2. Une fenêtre affiche `sudo -i` : entre **ton mot de passe** (et ton code de double authentification si elle est activée).
3. Tu vois maintenant tout le Pi depuis `/`, et tu peux ouvrir, modifier, créer, renommer ou supprimer n'importe quel fichier.

Garde-fous :

- le mode root dure **15 minutes** puis se ferme tout seul (bouton **Quitter le mode root** pour le fermer avant) ;
- il ne vaut que pour **l'appareil** où tu l'as activé : ton téléphone, lui, reste limité à `/DATA` ;
- un bandeau rouge reste affiché tant qu'il est actif, et l'éditeur rappelle que tu modifies un fichier système ;
- chaque action (activation, modification, suppression…) est notée dans le **Journal**, catégorie Sécurité ;
- les dossiers de premier niveau (`/etc`, `/usr`, `/home`…) ne peuvent pas être supprimés depuis l'interface ;
- les membres (non administrateurs) n'y ont jamais accès ; 8 mauvais mots de passe bloquent l'adresse 5 minutes.

> ⚠️ Une erreur dans un fichier comme `/etc/fstab` ou `/boot/firmware/config.txt` peut empêcher le Pi de démarrer.
> Fais une copie du fichier (Télécharger) avant de le modifier.

## Disques & partages (NAS)

### Utiliser un disque USB
1. Branche le disque : il apparaît dans **Disques** en quelques secondes.
2. **Utiliser ce disque** : il est monté dans `/DATA/Disks/<nom>`.
3. Active **Monter automatiquement au démarrage** pour le retrouver après un redémarrage.
4. **Éjecter** avant de le débrancher.

Un disque neuf peut être **formaté** (ext4 conseillé, exFAT pour le relire sur Windows/Mac).
Le disque système ne peut jamais être formaté ni éjecté.

### Partager des dossiers sur le réseau
1. Onglet **Partages réseau** → *Comptes réseau* → **Activer l'accès** pour ton compte et choisis un mot de passe réseau.
2. **Partager un dossier** : nom, dossier, lecture seule ou non, accès invité ou réservé.
3. Sur ton ordinateur :
   - Windows : explorateur → `\\azmoos`
   - Mac : Finder → *Aller* → *Se connecter au serveur* → `smb://azmoos.local`
   - Android/iOS : app Fichiers → serveur SMB

## Réseau

État de l'Ethernet et du Wi-Fi, connexion à un nouveau réseau, **IP fixe** ou automatique.

### Partage de connexion par USB

*Réseau → Partage de connexion par USB* : le Pi devient la carte réseau d'un ordinateur et lui partage sa connexion
(utile pour un PC sans Wi-Fi). Pi 4, Pi 5 ou Zero 2 uniquement.

1. Active le partage, puis **redémarre** le Pi.
2. **Débranche le chargeur du Pi** et relie l'ordinateur au **port USB-C du Pi** (celui de l'alimentation, pas les
   ports USB bleus ou noirs ; sur un Zero 2, le micro-USB marqué « USB »). C'est l'ordinateur qui alimente le Pi.
3. Une nouvelle carte réseau apparaît sur l'ordinateur au bout d'une trentaine de secondes. Si le bloqueur de pubs
   est installé, l'ordinateur l'utilise automatiquement.

Limites : si l'ordinateur s'éteint ou se met en veille, le Pi s'éteint aussi. Un port USB trop faible provoque des
sous-tensions (la carte le signale) : préfère un port USB-C à l'arrière du PC. Pour un Pi allumé en permanence,
un câble Ethernet entre le Pi et le PC est plus fiable.

## Sécurité

- **Pare-feu** : un interrupteur. L'interface et SSH restent toujours autorisés à l'activation.
- **SSH** : à désactiver si tu ne t'en sers pas.
- **Accès à distance** : utilise Tailscale ou WireGuard (App Store) plutôt que d'ouvrir des ports sur ta box.
- **Sessions** : la liste des appareils connectés à ton compte, avec déconnexion à distance.

## Utilisateurs

Ajoute ta famille ou tes colocs. Un **administrateur** a tous les droits ; un **membre** voit le
bureau et ses apps, et peut recevoir ces permissions :

| Permission | Effet |
|---|---|
| Gérer les applications | Installer, démarrer, arrêter, configurer les apps |
| Voir les fichiers | Parcourir et télécharger |
| Modifier les fichiers | Envoyer, renommer, supprimer |

## Terminal web

*Système → Terminal* (administrateurs) : la ligne de commande de ton Pi dans le navigateur.
Tu es connecté avec l'utilisateur principal du Pi (celui créé dans Raspberry Pi Imager) : utilise `sudo`
pour les commandes d'administration. Sur téléphone, une barre propose Échap, Tab, Ctrl+C et les flèches.
Le terminal peut être désactivé dans *Sécurité* ; chaque ouverture est enregistrée dans le *Journal*.

## Double authentification

*Sécurité → Double authentification → Activer* :
1. installe une app d'authentification (Google Authenticator, Authy, Microsoft Authenticator, 1Password, Bitwarden) ;
2. scanne le QR code, saisis le code à 6 chiffres ;
3. **mets les 8 codes de secours à l'abri** (téléchargement ou papier).

À chaque connexion, le code est demandé après le mot de passe. Téléphone perdu ? Utilise un code de secours,
demande à un administrateur de réinitialiser ta double authentification (*Utilisateurs*), ou en SSH :
`sudo azmod user 2fa-off <nom>`.

## HTTPS local

*Sécurité → HTTPS local → Activer le HTTPS* : l'interface est aussi disponible en `https://`.
Pour ne plus voir l'avertissement du navigateur, **télécharge le certificat** et installe-le une fois sur chaque
appareil (le guide pas à pas pour iPhone, Android, Windows, Mac et Linux est sur la page). Ensuite, active
*Toujours utiliser HTTPS*. Le certificat de l'autorité ne peut servir que pour des adresses locales.

### Sur iPhone ou iPad

1. Ouvre **Safari** (les autres navigateurs, DuckDuckGo compris, ne savent pas installer de profil) et va sur
   `http://<ip-du-pi>/api/https/azmoos.mobileconfig` (en `http`, pas `https`). Touche **Autoriser**.
2. **Réglages** → **Profil téléchargé**, tout en haut. S'il n'y est pas (il disparaît au bout de quelques minutes) :
   **Réglages → Général → VPN et gestion de l'appareil → Azmo OS**. Touche **Installer**, entre ton code, **Installer**.
3. **Réglages → Général → Informations → Réglages des certificats** (tout en bas) : active **Azmo OS — autorité locale**.

Ensuite `https://<ip-du-pi>` s'ouvre sans avertissement dans tous les navigateurs de l'iPhone. Si tu n'y arrives pas,
désactive *Toujours utiliser HTTPS* depuis un ordinateur et utilise `http://<ip-du-pi>` sur le téléphone.

## Notifications

La cloche 🔔 affiche les alertes : température, alimentation, stockage, mémoire, app arrêtée ou qui plante,
mise à jour disponible, tentatives d'intrusion, sauvegardes. *Système → Notifications* permet de choisir ce qui est
surveillé, les seuils, et de les recevoir **sur ton téléphone** :

| Service | Mise en place |
|---|---|
| **ntfy** (le plus simple) | Installe l'app ntfy, abonne-toi à un sujet secret, saisis-le dans Azmo OS |
| **Discord** | Paramètres du salon → Intégrations → Webhooks → copie l'URL |
| **Telegram** | Crée un bot avec @BotFather, récupère son jeton et ton identifiant de discussion |

Le bouton *Envoyer un test* vérifie que tout fonctionne. Une alerte n'est envoyée qu'une fois tant que le problème dure.

## Sauvegardes

### Sauvegardes automatiques

*Sauvegardes → Planifier* : choisis la fréquence (chaque jour ou chaque semaine), l'heure, la destination et
le nombre de sauvegardes à garder.

- **Disque ou dossier** : par exemple `/Disks/MonDisque/Sauvegardes` (branche le disque et clique *Utiliser ce disque*
  dans *Disques & partages*, puis active *Monter au démarrage*).
- **Cloud** : Google Drive, Dropbox, OneDrive, S3, et des dizaines d'autres grâce à rclone. Ouvre le *Terminal* et lance
  `sudo rclone config --config /etc/azmoos/rclone.conf` pour connecter ton compte, puis choisis-le dans Azmo OS.

Si le Pi était éteint à l'heure prévue, la sauvegarde est faite au démarrage suivant. Le bouton 🕘 liste les sauvegardes
présentes dans la destination et permet d'en restaurer une.

### Sauvegarde manuelle

**Télécharger la sauvegarde** crée un fichier `.tar.gz` avec comptes, réglages, partages et la
configuration de chaque app (option : données internes des apps). **Restaurer** remet tout en
place et redéploie les apps. Garde une copie hors du Pi !

## Mises à jour

- **Azmo OS** : vérifié automatiquement toutes les 12 h ; installation en un clic, fichier vérifié par SHA-256.
- **Système** : mises à jour Raspberry Pi OS / Debian, avec indication quand un redémarrage est nécessaire.
- **Applications, automatiquement** : dans *Mises à jour → Mises à jour automatiques des applications*, active
  l'interrupteur puis choisis le jour et l'heure (4 h du matin par défaut). À chaque passage, Azmo OS :
  1. ignore les apps arrêtées (elles restent arrêtées) et celles que tu as décochées ;
  2. télécharge les nouvelles images Docker ;
  3. recrée les conteneurs **seulement** si une nouvelle version existe : tes données et réglages sont gardés ;
  4. note le résultat dans l'historique et t'envoie une notification.

  Si le Pi était éteint à l'heure prévue, le passage est rattrapé au démarrage. **Vérifier maintenant** lance un
  passage tout de suite.

> 💡 Décoche les apps sensibles (base de données, Nextcloud avant une grosse mise à jour…) si tu préfères lire
> les notes de version avant. Les apps qui utilisent une version fixe (`image: app:1.2.3`) ne changent pas de version :
> la mise à jour automatique suit le tag écrit dans leur fichier compose.

## Anti-pub (toute la maison)

*Anti-pub* installe **Pi-hole** en un clic, préconfiguré par Azmo OS : listes de blocage complètes (pubs, pisteurs,
sites d'arnaque), serveurs DNS Quad9 derrière, mot de passe généré.

1. **Anti-pub → Activer le bloqueur** (1 à 3 minutes).
2. **Règle ta box** pour qu'elle donne l'adresse du Pi comme serveur DNS. La page détecte ta box et ouvre le bon guide.
   La **Livebox (Orange)** ne permet pas de changer ce réglage : on fixe alors l'adresse du Pi dans la Livebox
   (*Paramètres avancés → Réseau → DHCP → Baux DHCP statiques*) et on règle le DNS sur chaque appareil
   (onglet *Appareil par appareil*). C'est souvent le cas aussi chez SFR et Bouygues.
   Réserve aussi l'adresse du Pi dans la box (bail statique) pour qu'elle ne change pas.
3. Les appareils en profitent dès qu'ils se reconnectent au Wi-Fi. La page affiche les requêtes bloquées et le nombre
   d'appareils protégés. Un site ne marche plus ? **Pause 5 min**, puis autorise-le dans Pi-hole.

Ce que ça bloque : la plupart des pubs et pisteurs des sites, des applications, des jeux mobiles et des télés connectées.
Ce que ça **ne bloque pas** : les pubs de **YouTube** (elles viennent des mêmes adresses que les vidéos, aucun bloqueur
réseau ne peut les retirer). Pour YouTube : Firefox + uBlock Origin sur ordinateur, le navigateur Brave sur téléphone,
SmartTube sur télé Android.

> ⚠️ Si le Pi s'éteint, les appareils réglés sur lui n'ont plus internet : remets alors les DNS d'origine de ta box.

### Toute la maison, automatiquement

La carte **Toute la maison, automatiquement** évite de régler chaque appareil : le Pi distribue lui aussi les adresses
du réseau (DHCP), plus vite que la box, dans une plage à part (`.200` à `.249`) pour ne jamais créer de conflit.
Les appareils qui prennent son offre reçoivent le Pi comme DNS et sont protégés ; les autres y passent en se reconnectant.
Rien n'est à changer sur la box.

**Secours automatique** : la box continue de distribuer ses adresses, et le Pi donne des baux de 5 minutes. Si le Pi
s'éteint, chaque appareil revient tout seul vers la box en quelques minutes. Si Pi-hole s'arrête, Azmo OS le relance.

Limites : quelques appareils peuvent garder la configuration de la box (ils ne sont alors pas filtrés), et la box peut
annoncer son propre DNS en IPv6. Pour un appareil qui doit absolument être protégé, règle aussi son DNS à la main.

### Filtre des contenus pour adultes

Dans *Anti-pub*, la carte **Contenus pour adultes** bloque pour toute la connexion les sites pornographiques,
les sex-shops et les contenus explicites, force la recherche sécurisée sur Google, YouTube (mode restreint modéré)
et Bing, et bloque le « DNS sécurisé » des navigateurs qui permettrait de passer par-dessus le filtre.

Pour aider à tenir face à une addiction :

- la **pause** du bloqueur est désactivée tant que le filtre est actif (un site bloqué par erreur s'autorise dans Pi-hole) ;
- **désactiver le filtre prend 24 heures** : le temps de laisser passer l'envie, et tu peux annuler pendant ce délai.

Limites : seuls les appareils qui utilisent le Pi comme DNS sont protégés (avec une Livebox, ceux que tu as réglés un par
un), et les données mobiles ou un VPN passent à côté. Sur iPhone, ajoute *Temps d'écran → Contenu et confidentialité →
Contenu web → Limiter les sites pour adultes*, avec un code gardé par une personne de confiance.

## Mode silencieux

*Réglages → Mode silencieux*, **activé par défaut**, désactivable à tout moment (tout revient comme avant) :

- **Ventilateur silencieux** : sur un Pi 5 avec le ventilateur officiel, il reste coupé tant que le Pi est frais
  (moins de 60 °C, au lieu de 50 °C d'origine), puis rattrape la courbe d'origine : **à fond dès 75 °C, exactement
  comme sans le mode silencieux**. Sur un Pi 4 avec un ventilateur déclaré dans `config.txt` (`dtoverlay=gpio-fan`,
  comme le boîtier officiel), il se déclenche à 65 °C. S'applique au **prochain redémarrage** (bouton dans la carte).
  Un ventilateur branché en direct sur le 5 V tourne toujours : branche-le sur la broche GPIO 14.
- **Disques durs en veille** : les disques durs USB s'arrêtent après 20 minutes sans activité (réglable de 10 à 120).
  Le premier accès après la veille prend quelques secondes. Les SSD et cartes SD ne sont pas concernés.
- **Tâches de fond discrètes** : mises à jour, sauvegardes et installations tournent en priorité basse
  (processeur et disque) : l'interface et tes applications restent fluides pendant ce temps.
- Le processeur n'est jamais laissé en mode « performance » permanent (chaleur et bruit pour rien) :
  il accélère dès qu'il y a du travail, sans perte de réactivité.

`config.txt` est sauvegardé avant la première modification (`config.txt.azmoos-bak`), et les réglages d'Azmo OS
sont regroupés dans un bloc clairement marqué.

### Protection contre la surchauffe

Elle est **toujours active**, même mode silencieux désactivé. Azmo OS relève la température toutes les 15 secondes :

- au-delà de **78 °C pendant une minute**, ou de **83 °C d'un coup**, le ventilateur passe **à fond**,
  les mises à jour et sauvegardes programmées **attendent**, et tu reçois une notification (aussi sur ton téléphone
  si tu l'as configuré) ;
- tout reprend normalement quand le Pi redescend **sous 70 °C** : les tâches reportées partent à ce moment-là ;
- le Pi garde en plus sa propre sécurité matérielle : il ralentit tout seul vers 80-85 °C.

Si la protection se déclenche souvent : vérifie que l'aération n'est pas bouchée, ajoute un dissipateur ou le
ventilateur officiel, et sur un Pi 5 utilise l'alimentation officielle 27 W.

## Langue

*Réglages → Langue* : français ou English. Le choix est enregistré dans ton compte ; au premier accès, la langue
du navigateur est utilisée.

## Journal

Tout ce qui se passe est tracé : connexions (réussies ou non), installations, changements de
réglages, disques, réseau. Filtrable par catégorie.

# Flut Display

Écran d'infos tactile pour le salon de la coloc (Marseille) : date et heure, météo, post-it,
prochains départs (métro M1, car 50, TER), Pomodoro, coach sportif et diaporama photos.

![Accueil de Flut Display](docs/capture-accueil.png)

- **Serveur** : Go, bibliothèque standard (`net/http`, `html/template`), sans framework.
- **Pages** : HTML et CSS faits main, un peu de JavaScript sans bibliothèque.
- **Données** : fichiers JSON dans un dossier, pas de base de données.
- **Où ça tourne** : le serveur est dans un conteneur LXC sur le homelab (Proxmox) ; l'écran
  est un Raspberry Pi 5 avec Chromium en plein écran. Le site n'est accessible que sur le Wi-Fi
  de l'appartement (il n'y a pas de comptes).

## Fonctionnalités

| Page | Ce qu'on y fait |
|---|---|
| **Accueil** | Heure et date en haut, post-it à gauche, transports à droite (métro, bus, train : 3 prochains départs par ligne), météo du jour et de la semaine en bas. Le fond prend la couleur du temps qu'il fait (avec une version nuit). Raccourcis Pomodoro, Sport et Paramètres en haut à droite, QR code du Wi-Fi invités en haut à gauche. Les blocs se mettent à jour sans recharger la page. Mode diaporama possible. |
| **Post-it** | Écrire un mot depuis son téléphone (5, 15, 30 jours ou illimité). Les post-it expirés disparaissent tout seuls. |
| **Sport** | Pour chaque coloc : catégories, programmes et exercices. Mode séance avec timer de repos, bip et historique. |
| **Paramètres** | Colocs, affichage (infos ou diaporama), photos, Wi-Fi + QR code, timers, lieu de la météo. |

## Lancer en local

Il faut Go 1.27 ou plus récent.

```sh
go run .
```

Puis ouvrir http://localhost:8080. Au premier lancement, le serveur crée le dossier `data/` et télécharge
les horaires de transport (environ 35 Mo, quelques secondes) : le bloc Transports affiche
« Horaires indisponibles » pendant ce temps.

| Variable d'environnement | Défaut   | Rôle                    |
|--------------------------|----------|-------------------------|
| `FLUT_PORT`              | `8080`   | port HTTP               |
| `FLUT_DATA`              | `./data` | dossier des données     |

Les templates, le CSS et le JS sont **inclus dans le binaire** (`//go:embed`) : après une modification,
il faut relancer `go run .`.

## Tests

```sh
go test ./...
```

Les tests n'utilisent pas le réseau : les transports sont testés avec un petit GTFS fictif
(`services/testdata/gtfs/`). Ils couvrent le stockage JSON (y compris les écritures en même temps),
l'expiration des post-it, la validation des programmes, le Pomodoro, le calcul des départs
(services actifs, heures après minuit, retards) et l'affichage de chaque page.

## Organisation du code

```
main.go        démarrage : dossier de données, tâches de fond, serveur HTTP
api/           appels aux services externes : Open-Meteo, GTFS, GTFS-RT
services/      logique : post-it, sport, séances, Pomodoro, photos, transports…
storage/       fichiers JSON (verrou + écriture dans un fichier temporaire puis renommage)
models/        structures de données
controllers/   gestion des requêtes HTTP
routes/        liste des adresses du site
helpers/       affichage des templates, formatage (dates en français, « dans 4 min »…)
templates/     pages HTML
assets/        CSS et JavaScript
deploy/        fichiers pour le serveur (systemd, sauvegarde) et pour le Raspberry Pi
```

## Données

Tout est dans le dossier `FLUT_DATA` (`/var/lib/flut-display` sur le serveur) :

| Fichier | Contenu |
|---|---|
| `settings.json` | colocs, affichage, Wi-Fi, timers, météo |
| `notes.json` | post-it |
| `programmes.json` | catégories et programmes de sport, par coloc |
| `seances.json` | historique des séances |
| `pomodoro.json` | état du Pomodoro |
| `photos/` | photos du diaporama (renommées avec un identifiant aléatoire) |
| `gtfs/mamp.zip` | horaires de transport, retéléchargés chaque semaine (pas besoin de les sauvegarder) |

## Déploiement

Dans la suite, l'IP du conteneur est **`192.168.1.50`** : remplace-la par la tienne partout
(y compris dans `deploy/kiosque/kiosque.sh`).

### 1. Le serveur : conteneur LXC sur Proxmox

**Créer le conteneur** (interface web de Proxmox → *Create CT*) :
- modèle Debian (12 ou 13), conteneur *unprivileged* ;
- 1 cœur, **512 Mo de RAM** (le chargement des horaires utilise environ 35 Mo), 4 Go de disque ;
- réseau : **IP fixe** (*Static*), par exemple `192.168.1.50/24`, passerelle `192.168.1.254` (la Freebox).
  Pour un conteneur existant :
  `pct set <ID> -net0 name=eth0,bridge=vmbr0,ip=192.168.1.50/24,gw=192.168.1.254`

Dans le conteneur, mettre l'heure de Paris : les post-it et les séances sont datés avec l'heure du serveur.

```sh
timedatectl set-timezone Europe/Paris
apt update && apt install -y curl
```

**Compiler et copier** (depuis ton PC, dans Git Bash, à la racine du projet) :

```sh
GOOS=linux GOARCH=amd64 go build -o flut-display .
ssh root@192.168.1.50 mkdir -p /opt/flut-display
scp flut-display deploy/sauvegarde.sh root@192.168.1.50:/opt/flut-display/
scp deploy/*.service deploy/*.timer root@192.168.1.50:/etc/systemd/system/
```

**Installer le service** (dans le conteneur) :

```sh
useradd --system --no-create-home --shell /usr/sbin/nologin flut-display
chmod +x /opt/flut-display/flut-display /opt/flut-display/sauvegarde.sh
systemctl daemon-reload
systemctl enable --now flut-display
systemctl status flut-display
journalctl -u flut-display -f     # les logs en direct (Ctrl+C pour quitter)
```

Au premier démarrage, les logs doivent montrer les arrêts trouvés :

```
transports : M1 → arrêts [RTM-00002281 RTM-00002296], 2266 horaires
transports : 50 → arrêts [MAMP-26047], 592 horaires
transports : TER → arrêts [TER-87751008], 179 horaires
```

Le service redémarre tout seul s'il plante, et au démarrage du conteneur. Les données sont dans
`/var/lib/flut-display`, et le service ne peut écrire nulle part ailleurs.

**Mettre à jour** après une modification du code (sous Linux, on ne peut pas écraser un programme
en cours d'exécution : on envoie un nouveau fichier puis on le renomme) :

```sh
GOOS=linux GOARCH=amd64 go build -o flut-display .
scp flut-display root@192.168.1.50:/opt/flut-display/flut-display.new
ssh root@192.168.1.50 "mv /opt/flut-display/flut-display.new /opt/flut-display/flut-display && systemctl restart flut-display"
```

### 2. Sauvegarde chaque nuit

`deploy/sauvegarde.sh` crée chaque nuit à 3 h 30 une archive `flut-display-AAAA-MM-JJ.tar.gz`
et garde les 14 plus récentes. Par défaut elle va dans `/mnt/freebox/flut-display`.

**Rendre le disque de la Freebox visible dans le conteneur.** Un conteneur *unprivileged* ne peut
pas monter un partage réseau lui-même : on le monte sur l'hôte Proxmox, puis on le prête au conteneur.

1. Dans Freebox OS : *Paramètres de la Freebox → Partages Windows*, activer et choisir un mot de passe.
2. Sur l'**hôte Proxmox** :

   ```sh
   apt install -y cifs-utils
   mkdir -p /mnt/freebox
   printf 'username=freebox\npassword=TON_MOT_DE_PASSE\n' > /root/.freebox-identifiants
   chmod 600 /root/.freebox-identifiants
   ```

   Ajouter cette ligne dans `/etc/fstab`. `\040` remplace l'espace de « Disque dur », et
   `uid=100000` correspond à root dans un conteneur *unprivileged* :

   ```
   //192.168.1.254/Disque\040dur /mnt/freebox cifs credentials=/root/.freebox-identifiants,uid=100000,gid=100000,vers=3.0,_netdev 0 0
   ```

   puis `mount -a`. Si le montage échoue, essayer `vers=2.0`.
3. Toujours sur l'hôte : `pct set <ID> -mp0 /mnt/freebox,mp=/mnt/freebox`, puis redémarrer le conteneur.

**Activer la sauvegarde** (dans le conteneur) :

```sh
systemctl enable --now flut-sauvegarde.timer
systemctl start flut-sauvegarde.service     # une sauvegarde tout de suite, pour tester
journalctl -u flut-sauvegarde               # doit afficher « Sauvegarde OK »
```

Si le disque de la Freebox n'est pas monté, la sauvegarde s'arrête avec une erreur, au lieu de
remplir le disque du conteneur.

**Restaurer** une sauvegarde :

```sh
systemctl stop flut-display
tar -xzf /mnt/freebox/flut-display/flut-display-2026-12-01.tar.gz -C /var/lib/flut-display
chown -R flut-display:flut-display /var/lib/flut-display
systemctl start flut-display
```

### 3. L'écran : Raspberry Pi 5

1. Installer **Raspberry Pi OS (version Desktop)** avec Raspberry Pi Imager, en se connectant au Wi-Fi de l'appart.
2. `sudo raspi-config` :
   - *System Options → Auto Login* : connexion automatique au bureau ;
   - *Display Options → Screen Blanking* : **Non** (l'écran ne se met jamais en veille).
3. Installer la police des emojis (icônes météo) et l'outil qui allume et éteint l'écran :

   ```sh
   sudo apt install -y fonts-noto-color-emoji wlr-randr
   ```

4. Copier les scripts (depuis ton PC) puis les rendre exécutables (sur le Pi) :

   ```sh
   scp -r deploy/kiosque pi@<IP-du-Pi>:~/flut-kiosque
   chmod +x ~/flut-kiosque/*.sh
   ```

   Vérifier l'adresse du serveur dans `~/flut-kiosque/kiosque.sh` (`ADRESSE=…`).
5. **Lancement automatique** de Chromium en plein écran à l'ouverture de la session.
   Ajouter cette ligne dans `~/.config/labwc/autostart` (créer le fichier s'il n'existe pas) :

   ```
   ~/flut-kiosque/kiosque.sh &
   ```

   Le script attend que le serveur réponde avant d'ouvrir Chromium, et le relance s'il se ferme.
   Il active aussi le son sans toucher l'écran (`--autoplay-policy=no-user-gesture-required`) :
   le Pomodoro peut donc biper même si personne n'a touché l'écran.
6. **Éteindre l'écran la nuit** (de 1 h à 7 h) : `crontab -e`, puis ajouter :

   ```
   0 1 * * * $HOME/flut-kiosque/ecran.sh off
   0 7 * * * $HOME/flut-kiosque/ecran.sh on
   ```

7. Redémarrer le Pi (`sudo reboot`) : l'accueil doit s'afficher tout seul.

Le **curseur** est masqué par le site lui-même, sur un écran tactile sans souris (règle CSS
`hover: none`). Rien à installer.

Si ton Raspberry Pi OS utilise encore X11 au lieu de Wayland (anciennes versions) : remplace
`wlr-randr` par `xrandr` dans `ecran.sh`, et mets la ligne de lancement dans
`~/.config/lxsession/LXDE-pi/autostart` (sous la forme `@/home/pi/flut-kiosque/kiosque.sh`).

## Dépannage

- **« Horaires indisponibles » sur l'accueil** : lire les logs (`journalctl -u flut-display`).
  - Si le téléchargement a échoué, il sera retenté au prochain démarrage du service.
  - Si un message dit « ATTENTION, aucun horaire pour … », un arrêt a sans doute été renommé dans le GTFS.
    Il faut alors indiquer ses identifiants dans `arretsForces` (`services/transports.go`), puis recompiler.
- **Écran noir ou page d'erreur au démarrage du Pi** : le serveur est-il joignable ?
  Tester `curl http://192.168.1.50:8080/` depuis le Pi.
- **Pas de son** : vérifier la sortie audio du Pi (HDMI ou prise jack) et son volume.

## Limites connues

- **Pas de temps réel pour le métro M1 ni pour le car 50.** La RTM et lecar ne publient leur temps
  réel qu'au format SIRI (un service SOAP), pas en GTFS-RT : ces lignes affichent l'horaire prévu
  (badge « prévu »). Les TER utilisent le flux GTFS-RT de la SNCF.
- **8 post-it au maximum sur l'accueil** (au lieu de 12), pour que tout tienne sur l'écran avec les
  transports. Un post-it trop long est coupé après 4 lignes.
- **Pas de vraies miniatures pour les photos** : la page Paramètres charge les photos en taille réelle.

## Sources des données

- Météo : [Open-Meteo](https://open-meteo.com/) (licence CC BY 4.0).
- Horaires : [transport.data.gouv.fr](https://transport.data.gouv.fr/), jeu de données « Réseaux urbains
  de la Métropole Aix-Marseille-Provence » (référentiel complet).
- Temps réel des trains : flux GTFS-RT SNCF de transport.data.gouv.fr.

#!/bin/sh
# Sauvegarde du dossier de données de Flut Display, lancée chaque nuit par flut-sauvegarde.timer.
# Crée une archive datée flut-display-AAAA-MM-JJ.tar.gz et garde les 14 plus récentes.
set -eu

SOURCE="${FLUT_DATA:-/var/lib/flut-display}"
DESTINATION="${FLUT_SAUVEGARDE:-/mnt/freebox/flut-display}"
MONTAGE="${FLUT_MONTAGE:-}" # si renseigné, ce dossier doit être un disque monté (ex. /mnt/freebox)
GARDER="${FLUT_GARDER:-14}"

# Sans cette vérification, si le partage de la Freebox n'est pas monté,
# on remplirait le disque du conteneur en croyant sauvegarder ailleurs.
if [ -n "$MONTAGE" ] && ! mountpoint -q "$MONTAGE"; then
	echo "ERREUR : $MONTAGE n'est pas monté, sauvegarde annulée." >&2
	exit 1
fi

mkdir -p "$DESTINATION"
FICHIER="$DESTINATION/flut-display-$(date +%Y-%m-%d).tar.gz"

# L'archive des horaires (gtfs/, ~35 Mo) n'est pas sauvegardée : elle se retélécharge toute seule.
# Écriture dans un .tmp puis renommage : jamais d'archive à moitié écrite.
tar -czf "$FICHIER.tmp" --exclude='./gtfs' -C "$SOURCE" .
mv "$FICHIER.tmp" "$FICHIER"

# Supprime les archives les plus anciennes au-delà de $GARDER.
ls -1t "$DESTINATION"/flut-display-*.tar.gz | tail -n +"$((GARDER + 1))" | xargs -r rm --

echo "Sauvegarde OK : $FICHIER"

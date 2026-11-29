#!/bin/sh
# Écran du salon (Raspberry Pi) : ouvre Flut Display en plein écran dans Chromium.
# Lancé à l'ouverture de la session graphique (voir ~/.config/labwc/autostart dans le README).

# Adresse du serveur sur le homelab : À ADAPTER (IP fixe du conteneur).
ADRESSE="${FLUT_ADRESSE:-http://192.168.1.50:8080}"

# Au démarrage, le Wi-Fi ou le serveur ne sont pas toujours prêts : Chromium afficherait
# une page d'erreur et ne réessaierait jamais. On attend donc que le serveur réponde.
until curl -fsS -o /dev/null --max-time 5 "$ADRESSE/"; do
	sleep 5
done

# Si Chromium se ferme ou plante, on le relance.
while true; do
	chromium --kiosk --noerrdialogs --disable-infobars \
		--password-store=basic \
		--autoplay-policy=no-user-gesture-required \
		"$ADRESSE"
	sleep 5
done

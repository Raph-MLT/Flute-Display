#!/bin/sh
# Allume ou éteint l'écran du Raspberry Pi : ecran.sh on | ecran.sh off
# Utilisé par cron pour éteindre l'écran la nuit (voir le README).
# Raspberry Pi OS récent utilise Wayland (labwc) : on passe par wlr-randr.
set -eu

# cron ne connaît pas la session graphique : on lui indique où elle se trouve.
export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}"
export WAYLAND_DISPLAY="${WAYLAND_DISPLAY:-wayland-0}"

# Première sortie vidéo trouvée (souvent HDMI-A-1).
SORTIE="$(wlr-randr | awk 'NR == 1 { print $1 }')"

case "${1:-}" in
on) wlr-randr --output "$SORTIE" --on ;;
off) wlr-randr --output "$SORTIE" --off ;;
*)
	echo "usage : $0 on|off" >&2
	exit 1
	;;
esac

#!/bin/sh
# Run as an ordinary user inside the installed Linux guest.
# Requires Xorg, xinit, openbox, a browser and a matching Linux RENASCE package.
set -eu
[ "$(id -u)" != 0 ] || { echo "Execute como usuario comum"; exit 1; }
[ "$#" = 1 ] || { echo "Uso: sh start-desktop.sh /pasta/renasce"; exit 1; }
ROOT="$(realpath "$1")"
[ -x "$ROOT/renasce-launcher" ] && [ -f "$ROOT/runtime/index.html" ] || { echo "Pacote Linux ausente"; exit 1; }
command -v openbox >/dev/null
command -v xdg-open >/dev/null
if [ -z "${DISPLAY:-}" ]; then
 command -v startx >/dev/null
 exec startx /bin/sh "$(realpath "$0")" "$ROOT" -- :0
fi
openbox &
WM=$!
trap 'kill "$WM" 2>/dev/null || true' EXIT
cd "$ROOT"
# Keep stdin open without a terminal; launcher exits on EOF on some builds.
# A private FIFO provides a blocking input until session termination.
TMP="$(mktemp -d)"
mkfifo "$TMP/input"
exec 3<>"$TMP/input"
trap 'exec 3>&-; rm -f "$TMP/input"; rmdir "$TMP"; kill "$WM" 2>/dev/null || true' EXIT
./renasce-launcher <&3

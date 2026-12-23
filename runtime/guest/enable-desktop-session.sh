#!/bin/sh
# Run as the ordinary guest user, not root. Does not enable passwordless login.
set -eu
[ "$(id -u)" != 0 ] || { echo "Usuario comum necessario"; exit 1; }
[ "$#" = 2 ] && [ "$1" = "--confirm-guest" ] || { echo "Uso: sh enable-desktop-session.sh --confirm-guest /pasta/renasce"; exit 1; }
ROOT="$(realpath "$2")"
[ -x "$ROOT/renasce-launcher" ] && [ -f "$ROOT/runtime/index.html" ] || exit 1
SCRIPT="$(realpath "$(dirname "$0")/start-desktop.sh")"
[ -f "$SCRIPT" ] || exit 1
# Avoid shell interpolation in generated login hook.
case "$ROOT:$SCRIPT" in *[!a-zA-Z0-9_./:-]*) echo "Use caminhos simples sem espacos"; exit 1;; esac
PROFILE="$HOME/.profile"
[ ! -L "$PROFILE" ] || exit 1
if [ -e "$PROFILE" ]; then
 [ -f "$PROFILE" ] || exit 1
 if grep -q '^# RENASCE SESSION BEGIN$' "$PROFILE"; then echo "Sessao ja configurada"; exit 0; fi
 cp -p "$PROFILE" "$(mktemp "$HOME/.profile.renasce-backup.XXXXXX")"
fi
cat >> "$PROFILE" <<EOF

# RENASCE SESSION BEGIN
if [ -z "\${DISPLAY:-}" ] && [ -z "\${SSH_CONNECTION:-}" ] && [ "\$(tty 2>/dev/null)" = /dev/tty1 ]; then
 /bin/sh '$SCRIPT' '$ROOT'
fi
# RENASCE SESSION END
EOF
echo "Sessao configurada para iniciar apos login local em tty1."

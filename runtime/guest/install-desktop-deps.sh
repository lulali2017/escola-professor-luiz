#!/bin/sh
# Run only inside the disposable installed RENASCE Linux guest.
set -eu
[ "$(id -u)" = 0 ] || { echo "Execute como root dentro do guest"; exit 1; }
[ "$#" = 1 ] && [ "$1" = "--confirm-guest" ] || { echo "Confirme o ambiente virtual com --confirm-guest"; exit 1; }
# Require a QEMU/KVM identification; refuse unknown environments.
grep -Eiq 'qemu|kvm' /sys/class/dmi/id/sys_vendor /sys/class/dmi/id/product_name 2>/dev/null || { echo "Guest QEMU/KVM nao identificado"; exit 1; }
. /etc/os-release
case "$ID" in
 debian)
  apt-get update
  apt-get install --no-install-recommends xserver-xorg-core xserver-xorg-input-libinput xserver-xorg-video-vesa xinit openbox xdg-utils dbus-x11 firefox-esr fonts-dejavu-core
  ;;
 alpine)
  apk add xorg-server xf86-input-libinput xf86-video-vesa xinit openbox xdg-utils dbus firefox font-dejavu
  ;;
 *) echo "Base nao suportada"; exit 1;;
esac
echo "Dependencias instaladas. Execute start-desktop.sh como usuario comum."

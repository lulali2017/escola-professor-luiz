#!/bin/sh
# Run only in a disposable Debian amd64 build VM, as root.
# Produces a rootfs, not a bootable image.
set -eu
[ "$(id -u)" = 0 ] && [ "$(uname -m)" = x86_64 ] || exit 1
[ -f /etc/debian_version ] || exit 1
command -v debootstrap >/dev/null || { echo "Instale debootstrap na VM de build"; exit 1; }
[ "$#" = 1 ] || { echo "Uso: $0 /caminho/novo-rootfs"; exit 1; }
case "$1" in /*) ;; *) exit 1;; esac
[ ! -e "$1" ] || exit 1
mkdir -m 700 "$1"
ROOT="$(realpath "$1")"
debootstrap --arch=amd64 --variant=minbase --include=linux-image-amd64,systemd-sysv --keyring=/usr/share/keyrings/debian-archive-keyring.gpg trixie "$ROOT" https://deb.debian.org/debian
printf '%s\n' renasce > "$ROOT/etc/hostname"
printf '%s\n' 'RENASCE Debian experimental — rootfs sem bootloader.' > "$ROOT/etc/motd"
echo "Rootfs Debian preparado: $ROOT"

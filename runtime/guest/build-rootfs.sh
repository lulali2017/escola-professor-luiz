#!/bin/sh
# Execute only inside a disposable Alpine Linux x86_64 build VM.
# Creates a root filesystem, not a bootable disk.
set -eu
[ "$(uname -m)" = x86_64 ] || { echo "Build x86_64 necessário"; exit 1; }
[ "$(id -u)" = 0 ] || { echo "Root necessário na VM de build"; exit 1; }
[ -f /etc/alpine-release ] || exit 1
[ "$#" = 1 ] || { echo "Uso: sh build-rootfs.sh /caminho/novo-rootfs"; exit 1; }
case "$1" in /*) ;; *) exit 1;; esac
[ ! -e "$1" ] || { echo "Destino já existe"; exit 1; }
mkdir -m 700 "$1"
ROOT="$(realpath "$1")"
apk --root "$ROOT" --initdb --arch x86_64 --keys-dir /etc/apk/keys --repositories-file /etc/apk/repositories add alpine-base linux-virt openrc
printf '%s\n' RENASCE > "$ROOT/etc/hostname"
printf '%s\n' 'RENASCE guest experimental — rootfs, sem bootloader.' > "$ROOT/etc/motd"
echo "Rootfs preparado em $ROOT; kernel, initramfs e bootloader ainda precisam de integração."

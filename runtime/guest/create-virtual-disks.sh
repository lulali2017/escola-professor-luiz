#!/bin/sh
# Creates empty virtual disks only. No host disks, mounts or partitioning.
set -eu
[ "$#" = 1 ] || { echo "Uso: sh create-virtual-disks.sh /pasta/nova"; exit 1; }
case "$1" in /*) ;; *) echo "Caminho absoluto necessário"; exit 1;; esac
command -v qemu-img >/dev/null || { echo "qemu-img necessário no ambiente de build"; exit 1; }
[ ! -e "$1" ] && [ ! -L "$1" ] || { echo "Destino já existe"; exit 1; }
umask 077
mkdir "$1"
qemu-img create -f qcow2 "$1/renasce-debian.qcow2" 8G
qemu-img create -f qcow2 "$1/renasce-alpine.qcow2" 4G
for disk in "$1/renasce-debian.qcow2" "$1/renasce-alpine.qcow2"; do
 qemu-img check -f qcow2 "$disk"
 qemu-img info --output=json "$disk"
done
echo "Discos vazios criados. Instalação do guest e bootloader ainda necessários."

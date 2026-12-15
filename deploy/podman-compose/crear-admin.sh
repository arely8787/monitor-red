#!/usr/bin/env bash
# Crea el primer administrador de monitor-red (solo en una base nueva).
# Uso, en la carpeta de despliegue: sudo bash crear-admin.sh
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"
[[ $EUID -eq 0 ]] || exec sudo bash "$0" "$@"
[[ -s .env ]] || { echo "Primero ejecuta: sudo bash instalar.sh" >&2; exit 1; }
VERSION=$(grep -oP '^VERSION=\K.*' .env)

read -rp "Correo del administrador: " BOOTSTRAP_ADMIN_EMAIL
read -rp "Nombre completo: " BOOTSTRAP_ADMIN_NAME
read -rsp "Contraseña (mínimo 12 caracteres): " BOOTSTRAP_ADMIN_PASSWORD; echo
read -rsp "Repite la contraseña: " repetida; echo
[[ "$BOOTSTRAP_ADMIN_PASSWORD" == "$repetida" ]] || { echo "No coinciden." >&2; exit 1; }
unset repetida
export BOOTSTRAP_ADMIN_EMAIL BOOTSTRAP_ADMIN_NAME BOOTSTRAP_ADMIN_PASSWORD

podman run --rm --network monitor-red-net --env-file .env \
  -e BOOTSTRAP_ADMIN_EMAIL -e BOOTSTRAP_ADMIN_NAME -e BOOTSTRAP_ADMIN_PASSWORD \
  "localhost/monitor-red:$VERSION" bootstrap-admin

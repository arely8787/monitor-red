#!/usr/bin/env bash
# Crea el primer administrador de monitor-red en una instalación nueva.
# Uso: sudo /usr/local/sbin/pulso-crear-admin
set -euo pipefail
[[ $EUID -eq 0 ]] || exec sudo "$0" "$@"

read -rp "Correo del administrador: " BOOTSTRAP_ADMIN_EMAIL
read -rp "Nombre completo: " BOOTSTRAP_ADMIN_NAME
read -rsp "Contraseña (mínimo 12 caracteres): " BOOTSTRAP_ADMIN_PASSWORD; echo
read -rsp "Repite la contraseña: " repetida; echo
if [[ "$BOOTSTRAP_ADMIN_PASSWORD" != "$repetida" ]]; then
  echo "Las contraseñas no coinciden." >&2
  exit 1
fi
unset repetida
export BOOTSTRAP_ADMIN_EMAIL BOOTSTRAP_ADMIN_NAME BOOTSTRAP_ADMIN_PASSWORD

podman run --rm --network pulso-privada --env-file /etc/pulso/pulso.env \
  -e BOOTSTRAP_ADMIN_EMAIL -e BOOTSTRAP_ADMIN_NAME -e BOOTSTRAP_ADMIN_PASSWORD \
  localhost/pulso:local bootstrap-admin

#!/usr/bin/env bash
# Instala o actualiza Pulso en AlmaLinux 9 con Podman (quadlets de systemd)
# y Nginx como proxy HTTPS. Se puede ejecutar de nuevo para actualizar: los
# secretos, el certificado y la configuración de monitoreo se conservan.
#
# Uso, como root, en una carpeta con este directorio y, junto a él:
#   app                 binario de ./build.sh (Linux amd64 con el frontend)
#   Dockerfile.backend  del repositorio
#
#   sudo ./instalar.sh
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

[[ $EUID -eq 0 ]] || { echo "Ejecuta este script como root (sudo)." >&2; exit 1; }
for f in app Dockerfile.backend; do
  [[ -s $f ]] || { echo "Falta $f junto a instalar.sh." >&2; exit 1; }
done

CONF=/etc/pulso
QUADLETS=/etc/containers/systemd
install -d -m 700 "$CONF"

# Direcciones IPv4 del servidor, sin interfaces de contenedores.
mapfile -t IPS < <(ip -4 -o addr show scope global |
  awk '$2 !~ /^(podman|cni|veth|virbr)/ {split($4, a, "/"); print a[1]}')
mapfile -t REDES < <(ip -4 -o route show scope link proto kernel |
  awk '$3 !~ /^(podman|cni|veth|virbr)/ && $1 ~ /\// {print $1}' | sort -u)
((${#IPS[@]})) || { echo "No se encontraron direcciones IPv4." >&2; exit 1; }

unir() { local IFS=,; echo "$*"; }

# --- Secretos (se generan una sola vez) ---
umask 077
if [[ ! -s $CONF/secretos.env ]]; then
  cat > "$CONF/secretos.env" <<EOF
POSTGRES_SUPER_PASSWORD=$(openssl rand -hex 24)
PULSO_DB_PASSWORD=$(openssl rand -hex 24)
PULSO_REDIS_PASSWORD=$(openssl rand -hex 24)
RESTCONF_ENCRYPTION_KEY=$(openssl rand -base64 32)
EOF
fi
# shellcheck disable=SC1091
source "$CONF/secretos.env"

printf 'POSTGRES_PASSWORD=%s\n' "$POSTGRES_SUPER_PASSWORD" > "$CONF/postgres.env"

ORIGENES=()
for ip in "${IPS[@]}"; do ORIGENES+=("https://$ip"); done
cat > "$CONF/pulso.env" <<EOF
PORT=8080
DATABASE_URL=postgres://pulso:${PULSO_DB_PASSWORD}@pulso-postgres:5432/pulso?sslmode=disable
REDIS_URL=redis://pulso:${PULSO_REDIS_PASSWORD}@pulso-redis:6379/0
SESSION_COOKIE_SECURE=true
SESSION_TTL=8h
CORS_ALLOW_ORIGINS=$(unir "${ORIGENES[@]}")
RESTCONF_ENCRYPTION_KEY=${RESTCONF_ENCRYPTION_KEY}
EOF

# Monitoreo: se crea una vez y después se edita a mano si hace falta.
# Los IDs que todavía no existen se ignoran, así que los equipos nuevos
# (hasta el 50) entran al monitoreo en cuanto se registran.
if [[ ! -s $CONF/monitoreo.env ]]; then
  DENEGADAS=()
  for ip in "${IPS[@]}"; do DENEGADAS+=("$ip/32"); done
  umask 022
  cat > "$CONF/monitoreo.env" <<EOF
MONITOR_ENABLED=true
MONITOR_ALLOWED_CIDRS=$(unir "${REDES[@]}")
MONITOR_DENIED_CIDRS=$(unir "${DENEGADAS[@]}")
MONITOR_RESTCONF_PORTS=443
MONITOR_DEVICE_IDS=$(seq -s, 1 50)
MONITOR_INTERVAL=30s
MONITOR_TIMEOUT=5s
MONITOR_CONCURRENCY=2
MONITOR_ALERT_FAILURE_THRESHOLD=3
EOF
  chmod 600 "$CONF/monitoreo.env"
  umask 077
fi

# Redis: cuenta ACL dedicada, solo claves de Pulso y sin comandos peligrosos.
HASH=$(printf %s "$PULSO_REDIS_PASSWORD" | sha256sum | cut -d' ' -f1)
cat > "$CONF/redis-users.acl" <<EOF
user default off
user pulso on #${HASH} ~monitor-red:* resetchannels +@all -@dangerous
EOF
chmod 644 "$CONF/redis-users.acl"   # solo contiene el hash

# --- Certificado HTTPS autofirmado con las IP del servidor ---
CRT=/etc/pki/tls/certs/pulso.crt
KEY=/etc/pki/tls/private/pulso.key
if [[ ! -s $CRT || ! -s $KEY ]]; then
  SAN=()
  for ip in "${IPS[@]}"; do SAN+=("IP:$ip"); done
  openssl req -x509 -newkey rsa:2048 -nodes -sha256 -days 825 \
    -subj "/O=Pulso/CN=${IPS[0]}" \
    -addext "subjectAltName=$(unir "${SAN[@]}")" \
    -addext "extendedKeyUsage=serverAuth" \
    -keyout "$KEY" -out "$CRT" 2>/dev/null
  chmod 600 "$KEY"; chmod 644 "$CRT"
  restorecon -q "$KEY" "$CRT" || true
fi
umask 022

# --- Imágenes ---
podman pull -q mirror.gcr.io/library/postgres:18-alpine >/dev/null
podman pull -q mirror.gcr.io/library/redis:8-alpine >/dev/null
chmod 755 app
podman build -q -f Dockerfile.backend -t localhost/pulso:local . >/dev/null
podman image prune -f >/dev/null || true

# --- Servicios de datos ---
install -m 644 pulso.network pulso-postgres.container pulso-redis.container pulso.container "$QUADLETS/"
systemctl daemon-reload
systemctl stop pulso.service 2>/dev/null || true
systemctl restart pulso-postgres.service pulso-redis.service

# Rol y base de la aplicación, sin privilegios globales.
podman exec -i -e PGPASSWORD="$POSTGRES_SUPER_PASSWORD" pulso-postgres psql -q -v ON_ERROR_STOP=1 -U postgres -d postgres >/dev/null <<SQL
SELECT 'CREATE ROLE pulso LOGIN' WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'pulso')\gexec
ALTER ROLE pulso WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD '${PULSO_DB_PASSWORD}';
SELECT 'CREATE DATABASE pulso OWNER pulso' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'pulso')\gexec
SQL

# --- Migración y arranque ---
podman run --rm --network pulso-privada --env-file "$CONF/pulso.env" localhost/pulso:local migrate
systemctl restart pulso.service

for _ in $(seq 60); do
  curl -fsS -o /dev/null http://127.0.0.1:8081/readyz 2>/dev/null && break
  sleep 2
done
curl -fsS -o /dev/null http://127.0.0.1:8081/readyz || { echo "Pulso no quedó listo; revisa: journalctl -u pulso" >&2; exit 1; }

# --- Nginx ---
install -m 644 nginx-pulso.conf /etc/nginx/conf.d/pulso.conf
# El servidor de ejemplo de nginx.conf también escucha en el 80; desactívalo.
if grep -q '^    server {' /etc/nginx/nginx.conf; then
  cp -n /etc/nginx/nginx.conf /etc/nginx/nginx.conf.original
  awk '
    /^    server \{/ { skip = 1 }
    skip { print "#" $0; if ($0 ~ /^    \}/) skip = 0; next }
    { print }
  ' /etc/nginx/nginx.conf.original > /etc/nginx/nginx.conf
  restorecon -q /etc/nginx/nginx.conf || true
fi
nginx -t -q
systemctl enable -q nginx
systemctl reload-or-restart nginx

install -m 755 crear-admin.sh /usr/local/sbin/pulso-crear-admin

echo "Pulso listo en: $(unir "${ORIGENES[@]}")"

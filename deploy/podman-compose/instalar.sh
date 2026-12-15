#!/usr/bin/env bash
# Instala o actualiza Pulso (Monitor de Red) en AlmaLinux 9 con Podman y
# podman-compose: Nginx (balanceador) -> app1 / app2 -> PostgreSQL + Redis.
#
# Uso, en esta carpeta y con el binario `app` y Dockerfile.backend al lado:
#   sudo bash instalar.sh
# Se puede repetir para actualizar: .env (contraseñas) y monitoreo.env se
# conservan; el certificado solo se rehace si le falta un dominio o IP.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

[[ $EUID -eq 0 ]] || { echo "Ejecuta como root: sudo bash instalar.sh" >&2; exit 1; }
for f in app Dockerfile.backend podman-compose.yml nginx/monitor-red.conf nginx/monitor-red-comun.inc dominios.txt; do
  [[ -s $f ]] || { echo "Falta $f en esta carpeta." >&2; exit 1; }
done
VERSION=${VERSION:-v1.0.0}
RED=monitor-red-net
PUERTA=10.89.50.1   # debe coincidir con podman-compose.yml (red de nginx/monitor-red.conf)
unir() { local IFS=,; echo "$*"; }

echo "== Paquetes, firewall y SELinux"
dnf -y -q install epel-release >/dev/null
dnf -y -q install podman podman-compose openssl >/dev/null
# curl ya viene en AlmaLinux (a veces como curl-minimal, que choca con "curl").
command -v curl >/dev/null || dnf -y -q install curl >/dev/null
firewall-cmd -q --permanent --add-service=http --add-service=https
firewall-cmd -q --reload
# Reinicia al encender el servidor los contenedores con restart: always.
systemctl enable -q --now podman-restart.service

mapfile -t IPS < <(ip -4 -o addr show scope global |
  awk '$2 !~ /^(podman|cni|veth|virbr)/ {split($4, a, "/"); print a[1]}')
mapfile -t REDES < <(ip -4 -o route show scope link proto kernel |
  awk '$3 !~ /^(podman|cni|veth|virbr)/ && $1 ~ /\// {print $1}' | sort -u)
mapfile -t DOMINIOS < <(grep -vE '^[[:space:]]*(#|$)' dominios.txt | tr -d ' \t\r')
((${#IPS[@]})) || { echo "No se encontraron IPv4 en el servidor." >&2; exit 1; }
((${#DOMINIOS[@]})) || { echo "dominios.txt no tiene dominios." >&2; exit 1; }

echo "== Variables de entorno (.env)"
umask 077
if [[ ! -s .env ]]; then
  PG=$(openssl rand -hex 24); RD=$(openssl rand -hex 24)
  cat > .env <<ENV
VERSION=$VERSION
POSTGRES_PASSWORD=$PG
REDIS_PASSWORD=$RD
PORT=8080
DATABASE_URL=postgres://monitor_red:$PG@monitor-red-postgres:5432/monitor_red?sslmode=disable
REDIS_URL=redis://:$RD@monitor-red-redis:6379/0
SESSION_COOKIE_SECURE=true
SESSION_TTL=8h
RESTCONF_ENCRYPTION_KEY=$(openssl rand -base64 32)
CORS_ALLOW_ORIGINS=
ENV
fi
ORIGENES=()
for d in "${DOMINIOS[@]}"; do ORIGENES+=("https://$d"); done
for ip in "${IPS[@]}"; do ORIGENES+=("https://$ip"); done
sed -i "s#^CORS_ALLOW_ORIGINS=.*#CORS_ALLOW_ORIGINS=$(unir "${ORIGENES[@]}")#; s#^VERSION=.*#VERSION=$VERSION#" .env

# WhatsApp (docs/WHATSAPP.md). Un .env de una versión anterior recibe las
# variables que le falten; las que ya tiene no se tocan.
[[ -z $(tail -c1 .env) ]] || echo >> .env
for par in WHATSAPP_PROVEEDOR=log WHATSAPP_TOKEN= WHATSAPP_PHONE_NUMBER_ID= WHATSAPP_PLANTILLA= \
  WHATSAPP_IDIOMA=es_MX WHATSAPP_API_VERSION= WHATSAPP_RETENCION_DIAS=90; do
  grep -q "^${par%%=*}=" .env || printf '%s\n' "$par" >> .env
done
leer_env() { sed -n "s/^$1=//p" .env | tail -n 1; }
# Solo con comandos internos de bash: el token no aparece en la lista de procesos.
guardar_env() {
  local linea
  while IFS= read -r linea; do
    if [[ $linea == "$1="* ]]; then linea="$1=$2"; fi
    printf '%s\n' "$linea"
  done < .env > .env.nuevo
  mv -f .env.nuevo .env
}
# Pregunta solo en una terminal y si faltan credenciales; Enter las deja vacías.
if [[ -t 0 && ( -z $(leer_env WHATSAPP_TOKEN) || -z $(leer_env WHATSAPP_PHONE_NUMBER_ID) ) ]]; then
  read -rp "¿Conectar WhatsApp con Meta ahora? Se puede hacer después. [s/N]: " respuesta
  if [[ $respuesta == [sS]* ]]; then
    read -rp "  Phone Number ID (solo números): " wa_id
    read -rp "  Nombre de la plantilla aprobada: " wa_plantilla
    read -rp "  Idioma de la plantilla [es_MX]: " wa_idioma
    read -rsp "  Token de acceso (no se ve al escribir): " wa_token; echo
    wa_idioma=${wa_idioma:-es_MX}
    if [[ $wa_id =~ ^[0-9]{5,}$ && $wa_plantilla =~ ^[a-z0-9_]+$ &&
      $wa_idioma =~ ^[a-z]{2,3}(_[A-Za-z]{2,4})?$ && $wa_token =~ ^[A-Za-z0-9._|-]{20,}$ ]]; then
      guardar_env WHATSAPP_PHONE_NUMBER_ID "$wa_id"
      guardar_env WHATSAPP_PLANTILLA "$wa_plantilla"
      guardar_env WHATSAPP_IDIOMA "$wa_idioma"
      guardar_env WHATSAPP_TOKEN "$wa_token"
      guardar_env WHATSAPP_PROVEEDOR meta
    else
      echo "  Algún dato no tiene el formato esperado: no se guardó nada. Vuelve a" >&2
      echo "  ejecutar instalar.sh o edita .env (docs/WHATSAPP.md)." >&2
    fi
    unset wa_id wa_plantilla wa_idioma wa_token
  fi
fi

if [[ ! -s monitoreo.env ]]; then
  DENEGADAS=(); for ip in "${IPS[@]}"; do DENEGADAS+=("$ip/32"); done
  cat > monitoreo.env <<ENV
# Solo app1 corre el colector (app2 lo tiene apagado en podman-compose.yml).
MONITOR_ENABLED=true
MONITOR_ALLOWED_CIDRS=$(unir "${REDES[@]}")
MONITOR_DENIED_CIDRS=$(unir "${DENEGADAS[@]}")
MONITOR_RESTCONF_PORTS=443
MONITOR_DEVICE_IDS=$(seq -s, 1 50)
MONITOR_INTERVAL=30s
MONITOR_TIMEOUT=5s
MONITOR_CONCURRENCY=2
MONITOR_ALERT_FAILURE_THRESHOLD=3
ENV
fi

echo "== Certificado autofirmado (dominios + IP)"
install -d -m 755 certs
SAN=(); for d in "${DOMINIOS[@]}"; do SAN+=("DNS:$d"); done
for ip in "${IPS[@]}"; do SAN+=("IP:$ip"); done
rehacer=false
if [[ -s certs/monitor-red.crt && -s certs/monitor-red.key ]]; then
  ACTUAL=$(openssl x509 -in certs/monitor-red.crt -noout -ext subjectAltName 2>/dev/null)
  for s in "${SAN[@]}"; do grep -qF "${s/IP:/IP Address:}" <<<"$ACTUAL" || rehacer=true; done
else
  rehacer=true
fi
if $rehacer; then
  openssl req -x509 -newkey rsa:2048 -nodes -sha256 -days 825 \
    -subj "/O=Pulso/CN=${DOMINIOS[0]}" \
    -addext "subjectAltName=$(unir "${SAN[@]}")" \
    -keyout certs/monitor-red.key -out certs/monitor-red.crt 2>/dev/null
fi
chmod 644 certs/monitor-red.crt; chmod 600 certs/monitor-red.key
umask 022

echo "== Imagen localhost/monitor-red:$VERSION"
chmod 755 app
podman build -q -f Dockerfile.backend -t "localhost/monitor-red:$VERSION" . >/dev/null

# Una red creada por una versión anterior de este archivo tendría otra puerta
# de enlace y Nginx no encontraría a las apps: se recrea (los datos se conservan).
if podman network exists "$RED" &&
  [[ $(podman network inspect "$RED" --format '{{range .Subnets}}{{.Gateway}}{{end}}') != "$PUERTA" ]]; then
  echo "== Recreando la red $RED"
  podman-compose down >/dev/null 2>&1 || true
  podman network rm -f "$RED" >/dev/null
fi

echo "== Base de datos y Redis"
# --no-recreate: si ya existen, no los toca (ni a sus datos).
podman-compose up -d --no-recreate postgres redis >/dev/null
for _ in $(seq 60); do
  podman exec monitor-red-postgres pg_isready -q -h 127.0.0.1 -U monitor_red -d monitor_red && break
  sleep 2
done

echo "== Migraciones"
podman run --rm --network "$RED" --env-file .env "localhost/monitor-red:$VERSION" migrate

# Túnel rápido de Cloudflare: solo si este servidor ya lo tiene (deploy/almalinux).
# Cada vez que arranca, guarda su dirección para el comando pulso-url.
if [[ -s tunel-url.sh ]] && systemctl cat cloudflared-pulso.service >/dev/null 2>&1; then
  echo "== Túnel de Cloudflare"
  install -m 755 tunel-url.sh /usr/local/sbin/monitor-red-tunel-url
  install -d -m 755 /etc/systemd/system/cloudflared-pulso.service.d
  printf '[Service]\nExecStartPost=\nExecStartPost=-+/usr/local/sbin/monitor-red-tunel-url\n' \
    > /etc/systemd/system/cloudflared-pulso.service.d/monitor-red.conf
  systemctl daemon-reload
  rm -f tunel.env   # de una versión anterior de este script
  if systemctl is-active -q cloudflared-pulso.service; then
    /usr/local/sbin/monitor-red-tunel-url || true
  fi
fi

echo "== app1, app2 y Nginx"
# Solo se recrean estos tres, con la imagen nueva; PostgreSQL y Redis siguen igual.
podman rm -f --ignore monitor-red-nginx >/dev/null
podman rm -f --ignore app1 app2 >/dev/null
podman-compose up -d --no-recreate --no-deps app1 app2 nginx >/dev/null
listo=false
for _ in $(seq 60); do
  if podman healthcheck run app1 >/dev/null 2>&1 && podman healthcheck run app2 >/dev/null 2>&1 &&
    curl -fsSk -o /dev/null "https://127.0.0.1/readyz"; then
    listo=true; break
  fi
  sleep 2
done
$listo || { echo "No respondió; revisa: podman logs app1 / podman logs monitor-red-nginx" >&2; exit 1; }

podman ps --format '{{.Names}}\t{{.Status}}'
echo
echo "Listo en: $(unir "${ORIGENES[@]}")"
if [[ $(leer_env WHATSAPP_PROVEEDOR) == meta ]]; then
  echo "WhatsApp: conectado con Meta. Pruébalo en Mi perfil → Enviar mensaje de prueba."
else
  echo "WhatsApp: sin conectar; los mensajes solo quedan en el log (docs/WHATSAPP.md)."
fi
echo "Instalación nueva: crea el administrador con  sudo bash crear-admin.sh"

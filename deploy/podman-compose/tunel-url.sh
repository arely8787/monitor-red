#!/usr/bin/env bash
# Solo para un servidor que ya tiene el túnel rápido de Cloudflare
# (cloudflared-pulso.service, ver deploy/almalinux). instalar.sh lo instala
# como /usr/local/sbin/monitor-red-tunel-url y lo engancha al túnel.
#
# Guarda la dirección pública del túnel (cambia cada vez que el túnel arranca)
# en /etc/pulso-url-publica, que muestra el comando pulso-url. No toca los
# contenedores: Nginx acepta el origen del túnel (ver nginx/monitor-red.conf).
set -euo pipefail

url=""
for _ in $(seq 60); do
  host=$(curl -fsS --max-time 2 http://127.0.0.1:20241/quicktunnel 2>/dev/null |
    sed -n 's/.*"hostname":"\([^"]*\)".*/\1/p' || true)
  if [[ -n $host ]]; then url="https://$host"; break; fi
  sleep 1
done
[[ -n $url ]] || { echo "El túnel no entregó una dirección pública." >&2; exit 1; }

printf '%s\n' "$url" > /etc/pulso-url-publica.tmp
chmod 644 /etc/pulso-url-publica.tmp
mv -f /etc/pulso-url-publica.tmp /etc/pulso-url-publica
echo "monitor-red en internet: $url"

#!/usr/bin/env bash
# Lee la dirección pública del túnel rápido de Cloudflare, la guarda en
# /etc/pulso-url-publica (comando pulso-url) y la agrega a los orígenes
# permitidos de monitor-red. La dirección cambia cada vez que el túnel se reinicia.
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

base=$(sed -n 's/^CORS_ALLOW_ORIGINS=//p' /etc/pulso/pulso.env)
nuevo="CORS_ALLOW_ORIGINS=${base:+$base,}$url"
if [[ "$(cat /etc/pulso/tunel.env 2>/dev/null)" != "$nuevo" ]]; then
  (umask 077; printf '%s\n' "$nuevo" > /etc/pulso/tunel.env)
  systemctl restart --no-block pulso.service
fi
echo "monitor-red en internet: $url"

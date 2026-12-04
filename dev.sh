#!/usr/bin/env bash
set -euo pipefail

project_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$project_dir"
project_name="$(basename "$project_dir")"

container_id_for_service() {
  podman ps -aq \
    --filter "label=io.podman.compose.project=$project_name" \
    --filter "label=io.podman.compose.service=$1" \
    | head -n 1
}

if [[ ! -f backend/.env ]]; then
  cp backend/.env.example backend/.env
fi

set -a
source backend/.env
set +a
: "${POSTGRES_PASSWORD:?Define POSTGRES_PASSWORD en backend/.env}"
: "${DATABASE_URL:?Define DATABASE_URL en backend/.env}"

podman-compose up -d postgres

container_id="$(container_id_for_service postgres)"
if [[ -z "$container_id" ]]; then
  echo "No se encontró el contenedor de PostgreSQL." >&2
  exit 1
fi

deadline=$((SECONDS + 60))
until podman inspect --format '{{.State.Health.Status}}' "$container_id" 2>/dev/null | grep -qx healthy; do
  status="$(podman inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$container_id" 2>/dev/null || true)"
  if [[ "$status" == "exited" || "$status" == "dead" || "$SECONDS" -ge "$deadline" ]]; then
    podman-compose logs --no-color postgres >&2
    exit 1
  fi
  sleep 1
done

./build.sh --backend-only
podman-compose up -d --build backend

backend_id="$(container_id_for_service backend)"
if [[ -z "$backend_id" ]]; then
  echo "No se encontró el contenedor del backend." >&2
  exit 1
fi

deadline=$((SECONDS + 60))
until podman inspect --format '{{.State.Health.Status}}' "$backend_id" 2>/dev/null | grep -qx healthy; do
  status="$(podman inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$backend_id" 2>/dev/null || true)"
  if [[ "$status" == "exited" || "$status" == "dead" ]]; then
    podman-compose logs --no-color backend >&2
    exit 1
  fi
  if [[ "$SECONDS" -ge "$deadline" ]]; then
    podman-compose logs --no-color backend >&2
    exit 1
  fi
  sleep 1
done

echo "Backend conectado a PostgreSQL. Las migraciones se ejecutan por separado."
echo "Puerto publicado para desarrollo: http://127.0.0.1:${BACKEND_HOST_PORT:-8081}"

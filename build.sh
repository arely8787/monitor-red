#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")"

tags=()
if [[ $# -eq 0 ]]; then
  (
    cd frontend
    node .yarn/releases/yarn-4.14.1.cjs install --immutable
    node .yarn/releases/yarn-4.14.1.cjs build
  )
  test -s internal/web/dist/index.html
  tags=(-tags pulso_web)
elif [[ $# -ne 1 || "$1" != --backend-only ]]; then
  echo "Uso: $0 [--backend-only]" >&2
  exit 2
fi

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath "${tags[@]}" -o app ./backend/cmd
echo "Compilado en ./app"

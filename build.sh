#!/bin/bash
set -euo pipefail

if [ ! -f backend/cmd/main.go ]; then
  echo "Error: no existe backend/cmd/main.go" >&2
  echo "El backend todavia no tiene codigo fuente." >&2
  exit 1
fi

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./backend/cmd
echo "Compilado en ./app"
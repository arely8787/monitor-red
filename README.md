# monitor-red

Monitoreo de red: panel web para visualizar dispositivos, alertas, tickets y reportes.

## Stack

| Parte | Tecnologia |
|-------|-----------|
| Backend | Go 1.27, [Fiber v3](https://gofiber.io) |
| Frontend | Vue 3, TypeScript, [Vite](https://vite.dev), [Vuetify](https://vuetifyjs.com) |
| Graficos | ECharts (via `vue-echarts`) |
| Paquetes | yarn 4 (Berry) |

## Estructura

```
monitor-red/
├── backend/
│   ├── cmd/              punto de entrada del servidor
│   └── internal/         configuración, HTTP, dispositivos, almacenamiento y migraciones
├── docker-compose.yml    servicios de desarrollo con Podman Compose
├── frontend/             SPA de Vue 3 + Vuetify
│   ├── src/
│   │   ├── pages/        paginas (Dashboard, Dispositivos, Alertas, ...)
│   │   ├── components/   componentes reutilizables
│   │   ├── plugins/      configuracion de Vuetify, i18n
│   │   └── styles/       estilos globales y tema
│   ├── public/           archivos estaticos
│   └── .yarn/releases/   binario de yarn 4 (requerido por .yarnrc.yml)
├── internal/web/dist/    build del frontend (generado, no se versiona)
├── build.sh              compila el backend a ./app
└── go.mod                modulo Go (raiz)
```

## Requisitos

- Go >= 1.27
- Node.js >= 22
- yarn 4 (ya incluido en `frontend/.yarn/releases/`, no hace falta instalarlo global)

## Puesta en marcha

### Frontend

```bash
cd frontend
yarn install
yarn dev          # servidor de desarrollo en http://localhost:3000
```

Otros comandos:

```bash
yarn build        # type-check + build a ../internal/web/dist
yarn build-only   # solo el build
yarn type-check   # vue-tsc
yarn lint         # eslint
yarn lint:fix
```

### Backend con Podman

La primera fase implementa el inventario de dispositivos. Usa Podman rootless,
`podman-compose` y PostgreSQL para desarrollo. El archivo conserva el nombre
`docker-compose.yml` por compatibilidad con Compose, pero se opera con Podman.

La forma recomendada, compatible con fish, compila el backend, levanta los
servicios, espera sus healthchecks y aplica migraciones automáticamente:

```fish
./dev.sh
podman-compose ps
curl -i http://127.0.0.1:8081/healthz
```

`dev.sh` crea `backend/.env` desde el ejemplo si no existe. Para ejecutar el
backend fuera de Podman, fish no usa `source` de sintaxis Bash; exporta las
variables así:

```fish
cp backend/.env.example backend/.env
set -gx PORT 8080
set -gx DATABASE_URL 'postgres://monitor_red:monitor_red@127.0.0.1:5433/monitor_red?sslmode=disable'
set -gx CORS_ALLOW_ORIGINS 'http://localhost:5173,http://localhost:3000'
```

Los servicios de Podman usan imágenes con registro completo desde el mirror y
crean un volumen propio llamado `monitor-red_postgres_data`; no usan ni borran
volúmenes Docker. PostgreSQL 18 monta dicho volumen en `/var/lib/postgresql`.
SELinux no está activo en el host actual, por lo que no se usa el sufijo `:Z`.

El backend publicado por Podman escucha en `http://127.0.0.1:8081`, expone
`GET /healthz` y el CRUD de `/api/dispositivos`. Internamente escucha en 8080.
El origen CORS permitido incluye `http://localhost:5173` y
`http://localhost:3000`.

### Frontend real desde fish

Con el backend saludable, inicia Vite sin mocks:

```fish
cd frontend
set -gx VITE_API_URL /api
set -gx VITE_USE_MOCK false
set -gx VITE_API_PROXY_TARGET http://127.0.0.1:8081
yarn dev
```

El proxy de Vite dirige `/api` al backend Podman en 8081. Vite usa el puerto
3000 en este repositorio.

Podman publica PostgreSQL en `127.0.0.1:5433` para evitar chocar con una
instalación local habitual en 5432. Si 8081 está ocupado, cambia
`BACKEND_HOST_PORT` en `backend/.env` (por ejemplo, a 8082) y usa el mismo
valor en `VITE_API_PROXY_TARGET`.

### Probar el alta con curl

Con Podman saludable:

```fish
curl -i http://127.0.0.1:8081/healthz

curl -i -X POST http://127.0.0.1:8081/api/dispositivos \
  -H 'Content-Type: application/json' \
  --data '{
    "nombre":"Core-Router-01",
    "ip":"10.0.0.1",
    "tipo":"router",
    "ubicacion":"Sala de servidores",
    "metodo":"snmp",
    "descripcion":"Router principal",
    "comunidadSnmp":"no-se-persistira"
  }'

curl -i http://127.0.0.1:8081/api/dispositivos
curl -i http://127.0.0.1:8081/api/dispositivos/1
```

`comunidadSnmp` se acepta para mantener compatibilidad con el formulario, pero
no se guarda ni se devuelve. Se añadirá únicamente cuando exista cifrado y una
gestión de secretos.

### Pruebas del backend

```bash
go test ./...
go build ./backend/cmd
```

## Configuracion de git

Los hooks y el `.env` no se versionan. Si necesitas variables de entorno,
copia un ejemplo y renombralo:

```bash
cp .env.example .env
```

## Convenciones

- Frontend en TypeScript salvo que se indique lo contrario
- Usa `yarn` para correr comandos del frontend
- `.env` nunca se sube al repositorio

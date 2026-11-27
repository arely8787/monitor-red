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
│   └── cmd/              punto de entrada del servidor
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

### Backend

Prepara una instancia PostgreSQL de desarrollo separada de la recuperación.
Copia `backend/.env.example` a `backend/.env` y completa
`POSTGRES_PASSWORD` y `DATABASE_URL` para el servicio local `postgres`.
Si la contraseña contiene caracteres reservados, codifícala para el componente
de contraseña de la URL. Conserva el archivo fuera de Git.

Desde la raíz del repositorio, en una base nueva ejecuta la migración explícita
antes del primer arranque HTTP.

```bash
./build.sh
podman-compose --env-file backend/.env up -d postgres
# Espera a que PostgreSQL esté saludable.
podman-compose --env-file backend/.env build backend
podman-compose --env-file backend/.env run --rm --no-deps backend migrate
podman-compose --env-file backend/.env up -d backend
```

El servidor ya puede iniciarse con `./dev.sh` después de preparar el esquema.
La API se publica por defecto en `127.0.0.1:8081`. PostgreSQL y Redis permanecen
en la red de Compose sin puertos publicados. `GET /healthz` comprueba el
proceso y `GET /readyz` comprueba la conexión PostgreSQL. Readiness no verifica
la versión del esquema.

Para preparar Redis en desarrollo, usa
`podman-compose --env-file backend/.env --profile sessions up -d redis`
y reserva `REDIS_URL=redis://redis:6379/0` para ese entorno aislado.
El backend lee esa variable y todavía no se conecta a Redis.
En producción configura ACL y gestión de secretos antes de usarlo para sesiones.

Consulta [Migraciones PostgreSQL](docs/POSTGRES_MIGRATIONS.md) y el
[contrato de la API](docs/API_CONTRACT.md).

## Configuracion de git

Los hooks y el `.env` no se versionan. Si necesitas variables de entorno,
copia un ejemplo y renombralo:

```bash
cp backend/.env.example backend/.env
```

## Convenciones

- Frontend en TypeScript salvo que se indique lo contrario
- Usa `yarn` para correr comandos del frontend
- `.env` nunca se sube al repositorio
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

```bash
./build.sh        # compila a ./app
./app             # ejecuta el servidor
```

> **Nota:** el backend todavia no tiene codigo fuente. `backend/cmd/` esta
> vacio y `build.sh` avisa si se intenta compilar sin el. Agrega
> `backend/cmd/main.go` para empezar.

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
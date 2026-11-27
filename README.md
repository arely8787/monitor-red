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
podman-compose --env-file backend/.env up -d postgres redis
# Espera a que PostgreSQL y Redis estén saludables.
podman-compose --env-file backend/.env build backend
podman-compose --env-file backend/.env run --rm --no-deps backend migrate
podman-compose --env-file backend/.env up -d backend
```

El servidor ya puede iniciarse con `./dev.sh` después de preparar el esquema.
La API se publica por defecto en `127.0.0.1:8081`. PostgreSQL y Redis permanecen
en la red de Compose sin puertos publicados. `GET /healthz` comprueba el
proceso y `GET /readyz` comprueba PostgreSQL y Redis. Readiness comprueba
conectividad. La versión del esquema se comprueba con la migración explícita.

Redis usa `REDIS_URL=redis://redis:6379/0` por defecto en Compose.
`SESSION_TTL` admite entre `1s` y `168h`, con valor predeterminado `8h`.
Para desarrollo HTTP local usa `SESSION_COOKIE_SECURE=false` y navega a
Pulso y a la API con el mismo hostname, por ejemplo `localhost`. En producción
usa HTTPS, `SESSION_COOKIE_SECURE=true`, una lista exacta de orígenes y Redis
privado con ACL y TLS cuando cruce una red. El servidor HTTP requiere Redis.
Los comandos de migración y bootstrap solo requieren PostgreSQL.
El límite de login usa la IP de la conexión. Si hay un proxy inverso, sus
peticiones pueden compartir el mismo límite. Configura un control de tráfico
en el proxy y revisa la identificación de clientes antes de exponer el login.

### Primer administrador

Después de migrar, suministra `BOOTSTRAP_ADMIN_EMAIL`,
`BOOTSTRAP_ADMIN_NAME` y `BOOTSTRAP_ADMIN_PASSWORD` al proceso temporal desde
un gestor de secretos o el entorno de tu sesión. Evita escribir el valor de la
contraseña en el historial de la consola, `.env.example` o archivos versionados.

```bash
podman-compose --env-file backend/.env run --rm --no-deps \
  -e BOOTSTRAP_ADMIN_EMAIL -e BOOTSTRAP_ADMIN_NAME -e BOOTSTRAP_ADMIN_PASSWORD \
  backend bootstrap-admin
unset BOOTSTRAP_ADMIN_PASSWORD
```

El comando rechaza la operación si ya existe un administrador. El login
admite hashes bcrypt válidos con costo de 4 a 14. Si la base
recuperada contiene administradores con hashes de otro formato, hay que
acordar un procedimiento de recuperación autorizado antes de habilitar el login.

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
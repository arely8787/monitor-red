# 00 · Arranque para la nueva sesión de Claude Code

> **Lee esto primero.** Después lee `01_ESTADO_ACTUAL.md` y `02_PLAN_RESTANTE.md`, en ese orden.
> Corte de este documento: **2 de diciembre de 2026**, commit `6cd1409` en `main`, `master`,
> `recuperacion-backend` e `integracion-frontend`.

## Qué es este proyecto

**monitor-red** es un sistema de monitoreo de red con dos partes:

- **Backend** en Go 1.27 + Fiber v3, PostgreSQL 18 y Redis 8. Hace autenticación por
  sesión, inventario de dispositivos, sondeo de disponibilidad (ICMP y RESTCONF), alertas
  automáticas y tickets. Lo construyó **Arely** (`arely8787`).
- **Frontend de monitor-red** en Vue 3 + Vuetify 4 + TypeScript + Vite, con un diseño propio,
  premium y mobile‑first. Lo construyó **Ian** (`IAN VILLAGRÁN`), que trabajó en el rol que el
  contrato llama "Romina" (integración del frontend).

Repositorio: `https://github.com/arely8787/monitor-red` (privado).

## Qué te toca a ti

Terminar la integración para que la app quede completa y sin datos simulados:

1. **Frontend F5–F9** (alertas, tickets, retirar mocks, notificaciones/reportes, pruebas). Detalle
   y criterios de aceptación en `02_PLAN_RESTANTE.md`.
2. **Integrar lo que Arely publique** del backend (fases B1–B6) en cuanto aparezca en el remoto.
3. Mantener el diseño de monitor-red intacto y la honestidad de datos (reglas abajo).

## Reglas no negociables

1. **No inventes datos.** Si la API no da algo (tráfico, CPU, enlaces de topología, latencia,
   tendencias), la UI lo dice ("aún no se mide", "sin medición") en lugar de dibujar ceros o
   números falsos. Un `null` de disponibilidad es **indeterminado**, nunca caída ni cero.
2. **No inventes endpoints.** La fuente de verdad es `docs/API_CONTRACT.md`. Si falta algo,
   registra un bloqueo con: ruta, respuesta observada, respuesta necesaria y motivo.
3. **Frontend solo en `frontend/`.** El backend, las migraciones y `docs/API_CONTRACT.md` son de
   Arely. Si necesitas un cambio ahí, pídelo, salvo que Ian te diga explícitamente lo contrario.
4. **Git seguro:** nada de `push --force`, `reset --hard` sobre ramas publicadas ni rebase de
   ramas compartidas. Commits pequeños por fase con los mensajes acordados en `02_PLAN_RESTANTE.md`.
   Cada commit termina con la línea `Co-Authored-By` que indique tu sesión.
5. **Nunca subas secretos:** `backend/.env`, `backend/.env.*` (salvo `.env.example`), cookies,
   claves, contraseñas, volcados SQL ni binarios (`/app`). El `.gitignore` ya los cubre.
6. **Mantén el diseño de monitor-red:** usa los tokens y piezas existentes (`src/styles/pulso.scss`,
   `RollingNumber`, `TrendChart`, `SegmentedControl`, `TabBar`, `lib/swal.ts`, clases
   `.state`, `.skeleton`, `.note`, `.pill`). Radio único de 4 px, paleta cálida, coral solo para
   acciones. Revisa siempre a 375 px de ancho (mobile‑first) y en escritorio.
7. **Lint:** el proyecto ya tenía miles de fallos de lint previos. No reformatees todo. Corre
   `eslint --fix` **solo en los archivos que crees o reescribas**, y deja limpios esos.
8. **Español mexicano** en la UI, en los commits y en la documentación.

## Arranque rápido (paso a paso)

### 1. Traer el código

```bash
git clone https://github.com/arely8787/monitor-red.git
cd monitor-red
git fetch origin
git switch integracion-frontend        # la rama de trabajo del frontend
git status -sb
git log --oneline -5                   # debe incluir 6cd1409 o algo más nuevo
```

Antes de trabajar, revisa si Arely publicó algo nuevo (ver "Sincronización" en
`01_ESTADO_ACTUAL.md`).

### 2. Frontend

`yarn` puede no estar en el PATH; el binario viene en el repo:

```bash
cd frontend
node .yarn/releases/yarn-4.14.1.cjs install
node .yarn/releases/yarn-4.14.1.cjs dev          # http://localhost:3000 (o 3001 si está ocupado)
node .yarn/releases/yarn-4.14.1.cjs type-check
node .yarn/releases/yarn-4.14.1.cjs build-only
```

O instala yarn una vez con `corepack enable`. El servidor de Vite hace proxy de `/api`,
`/readyz` y `/healthz` a `http://127.0.0.1:8081`, y `VITE_API_PROXY` lo cambia.

### 3. Backend local (necesario para probar)

Necesitas Docker o Podman con Compose. **No hace falta Go instalado**: el binario se compila
dentro de un contenedor de Go.

```bash
# desde la raíz del repo
cp backend/.env.example backend/.env
```

En `backend/.env` completa estos valores con valores **generados** y locales:

- `POSTGRES_PASSWORD`: aleatoria, sin caracteres reservados de URL.
- `DATABASE_URL=postgres://monitor_red:<la misma contraseña>@postgres:5432/monitor_red?sslmode=disable`
- `RESTCONF_ENCRYPTION_KEY`: 32 bytes aleatorios en Base64.
- `CORS_ALLOW_ORIGINS`: debe incluir el origen exacto del Vite (por ejemplo
  `http://localhost:3000,http://localhost:3001`).

Un ejemplo para generarlos con Node, sin imprimirlos:

```bash
node -e 'const c=require("crypto");console.log("POSTGRES_PASSWORD="+c.randomBytes(24).toString("hex"));console.log("RESTCONF_ENCRYPTION_KEY="+c.randomBytes(32).toString("base64"))' >> /tmp/valores.txt
```

Después:

```bash
# Compilar el binario Linux sin Go local
docker run --rm -v "$PWD:/src" -v monitor-red-gomod:/go/pkg/mod -w /src \
  -e CGO_ENABLED=0 -e GOOS=linux -e GOARCH=amd64 \
  mirror.gcr.io/library/golang:1.27 go build -o app ./backend/cmd
# En Git Bash de Windows antepón MSYS_NO_PATHCONV=1 y usa "$(pwd -W)" en lugar de "$PWD".

docker compose --env-file backend/.env up -d postgres redis
docker compose --env-file backend/.env build backend
docker compose --env-file backend/.env run --rm --no-deps backend migrate
# Primer administrador (pasa las variables desde el entorno, nunca en archivos versionados):
BOOTSTRAP_ADMIN_EMAIL=admin@pulso.test BOOTSTRAP_ADMIN_NAME="Admin de prueba" \
BOOTSTRAP_ADMIN_PASSWORD='<genera una de 12+ caracteres>' \
docker compose --env-file backend/.env run --rm --no-deps \
  -e BOOTSTRAP_ADMIN_EMAIL -e BOOTSTRAP_ADMIN_NAME -e BOOTSTRAP_ADMIN_PASSWORD backend bootstrap-admin
docker compose --env-file backend/.env up -d backend
curl -s http://127.0.0.1:8081/readyz     # {"status":"ok"}
```

Guarda las credenciales de prueba en un archivo local ignorado, por ejemplo
`backend/.env.dev-usuarios` (el patrón `.env.*` ya está en `.gitignore`), y crea un lector desde
Administración o con `POST /api/usuarios`.

Para tener **muestras reales** del sondeo en local, sigue la receta de "Datos reales en local" en
`02_PLAN_RESTANTE.md` (monitoreo activado más un contenedor que puedes apagar para provocar una
caída real con alerta y ticket).

## Cómo trabajar cada fase

1. Lee la sección de la fase en `02_PLAN_RESTANTE.md` y la parte correspondiente de
   `docs/API_CONTRACT.md`.
2. Implementa reutilizando `src/api/*` y los patrones de las fases ya hechas (`Dispositivos.vue`,
   `DispositivoDetalle.vue`, `Administracion.vue`, `useTablero.ts` son la referencia).
3. Verifica en el navegador contra el backend local, con **admin y lector**, a **375 px y en
   escritorio**, y prueba también el error (backend detenido) y el vacío.
4. Corre `type-check`, `build-only` y `eslint --fix` sobre tus archivos.
5. Haz un commit pequeño con el mensaje acordado y súbelo a `integracion-frontend`.
6. Escribe el **mensaje de handoff** (plantilla al final de `02_PLAN_RESTANTE.md`) para que Ian
   se lo pase a Arely.

## Prompt sugerido para iniciar la sesión

> Trabaja en el repo `monitor-red`. Lee `docs/handoff/00_ARRANQUE.md`,
> `docs/handoff/01_ESTADO_ACTUAL.md`, `docs/handoff/02_PLAN_RESTANTE.md` y `docs/API_CONTRACT.md`.
> Verifica rama y hash, sincroniza con `origin`, levanta backend y frontend locales y confirma
> que F1–F4 funcionan. Luego presenta un plan breve y empieza F5. Respeta las reglas del arranque.

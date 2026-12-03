# Tareas de backend para Claude Code · monitor-red

Corte: 3 de diciembre de 2026. Frontend terminado en `integracion-frontend`.
Pensado para EndeavourOS (Arch Linux) con Claude Code.

---

## Parte A · Para Arely (cómo usar este archivo)

Un paso a la vez.

1. Guarda este archivo en la carpeta `docs/handoff/` de tu repo `monitor-red`.
2. Abre una terminal en tu carpeta de `monitor-red`.
3. Escribe `claude` y presiona Enter.
4. Escríbele a Claude: `Lee docs/handoff/03_TAREAS_BACKEND_CLAUDE.md y haz solo la Tarea 0.`
5. Cuando Claude te pida permiso para correr un comando, léelo y acepta si tiene que ver con la tarea.
6. Lee el resumen que te da Claude al terminar.
7. Escribe `/clear` para empezar limpio.
8. Escríbele: `Lee docs/handoff/03_TAREAS_BACKEND_CLAUDE.md y haz solo la Tarea 1.`
9. Repite los pasos 7 y 8 con el número siguiente.
10. Después de la Tarea 7, avísale a Ian.
11. En las tareas grandes (8 a 14), Claude primero te propone cómo quedará: léelo y dile "sí" o qué cambiar.
12. Avísale a Ian después de cada tarea grande.

Dos cosas **no** son para Claude, son pláticas con Ian:

- ¿Se archiva la rama `correcciones-frontend`? (Responde "sí" o "no").
- ¿Quién publica la app en un servidor con HTTPS? (Ver Tarea 15).

---

## Parte B · Para Claude Code

### Equipo de trabajo (EndeavourOS)

- Sistema: EndeavourOS (Arch Linux). Paquetes con `pacman`; usa `sudo` solo si hace falta y avisa antes.
- Si falta Go: `sudo pacman -S --needed go`. Si `go version` es menor que la de `go.mod`, Go descarga la correcta solo (`GOTOOLCHAIN=auto`); no la fuerces de otra forma.
- Contenedores: el proyecto ya funciona con Podman (`dev.sh` usa `podman-compose`). Si falta: `sudo pacman -S --needed podman podman-compose`. No cambies a Docker ni toques la configuración de Podman sin preguntar.
- No hay SELinux en Arch; no agregues `:Z` a los volúmenes.
- No instales nada fuera de `pacman` (ni AUR) sin preguntar.

### Contexto del proyecto

- Backend en Go 1.27 con Fiber v3, PostgreSQL 18 y Redis 8. Código en `backend/`.
- `go.mod` está en la raíz del repo. Punto de entrada: `backend/cmd/main.go`.
- Migraciones goose embebidas en `backend/internal/storage/migrations/` (hoy van de `00001` a `00008`).
- Paquetes: `alerts`, `auth`, `config`, `devices`, `http`, `monitoring`, `storage`, `tickets` en `backend/internal/`.
- El frontend (Vue) vive en `frontend/` y ya consume la API. **No es tuyo.**
- La fuente de verdad de la API es `docs/API_CONTRACT.md`. Léelo completo antes de empezar.
- Rama de trabajo: `recuperacion-backend`.
- Pruebas: `go test ./...` desde la raíz del repo.
- Compilar el binario Linux: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./backend/cmd`.
- Entorno local con Compose: ver `docs/handoff/00_ARRANQUE.md`. Ahí los comandos dicen `docker compose`; con Podman usa `podman-compose` con los mismos argumentos.

### Reglas (obligatorias)

1. No modifiques nada dentro de `frontend/`.
2. Haz solo la tarea que se te pidió. Una tarea = un commit.
3. Mensajes de commit en español, formato `tipo(área): descripción` (por ejemplo `fix(devices): devolver descripcion en GET`).
4. Todo cambio visible de la API se documenta en `docs/API_CONTRACT.md` **en el mismo commit**.
5. Nunca edites una migración existente. Crea la siguiente (`00009_…`, `00010_…`) con `-- +goose Up` y `-- +goose Down`.
6. Respeta las convenciones del contrato: errores `{"message":"…"}` en español; 400/401/403/404/409/429; escrituras con cabecera `X-CSRF-Protection: 1`; roles `admin` y `lector`; listas con cursor `{items,nextCursor}`, `limit` de 1 a 100 (50 por defecto); fechas ISO 8601 UTC; mediciones ausentes como `null`, nunca `0`.
7. Agrega o ajusta pruebas para cada cambio. Corre `go test ./...` y que pase antes de terminar.
8. Nada de `git push --force`, `git reset --hard` ni rebase de ramas compartidas.
9. Nunca versiones secretos: `backend/.env`, `backend/.env.*` (salvo `.env.example`), contraseñas, claves, volcados SQL ni el binario `app`.
10. Si el contrato no deja claro algo, **pregunta** en lugar de suponer.
11. Al terminar cada tarea, entrega un resumen corto: qué cambió, rutas afectadas, cómo probarlo con `curl` y resultado de `go test ./...`.

---

### Tarea 0 · Sincronizar la rama

1. `git switch recuperacion-backend`
2. `git pull --ff-only origin recuperacion-backend`
3. Si el pull falla o hay conflictos, **detente** y reporta el error. No lo resuelvas a ciegas.
4. Corre `go test ./...` y reporta el resultado (es la línea base).

Sin commit.

---

### Tareas 1 a 7 · Ajustes chicos (fase B1)

Son cambios pequeños que el frontend ya espera. Al terminar la Tarea 7, haz `git push origin recuperacion-backend`.

#### Tarea 1 · Devolver `descripcion` en los dispositivos

- **Problema:** `POST` y `PUT /api/dispositivos` guardan `descripcion`, pero `GET /api/dispositivos` y `GET /api/dispositivos/:id` no la devuelven. Como el `PUT` es completo, el frontend no puede reenviarla y editar un equipo la borra.
- **Hacer:** incluir `descripcion` (string, `""` si está vacía) en la respuesta de dispositivos (lista, detalle, alta y edición).
- **Listo cuando:** `GET /api/dispositivos/:id` trae `descripcion` y un `PUT` que la reenvía la conserva. Hay prueba. Contrato actualizado.
- Commit: `fix(devices): devolver descripcion en las respuestas`

#### Tarea 2 · `fabricante` y `modelo` vacíos como `""`

- **Problema:** `backend/internal/storage/devices.go` usa `COALESCE(NULLIF(fabricante, ''), '—')` (y lo mismo con `modelo`), así que los vacíos llegan como `"—"`.
- **Hacer:** devolver `""` cuando estén vacíos. La presentación es trabajo del frontend.
- **Listo cuando:** un equipo sin fabricante ni modelo responde `"fabricante":""` y `"modelo":""`. Prueba y contrato.
- Commit: `fix(devices): devolver cadena vacía en fabricante y modelo`

#### Tarea 3 · `createdAt` en el perfil

- **Contexto:** la tabla `users` ya tiene `created_at`.
- **Hacer:** agregar `createdAt` (ISO 8601 UTC) al perfil que devuelven `POST /api/auth/login`, `GET /api/auth/me`, `GET /api/usuarios`, `GET /api/usuarios/:id`, `POST /api/usuarios` y `PATCH /api/usuarios/:id`.
- **Listo cuando:** el perfil es `{id,email,nombre,rol,activo,createdAt}` en todas esas rutas. Prueba y contrato.
- Commit: `feat(auth): exponer createdAt en el perfil`

#### Tarea 4 · `ticketId` en cada alerta

- **Problema:** para saber el ticket de una alerta, el frontend hace una petición extra por alerta (`GET /api/tickets?alertId=`).
- **Hacer:** agregar `ticketId` (número o `null`) a cada alerta en `GET /api/alertas`, `GET /api/alertas/activas`, `GET /api/alertas/:id` y `PATCH /api/alertas/:id`. Sale de `tickets.alert_id` (es único), por ejemplo con `LEFT JOIN`.
- **Listo cuando:** las alertas con ticket automático traen su `ticketId`; las demás, `null`. Prueba y contrato.
- Commit: `feat(alerts): incluir ticketId en las alertas`

#### Tarea 5 · Saber si una alerta se resolvió sola o a mano

- **Problema:** la alerta no dice si la resolvió el monitoreo o un admin.
- **Hacer:**
  1. Migración nueva (`00009_…`) con una columna nullable en `alerts`, por ejemplo `resolution_source TEXT CHECK (resolution_source IN ('automatica','manual'))`.
  2. Guardar `automatica` cuando el monitoreo resuelve y `manual` en `PATCH /api/alertas/:id`.
  3. Exponerlo como `resolucion` (`"automatica" | "manual" | null`). Las alertas abiertas y las históricas quedan en `null`.
- **Listo cuando:** una resolución manual responde `"resolucion":"manual"` y una automática `"automatica"`. Repetir el `PATCH` conserva el valor y la fecha. Prueba, migración con Down y contrato.
- Commit: `feat(alerts): registrar cómo se resolvió cada alerta`

#### Tarea 6 · Mensaje del 403 en español

- **Problema:** `adminOnly` en `backend/internal/http/auth.go` devuelve `fiber.ErrForbidden`, que responde `{"message":"Forbidden"}`.
- **Hacer:** responder 403 con `{"message":"Solo un administrador puede hacer esto."}`. Revisa que no queden otros mensajes de error en inglés hacia el cliente.
- **Listo cuando:** un `PATCH /api/alertas/:id` con sesión de lector responde 403 con el mensaje en español. Prueba.
- Commit: `fix(http): mensajes de permiso en español`

#### Tarea 7 · Cerrar B1

1. Revisa que `docs/API_CONTRACT.md` refleje las Tareas 1 a 6.
2. Corre `go test ./...`.
3. `git push origin recuperacion-backend`.
4. Entrega un resumen de B1 para que Arely se lo pase a Ian.

---

### Tareas 8 a 14 · Lo grande (fases B2 a B6)

Para cada tarea, en este orden:

1. **Primero propón** el formato exacto (rutas, parámetros, respuesta y errores) en `docs/API_CONTRACT.md` y muéstralo. Espera el visto bueno antes de programar.
2. Implementa con migración, pruebas y permisos.
3. Mueve la ruta de "Endpoints previstos" a una sección de implementados.
4. Corre `go test ./...`, haz commit y `git push origin recuperacion-backend`.

#### Tarea 8 · `GET /api/dashboard` (B2)

- Admin y lector. Parámetro `periodo=dia|semana|mes`.
- Debe traer: totales de equipos por estado (`online`, `warning`, `offline`, `desconocido`), número de alertas abiertas y una serie de disponibilidad agregada (`[{t, valor, muestras}]`), donde `valor` es el porcentaje de muestras con `available=true` sobre las que tienen `available` no nulo; `null` si no hubo mediciones en ese intervalo.
- Las muestras indeterminadas (`available=null`) no cuentan ni como disponibles ni como caídas.
- Commit: `feat(dashboard): resumen agregado en una llamada`

#### Tarea 9 · CPU, RAM e interfaces (B3)

- La tabla `metric_samples` ya tiene `cpu_percent`, `memory_percent` e `interfaces` (JSONB), pero el colector los deja vacíos.
- Para equipos `restconf` (Cisco IOS-XE, probados con CSR1000v en GNS3, ver `docs/PRUEBAS_GNS3.md`): leer CPU, memoria y estado y contadores de interfaces con los modelos YANG operativos de IOS-XE.
- Para equipos `ping`: CPU y memoria quedan `null` (no se pueden medir).
- Exponer `cpu`, `memoria` e `interfaces` en las muestras (`/metricas`, `/metricas/ultima`, `/estado`). `null` si no se midió, nunca `0`.
- Respeta la política de destinos (`MONITOR_ALLOWED_CIDRS`) y el TLS verificado que ya usa la prueba de conectividad.
- Commit: `feat(monitoring): recolectar CPU, memoria e interfaces por RESTCONF`

#### Tarea 10 · `GET /api/topologia` (B4)

- Admin y lector. Respuesta `{nodos, enlaces}`: nodos por ID de dispositivo; enlaces con IDs de extremos, interfaces y estado observado.
- Los enlaces deben ser **reales**: propón la fuente (vecinos CDP/LLDP por RESTCONF, o una tabla de enlaces que el admin captura). Nunca inventes enlaces.
- Commit: `feat(topologia): enlaces reales entre equipos`

#### Tarea 11 · Notificaciones (B5)

- La tabla `notifications` ya existe (`user_id`, `titulo`, `mensaje`, `leida`, `created_at`). Puedes agregar columnas con una migración nueva (por ejemplo, el enlace a la alerta o al ticket).
- Rutas del contrato: `GET /api/notificaciones` (bandeja del usuario autenticado, filtro de leídas, con cursor), `PATCH /api/notificaciones/:id` con `{leida:true}` (solo propias) y `POST /api/notificaciones/leer-todas` (204).
- Generarlas al abrir y al resolver una alerta (para los usuarios activos) y al asignar un ticket (para el responsable).
- Commit: `feat(notificaciones): bandeja por usuario`

#### Tarea 12 · `GET /api/reportes` (B6)

- Admin y lector. Parámetros `desde`, `hasta` y `deviceId`. JSON paginado; con `formato=csv` responde CSV (UTF-8 con BOM) y `Content-Disposition` con nombre de archivo.
- Contenido: incidentes (alertas de caída) del rango, con el tiempo caído recortado al rango. Misma metodología que hoy calcula el frontend: desde `inicio` hasta `resolvedAt` (o hasta ahora si sigue abierta); sin contar fallos previos a la confirmación ni indeterminados.
- Commit: `feat(reportes): incidentes por rango con CSV`

#### Tarea 13 · Bitácora de auditoría (B6)

- Tabla nueva, por ejemplo `audit_log(id, user_id, accion, recurso, recurso_id, detalle JSONB, created_at)`.
- Registrar las escrituras de admin: usuarios, dispositivos, alertas y tickets. Nunca guardes contraseñas ni credenciales en `detalle`.
- `GET /api/auditoria`, solo admin, con cursor.
- Commit: `feat(auditoria): bitácora de acciones de administración`

#### Tarea 14 · API de configuración (B6)

- `GET` y `PATCH /api/configuracion`, solo admin, con CSRF.
- Proponer solo parámetros seguros: intervalo de monitoreo y umbral de fallos para abrir alerta, con límites validados.
- `MONITOR_ALLOWED_CIDRS`, `MONITOR_DENIED_CIDRS` y los IDs monitoreados son política de seguridad: **no** los hagas editables por API sin el visto bueno de Ian y Arely.
- Commit: `feat(config): ajustes del monitoreo por API`

---

### Tarea 15 · Producción (solo si Ian lo aprueba)

Hoy todo corre en local y el backend no sirve la página web. Vite compila el frontend en `internal/web/dist` (en la raíz del repo).

- Servir `internal/web/dist` desde el backend (por ejemplo con `embed` en un paquete `internal/web`), con respaldo a `index.html` para rutas que no empiecen con `/api`, `/healthz` ni `/readyz`.
- Detrás de HTTPS: `SESSION_COOKIE_SECURE=true` y `CORS_ALLOW_ORIGINS` con el dominio real.
- Documenta el despliegue en `docs/`.
- Commit: `feat(web): servir Pulso desde el backend`

# 05 — Tareas: Varios roles por usuario y elección de rol al iniciar sesión (monitor-red)

> **Reglas para el agente (Codex o Claude Code):**
> - Haz **una sola tarea por vez**, en orden. Al terminar: muestra qué cambiaste, corre la verificación, haz el commit indicado y **detente**.
> - Rama: `feat/roles`, creada desde `feat/notificaciones-whatsapp` (no desde `main`). Sin push ni merge.
> - Pruebas de backend: `go vet ./...` y `go test ./...` con un PostgreSQL 18 temporal en podman (`TEST_DATABASE_URL`); bórralo al terminar.
> - Pruebas de frontend: `yarn build` y type-check.
> - No cambies el funcionamiento de WhatsApp (Tareas 04), salvo los permisos indicados en la matriz.
> - El repositorio es público: no escribas contraseñas, tokens ni números reales. El proyecto se llama "monitor-red" en textos y documentos.
> - Respuestas y textos de la app en español.

---

## Objetivo

Sugerencia del docente: **un mismo usuario puede tener varios roles y, al iniciar sesión, elige con cuál entra.**

- Roles: `admin`, `operador` (nuevo) y `lector`.
- Un usuario tiene **uno o más** roles.
- Al iniciar sesión: si tiene **un solo rol**, entra directo; si tiene **varios**, elige uno antes de entrar.
- Durante la sesión, los permisos dependen del **rol elegido** (rol activo), no de todos sus roles. Para usar otro rol, cierra sesión y vuelve a entrar.

## Ajustes acordados

1. Solo el administrador puede crear o eliminar enlaces de topología y ver el nombre de usuario RESTCONF. Todos pueden consultar la topología.
2. Para asignar tickets, la Tarea 3 incorpora `GET /api/usuarios/asignables` para admin y operador. Devuelve únicamente `id` y `nombre` de usuarios activos. En la Tarea 6, `Tickets.vue` usa esa ruta.
3. En las Tareas 2 y 5, si hay varios roles, el login devuelve `{seleccionarRol, roles, tokenSeleccion}`. Redis vincula el token al usuario durante 2 minutos. Es de un solo uso. `POST /api/auth/login/rol` recibe `{tokenSeleccion, rol}`, crea la sesión y no cuenta para el límite de intentos. El frontend nunca guarda la contraseña.
4. Descripción del lector: «Consulta y gestiona sus propios avisos».

## Matriz de permisos (rol activo)

| Función | admin | operador | lector |
|---|---|---|---|
| Ver dashboard, dispositivos, topología, alertas, tickets, reportes, notificaciones | ✅ | ✅ | ✅ |
| Crear y eliminar enlaces de topología, ver usuario RESTCONF | ✅ | ❌ | ❌ |
| Consultar usuarios asignables | ✅ | ✅ | ❌ |
| Alta, edición y baja de dispositivos | ✅ | ❌ | ❌ |
| Probar conectividad de un dispositivo | ✅ | ✅ | ❌ |
| Resolver alertas a mano | ✅ | ✅ | ❌ |
| Crear tickets, cambiar estado, asignar y comentar | ✅ | ✅ | ❌ |
| Exportar reportes CSV | ✅ | ✅ | ✅ |
| Historial WhatsApp: ver | todas | todas | solo las suyas |
| Historial WhatsApp: editar nota y estado de atención | todas | todas | solo las suyas |
| Historial WhatsApp: eliminar | ✅ | ❌ | ❌ |
| Mi perfil (teléfono, avisos, mensaje de prueba) | ✅ | ✅ | ✅ |
| Usuarios, bitácora y configuración (monitoreo y WhatsApp) | ✅ | ❌ | ❌ |

Si en la Tarea 0 encuentras que el código actual hace algo distinto para `lector` (por ejemplo, si hoy puede comentar tickets), **repórtalo** y propón cómo queda antes de cambiarlo.

---

## Tarea 0 — Reconocimiento (sin cambios)

- Crea la rama `feat/roles` desde `feat/notificaciones-whatsapp`.
- Localiza y resume, con rutas de archivo:
  - dónde se define y valida el rol (migración 00002, `backend/internal/auth/users.go`, `storage/users.go`);
  - cómo funciona el login (`backend/internal/http/auth.go`), la sesión en Redis, `session_version` y el límite de intentos;
  - cómo se revisan los permisos en cada ruta (middleware o chequeos sueltos) y la matriz **actual** de admin y lector;
  - dónde usa el frontend el rol (`useSesion.ts`, router, menú, botones, `Administracion.vue`, `Perfil.vue`, `Login.vue`);
  - la protección del último administrador y la bitácora de usuarios.
- Compara la matriz actual con la de este archivo y lista las diferencias.

**Verificación:** reporte en español. **No modifiques nada.**
**Commit:** ninguno.

---

## Tarea 1 — Migración: roles por usuario

- Migración goose nueva (la siguiente al último número existente):
  - tabla `user_roles (user_id BIGINT REFERENCES users(id) ON DELETE CASCADE, rol VARCHAR(16) CHECK (rol IN ('admin','operador','lector')), PRIMARY KEY (user_id, rol))`;
  - copia el rol actual de cada usuario a `user_roles`;
  - quita la columna `users.rol` y su `CHECK`.
- `Down`: vuelve a crear `users.rol` con el rol de mayor nivel de cada usuario (admin > operador > lector; operador baja a lector porque el esquema viejo no lo tiene) y borra `user_roles`.
- Ajusta el modelo y las consultas de usuarios para leer los roles como lista. Por ahora el login usa el rol de mayor nivel, para que todo siga funcionando hasta la Tarea 2.

**Verificación:** prueba de la migración con usuarios existentes: sube, baja y vuelve a subir sin perder usuarios; ningún usuario queda sin roles; todas las pruebas pasan.
**Commit:** `feat(db): varios roles por usuario`

---

## Tarea 2 — Backend: elegir el rol al iniciar sesión

- `POST /api/auth/login` acepta `{email, password}`:
  - credenciales inválidas → 401 genérico, como hoy;
  - un solo rol → crea la sesión con ese rol;
  - varios roles → **200 sin crear sesión**, con `{"seleccionarRol": true, "roles": [...], "tokenSeleccion": "..."}`.
- Guarda en Redis un token de selección de un solo uso ligado al usuario y con vigencia de 2 minutos.
- `POST /api/auth/login/rol` recibe `{tokenSeleccion, rol}`. Verifica el token y la pertenencia del rol al usuario, consume el token de forma atómica y crea la sesión. Un rol ajeno devuelve 403 sin crear sesión. Rechaza tokens inválidos, vencidos o reutilizados.
- La selección de rol no consume intentos del límite de login.
- La sesión en Redis guarda el **rol activo**. `GET /api/auth/me` devuelve `rol` (activo) y `roles` (todos).
- La bitácora registra el inicio de sesión con el rol elegido.

**Verificación:** probar un rol, varios sin elegir, selección válida, rol ajeno y contraseña incorrecta. Verificar que el primer paso con varios roles no crea sesión, que el segundo no consume intentos y que un token inválido, vencido o reutilizado no crea sesión.
**Commit:** `feat(auth): elegir rol al iniciar sesión`

---

## Tarea 3 — Backend: permisos según el rol activo

- Agrega `GET /api/usuarios/asignables` para admin y operador, solo con `id` y `nombre` de usuarios activos. Mantén el resto de usuarios exclusivo de admin.
- Centraliza los permisos en un solo lugar (por ejemplo `auth.Puede(rol, accion)` o un middleware por ruta) usando el **rol activo de la sesión**.
- Aplica la matriz de arriba en todas las rutas, incluidas las de historial WhatsApp (el operador ve y edita todas, sin eliminar).
- Respuesta 403 con mensaje en español cuando el rol no tiene permiso.

**Verificación:** prueba de tabla que recorra cada ruta protegida con los tres roles y compare con la matriz.
**Commit:** `feat(auth): permisos por rol activo y rol operador`

---

## Tarea 4 — Backend: administración de roles

- `POST /api/usuarios` y `PATCH /api/usuarios/:id` reciben `roles: [...]` (al menos uno, sin repetidos, solo valores válidos). Quita el campo `rol` único y documenta el cambio.
- La protección del último administrador cuenta usuarios **activos con el rol admin**.
- Cambiar los roles de un usuario incrementa `session_version` (cierra sus sesiones abiertas).
- La bitácora registra los roles antes y después.

**Verificación:** pruebas de alta y edición con 1, 2 y 3 roles, lista vacía (400), rol inválido (400), quitar el admin al último administrador (409) y cierre de sesiones al cambiar roles.
**Commit:** `feat(usuarios): asignar varios roles`

---

## Tarea 5 — Frontend: selector de rol en el login

- En `Login.vue`, si la respuesta trae `seleccionarRol`, muestra los roles como opciones con su descripción corta:
  - Administrador: todo, incluidos usuarios y configuración.
  - Operador: atiende alertas y tickets.
  - Lector: Consulta y gestiona sus propios avisos.
- Nunca guardes la contraseña. Limpia el campo al enviar las credenciales. Conserva el token de selección solo en memoria y descártalo al terminar o cancelar.
- Al elegir, envía `{tokenSeleccion, rol}` a `POST /api/auth/login/rol` sin repetir la contraseña. Si vence el token, vuelve al inicio de sesión.
- Botón para volver y usar otra cuenta.
- Debe verse bien en modo claro, oscuro y celular.

**Verificación:** `yarn build` y type-check; prueba en el navegador con un usuario de 1 rol y otro de 3 roles.
**Commit:** `feat(frontend): elegir rol al iniciar sesión`

---

## Tarea 6 — Frontend: interfaz según el rol activo

- `Tickets.vue` usa `GET /api/usuarios/asignables` para asignar tickets como admin u operador.
- `useSesion` guarda `rol` (activo) y `roles`.
- Menú, rutas y botones respetan la matriz (por ejemplo: el operador no ve Administración, ve "Resolver" en alertas y puede gestionar tickets; el lector no ve esos botones).
- En el menú de usuario y en Mi perfil: el rol activo y, si tiene más, un texto como "También puedes entrar como: Operador, Lector. Cierra sesión para cambiar."

**Verificación:** `yarn build` y type-check; recorrido en el navegador con cada rol.
**Commit:** `feat(frontend): interfaz por rol activo`

---

## Tarea 7 — Frontend: roles en Administración

- En la tabla de usuarios: chips con todos los roles de cada usuario.
- En alta y edición: selección múltiple de roles (al menos uno), con la descripción corta de cada rol.
- Filtro de la tabla por rol (admin, operador, lector).
- Mensaje claro si el backend rechaza quitar el último administrador.

**Verificación:** `yarn build` y type-check; alta y edición en el navegador.
**Commit:** `feat(frontend): asignar varios roles en Administración`

---

## Tarea 8 — Documentación y revisión local

- Actualiza `docs/API_CONTRACT.md` (login, `/me`, usuarios con `roles`, matriz de permisos) y el README.
- Levanta el servidor local (como en las tareas de WhatsApp, sin tocar los contenedores del usuario) con usuarios de ejemplo:
  - uno con los tres roles;
  - uno solo operador;
  - uno solo lector.
- Indica la URL, dónde ver las contraseñas y una lista corta de qué revisar con cada rol.

**Verificación:** `go test ./...` y `yarn build` pasan; el recorrido local funciona con los tres usuarios.
**Commit:** `docs(roles): contrato de API y guía de roles`

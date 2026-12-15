# 04 — Tareas: Notificaciones por WhatsApp (monitor-red)

> **Cómo usar este archivo (para Claude Code):**
> - Haz **una sola tarea a la vez**, en orden. Al terminar cada tarea, muestra qué cambiaste, corre la verificación y **detente a esperar aprobación** antes de seguir.
> - Trabaja en la rama `feat/notificaciones-whatsapp` (créala desde `main` actualizado). **No hagas merge ni push a `main`.**
> - Un commit por tarea, con el mensaje que se indica.
> - Respeta el estilo actual del proyecto: Go Fiber v3 + PostgreSQL (migraciones goose) + Redis; frontend Vue 3 + Vuetify, tablas `v-data-table`, confirmaciones con SweetAlert2 en español.
> - **El repositorio es público.** Nunca escribas tokens, números reales ni contraseñas en el código, en los docs ni en los commits. Todo va en `.env` (que ya está en `.gitignore`) y solo se documenta en `.env.example` con valores vacíos.
> - Explica todo en español.

---

## Objetivo general

Cuando el sistema genere una alerta, se envía un **mensaje de WhatsApp** al número de cada usuario que lo haya registrado. El mensaje incluye:

- **Descripción** de la alerta (qué pasó y en qué dispositivo)
- **Nivel**: `bajo`, `medio`, `crítico` y `estable` (este último se usa para avisar que la alerta **se resolvió** y el equipo volvió a la normalidad)
- **Fecha y hora** (zona `America/Mexico_City`)
- **Recomendación** de qué hacer

Además:

- Al **registrarse**, el sistema pide el número de WhatsApp. También se puede editar después en el perfil.
- Los mensajes de WhatsApp son avisos; el sistema guarda un **historial de notificaciones de 3 meses**. Lo que pase de ese tiempo se borra automáticamente.
- Una pantalla de **historial** para **ver, editar** (nota y estado de atención) **y eliminar** registros.

## Antes de empezar (lo hace Arely, no Claude Code)

Para enviar mensajes reales se usa la **WhatsApp Cloud API de Meta**:

1. Crear una cuenta en developers.facebook.com y una app de tipo *Business* con el producto **WhatsApp**.
2. Meta da un **número de prueba**. Se agregan ahí los números que recibirán mensajes (el modo de prueba admite pocos destinatarios, y cada uno debe verificarse).
3. Crear una **plantilla de mensaje** (Meta solo deja iniciar conversaciones con plantillas aprobadas) con variables para descripción, nivel, hora y recomendación.
4. Guardar el **token**, el **Phone Number ID** y el **nombre de la plantilla** en el `.env` local. **No subirlos al repo.**

Mientras esto no esté listo, todo funciona con el proveedor `log`, que escribe el mensaje en la consola en lugar de enviarlo. Así se puede avanzar con las tareas sin la cuenta de Meta.

---

## Ajustes acordados después de la Tarea 0

El reconocimiento encontró diferencias con el plan original. Estos ajustes valen para **todas** las tareas y ya están aplicados en cada una:

1. **Tabla real `users`.** La tabla de usuarios se llama `users` (no `usuarios`). Las Tareas 2 y 8 la usan.
2. **No hay registro público.** Solo el administrador da de alta usuarios (`POST /api/usuarios`). El teléfono es obligatorio en el **alta** y en la **edición** que hace el admin. Además se agrega `PATCH /api/auth/me` para que cada usuario edite **solo** su teléfono y `whatsapp_activo` (Tarea 3).
3. **Bitácora.** `audit_log.recurso` tiene un `CHECK` con los recursos permitidos: cuando una tarea registre algo nuevo, agrega el recurso por migración. `appendAudit` hoy ignora las acciones sin sesión; para las acciones del sistema (la limpieza de la Tarea 11) se define un actor de sistema explícito (ver Tarea 11).
4. **Ajustes leídos de la base en cada ciclo.** Los ajustes del monitoreo se guardan hoy en la memoria de cada réplica, y app2 no se entera de los cambios hechos en app1. El switch global de WhatsApp y los demás ajustes de WhatsApp se **leen de PostgreSQL en cada ciclo de envío**, no de la memoria de la app.
5. **Niveles completos (opción A).** Hoy solo existe la alerta de caída (`caida_disponibilidad`, severidad `critica`). Se crean alertas nuevas de CPU, memoria e interfaces para que existan los cuatro niveles (Tarea 5, dividida en 5a, 5b y 5c).

---

## Tarea 0 — Reconocimiento (sin cambios)

**Objetivo:** entender el código actual antes de tocarlo.

- Crea la rama `feat/notificaciones-whatsapp` desde `main`.
- Localiza y resume:
  - dónde y cómo se **crean y resuelven las alertas** (worker de monitoreo);
  - cómo funcionan las **notificaciones** internas que ya existen;
  - si existe **registro público** de usuarios o solo alta por administrador;
  - cómo están las **severidades** actuales de las alertas;
  - la tabla `usuarios`, el perfil y la administración de usuarios;
  - cómo se carga la configuración (`.env`) y cómo está la bitácora.

**Verificación:** un reporte en español con rutas de archivos. **No modifiques nada.**
**Commit:** ninguno.

---

## Tarea 1 — Configuración y proveedor de prueba (`log`)

**Objetivo:** preparar la base para enviar mensajes sin depender todavía de Meta.

- Crea un paquete (por ejemplo `backend/internal/whatsapp`) con una interfaz:
  ```go
  type Enviador interface {
      Enviar(ctx context.Context, telefono string, msg Mensaje) (idExterno string, err error)
  }
  ```
- Implementa `EnviadorLog`, que solo escribe el mensaje en el log.
- Variables nuevas en `backend/.env.example` (vacías o con valores por defecto seguros):
  `WHATSAPP_PROVEEDOR=log`, `WHATSAPP_TOKEN=`, `WHATSAPP_PHONE_NUMBER_ID=`, `WHATSAPP_PLANTILLA=`, `WHATSAPP_IDIOMA=es_MX`, `WHATSAPP_API_VERSION=`, `WHATSAPP_RETENCION_DIAS=90`.
- Si el proveedor es `meta` y falta el token o el Phone Number ID, la app debe avisar con claridad al arrancar y no caerse (sigue con el enviador `log`). Un valor mal escrito (proveedor desconocido, retención fuera de 1–365 días) sí detiene el arranque con un mensaje en español, como el resto de la configuración.

**Verificación:** `go build` y `go test ./...` pasan; con `WHATSAPP_PROVEEDOR=log` la app arranca normal.
**Commit:** `feat(whatsapp): configuración y enviador de prueba`

---

## Tarea 2 — Migración: teléfono en usuarios

**Objetivo:** guardar el número de WhatsApp de cada usuario.

- Migración goose nueva que agrega a `users` (la tabla real; no existe `usuarios`):
  - `telefono_whatsapp VARCHAR(20) NULL` en formato internacional E.164 (ej. `+527711234567`)
  - `whatsapp_activo BOOLEAN NOT NULL DEFAULT false`
- Los usuarios que ya existen quedan con teléfono vacío y WhatsApp desactivado.
- Incluye la parte `Down` de la migración.

**Verificación:** la migración sube y baja sin errores en una base limpia y en una con datos.
**Commit:** `feat(db): teléfono de WhatsApp en usuarios`

---

## Tarea 3 — Backend: pedir y validar el teléfono

**Objetivo:** que el registro, el perfil y la administración manejen el teléfono.

- Función de validación y normalización:
  - acepta 10 dígitos mexicanos (`7711234567`) y los convierte a `+527711234567`;
  - acepta formato `+52...` o de otro país en E.164;
  - rechaza letras, longitudes incorrectas, etc., con mensajes en español.
- **Alta por admin (`POST /api/usuarios`):** no hay registro público, así que el teléfono es **obligatorio** aquí.
- **Edición por admin (`PATCH /api/usuarios/:id`):** el admin puede ver y editar el teléfono; no se puede dejar vacío un teléfono ya registrado.
- **Perfil (`PATCH /api/auth/me`, nuevo):** cada usuario edita **solo** su `telefonoWhatsapp` y `whatsappActivo`; cualquier otro campo se rechaza con 400. Requiere sesión y la cabecera anti-CSRF. `GET /api/auth/me` devuelve ambos campos.
- Los usuarios que ya existen sin teléfono siguen pudiendo entrar; no reciben WhatsApp hasta registrarlo y activarlo.
- Registra los cambios de teléfono en la bitácora (sin escribir el número completo; usa `whatsapp.Enmascarar`, que da `+52771****567`).

**Verificación:** pruebas unitarias de la validación (casos buenos y malos) y de los endpoints (alta sin teléfono → 400, `PATCH /api/auth/me` con otros campos → 400, lector editando su propio teléfono → 200).
**Commit:** `feat(usuarios): registrar y validar teléfono de WhatsApp`

---

## Tarea 4 — Frontend: campo de teléfono

**Objetivo:** que el usuario capture su número.

- Campo "Número de WhatsApp" (obligatorio) en el diálogo de **alta y edición de usuario** de Administración (no hay registro público), con validación en vivo y ayuda: *"10 dígitos, ej. 7711234567"*.
- Un aviso corto de consentimiento: *"Recibirás alertas del sistema por WhatsApp en este número."*
- En **Perfil** (hoy solo lectura): editar el número y un switch "Recibir alertas por WhatsApp", guardando con `PATCH /api/auth/me`.
- En **Administración de usuarios**: una columna con el teléfono (enmascarado) y el campo en el diálogo de edición.

**Verificación:** `yarn build` sin errores; probar el registro y la edición en el navegador.
**Commit:** `feat(frontend): capturar teléfono de WhatsApp`

---

## Tarea 5 — Niveles de alerta (opción A: niveles completos)

**Objetivo:** usar los niveles `bajo`, `medio`, `crítico` y `estable`, con alertas nuevas además de la caída.

**Tabla final aprobada (14/12/2026).**

Niveles (valor guardado en `alerts.severidad`, sin acento):

| Nivel | Valor | Etiqueta | Color / emoji |
|---|---|---|---|
| Crítico | `critico` | Crítico | rojo 🔴 |
| Medio | `medio` | Medio | naranja 🟠 |
| Bajo | `bajo` | Bajo | amarillo 🟡 |
| Estable | — (no se guarda en `alerts`) | Estable | verde 🟢 |

`estable` no es una alerta abierta: es el aviso que sale cuando una alerta pasa a `resuelta`. El `estado` de las alertas sigue siendo `abierta` o `resuelta`.

Alertas:

| Alerta (`tipo`) | Nivel | Abre cuando… | Se resuelve sola cuando… | Ticket automático |
|---|---|---|---|---|
| `caida_disponibilidad` (ya existe) | crítico | N fallas seguidas (`failure_threshold`, igual que hoy) | la primera muestra en que el equipo responde | Sí, prioridad `Alta` |
| `cpu_alta` | bajo | CPU ≥ `umbral_alto_pct` (80 %) en `muestras_umbral` (3) muestras seguidas | CPU < umbral − `margen_resolucion_pct` (< 75 %) en `muestras_resolucion` (2) muestras seguidas | No |
| `cpu_muy_alta` | medio | CPU ≥ `umbral_muy_alto_pct` (95 %) en 3 muestras seguidas | CPU < 90 % en 2 muestras seguidas | Sí, prioridad `Media` |
| `memoria_alta` | bajo | memoria ≥ 80 % en 3 muestras seguidas | memoria < 75 % en 2 muestras seguidas | No |
| `memoria_muy_alta` | medio | memoria ≥ 95 % en 3 muestras seguidas | memoria < 90 % en 2 muestras seguidas | Sí, prioridad `Media` |
| `interfaz_caida` | medio | una interfaz física (Ethernet) que estaba arriba pasa a `down` o `lowerLayerDown` con estado administrativo `up` | la primera muestra en que vuelve a `up` | Sí, prioridad `Media` |

Reglas generales:

- **Alta y muy alta son alertas separadas.** Con CPU al 96 % quedan abiertas `cpu_alta` y `cpu_muy_alta`; al bajar a 85 % se resuelve solo la de nivel medio. En la Tarea 14 se podrá excluir el nivel `bajo` de WhatsApp.
- **Histéresis en CPU y memoria** para que las alertas no se abran y cierren seguido (cada cierre manda un WhatsApp `estable`). La caída y las interfaces se resuelven con la primera muestra buena.
- **Huecos en los datos:** una muestra sin CPU, memoria o interfaces no cuenta para abrir ni para resolver.
- **Interfaces:** no hay alerta por puertos que nunca estuvieron arriba ni por los apagados a propósito (`shutdown`). Una alerta abierta como máximo por equipo e interfaz; la Tarea 5c agrega `alerts.interfaz TEXT NULL`.
- **Sin duplicados:** nunca hay dos alertas abiertas iguales para el mismo equipo (e interfaz). Abrir y resolver ocurre en la transacción que guarda la muestra, con el candado del dispositivo.
- **Notificaciones internas (campana):** en todos los niveles, al abrir y al resolver.
- Cada alerta nueva genera su notificación interna de "resuelta" al cerrarse sola.

Ajustes nuevos en `monitor_settings` (columnas `NOT NULL` con valor por defecto, editables en Administración → Configuración y registrados en la bitácora). Un solo juego de umbrales para CPU y memoria. El worker los lee de PostgreSQL dentro de la consulta que abre o resuelve la alerta, así app1 y app2 usan el mismo valor:

| Columna | Por defecto | Validación |
|---|---|---|
| `umbral_alto_pct` | 80 | 1–99 |
| `umbral_muy_alto_pct` | 95 | 2–100 y mayor que `umbral_alto_pct` |
| `muestras_umbral` | 3 | 1–100 |
| `margen_resolucion_pct` | 5 | 1–99 y menor que `umbral_alto_pct` |
| `muestras_resolucion` | 2 | 1–100 |

Migración de severidades (sin perder alertas; `Down` incluido):

| Antes | Después |
|---|---|
| `critica` | `critico` |
| `advertencia` | `medio` |
| `info` | `bajo` |

Frontend: `frontend/src/api/alertas.ts` (tipo, etiquetas y orden crítico → medio → bajo) y los chips de color de las pantallas que muestran severidad.

Por su tamaño se divide en tres entregas, cada una con su commit y su aprobación:

### Tarea 5a — Migración y niveles

- Migración de severidades y del `CHECK` de `alerts`, con la correspondencia aprobada.
- Columnas nuevas en `monitor_settings` para umbrales, muestras y la histéresis (margen y muestras de resolución), editables en Configuración.
- Backend y frontend usan los nombres nuevos; la caída queda como `crítico`.

**Verificación:** la migración sube y baja con alertas existentes; las pruebas del worker siguen pasando.
**Commit:** `feat(alertas): niveles bajo, medio, crítico y estable`

### Tarea 5b — Alertas de CPU y memoria

- Alertas `bajo` (alta sostenida) y `medio` (muy alta) para CPU y memoria, con apertura y resolución automática en la misma transacción que la muestra.
- Resolución con histéresis (margen y muestras de resolución).
- Ticket automático según lo aprobado (solo nivel medio).

**Verificación:** pruebas con muestras de ejemplo: abre al cruzar el umbral las N veces seguidas, no duplica, no se resuelve dentro del margen y se resuelve tras las muestras de resolución por debajo de umbral − margen.
**Commit:** `feat(alertas): alertas de CPU y memoria`

### Tarea 5c — Alertas de interfaces

- Alerta `medio` cuando una interfaz física pasa a caída, y resolución automática cuando vuelve.

**Verificación:** pruebas con muestras de ejemplo de interfaces arriba y caídas.
**Commit:** `feat(alertas): alertas de interfaces caídas`

---

## Tarea 6 — Recomendaciones

**Objetivo:** que cada mensaje lleve una recomendación útil.

- Catálogo de recomendaciones por **tipo de alerta + nivel**: puede ser una tabla `recomendaciones` con datos iniciales, o un mapa en Go si es más simple; justifica cuál eliges. Ejemplos:
  - Dispositivo caído / crítico: *"Verifica la alimentación eléctrica y el enlace físico del equipo. Revisa la topología para ver qué servicios dependen de él."*
  - CPU alta / medio: *"Revisa qué procesos consumen CPU y si hay tráfico anormal en las interfaces."*
  - Recuperado / estable: *"El equipo volvió a la normalidad. Revisa la causa para evitar que se repita."*
- Siempre hay una recomendación genérica por si no hay una específica.

**Verificación:** prueba unitaria: cada combinación tipo + nivel devuelve un texto que no está vacío.
**Commit:** `feat(alertas): catálogo de recomendaciones`

---

## Tarea 7 — Armar el mensaje

**Objetivo:** construir el texto de la notificación.

- Función que, a partir de una alerta, arma el `Mensaje` con: nivel (con emoji: 🟢 estable, 🟡 bajo, 🟠 medio, 🔴 crítico), dispositivo, descripción, fecha y hora en `America/Mexico_City` (formato `13/12/2026 22:15`) y recomendación.
- Que sirva para dos salidas:
  - **texto completo**, para el proveedor `log` y para el historial;
  - **parámetros de la plantilla**, para Meta (una variable por cada dato).
- Ejemplo de texto:
  ```
  🔴 Alerta CRÍTICA — monitor-red
  Dispositivo: Router-Core (192.168.1.1)
  Descripción: El dispositivo no responde a ping.
  Hora: 13/12/2026 22:15
  Recomendación: Verifica la alimentación eléctrica y el enlace físico del equipo.
  ```

**Verificación:** pruebas unitarias con alertas de ejemplo de cada nivel, incluida la conversión de zona horaria.
**Commit:** `feat(whatsapp): construir mensaje de alerta`

---

## Tarea 8 — Migración: historial de notificaciones

**Objetivo:** guardar el registro de cada notificación enviada.

- Tabla `notificaciones_whatsapp`:
  - `id`, `alerta_id` (FK a `alerts`), `usuario_id` (FK a `users`), `telefono` (el número al que se envió)
  - `nivel`, `descripcion`, `recomendacion`, `mensaje` (texto completo)
  - `estado_envio` (`pendiente`, `enviado`, `fallido`), `intentos`, `ultimo_error`, `id_externo` (el id que regresa Meta)
  - `estado_atencion` (`sin_revisar`, `en_revision`, `atendida`), `nota` (texto libre)
  - `creado_en`, `enviado_en`, `actualizado_en`
- Índices por `creado_en`, `usuario_id`, `estado_envio` y `nivel`.

**Verificación:** la migración sube y baja sin errores.
**Commit:** `feat(db): historial de notificaciones de WhatsApp`

---

## Tarea 9 — Cola de envío (sin mensajes duplicados)

**Objetivo:** enviar los mensajes sin frenar el monitoreo y sin mandarlos dos veces.

> ⚠️ En el servidor corren **dos réplicas** (app1 y app2). Si no se cuida, cada mensaje se enviaría dos veces.

- Cuando el worker **crea** o **resuelve** una alerta, inserta una fila `pendiente` en `notificaciones_whatsapp` por cada usuario con `whatsapp_activo = true` y teléfono registrado, dentro de la misma transacción si es posible.
- Un worker de envío toma las filas pendientes con `SELECT ... FOR UPDATE SKIP LOCKED`, así cada fila solo la procesa una réplica.
- Reintentos con espera creciente (máximo 3); después la fila queda como `fallido` con el error guardado.
- **Anti-spam:** si la misma alerta del mismo dispositivo ya se notificó en los últimos N minutos (configurable), no se repite. La recuperación (`estable`) sí se envía siempre.
- Un switch global en la configuración: "Notificaciones por WhatsApp activas". El worker de envío lee el switch y los demás ajustes de WhatsApp **desde PostgreSQL en cada ciclo**, no de la memoria de la app, para que app1 y app2 respeten el mismo valor.

**Verificación:** prueba con el proveedor `log` y dos instancias del worker contra la misma base: cada mensaje sale una sola vez. También probar el caso de falla y sus reintentos.
**Commit:** `feat(whatsapp): cola de envío con reintentos`

---

## Tarea 10 — Proveedor real: WhatsApp Cloud API (Meta)

**Objetivo:** enviar mensajes de verdad.

- Implementa `EnviadorMeta`: un `POST` al endpoint de mensajes de la Graph API con el `WHATSAPP_PHONE_NUMBER_ID`, el token en el header `Authorization: Bearer`, un mensaje de tipo `template` con la plantilla, el idioma y los parámetros de la tarea 7.
- Timeout de 10 segundos. Interpreta los errores de Meta (token vencido, número no autorizado, plantilla no aprobada) y guárdalos en `ultimo_error` con un mensaje claro en español.
- **Nunca** escribas el token en los logs.
- Se elige con `WHATSAPP_PROVEEDOR=meta`.

**Verificación:** pruebas con `httptest` que simulen a Meta (respuesta correcta, 401 y 400). La prueba real la hace Arely con su número cuando tenga las credenciales.
**Commit:** `feat(whatsapp): enviador con WhatsApp Cloud API`

---

## Tarea 11 — Retención de 3 meses

**Objetivo:** que el historial guarde solo los últimos 3 meses.

- Tarea diaria que borra de `notificaciones_whatsapp` los registros con más de `WHATSAPP_RETENCION_DIAS` días (por defecto 90).
- Que no se ejecute dos veces por las dos réplicas: usa un lock de Redis o `pg_try_advisory_lock`.
- Que registre en la bitácora cuántos registros borró. Como no hay sesión, define un **actor de sistema** explícito (por ejemplo `audit.Sistema`, con `user_id` 0 y nombre "Sistema") y una forma de escribir en la bitácora con ese actor; la migración agrega el recurso nuevo al `CHECK` de `audit_log.recurso` y, si hace falta, ajusta la columna para aceptar el actor de sistema. La bitácora debe mostrarlo como "Sistema".

**Verificación:** prueba que inserte registros viejos y nuevos, ejecute la limpieza y compruebe que solo se borraron los viejos.
**Commit:** `feat(whatsapp): retención automática de 3 meses`

---

## Tarea 12 — API del historial (ver, editar, eliminar)

**Objetivo:** exponer el historial para el frontend.

- `GET /api/notificaciones-whatsapp` con paginación y filtros por rango de fechas, nivel, estado de envío, estado de atención, dispositivo y usuario.
- `GET /api/notificaciones-whatsapp/:id` para el detalle completo, con el mensaje tal cual se envió.
- `PATCH /api/notificaciones-whatsapp/:id` para editar **solo** `estado_atencion` y `nota`. El mensaje enviado no se edita, porque es el registro de lo que realmente se mandó.
- `DELETE /api/notificaciones-whatsapp/:id`
- `POST /api/notificaciones-whatsapp/prueba` envía un mensaje de prueba al número del usuario que inició sesión.
- **Permisos:** el `admin` ve, edita y elimina todo; el `lector` solo ve las suyas y puede editar la nota y el estado de atención, pero no eliminar.
- Respeta el CSRF y registra en la bitácora cada edición y eliminación (recurso `notificacion_whatsapp`, agregado por migración al `CHECK` de `audit_log.recurso` si no se hizo antes).

**Verificación:** pruebas de los endpoints, incluidos los permisos de admin y de lector.
**Commit:** `feat(api): historial de notificaciones de WhatsApp`

---

## Tarea 13 — Frontend: pantalla de historial

**Objetivo:** ver y administrar el historial.

- Página nueva "Historial WhatsApp" en el menú, con un `v-data-table` y columnas: fecha y hora, nivel (chip de color), dispositivo, descripción, destinatario (enmascarado), estado de envío, estado de atención y acciones.
- Filtros por fechas (últimos 3 meses como máximo), nivel y estado.
- **Ver:** diálogo que muestra el mensaje con estilo de burbuja de WhatsApp, junto con todos los datos y el error si falló.
- **Editar:** diálogo para cambiar el estado de atención y la nota.
- **Eliminar:** confirmación con SweetAlert2 en español (*"¿Eliminar esta notificación del historial?"*); el botón solo aparece para admin.
- Que se vea bien en modo claro y oscuro, y en celular.

**Verificación:** `yarn build` sin errores; probar ver, editar y eliminar en el navegador con admin y con lector.
**Commit:** `feat(frontend): historial de notificaciones de WhatsApp`

---

## Tarea 14 — Ajustes y mensaje de prueba

**Objetivo:** controlar las notificaciones desde la app.

- En **Administración → Configuración**:
  - switch global de WhatsApp (guardado en la base y leído por el worker en cada ciclo);
  - qué niveles generan un mensaje (por ejemplo, solo `medio`, `crítico` y `estable`, para no llenar el teléfono con avisos de nivel `bajo`);
  - minutos del anti-spam;
  - si el administrador lo requiere, editar los textos de las recomendaciones.
- En **Perfil**: botón "Enviar mensaje de prueba".
- Que la campana de notificaciones de la app indique si el mensaje se envió por WhatsApp.

**Verificación:** cambiar los ajustes y comprobar que el worker los respeta (con el proveedor `log`).
**Commit:** `feat(whatsapp): ajustes y mensaje de prueba`

---

## Tarea 15 — Despliegue, documentación y prueba final

**Objetivo:** dejarlo listo para el servidor AlmaLinux.

- Agrega las variables `WHATSAPP_*` a los compose de `deploy/`, leídas del `.env` del servidor y nunca escritas en el archivo.
- Actualiza `instalar.sh` (o el script que corresponda) para que pregunte o deje vacías las credenciales de WhatsApp.
- Crea `docs/WHATSAPP.md`: cómo crear la app en Meta, el número de prueba, cómo agregar destinatarios, cómo crear la plantilla (con el texto sugerido y sus variables), qué poner en el `.env` y cómo solucionar los errores comunes. Sin datos reales.
- Actualiza el `README.md`.
- **Prueba de punta a punta** con el proveedor `log`, y con `meta` si ya hay credenciales: apagar un dispositivo, que llegue el mensaje `crítico`; encenderlo, que llegue el `estable`; revisar que todo aparezca en el historial.
- Una lista de capturas sugeridas para el documento técnico.

**Verificación:** `go test ./...` y `yarn build` pasan; la prueba de punta a punta queda documentada.
**Commit:** `docs(whatsapp): despliegue y guía de configuración`

> Al terminar: **no hagas merge**. Arely y Romina revisan la rama y deciden cuándo pasarla a `main` y desplegarla.

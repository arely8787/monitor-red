# Contrato de la API de monitor-red

## Estado actual

| Método | Ruta | Resultado |
|---|---|---|
| GET | `/healthz` | 200 con `{"status":"ok"}` si responde el proceso. |
| GET | `/readyz` | 200 con `{"status":"ok"}` si PostgreSQL y Redis responden al ping. 503 con `{"status":"unavailable"}` si falla o vence el plazo. |
| GET | `/api/dispositivos` | 200 con un arreglo. Actualmente devuelve el catálogo completo. |
| GET | `/api/dispositivos/:id` | 200 con un dispositivo. |
| POST | `/api/dispositivos` | 201 con el dispositivo creado. |
| PUT | `/api/dispositivos/:id` | 200 con el dispositivo actualizado. Recibe los campos editables completos. |
| DELETE | `/api/dispositivos/:id` | 204 sin cuerpo. La FK recuperada elimina las muestras por cascada. |

Las lecturas de dispositivos requieren una sesión de `admin`, `operador` o `lector`.
Crear, editar y eliminar requiere `admin` y la cabecera de protección CSRF.
Los errores tienen la forma `{"message":"…"}` y el mensaje está en
español, también en los errores genéricos: por ejemplo, 401 sin sesión responde
`inicia sesión para continuar`, una ruta inexistente responde 404
`recurso no encontrado` y un cuerpo que no es JSON responde 415. El CRUD usa 400 para entradas
inválidas, 404 para IDs inexistentes, 409 para IP o hostname duplicado y
500 para errores inesperados.

Todas las fechas que devuelve la API están en ISO 8601 UTC con sufijo `Z`
(por ejemplo `2026-12-04T01:00:00Z`), sin importar la zona horaria del
servidor ni del proceso. Pueden llevar fracciones de segundo.

## Permisos por rol activo

Cada cuenta tiene uno o más roles. El servidor autoriza cada petición con el
rol elegido al iniciar sesión. Para cambiarlo, cierra la sesión y vuelve a entrar.
La bitácora del inicio de sesión registra el rol elegido.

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

## Autenticación y usuarios implementados

| Método y ruta | Acceso | Entrada y resultado |
|---|---|---|
| POST `/api/auth/login` | Público, con protección CSRF | JSON `{email,password}`. 200 con el perfil y cookie si hay un rol. Con varios, 200 con `{seleccionarRol:true,roles,tokenSeleccion}` sin crear sesión. 401 genérico para credenciales inválidas o cuenta inactiva. 429 al superar el límite. |
| POST `/api/auth/login/rol` | Público, con protección CSRF | JSON `{tokenSeleccion,rol}`. 200 con perfil y cookie. 401 si el token es inválido, venció o ya se usó. 403 si el rol no está asignado. |
| POST `/api/auth/logout` | Todos los roles, con protección CSRF | Invalida la sesión en Redis y expira la cookie. 204. |
| GET `/api/auth/me` | Todos los roles | 200 con el perfil vigente. |
| PATCH `/api/auth/me` | Todos los roles, con protección CSRF | JSON con al menos uno de `telefonoWhatsapp` o `whatsappActivo`, y nada más (otro campo responde 400). Cada usuario cambia solo los suyos. 200 con el perfil actualizado. |
| GET `/api/usuarios?cursor=0&limit=50` | Admin | 200 con `{items,nextCursor}`. El límite acepta 1–100. `nextCursor` es un ID o `null`. |
| GET `/api/usuarios/asignables` | Admin y operador | 200 con `{items}`. Solo cuentas activas, con `id` y `nombre` para asignar tickets. |
| GET `/api/usuarios/:id` | Admin | 200 con el perfil consultado. |
| POST `/api/usuarios` | Admin, con protección CSRF | JSON `{email,nombre,roles,password,telefonoWhatsapp}` y opcional `whatsappActivo` (por defecto `true`). El teléfono es obligatorio porque no hay registro público. 201 con el perfil. |
| PATCH `/api/usuarios/:id` | Admin, con protección CSRF | JSON con al menos uno de `email`, `nombre`, `roles`, `activo`, `telefonoWhatsapp` o `whatsappActivo`. 200 con el perfil actualizado. |
| PUT `/api/usuarios/:id/password` | Admin, con protección CSRF | JSON `{password}`. Reemplaza el hash e invalida sesiones. 204. |

La lista, el detalle, el alta y la edición de usuarios devuelven perfiles con
`{id,email,nombre,roles,activo,createdAt,telefonoWhatsapp,whatsappActivo}`.
`createdAt` es la fecha de alta en ISO 8601 UTC. El perfil de sesión de login
y `/api/auth/me` incluye además `rol` con el rol activo.

En el alta, `roles` es obligatorio. En PATCH se conservan las asignaciones si
se omite el campo. Enviarlo reemplaza la lista completa. Se admite una lista
de uno a tres valores distintos de `admin`, `operador` y `lector`. Las respuestas
los ordenan en esa secuencia. Se devuelve 400 por una lista vacía, nula,
con duplicados o valores desconocidos, o al enviar el campo anterior `rol`.

Cambiar el conjunto de roles invalida todas las sesiones abiertas de la cuenta.
Reordenar los mismos roles conserva las sesiones y no genera un cambio en la
bitácora. En `usuario.editar`, `detalle.cambios.roles` contiene las listas
`antes` y `despues`. Siempre debe quedar al menos una cuenta activa con
`admin`, incluso si tiene otros roles asignados.

`telefonoWhatsapp` es el número en formato E.164 (`+527711234567`) o `null` si
la cuenta todavía no lo registra (cuentas anteriores a la migración 00017 y el
primer administrador). Al escribirlo se aceptan 10 dígitos mexicanos
(`7711234567`, que se guarda como `+527711234567`), `+52` con 10 dígitos (el
formato anterior `+521…` se normaliza), o `+` y de 8 a 15 dígitos de otro país;
se ignoran espacios, guiones, puntos y paréntesis. Un valor vacío o inválido
responde 400 con el motivo en español; el teléfono no se puede borrar, solo
cambiar. `whatsappActivo` indica si la persona recibe avisos; activarlo sin
teléfono responde 400 `registra un número de WhatsApp antes de activar los
avisos`. Cambiar el teléfono o `whatsappActivo` no cierra las sesiones. La
bitácora guarda el teléfono enmascarado (`+52771****567`).

Se devuelven 401 al faltar una sesión vigente y 403 por rol
insuficiente o rechazo CSRF. Un operador o lector que intenta una operación de admin
recibe 403 con `{"message":"Solo un administrador puede hacer esto."}`; el
rechazo CSRF responde `{"message":"solicitud CSRF rechazada"}`. La API devuelve 409 para correos duplicados y al
intentar desactivar o degradar al último administrador activo. El correo se
normaliza a minúsculas. Las contraseñas nuevas se almacenan con bcrypt y
requieren al menos 12 caracteres y un máximo de 72 bytes. Cambiar el correo,
los roles, la contraseña o el estado invalida todas las sesiones anteriores de esa cuenta.
Un cambio de nombre conserva la sesión. El límite de login es de 20 intentos
por IP y 5 por combinación de IP y correo cada 60 segundos.

La cookie `monitor_red_session` es `HttpOnly`, `SameSite=Lax`, de alcance
`/` y `Secure` con HTTPS de producción. Redis conserva la sesión durante
`SESSION_TTL` sin renovarla en cada petición. Envía
`X-CSRF-Protection: 1` en ambos pasos del login, logout y todas las escrituras autenticadas.
Las lecturas de `/api/configuracion` y `/api/configuracion/whatsapp` también exigen esta cabecera.
Cuando el navegador envía `Origin`, debe coincidir con un origen de
`CORS_ALLOW_ORIGINS`. Usa `credentials: 'include'` al consumir la API
desde el puerto de Vite y el mismo hostname en ambas URLs. En producción
sirve monitor-red y la API bajo el mismo sitio HTTPS.

### Inicio de sesión con varios roles

El primer POST valida las credenciales. Si devuelve `seleccionarRol: true`,
muestra únicamente las opciones de `roles`. Redis vincula el token a la
cuenta por dos minutos. El cliente limpia la contraseña al enviarla y
mantiene el token solo en memoria hasta elegir o cancelar.

```json
{"seleccionarRol":true,"roles":["admin","operador","lector"],"tokenSeleccion":"<token temporal>"}
```

```http
POST /api/auth/login/rol
Content-Type: application/json
X-CSRF-Protection: 1

{"tokenSeleccion":"<token temporal>","rol":"operador"}
```

Este segundo POST no consume intentos de login. El token es de un solo uso,
incluso si se elige un rol ajeno. Ante 401 o 403 vuelve al primer paso.
Al aceptar la elección, tanto la respuesta como `GET /api/auth/me` incluyen
`"rol":"operador"` y `"roles":["admin","operador","lector"]` en el perfil.

### Inicio de sesión con un solo rol

```http
POST /api/auth/login
Content-Type: application/json
X-CSRF-Protection: 1
Origin: http://localhost:3000

{"email":"admin@example.test","password":"<contraseña de prueba>"}
```

```json
{"id":1,"email":"admin@example.test","nombre":"Admin de prueba","rol":"admin","roles":["admin"],"activo":true,"createdAt":"2026-11-27T17:20:00Z","telefonoWhatsapp":null,"whatsappActivo":false}
```

### Ejemplo de actualización de roles con la cookie de sesión

```http
PATCH /api/usuarios/2
Content-Type: application/json
X-CSRF-Protection: 1

{"nombre":"Lectura de prueba","roles":["operador","lector"],"activo":false}
```

```json
{"id":2,"email":"lector@example.test","nombre":"Lectura de prueba","roles":["operador","lector"],"activo":false,"createdAt":"2026-11-28T09:05:00Z","telefonoWhatsapp":"+527711234567","whatsappActivo":true}
```

Cada usuario cambia su propio número desde el perfil.

```http
PATCH /api/auth/me
Content-Type: application/json
X-CSRF-Protection: 1

{"telefonoWhatsapp":"771 123 4567","whatsappActivo":false}
```

## Dispositivos

La escritura de dispositivos acepta `nombre`, `ip`, `tipo`, `ubicacion`, `metodo`, `descripcion`, `fabricante` y `modelo`. `tipo` admite `router|switch|servidor` y `metodo` admite `ping|snmp|restconf`. Se acepta `comunidadSnmp` por compatibilidad y se descarta. La respuesta devuelve `id`, `nombre`, `ip`, `tipo`, `ubicacion`, `descripcion`, `estado`, `cpu`, `memoria`, `uptime`, `metodo`, `fabricante`, `modelo` y `ultimoPing`. `descripcion` se devuelve en la lista, el detalle, el alta y la edición; es `""` si está vacía. `fabricante` y `modelo` también se devuelven como `""` cuando están vacíos; la presentación (por ejemplo, un guion) le toca al cliente. Como `PUT` reemplaza el registro completo, el cliente debe reenviar `descripcion` para conservarla; si la omite, queda vacía. `cpu` y `memoria` son los de la última muestra del equipo, o `null` si no se midieron (ver "CPU, memoria e interfaces implementados"). `uptime` es `null` mientras no se mida (ningún modelo consultado lo da), nunca `0`. `ultimoPing` contiene la fecha de edición y sigue siendo provisional.

### Configuración RESTCONF

`POST /api/dispositivos` y `PUT /api/dispositivos/:id` aceptan un objeto
opcional `restconf` si `metodo` es `restconf`. El resto del cuerpo mantiene el
contrato del CRUD. `port` admite enteros del 1 al 65535 y por defecto es 443
en altas. `username` admite hasta 255 bytes, sin dos puntos ni caracteres
de control. Para guardar una contraseña se requiere un usuario efectivo y
la clave externa del servidor. `insecureTls` es un booleano con valor inicial
`false`.

```json
{
  "nombre": "Router de prueba",
  "ip": "router.example.test",
  "tipo": "router",
  "metodo": "restconf",
  "restconf": {
    "port": 443,
    "username": "operador",
    "password": "<contraseña de prueba>",
    "insecureTls": false
  }
}
```

En una edición, omitir `restconf` o un campo del objeto conserva su valor.
Una contraseña ausente o vacía conserva el ciphertext existente. Cambiar
host, puerto o usuario exige reingresar la contraseña para usarla con ese
destino. La API devuelve 400 para parámetros inválidos y 503 si se envía
una contraseña y la clave de cifrado está sin configurar.

Las respuestas de dispositivos RESTCONF incluyen metadatos como estos.

```json
{"restconf":{"port":443,"username":"operador","insecureTls":false,"credentialsConfigured":true}}
```

El campo `username` solo se devuelve a `admin` y se omite si está vacío.
La API excluye contraseñas y ciphertext. `credentialsConfigured` indica
que hay un sobre reconocido para el host, el puerto y el usuario vigentes.
No comprueba la contraseña en el equipo ni la capacidad de abrir el sobre
con la clave desplegada. Los valores de cifrado anteriores requieren
reconfiguración. No se procesan con la clave nueva.

### Prueba de conectividad

`POST /api/dispositivos/:id/conectividad` requiere una sesión de
`admin` u `operador` y `X-CSRF-Protection: 1`. La petición usa el dispositivo
guardado y se envía sin cuerpo. El resultado tiene la forma
`{method,ok,code,message}`.

| Código | Significado |
|---|---|
| `ok` | Eco ICMP recibido o respuesta HTTPS 2xx de `GET /restconf`. |
| `destination_denied` | Red, dirección o puerto fuera de la política de monitoreo. |
| `resolution` | No se pudo resolver o verificar el destino de forma segura. |
| `unreachable` / `timeout` | Fallo de conexión o vencimiento del plazo de la sonda. |
| `permission` | El entorno no permite sockets ICMP. |
| `tls` | Validación o negociación TLS fallida, o configuración TLS insegura. |
| `authentication` | El equipo respondió HTTP 401 o 403. |
| `restconf` | HTTP inesperado, incluida cualquier redirección. |
| `credentials_required` / `configuration` | Credenciales guardadas inutilizables o clave externa ausente. |
| `unsupported` | SNMP aún carece de una prueba en esta fase. |
| `busy` | Se alcanzó el límite de sondas simultáneas. |

Los diagnósticos devuelven HTTP 200, excepto `busy` que devuelve 429.
El endpoint conserva 400, 401, 403 y 404 para errores de petición, acceso
o ID. La sonda verifica TLS y rechaza el modo inseguro aunque el campo se
pueda almacenar para compatibilidad. Usa una CA confiable para el equipo.
La prueba no devuelve el cuerpo remoto ni escribe muestras.

### Disponibilidad implementada

Todas las rutas de esta sección son de solo lectura y requieren una sesión
vigente de `admin`, `operador` o `lector`. Devuelven 401 sin sesión y 404 si el
dispositivo no existe.

| Ruta GET | Resultado HTTP 200 |
|---|---|
| `/api/dispositivos/:id/estado` | `{deviceId,estado,latest}`. `estado` es el estado persistido del dispositivo. `latest` es la última muestra o `null`. |
| `/api/dispositivos/:id/metricas/ultima` | Última muestra o el valor JSON `null`. |
| `/api/dispositivos/:id/metricas` | Arreglo de muestras de la más reciente a la más antigua, con ID descendente para empates. Devuelve `[]` cuando no hay coincidencias. |

El historial acepta `limit` entre 1 y 500, con valor inicial 100, y los
parámetros opcionales `desde` inclusivo y `hasta` exclusivo en RFC 3339.
Rechaza con 400 un límite, una fecha o un intervalo inválidos. Para consultar
ventanas de tiempo sucesivas, usa esos filtros. Los empates de timestamp
se ordenan por ID dentro de cada respuesta.

```json
{
  "deviceId": 4,
  "estado": "warning",
  "latest": {
    "id": 31,
    "deviceId": 4,
    "sampledAt": "2026-11-27T17:20:00Z",
    "available": null,
    "diagnosticCode": "tls"
  }
}
```

`available=true` indica sonda completada y estado `online`. Los códigos
`timeout` y `unreachable` registran `available=false` y `offline` para el
método consultado. Esto describe la sonda desde el colector. Los errores de
TLS, autenticación, configuración, permisos o política registran
`available=null` y `warning`. Un resultado ocupado o cancelado no se
almacena. Las muestras anteriores pueden tener `diagnosticCode=null`.
Para equipos RESTCONF, las muestras incluyen además `cpu`, `memoria` e
`interfaces` (ver "CPU, memoria e interfaces implementados"); en los demás
casos esos campos son `null`.

La hora de observación real es `sampledAt`. Usa ese campo para mostrar la
antigüedad del resultado. El campo `ultimoPing` del CRUD sigue siendo
provisional.

## Alertas implementadas

| Método y ruta | Acceso | Resultado |
|---|---|---|
| GET `/api/alertas` | Todos los roles | 200 con `{items,nextCursor}`. |
| GET `/api/alertas/activas` | Todos los roles | Mismo formato, restringido a alertas `abierta`. |
| GET `/api/alertas/:id` | Todos los roles | 200 con la alerta solicitada. |
| PATCH `/api/alertas/:id` | Admin y operador, con `X-CSRF-Protection: 1` | JSON `{"estado":"resuelta"}`. 200 con la alerta actualizada y `resolucion="manual"`. Repetir la operación conserva la fecha y el origen de la resolución. |

Las listas aceptan `deviceId`, `severidad=bajo|medio|critico`,
`estado=abierta|resuelta`, `limit` de 1 a 100 (valor inicial 50) y
`cursor`. La ruta de activas rechaza `estado=resuelta`. Empieza sin
cursor y usa el `nextCursor` de la respuesta para avanzar, conservando
los filtros. El orden es por ID descendente. El cursor es exclusivo.

```http
GET /api/alertas/activas?deviceId=4&severidad=critico
```

```json
{
  "items": [
    {
      "id": 24,
      "deviceId": 4,
      "dispositivo": "Router de prueba",
      "tipo": "caida_disponibilidad",
      "severidad": "critico",
      "estado": "abierta",
      "inicio": "2026-11-27T17:20:00Z",
      "resolvedAt": null,
      "resolucion": null,
      "ticketId": 31
    }
  ],
  "nextCursor": null
}
```

Cada alerta incluye `ticketId`, el ID del ticket vinculado, en la lista, las
activas, el detalle y la respuesta del `PATCH`. Es `null` si la alerta no tiene
ticket, por ejemplo una alerta histórica abierta antes de los tickets
automáticos. Como la relación admite un ticket por alerta, ya no hace
falta consultar `GET /api/tickets?alertId=` por cada alerta.

Cada alerta incluye `resolucion`, que indica cómo se resolvió:
`"automatica"` si la resolvió el monitoreo al observar el equipo disponible,
`"manual"` si la resolvió un administrador u operador con `PATCH`, y `null` si sigue abierta o se
resolvió antes de que existiera este registro. Repetir el `PATCH` sobre una
alerta ya resuelta conserva `resolucion` y `resolvedAt`; un `PATCH` sobre una
alerta que se resolvió sola mantiene `"automatica"`.

`deviceId` puede ser `null` si el equipo asociado se eliminó. La alerta
conserva el nombre registrado al abrirla. La API devuelve 400 para filtros,
IDs o estados inválidos, 401 sin sesión, 403 cuando el rol o CSRF bloquean
la operación, y 404 si la alerta individual no existe.

Los niveles son `bajo`, `medio` y `critico` (sin acento). La migración
00018 convirtió `critica` → `critico`, `advertencia` → `medio` e
`info` → `bajo`. «Estable» no es un nivel: es el aviso de que una alerta
se resolvió.

Una alerta automática usa `tipo=caida_disponibilidad` y `severidad=critico`.
Se abre al confirmar el umbral de fallos consecutivos después de una
muestra disponible de la configuración vigente del equipo. `inicio` es la
hora de la muestra que confirmó la caída. Los resultados indeterminados
interrumpen la racha y mantienen abiertas las alertas previas. Una muestra
disponible resuelve automáticamente la alerta del equipo. Una resolución
manual se conserva durante la misma caída. Un nuevo episodio requiere
otra observación disponible y una nueva racha. El estado `offline` del
dispositivo puede aparecer desde el primer fallo, antes de confirmar una
alerta. El monitoreo desactivado conserva las alertas y permite consultarlas
o resolverlas manualmente.

Alertas de uso de CPU y memoria (umbrales en `/api/configuracion`):

| `tipo` | `severidad` | Se abre | Se resuelve sola | Ticket |
|---|---|---|---|---|
| `cpu_alta` / `memoria_alta` | `bajo` | `muestrasUmbral` muestras seguidas con valor ≥ `umbralAltoPct` | `muestrasResolucion` muestras seguidas con valor < `umbralAltoPct` − `margenResolucionPct` | No |
| `cpu_muy_alta` / `memoria_muy_alta` | `medio` | `muestrasUmbral` muestras seguidas con valor ≥ `umbralMuyAltoPct` | `muestrasResolucion` muestras seguidas con valor < `umbralMuyAltoPct` − `margenResolucionPct` | Sí, prioridad `Media` |

Alta y muy alta son alertas separadas: con la CPU al 96 % quedan abiertas
las dos, y al bajar a 85 % solo se resuelve la de nivel medio. Las muestras
sin la medición (equipo caído o falla de RESTCONF) no cuentan para abrir ni
para resolver, y solo cuentan las muestras de la configuración vigente del
equipo. Se evalúan en la transacción que guarda la muestra, con el equipo
bloqueado, así no se abren alertas duplicadas. Cada apertura y resolución
avisa a los usuarios activos (`alerta_abierta` y `alerta_resuelta`).

Alerta de interfaz: `tipo=interfaz_caida`, `severidad=medio`, con ticket de
prioridad `Media` y el campo `interfaz` con el nombre (por ejemplo `"Gi2"`;
`null` en los demás tipos). Se abre cuando una interfaz física Ethernet que
estaba `up` en la muestra anterior con interfaces pasa a `down` o
`lowerLayerDown` y su estado administrativo sigue en `up`. Un `shutdown`, un
puerto que nunca estuvo arriba y las interfaces lógicas (loopback, VLAN,
túneles) no alertan. Se resuelve con la primera muestra en que la interfaz
vuelve a `up`. Hay como máximo una alerta abierta por equipo e interfaz.

## Tickets y comentarios implementados

| Método y ruta | Acceso | Entrada y resultado |
|---|---|---|
| GET `/api/tickets` | Todos los roles | 200 con `{items,nextCursor}`. |
| GET `/api/tickets/:id` | Todos los roles | 200 con el ticket. |
| POST `/api/tickets` | Admin y operador, con CSRF | JSON `{titulo,descripcion,prioridad,asignadoA}`. 201 con el ticket, inicialmente `Abierto`. El servidor fija el creador. |
| PATCH `/api/tickets/:id` | Admin y operador, con CSRF | Al menos uno de `titulo`, `descripcion`, `prioridad`, `estado` y `asignadoA`. 200 con el ticket actualizado. |
| GET `/api/tickets/:id/comentarios` | Todos los roles | 200 con `{items,nextCursor}`, ordenado por ID ascendente. |
| POST `/api/tickets/:id/comentarios` | Admin y operador, con CSRF | JSON `{texto}`. 201 con el comentario. El servidor fija el autor y actualiza la fecha del ticket. |

Los lectores pueden consultar todos los tickets y comentarios. Las escrituras
requieren `X-CSRF-Protection: 1`. El título admite 1 a 200 caracteres, la
descripción hasta 5000 y cada comentario de 1 a 3000. Se recortan espacios
exteriores. Las prioridades son `Alta`, `Media` y `Baja`, con valor inicial
`Media`. Los estados de monitor-red son `Abierto`, `En progreso` y `Cerrado`.
Los registros históricos mantienen sus valores originales.

`asignadoA` acepta un ID de usuario existente. En un PATCH, omitirlo
mantiene la asignación y enviarlo como `null` la retira. Los perfiles
asociados exponen únicamente ID y nombre. Los campos se devuelven como
`null` para usuarios que ya no estén asociados y para un creador automático.

El listado de tickets filtra por `estado`, `prioridad`, `asignadoA` y
`alertId`. Ordena por ID descendente. En ambos listados, `limit` acepta
1 a 100 y vale 50 por defecto. Envía `nextCursor` como `cursor` para
obtener la siguiente página. El cursor es exclusivo y `null` en la
respuesta indica que terminó el listado.

```http
POST /api/tickets
Content-Type: application/json
X-CSRF-Protection: 1

{"titulo":"Revisar conexión","descripcion":"Validar enlace de gestión","asignadoA":4}
```

```json
{
  "id": 12,
  "titulo": "Revisar conexión",
  "descripcion": "Validar enlace de gestión",
  "prioridad": "Media",
  "estado": "Abierto",
  "creadoPor": 1,
  "creadoPorNombre": "Admin de prueba",
  "asignadoA": 4,
  "asignadoNombre": "Operador de prueba",
  "alertId": null,
  "createdAt": "2026-11-27T17:20:00Z",
  "updatedAt": "2026-11-27T17:20:00Z"
}
```

Los comentarios devuelven `{id,ticketId,authorId,authorName,texto,createdAt}`.
La API devuelve 400 para entradas, filtros o responsables inválidos, 401
sin sesión, 403 por rol o CSRF, y 404 si el ticket no existe. Para terminar
un ticket usa `PATCH` con `estado=Cerrado`. Esto conserva su historial.

Al abrirse una alerta automática de caída confirmada se crea en la misma
transacción un ticket `Abierto`, de prioridad `Alta`, sin responsable y
con `alertId`. La relación admite un ticket por alerta. No se crean tickets
por diagnósticos indeterminados ni se rellenan alertas históricas. Al
resolverse una alerta, su ticket conserva estado, asignación y comentarios.
Si se elimina la alerta desde mantenimiento de base de datos, el vínculo
queda en `null` y se conserva el ticket.

## CPU, memoria e interfaces implementados

Las muestras de `/api/dispositivos/:id/estado` (`latest`),
`/metricas/ultima` y `/metricas` incluyen tres campos de métricas. Si no se
midieron, valen `null`, nunca `0`. Ejemplo con valores reales del CSR1000v del
laboratorio (se omiten GigabitEthernet2 a 4):

```json
{
  "id": 31,
  "deviceId": 1,
  "sampledAt": "2026-12-04T01:00:00Z",
  "available": true,
  "diagnosticCode": "ok",
  "cpu": 1,
  "memoria": {
    "porcentaje": 28.3,
    "totalBytes": 1249870192,
    "usadaBytes": 353726496,
    "pools": [
      {"nombre": "Processor", "totalBytes": 1249870192, "usadaBytes": 353726496, "libreBytes": 896143696},
      {"nombre": "lsmpi_io", "totalBytes": 3149400, "usadaBytes": 3148576, "libreBytes": 824}
    ]
  },
  "interfaces": [
    {
      "nombre": "GigabitEthernet1",
      "tipo": "ethernetCsmacd",
      "estadoAdmin": "up",
      "estadoOper": "up",
      "velocidadBps": 1024000000,
      "mac": "0c:0b:57:10:00:00",
      "bytesEntrada": 33547,
      "bytesSalida": 1903,
      "erroresEntrada": 0,
      "erroresSalida": 0,
      "descartesEntrada": 0,
      "descartesSalida": 0,
      "contadoresDesde": "2026-12-04T00:19:23.000781Z"
    }
  ]
}
```

| Campo | Modelo YANG de IOS-XE 16.8 (ruta RESTCONF) | Cálculo |
|---|---|---|
| `cpu` | `Cisco-IOS-XE-process-cpu-oper:cpu-usage/cpu-utilization/one-minute` | Porcentaje entero del promedio de un minuto. Se pide solo esa hoja: el contenedor completo trae la lista de procesos (unos 184 KB en el CSR). |
| `memoria` | `Cisco-IOS-XE-memory-oper:memory-statistics/memory-statistic` | La lista de pools se recorre completa: `pools` trae cada entrada (`name`, `total-memory`, `used-memory`, `free-memory`) como detalle. `porcentaje`, `totalBytes` y `usadaBytes` salen **solo del pool `Processor`**: `porcentaje` = `used-memory / total-memory × 100`, redondeado a 2 decimales. Los demás pools (por ejemplo `lsmpi_io`, que en el CSR está casi lleno) no entran en el porcentaje. Si no viene el pool `Processor`, o algún pool trae valores inválidos, `memoria` es `null`. |
| `interfaces` | `ietf-interfaces:interfaces-state/interface` | Solo interfaces físicas, ordenadas por nombre: `name`, `type` sin prefijo, `admin-status`, `oper-status`, `speed`, `phys-address` y los contadores `in-octets`, `out-octets`, `in-errors`, `out-errors`, `in-discards`, `out-discards` y `discontinuity-time`. Se excluyen los tipos `other` (como `Control Plane`), `softwareLoopback`, `tunnel`, `propVirtual`, `l2vlan`, `l3ipvlan` e `ieee8023adLag`. |

Reglas:

- Solo se miden los equipos con `metodo=restconf` del colector periódico, con
  la misma política de destinos (`MONITOR_ALLOWED_CIDRS`), las mismas
  credenciales cifradas y el mismo TLS verificado que la prueba de
  conectividad. Para `ping` y `snmp`, `cpu`, `memoria` e `interfaces` son
  `null`. La prueba manual de conectividad no mide métricas.
- Las métricas se piden solo si la raíz RESTCONF respondió. Cada modelo se
  consulta por separado y con su propio plazo de `MONITOR_TIMEOUT`. Si uno
  falla (HTTP no 2xx, tiempo agotado, respuesta mayor a 1 MiB o formato
  inválido), solo ese campo queda en `null`. La disponibilidad no cambia por
  un fallo de métricas.
- RESTCONF manda los enteros de 64 bits como texto (RFC 7951); se convierten a
  número. Dentro de una interfaz, un valor faltante o inválido deja `null` en
  ese campo, no `0`.
- Los contadores de interfaces son acumulados, tal como los da el equipo. El
  backend no calcula tasas; las calcula el frontend con dos muestras.
  `contadoresDesde` indica desde cuándo cuentan: si cambia entre dos
  muestras, los contadores se reiniciaron.
- `interfaces` es `[]` si se midió y no hay interfaces físicas, y `null` si no
  se midió o el equipo reporta más de 256 interfaces físicas.
- Almacenamiento: `cpu` en `cpu_percent`, `memoria.porcentaje` en
  `memory_percent`, el objeto `memoria` completo en `memory_detail` (JSONB,
  migración `00011`) e `interfaces` en `interfaces` (JSONB). Las muestras
  anteriores devuelven `null` en los tres campos.
- La lista, el detalle, el alta y la edición de dispositivos devuelven `cpu`
  (entero) y `memoria` (el `porcentaje`, número) de la **última muestra**
  del equipo, o `null` si esa muestra no los midió o no hay muestras.
- Para confiar en una CA privada de los equipos, el backend lee
  `RESTCONF_CA_FILE` (ver README). Sin una CA de confianza la conexión se
  rechaza con el diagnóstico `tls`.

## Dashboard implementado

| Método y ruta | Acceso | Entrada y resultado |
|---|---|---|
| GET `/api/dashboard?periodo=dia` | Todos los roles | `periodo` admite `dia`, `semana` o `mes`; `dia` por defecto. 200 con el resumen. 400 si `periodo` no es válido. 401 sin sesión. |

Una sola llamada devuelve todo lo que necesita el tablero:

```json
{
  "periodo": "dia",
  "desde": "2026-12-02T06:00:00Z",
  "hasta": "2026-12-03T06:00:00Z",
  "intervaloSegundos": 3600,
  "equipos": {"total": 5, "online": 3, "warning": 1, "offline": 1, "desconocido": 0},
  "alertasAbiertas": 2,
  "disponibilidad": {"valor": 97.83, "muestras": 1380},
  "serie": [
    {"t": "2026-12-02T06:00:00Z", "valor": null, "muestras": 0},
    {"t": "2026-12-02T07:00:00Z", "valor": 100, "muestras": 60},
    {"t": "2026-12-03T05:00:00Z", "valor": 95.5, "muestras": 58}
  ]
}
```

- `equipos`: cuántos dispositivos hay en cada `estado` persistido y el total.
  Siempre trae las cuatro claves, con `0` si no hay ninguno.
- `alertasAbiertas`: número de alertas con `estado=abierta`, de cualquier
  severidad.
- `serie`: un punto por intervalo, del más antiguo al más reciente, con
  longitud fija según el periodo:

  | `periodo` | Intervalo (`intervaloSegundos`) | Puntos | Ventana |
  |---|---|---|---|
  | `dia` | 1 hora (3600) | 24 | 24 horas |
  | `semana` | 6 horas (21600) | 28 | 7 días |
  | `mes` | 1 día (86400) | 30 | 30 días |

  Los intervalos se cortan en hora de México (`America/Mexico_City`): `dia`
  a la hora en punto, `semana` a las 00:00, 06:00, 12:00 y 18:00 locales y
  `mes` a la medianoche local. Las fechas `desde`, `hasta` y `t` se devuelven
  en ISO 8601 UTC; por ejemplo, la medianoche del 3 de diciembre en México
  es `2026-12-03T06:00:00Z`. El último punto es el intervalo en curso, así
  que puede estar incompleto. `hasta` es el final de ese intervalo (fuera
  de la ventana) y `desde` el inicio del primero; `t` es el inicio de cada
  intervalo.
- `valor`: porcentaje de 0 a 100, redondeado a 2 decimales, de las muestras
  con `available=true` sobre las muestras con `available` no nulo, sumando
  todos los equipos. Es `null` si el intervalo no tiene mediciones; nunca `0`
  por falta de datos.
- `muestras`: número de muestras con `available` no nulo en el intervalo. Las
  muestras indeterminadas (`available=null`) no cuentan como disponibles ni
  como caídas, ni entran en `muestras`.
- `disponibilidad`: el mismo cálculo sobre toda la ventana (`valor` y
  `muestras`), para el resumen del periodo. `valor` es `null` si no hubo
  mediciones.

Los conteos de equipos y alertas y la serie se leen de la misma foto de la
base. La migración `00010` agrega un índice sobre
`metric_samples(sampled_at)` para que la consulta de un mes no recorra toda
la tabla.

## Topología implementada

Los enlaces los captura un admin: no se descubren por CDP ni LLDP. Cada enlace
une dos extremos. Un extremo es un dispositivo del inventario más una
interfaz, o un **extremo externo**: un nombre libre para un equipo fuera del
inventario (por ejemplo el host Linux del laboratorio). Al menos un extremo
debe ser un dispositivo. El estado sale de las interfaces que ya mide el
colector ("CPU, memoria e interfaces implementados"); si no hay medición
vigente, es `desconocido`, nunca supuesto.

| Método y ruta | Acceso | Entrada y resultado |
|---|---|---|
| GET `/api/topologia` | Todos los roles | 200 con `{nodos,enlaces}`. |
| POST `/api/enlaces` | Solo admin, con `X-CSRF-Protection: 1` | JSON `{extremos,descripcion}`. 201 con el enlace, en el mismo formato que en `/api/topologia`. |
| DELETE `/api/enlaces/:id` | Solo admin, con `X-CSRF-Protection: 1` | 204 sin cuerpo. 404 si no existe. |

No hay edición: para cambiar un enlace, se borra y se vuelve a crear.

Ejemplo real con el CSR1000v del laboratorio (Gi1 arriba y Gi2 apagada):

```json
{
  "nodos": [
    {"id": 1, "nombre": "R1", "tipo": "router", "ip": "192.168.122.187", "estado": "online"}
  ],
  "enlaces": [
    {
      "id": 1,
      "descripcion": "Gi1 hacia el host del laboratorio",
      "estado": "up",
      "extremos": [
        {"externo": false, "deviceId": 1, "nombre": null, "interfaz": "GigabitEthernet1", "estado": "up", "observadoEn": "2026-12-04T00:56:34.939223Z"},
        {"externo": true, "deviceId": null, "nombre": "Host Linux (virbr0)", "interfaz": null, "estado": null, "observadoEn": null}
      ],
      "createdAt": "2026-12-04T00:56:46.402107Z"
    },
    {
      "id": 2,
      "descripcion": "",
      "estado": "down",
      "extremos": [
        {"externo": true, "deviceId": null, "nombre": "Puerto sin cable", "interfaz": null, "estado": null, "observadoEn": null},
        {"externo": false, "deviceId": 1, "nombre": null, "interfaz": "GigabitEthernet2", "estado": "down", "observadoEn": "2026-12-04T00:56:34.939223Z"}
      ],
      "createdAt": "2026-12-04T00:56:46.416663Z"
    }
  ]
}
```

**Nodos:** todos los dispositivos del inventario, tengan o no enlaces,
ordenados por `id`, con `id`, `nombre`, `tipo`, `ip` y `estado` (el estado
persistido del dispositivo). Los extremos externos no son nodos.

**Extremos:** todos tienen las mismas claves. En un extremo con dispositivo,
`externo=false`, `nombre=null`, y `deviceId` e `interfaz` con valor. En un
extremo externo, `externo=true`, `nombre` con valor, y `deviceId`,
`interfaz`, `estado` y `observadoEn` en `null`.

**Estado de un extremo con dispositivo**, tomado de la **última muestra** del
dispositivo:

| `estado` | Cuándo |
|---|---|
| `up` | La última muestra midió interfaces, no es vieja, y la interfaz con ese nombre exacto tiene `estadoOper="up"`. |
| `down` | Igual, con `estadoOper="down"` o `"lowerLayerDown"`. |
| `desconocido` | No hay muestras; la última muestra no midió interfaces (`interfaces=null`, por ejemplo un equipo `ping` o un fallo de RESTCONF); la muestra es **vieja**; la interfaz no aparece en la medición; o su `estadoOper` falta o es otro valor (`testing`, `unknown`, `dormant`, `notPresent`). |

Una muestra es vieja si tiene más de **3 × el intervalo efectivo de monitoreo** de
antigüedad (con el valor por defecto, 3 minutos), por ejemplo si el monitoreo
se apagó. `observadoEn` es el `sampledAt` de la muestra usada, también cuando
es vieja; es `null` si no hay muestras o la última no midió interfaces.

**Estado del enlace**, solo con los extremos con dispositivo (los externos no
cuentan):
- `down` si algún extremo medido está `down`;
- `up` si todos los extremos con dispositivo están `up`;
- `desconocido` en cualquier otro caso.

**Alta (`POST /api/enlaces`):**

```json
{
  "extremos": [
    {"deviceId": 1, "interfaz": "GigabitEthernet1"},
    {"nombre": "Host Linux (virbr0)"}
  ],
  "descripcion": "Gi1 hacia el host del laboratorio"
}
```

- `extremos` debe traer exactamente dos elementos. Cada uno lleva
  `deviceId` e `interfaz`, o solo `nombre` para un extremo externo; mezclar
  las dos formas es inválido. Al menos uno debe tener `deviceId`.
- `interfaz` y `nombre` se recortan y deben tener de 1 a 64 caracteres, sin
  caracteres de control. `interfaz` se compara con el nombre medido tal cual,
  distinguiendo mayúsculas (`GigabitEthernet1`).
- Los dos extremos pueden ser del mismo dispositivo si usan interfaces
  distintas. El mismo dispositivo con la misma interfaz dos veces es inválido.
- `descripcion` es opcional, de hasta 255 caracteres sin caracteres de
  control; vale `""` si se omite.
- No se exige que la interfaz ya esté medida: mientras no se mida, su estado
  es `desconocido`.
- Errores: 400 si el cuerpo es inválido o un `deviceId` no existe (`el
  dispositivo del extremo no existe`); 409 si la interfaz de un dispositivo
  ya pertenece a otro enlace (`la interfaz ya pertenece a otro enlace`). Esta
  regla solo aplica a extremos con dispositivo; un nombre externo puede
  repetirse. 401 sin sesión, 403 para operador o lector, o sin CSRF, 415 si el cuerpo no
  es JSON.

**Orden y borrado:** `enlaces` va ordenado por `id` y cada enlace conserva sus
extremos en el orden en que se capturaron. Al eliminar un dispositivo se
eliminan sus enlaces.

**Almacenamiento:** la migración `00012` crea la tabla `links` con los dos
extremos (`device_*_id` e `interface_*`, o `external_*`), `descripcion` y
`created_at`. Las llaves foráneas a `devices` usan `ON DELETE CASCADE`. Los
`CHECK` de la tabla rechazan extremos mezclados, enlaces sin dispositivo, el
mismo extremo dos veces y textos fuera de rango. Que una interfaz esté en un
solo enlace, como extremo A o B, lo garantizan índices únicos por columna más
una validación en el alta, dentro de una transacción con bloqueo.

## Notificaciones implementadas

Cada usuario tiene su propia bandeja. El servidor crea las notificaciones;
no hay alta por API. Todas las rutas trabajan **solo con la bandeja del
usuario de la sesión**: no reciben `userId` y nunca devuelven notificaciones
de otra cuenta.

| Método y ruta | Acceso | Entrada y resultado |
|---|---|---|
| GET `/api/notificaciones` | Todos los roles | 200 con `{items,nextCursor,noLeidas}`. |
| PATCH `/api/notificaciones/:id` | Todos los roles, solo propias, con `X-CSRF-Protection: 1` | JSON `{"leida":true}`. 200 con la notificación actualizada. |
| POST `/api/notificaciones/leer-todas` | Todos los roles, con `X-CSRF-Protection: 1` | Sin cuerpo. Marca como leídas todas las notificaciones propias. 204. |

```http
GET /api/notificaciones?leida=false&limit=2
```

```json
{
  "items": [
    {
      "id": 41,
      "tipo": "alerta_resuelta",
      "titulo": "Alerta resuelta: R1",
      "mensaje": "El monitoreo volvió a ver el equipo disponible.",
      "leida": false,
      "alertId": 24,
      "ticketId": 31,
      "createdAt": "2026-12-04T01:12:00Z",
      "severidad": "critico",
      "whatsapp": "enviado"
    },
    {
      "id": 37,
      "tipo": "alerta_abierta",
      "titulo": "Alerta crítica: R1",
      "mensaje": "El equipo dejó de responder. Se abrió el ticket #31.",
      "leida": false,
      "alertId": 24,
      "ticketId": 31,
      "createdAt": "2026-12-04T00:58:00Z",
      "severidad": "critico",
      "whatsapp": "enviado"
    }
  ],
  "nextCursor": 37,
  "noLeidas": 5
}
```

**Lista:** orden por `id` descendente (la más reciente primero). Acepta
`leida=true|false` (sin filtro trae todas), `limit` de 1 a 100 (50 por
defecto) y `cursor` (exclusivo; empieza sin cursor y usa `nextCursor`, que es
`null` al terminar). `noLeidas` es el total de notificaciones sin leer de la
bandeja, **sin importar** el filtro ni la página, para el contador de la
campana.

**Campos:** `tipo` es `alerta_abierta`, `alerta_resuelta` o
`ticket_asignado`; el cliente elige el ícono por `tipo`. `titulo` y
`mensaje` vienen ya redactados en español. `alertId` y `ticketId` enlazan al
recurso, o son `null` si no aplica o si el recurso se eliminó. `severidad`
es el nivel actual de la alerta vinculada (`bajo`, `medio` o `critico`), o
`null` si no hay alerta; el ícono de una alerta abierta usa el color de ese
nivel. `whatsapp` dice cómo le fue al mensaje de WhatsApp de ese mismo aviso a
esa misma persona (`pendiente`, `enviado` o `fallido`), o `null` si no se le
mandó (nivel o switch apagado, anti-spam, resolución manual) o si ya no está en
el historial.

**Cuándo se crean** (en la misma transacción que el evento, así que no hay
notificación sin evento ni evento sin notificación):

| `tipo` | Evento | Destinatarios | `titulo` / `mensaje` |
|---|---|---|---|
| `alerta_abierta` | El monitoreo confirma una caída y abre la alerta (con su ticket). | Todos los usuarios **activos** en ese momento. | `Alerta crítica: <dispositivo>` / `El equipo dejó de responder. Se abrió el ticket #<id>.` |
| `alerta_resuelta` | La alerta pasa de `abierta` a `resuelta`, sola o con `PATCH`. Repetir el `PATCH` sobre una ya resuelta no crea otra. | Todos los usuarios **activos** en ese momento. | `Alerta resuelta: <dispositivo>` / `El monitoreo volvió a ver el equipo disponible.` (automática) o `La resolvió <nombre de quien resolvió>.` (manual) |
| `ticket_asignado` | `POST /api/tickets` con `asignadoA`, o `PATCH` que cambia `asignadoA` a otro usuario. Quitar la asignación (`null`) o reenviar el mismo responsable no crea nada. | Solo el nuevo responsable, si está activo y **no** es quien hizo la asignación. | `Ticket #<id> asignado` / `Se te asignó el ticket "<titulo>".` |

Un usuario creado después de un evento no recibe las notificaciones
anteriores. `<dispositivo>` es el nombre guardado en la alerta, así que se
conserva aunque se elimine el equipo.

**Marcar como leída:** `PATCH` solo acepta `{"leida":true}`; no se puede
volver a marcar como no leída. Repetirlo responde 200 con la misma
notificación. `leer-todas` responde 204 aunque no haya nada sin leer.

**Errores:** 400 para `leida`, `limit`, `cursor` o un ID inválidos, o un
cuerpo distinto de `{"leida":true}`; 401 sin sesión; 403 sin CSRF; 404 si la
notificación no existe **o es de otro usuario** (no se distingue, para no
revelar IDs ajenos); 415 si el cuerpo no es JSON.

**Almacenamiento:** la migración `00013` agrega a `notifications` las
columnas `tipo` (con `CHECK` de los tres valores; `NULL` solo en filas
anteriores, que se devuelven con `tipo=null`), `alert_id` y `ticket_id`
(llaves foráneas con `ON DELETE SET NULL`), y un índice por
`(user_id, id DESC)` para la bandeja. Al eliminar un usuario se eliminan sus
notificaciones (la llave foránea ya existente usa `ON DELETE CASCADE`). No hay
borrado automático de notificaciones antiguas.

## Historial de WhatsApp implementado

Una fila por mensaje y destinatario. El administrador y el operador ven y editan todas. Solo el administrador puede eliminarlas. El
lector solo ve y edita **las suyas**. Los registros se borran solos a los
`WHATSAPP_RETENCION_DIAS` días (90 por defecto).

| Método y ruta | Acceso | Entrada y resultado |
|---|---|---|
| GET `/api/notificaciones-whatsapp` | Admin y operador (todas), lector (propias) | 200 con `{items,nextCursor}`. |
| GET `/api/notificaciones-whatsapp/:id` | Admin y operador (todas), lector (propias) | 200 con el detalle. |
| PATCH `/api/notificaciones-whatsapp/:id` | Admin y operador (todas), lector (propias), con CSRF | JSON con `estadoAtencion`, `nota` o ambos, y nada más. 200 con el detalle actualizado. |
| DELETE `/api/notificaciones-whatsapp/:id` | Solo admin, con CSRF | 204. |
| POST `/api/notificaciones-whatsapp/prueba` | Todos los roles, con CSRF | Sin cuerpo. 202 con el detalle del mensaje en cola. |

**Filtros de la lista** (acumulativos): `desde` y `hasta` (RFC3339, ambos
incluidos, sobre `creadoEn`), `nivel` (`bajo`, `medio`, `critico`, `estable`),
`estadoEnvio` (`pendiente`, `enviado`, `fallido`), `estadoAtencion`
(`sin_revisar`, `en_revision`, `atendida`), `deviceId`, `usuarioId`
(destinatario), `limit` de 1 a 100 (50 por defecto) y `cursor`. El orden es por
`id` descendente y el cursor es exclusivo. Para un lector, `usuarioId` no
amplía lo que puede ver.

```json
{
  "id": 12, "alertaId": 24, "deviceId": 4, "dispositivo": "R1",
  "usuarioId": 2, "usuarioNombre": "Lectura de prueba", "telefono": "+52771****567",
  "nivel": "critico", "descripcion": "El dispositivo no responde.",
  "estadoEnvio": "fallido", "intentos": 3, "ultimoError": "WhatsApp: no se pudo conectar con Meta",
  "estadoAtencion": "sin_revisar", "nota": "",
  "creadoEn": "2026-12-15T04:15:00Z", "enviadoEn": null, "actualizadoEn": "2026-12-15T04:16:35Z"
}
```

El detalle agrega `mensaje` (el texto tal cual se envió; no se puede editar),
`recomendacion` e `idExterno` (el ID de Meta, o `null`). `telefono` siempre va
enmascarado. `alertaId`, `deviceId`, `usuarioId` y `usuarioNombre` son `null`
si el recurso se eliminó o si es un mensaje de prueba sin alerta. Sin alerta,
`dispositivo` es el texto que llevaba el mensaje (`R1 (192.0.2.10)`, o
`Mensaje de prueba`).

**Edición:** `nota` admite hasta 2000 caracteres; `""` la borra. Repetir los
valores actuales responde 200 sin escribir ni registrar en la bitácora.

**Eliminar** una fila `pendiente` cancela su envío. Si se elimina el aviso de
apertura de una alerta que sigue abierta, esa persona no recibirá el aviso
`estable` cuando se resuelva.

**Mensaje de prueba:** va al número registrado de quien tiene la sesión, aunque
tenga apagado `whatsappActivo`. Responde antes de enviarse; consulta `GET /:id`
para ver si quedó `enviado` o `fallido`. Se permite uno por minuto por persona.

**Errores:** 400 por filtros, ID o cuerpo inválidos, o prueba sin teléfono
registrado; 401 sin sesión; 403 sin CSRF o si un operador o lector intenta eliminar; 404
si no existe **o es de otra persona** (no se distingue); 409 al pedir una
prueba con las notificaciones por WhatsApp desactivadas; 415 si el `PATCH` no
es JSON; 429 con `Retry-After` si ya pidió una prueba en el último minuto.

## Reportes implementados

Reporte de incidentes por rango, con la misma metodología que hoy calcula
la pantalla de Reportes en el navegador (`frontend/src/pages/Reportes.vue`):
para las alertas de caída da los mismos incidentes, tiempos, resumen,
tabla por equipo y CSV. Solo lectura; no requiere CSRF.

| Método y ruta | Acceso | Entrada y resultado |
|---|---|---|
| GET `/api/reportes` | Todos los roles | 200 con `{desde,hasta,resumen,porEquipo,items,nextCursor}`. Con `formato=csv`, 200 con el CSV completo del rango. |

**Parámetros:**

| Parámetro | Valor | Por defecto |
|---|---|---|
| `desde` | Fecha RFC 3339, inclusiva. | `hasta` menos 7 días. |
| `hasta` | Fecha RFC 3339, inclusiva. Si es posterior a ahora, se recorta a ahora. | Ahora. |
| `deviceId` | ID positivo. Solo incidentes de ese equipo. | Todos los equipos. |
| `formato` | `json` o `csv`. | `json`. |
| `limit` | 1 a 100. Solo en JSON. | 50. |
| `cursor` | `nextCursor` de la página anterior: el `id` del último incidente (exclusivo). Solo en JSON. | Sin cursor. |

El rango (`hasta` − `desde`, con `hasta` ya recortado) puede ser de hasta 92
días, inclusive. `desde`, `hasta` y la hora actual se truncan a milisegundos.
El servidor lee la hora actual **una vez por petición** y la usa como corte
para todas las alertas abiertas. Los rangos de la pantalla (24 h, 7 días y
30 días) se piden como `desde = ahora − rango` y sin `hasta`; para que todas
las páginas usen el mismo corte, manda en las siguientes páginas el `desde` y
el `hasta` que devolvió la primera.

**Metodología** (idéntica a la del frontend):

- Un incidente es una alerta `tipo=caida_disponibilidad`; **los demás tipos
  de alerta no entran al reporte**. Hoy es el único tipo que existe, pero la
  pantalla actual suma alertas de cualquier tipo: al migrarla a esta ruta,
  la cifra puede diferir si en el futuro aparecen otros tipos.
- Su `inicio` es la muestra que confirmó la caída, así que no cuenta los
  fallos previos a la confirmación; los resultados indeterminados no abren
  ni cierran alertas.
- El corte es `hasta` ya recortado a ahora (se devuelve en `hasta`).
- El fin de cada incidente es `resolvedAt`, o el corte si sigue abierta.
- Entra al reporte si `inicio ≤ hasta` y `fin ≥ desde` (ambos extremos
  inclusivos; puede entrar con duración 0). Incluye los incidentes que
  empezaron antes de `desde` y siguieron dentro del rango.
- `msEnRango = max(0, min(fin, hasta) − max(inicio, desde))`, en
  milisegundos enteros. Cada fecha se trunca a milisegundos antes de restar,
  como hace `Date.parse` en el navegador.

**Respuesta JSON:**

```http
GET /api/reportes?desde=2026-11-26T18:00:00Z&hasta=2026-12-03T18:00:00Z&limit=1
```

```json
{
  "desde": "2026-11-26T18:00:00Z",
  "hasta": "2026-12-03T18:00:00Z",
  "resumen": {
    "incidentes": 3,
    "equiposAfectados": 2,
    "msTotal": 5400000,
    "masLargo": { "alertId": 24, "deviceId": 4, "dispositivo": "R1", "ms": 3600000 }
  },
  "porEquipo": [
    {
      "deviceId": 4,
      "dispositivo": "R1",
      "incidentes": 2,
      "msTotal": 4500000,
      "msMax": 3600000,
      "ultimoInicio": "2026-12-03T17:20:00Z"
    }
  ],
  "items": [
    {
      "id": 24,
      "deviceId": 4,
      "dispositivo": "R1",
      "tipo": "caida_disponibilidad",
      "severidad": "critico",
      "estado": "abierta",
      "inicio": "2026-12-03T17:20:00Z",
      "resolvedAt": null,
      "resolucion": null,
      "ticketId": 31,
      "msEnRango": 2400000
    }
  ],
  "nextCursor": 24
}
```

- `items`: cada incidente es la alerta con el mismo formato que
  `/api/alertas`, más `msEnRango`. Orden por `inicio` descendente y, en
  empates, por `id` descendente. La página siguiente se calcula con el
  `inicio` y el `id` de la alerta del cursor, así que no se omiten ni se
  repiten incidentes cuando varios empiezan a la misma hora. `nextCursor` es
  `null` en la última página.
- `resumen` y `porEquipo` se calculan sobre **todo** el rango (no solo la
  página) y vienen iguales en cada página.
- `resumen.masLargo` es `null` si no hay incidentes; en empate gana el de
  `inicio` más reciente.
- `porEquipo` agrupa por `deviceId`; los incidentes de equipos eliminados
  (`deviceId=null`) se agrupan por `dispositivo`. Orden por `msTotal`
  descendente y, en empates, por `ultimoInicio` descendente.
- Sin incidentes: `resumen` en ceros con `masLargo=null`, `porEquipo=[]`,
  `items=[]`.

**CSV** (`formato=csv`): ignora `limit` y `cursor` (no los valida) e
incluye todos los incidentes del rango, sin paginar, en el mismo orden. Es el mismo archivo que hoy genera
el navegador:

- `Content-Type: text/csv; charset=utf-8` y
  `Content-Disposition: attachment; filename="incidentes-2026-11-26-a-2026-12-03.csv"`
  (fechas UTC de `desde` y `hasta`).
- UTF-8 con BOM, filas separadas por CRLF, sin salto final.
- Encabezado:
  `alerta_id,equipo,equipo_id,tipo,severidad,estado,inicio_utc,fin_utc,segundos_en_rango`.
- Todos los campos van entre comillas dobles, con `"` duplicada. Un valor que
  empieza con `=`, `+`, `-` o `@` se antepone con `'` para que la hoja de
  cálculo no lo tome como fórmula.
- `equipo_id` y `fin_utc` van vacíos si son `null`. Las fechas tienen el
  mismo formato que en JSON. `segundos_en_rango` es `msEnRango / 1000`
  redondeado (0.5 hacia arriba).

**Errores** (400 con `{"message":"…"}`):

| Caso | `message` |
|---|---|
| `desde` o `hasta` no es RFC 3339 | `desde debe ser una fecha RFC3339` / `hasta debe ser una fecha RFC3339` |
| `desde` no es anterior a `hasta` (ya recortado) | `desde debe ser anterior a hasta` |
| El rango pasa de 92 días | `el rango no puede pasar de 92 días` |
| `deviceId` o `cursor` no es un entero positivo | `deviceId debe ser un entero positivo` / `cursor debe ser un entero positivo` |
| `cursor` no corresponde a ninguna alerta | `cursor inválido` |
| `formato` distinto de `json` o `csv` | `formato debe ser json o csv` |
| `limit` fuera de 1 a 100 | `limit debe estar entre 1 y 100` |

Sin sesión responde 401. Un `deviceId` sin incidentes (o inexistente)
responde 200 con el reporte vacío, igual que `/api/alertas`.

**Almacenamiento:** la migración `00014` agrega el índice
`alerts_tipo_inicio_idx` sobre `alerts (tipo, inicio DESC, id DESC)` para
filtrar por tipo y rango en el orden del reporte. Las alertas y el inicio del
cursor se leen en una sola transacción de solo lectura.

## Auditoría implementada

La bitácora registra los inicios de sesión, las escrituras de administradores
y operadores, los cambios de cada usuario en su perfil y avisos de WhatsApp,
y la limpieza automática del historial. Las entradas no se pueden editar ni
borrar desde la API. La consulta no requiere CSRF.

| Método y ruta | Acceso | Entrada y resultado |
|---|---|---|
| GET `/api/auditoria` | Solo admin | 200 con `{items,nextCursor}`. |

**Parámetros:** `usuarioId` (quién hizo la acción), `recurso`
(`usuario`, `dispositivo`, `alerta`, `ticket`, `enlace`, `configuracion` o
`notificacion_whatsapp`), `recursoId`
(requiere `recurso`), `limit` de 1 a 100 (50 por defecto) y `cursor`.
`usuarioId`, `recursoId` y `cursor` son enteros positivos. Sin cursor, se
devuelve la primera página. Para avanzar, envía `nextCursor` como `cursor`
y conserva los filtros. El cursor es exclusivo y el orden es por `id`
descendente. `nextCursor` es `null` al terminar. Los filtros son acumulativos
y funcionan aunque el usuario o el recurso ya no existan. Si no hay
coincidencias, la respuesta es `{"items":[],"nextCursor":null}`.

```http
GET /api/auditoria?recurso=dispositivo&limit=2
```

```json
{
  "items": [
    {
      "id": 88,
      "usuarioId": 1,
      "usuarioNombre": "Admin de prueba",
      "accion": "dispositivo.editar",
      "recurso": "dispositivo",
      "recursoId": 4,
      "detalle": {
        "nombre": "R1",
        "cambios": { "ubicacion": { "antes": "Site A", "despues": "Site B" } },
        "credencialesCambiadas": ["password"]
      },
      "createdAt": "2026-12-04T02:10:00Z"
    },
    {
      "id": 87,
      "usuarioId": 1,
      "usuarioNombre": "Admin de prueba",
      "accion": "dispositivo.eliminar",
      "recurso": "dispositivo",
      "recursoId": 9,
      "detalle": { "nombre": "SW-viejo", "ip": "192.0.2.9" },
      "createdAt": "2026-12-04T02:05:00Z"
    }
  ],
  "nextCursor": 87
}
```

**Acciones registradas:**

| `accion` | Ruta | `detalle` |
|---|---|---|
| `usuario.login` | POST `/api/auth/login` o POST `/api/auth/login/rol` | `{rol}` con el rol activo al crear la sesión. La selección pendiente no genera entrada. |
| `usuario.crear` | POST `/api/usuarios` | `{email,nombre,roles,activo,telefonoWhatsapp,whatsappActivo}`, con el teléfono enmascarado |
| `usuario.editar` | PATCH `/api/usuarios/:id` y PATCH `/api/auth/me` | `{email,cambios}` con los campos que cambiaron de `email`, `nombre`, `roles`, `activo`, `telefonoWhatsapp` (enmascarado) y `whatsappActivo` |
| `usuario.cambiar_password` | PUT `/api/usuarios/:id/password` | `{email}`; nunca la contraseña ni su hash |
| `dispositivo.crear` | POST `/api/dispositivos` | `{nombre,ip,tipo,metodo,ubicacion,fabricante,modelo}` y `restconf: {puerto, tlsSinVerificar}` si aplica |
| `dispositivo.editar` | PUT `/api/dispositivos/:id` | `{nombre,cambios,credencialesCambiadas}` |
| `dispositivo.eliminar` | DELETE `/api/dispositivos/:id` | `{nombre,ip}` como estaban antes de borrar |
| `alerta.resolver` | PATCH `/api/alertas/:id` | `{dispositivo}` |
| `ticket.crear` | POST `/api/tickets` | `{titulo,prioridad,asignadoA}` |
| `ticket.editar` | PATCH `/api/tickets/:id` | `{titulo,cambios}` con los campos que cambiaron de `titulo`, `descripcion`, `prioridad`, `estado` y `asignadoA` |
| `ticket.comentar` | POST `/api/tickets/:id/comentarios` | `{comentarioId}` |
| `enlace.crear` | POST `/api/enlaces` | `{extremos,descripcion}` como se guardaron |
| `enlace.eliminar` | DELETE `/api/enlaces/:id` | `{extremos,descripcion}` como estaban antes de borrar |
| `configuracion.editar` | PATCH `/api/configuracion` | `{cambios}` con el intervalo o el umbral que cambió. Usa `recursoId=1`. |
| `configuracion.editar_whatsapp` | PATCH `/api/configuracion/whatsapp` | `{cambios}` con `activo`, `niveles` (como texto: `medio, critico, estable`) o `antispamMinutos`. Usa `recursoId=2`. |
| `notificacion_whatsapp.editar` | PATCH `/api/notificaciones-whatsapp/:id` | `{dispositivo,cambios}` con `estadoAtencion` o `nota` |
| `notificacion_whatsapp.eliminar` | DELETE `/api/notificaciones-whatsapp/:id` | `{dispositivo,nivel,descripcion,destinatario,telefono,estadoEnvio,creadoEn}`, con el teléfono enmascarado |
| `notificacion_whatsapp.limpiar` | Ninguna: limpieza diaria automática | `{eliminados,retencionDias}`. La hace el sistema: `usuarioId=0`, `usuarioNombre="Sistema"` y `recursoId=0`. Hay una entrada por día, aunque `eliminados` sea 0. |

- `cambios` tiene la forma `{campo: {antes, despues}}` y solo lleva los
  campos que cambiaron. En dispositivos incluye `nombre`, `ip`, `tipo`,
  `metodo`, `ubicacion`, `descripcion`, `fabricante`, `modelo`,
  `restconf.puerto` y `restconf.tlsSinVerificar` cuando cambian.
  En una edición que solo cambia credenciales, `cambios` es `{}`.
- **Credenciales:** `detalle` nunca guarda contraseñas, hashes, la
  comunidad SNMP ni el usuario o la contraseña RESTCONF.
  `credencialesCambiadas` solo contiene `"usuario"` y/o `"password"`, o `[]`.
  La contraseña RESTCONF anterior se compara en memoria cuando puede
  descifrarse. Si no puede descifrarse y se guarda un reemplazo, se
  registra `"password"`. La comunidad SNMP se descarta.
- `detalle` guarda nombres e IP como estaban en ese momento, para que la
  entrada se entienda aunque después se edite o elimine el recurso.
  `recursoId` se conserva aunque el recurso ya no exista.

El inicio de sesión se registra antes de entregar la cookie. Si falla el registro, se revoca la sesión recién creada.

Las escrituras en PostgreSQL se registran en la **misma transacción**, así
que no hay cambio sin entrada ni entrada sin cambio. Una petición que falla
(400, 404, 409…) no registra nada. Repetir el `PATCH` de una alerta ya
resuelta o una edición sin cambios auditables no genera una entrada.
`usuario.cambiar_password` registra el reemplazo del hash y la
invalidación de sesiones de la cuenta como una sola acción, sin guardar
ninguno de los valores de contraseña. Al eliminar un dispositivo,
`dispositivo.eliminar` cubre su borrado y el de sus enlaces por cascada.
`enlace.eliminar` corresponde al borrado explícito mediante su ruta.

Quedan fuera de la bitácora las lecturas, el cierre de sesión, la prueba de
conectividad (no cambia datos); el mensaje de prueba de WhatsApp (queda en su
historial); lo que hace el monitoreo solo (abrir y
resolver alertas, crear tickets automáticos, notificaciones); y el primer
admin creado con `bootstrap-admin` desde la consola.

**Campos:** `usuarioId` y `usuarioNombre` se toman del usuario de la sesión
autenticada en el momento de la acción. Permanecen disponibles aunque ese
usuario cambie de nombre o se elimine. `createdAt` se devuelve en UTC con
sufijo `Z`.

**Errores:** 400 si `usuarioId`, `recurso`, `recursoId`, `limit` o
`cursor` son inválidos, o si llega `recursoId` sin `recurso`; 401 sin
sesión; 403 para operadores y lectores (`Solo un administrador puede hacer esto.`);
500 si falla la consulta. Los errores usan `{"message":"…"}`.

**Almacenamiento:** la migración `00015` crea
`audit_log(id, user_id, user_name, accion, recurso, recurso_id, detalle JSONB,
created_at)`. `user_id`, `user_name` y `recurso_id` se guardan como datos
históricos. La migración `00016` agrega `configuracion` al `CHECK` de
recursos admitidos y la `00022` agrega `notificacion_whatsapp`. Se mantienen los índices por
`(user_id, id DESC)`, `(recurso, id DESC)` y
`(recurso, recurso_id, id DESC)`. No hay borrado automático de entradas
antiguas.

## Configuración del monitoreo

| Método y ruta | Acceso | Resultado |
|---|---|---|
| GET `/api/configuracion` | Admin con sesión y CSRF | 200 con los ajustes efectivos. |
| PATCH `/api/configuracion` | Admin con sesión y CSRF | 200 con los ajustes efectivos después de aplicar los campos enviados. |

**Integración con Vue.** Envía `X-CSRF-Protection: 1` en **ambas solicitudes**.
El cliente actual agrega esa cabecera automáticamente para las escrituras.
Para consultar la pestaña Configuración, agrega la cabecera explícitamente
al GET. Usa la cookie de sesión y un origen permitido cuando el navegador
envíe `Origin`.

| Campo | Predeterminado | Valores admitidos |
|---|---|---|
| `intervaloMonitoreo` | `"1m0s"` (60 segundos) | Duración de Go como cadena, de `1s` a `24h` inclusive. Acepta fracciones de segundo y devuelve la forma normalizada. |
| `umbralFallosAlerta` | `3` | Entero JSON de `2` a `100` inclusive. |
| `umbralAltoPct` | `80` | Entero de `1` a `99`, menor que `umbralMuyAltoPct`. CPU o memoria que abre la alerta de nivel bajo. |
| `umbralMuyAltoPct` | `95` | Entero de `2` a `100`, mayor que `umbralAltoPct`. Abre la alerta de nivel medio. |
| `muestrasUmbral` | `3` | Entero de `1` a `100`. Muestras seguidas sobre el umbral para abrir. |
| `margenResolucionPct` | `5` | Entero de `1` a `99`, menor que `umbralAltoPct`. La alerta se resuelve por debajo de umbral − margen. |
| `muestrasResolucion` | `2` | Entero de `1` a `100`. Muestras seguidas por debajo de umbral − margen para resolver. |

```http
PATCH /api/configuracion
Content-Type: application/json
X-CSRF-Protection: 1

{"intervaloMonitoreo":"90s"}
```

```json
{"intervaloMonitoreo":"1m30s","umbralFallosAlerta":3,"umbralAltoPct":80,"umbralMuyAltoPct":95,"muestrasUmbral":3,"margenResolucionPct":5,"muestrasResolucion":2}
```

Envía uno o varios campos. Las reglas entre umbrales se revisan contra los
valores guardados más los enviados: por ejemplo, `{"umbralAltoPct":5}` da
400 si el margen guardado es 5. Los umbrales de CPU y memoria siempre se
leen de PostgreSQL (no tienen variable de entorno), así las dos réplicas
responden y aplican el mismo valor. Los campos omitidos conservan su valor efectivo.
Un ajuste que coincide con su valor efectivo devuelve 200 sin crear una
sobrescritura ni una entrada de auditoría. Se devuelve 400 ante un cuerpo
vacío, JSON inválido, campos desconocidos, valores nulos, tipos incorrectos
o valores fuera de rango. Se devuelve 401 sin sesión, 403 por rol
insuficiente o CSRF, 415 si PATCH carece de `Content-Type: application/json`
y 500 si falla la escritura. Los errores usan `{"message":"…"}` en español.

**Precedencia por campo.** Primero se usa el valor guardado en PostgreSQL.
En su ausencia se usa `MONITOR_INTERVAL` o
`MONITOR_ALERT_FAILURE_THRESHOLD`, y si la variable está vacía se usa el
predeterminado. Al arrancar, el backend carga los valores persistidos y
valida el respaldo de entorno de cada campo que lo necesita. La API también
funciona con `MONITOR_ENABLED=false` y el colector sigue apagado. La
activación, los IDs de equipos, las redes permitidas y denegadas, los puertos
RESTCONF, el timeout, la concurrencia y la política de conectividad se
controlan desde el entorno del backend.

**Aplicación.** Se publican los ajustes en el proceso una vez confirmada
la transacción de PostgreSQL. Cada ciclo utiliza una sola instantánea.
Si cambia el intervalo durante la espera, se calcula el próximo ciclo a
partir del fin del último, sin solapar sondeos. El umbral se usa desde el
siguiente ciclo y puede contar la racha vigente. Editar los ajustes por sí
solo no genera ni resuelve alertas. La topología aplica tres veces el
intervalo efectivo para evaluar la antigüedad de las muestras.

La aplicación inmediata corresponde a la instancia que atiende el cambio.
Las otras instancias no reciben avisos de actualización. Cargan la
configuración persistida al reiniciarse o al atender un PATCH de esta ruta.

**Auditoría.** Un cambio efectivo registra `configuracion.editar` sobre
`configuracion` con `recursoId=1`, en la misma transacción. Si falla la
auditoría, se revierte el ajuste y la configuración activa del proceso se
conserva. Se puede consultar con `GET /api/auditoria?recurso=configuracion`.

## Configuración de WhatsApp

| Método y ruta | Acceso | Resultado |
|---|---|---|
| GET `/api/configuracion/whatsapp` | Admin con sesión y CSRF | 200 con los ajustes. |
| PATCH `/api/configuracion/whatsapp` | Admin con sesión y CSRF | 200 con los ajustes después del cambio. |

```json
{"activo":true,"niveles":["medio","critico","estable"],"antispamMinutos":15}
```

| Campo | Predeterminado | Valores admitidos |
|---|---|---|
| `activo` | `true` | Switch global. Al apagarlo no se encola nada y los mensajes pendientes quedan como `fallido`. |
| `niveles` | `["medio","critico","estable"]` | Lista con `bajo`, `medio`, `critico` y `estable`. Debe incluir al menos uno distinto de `estable`. Se devuelve sin repetidos y en ese orden. |
| `antispamMinutos` | `15` | Entero de `0` a `1440`. Dentro de ese tiempo no se repite la misma alerta del mismo equipo a la misma persona; `0` lo desactiva. |

`estable` solo llega a quien se le encoló la apertura de esa alerta: una alerta
de nivel bajo que no se avisó tampoco manda su recuperación. Los niveles se
aplican al crear el aviso; los mensajes que ya estaban en la cola salen igual.
El mensaje de prueba no depende de los niveles, pero sí de `activo`.

Se guardan en `whatsapp_ajustes` y se leen de PostgreSQL en cada aviso y en
cada ciclo de envío, así las dos réplicas respetan el mismo valor sin
reiniciar. `PATCH` acepta uno o varios campos y conserva los omitidos. Sin
cambios reales no escribe en la bitácora. Errores: los mismos que
`/api/configuracion`.

## Convenciones propuestas

- Mantener JSON y el campo de error `message`. Devolver 401 sin sesión, 403 cuando el rol carezca de permiso y 404 para un recurso inexistente o fuera del alcance del usuario.
- Usar IDs numéricos y fechas ISO 8601 UTC. Las listas nuevas aceptan `limit` y `cursor`, con respuesta `{items,nextCursor}`. Mantener el arreglo actual de dispositivos hasta acordar el cambio de contrato.
- Representar mediciones ausentes con `null` y separar la hora de observación de la fecha de edición. Acotar el tamaño de las respuestas, el rango temporal y la granularidad.
- Aplicar los permisos en el servidor. Reutilizar la sesión revocable y los controles CSRF de las rutas actuales. Las respuestas excluyen hashes, contraseñas y credenciales de sondas.

## Endpoints previstos

No quedan rutas propuestas pendientes en este contrato. Los reportes en PDF
y XLSX siguen pendientes de acuerdo.

## Aplicación web en producción

Con la compilación `pulso_web`, Fiber sirve los archivos incorporados de
Vite por el mismo puerto que la API. `GET` devuelve los archivos existentes
con su tipo MIME y `HEAD` devuelve sus cabeceras sin cuerpo. La raíz y las
rutas de navegación de la SPA, como `/alertas`, `/dispositivos/1`,
`/reportes` y `/configuracion`, sirven `index.html`.

El fallback se aplica a rutas sin extensión y excluye `/assets`, las rutas
que apuntan a directorios y los prefijos `/api`, `/healthz` y `/readyz`
(sin distinguir mayúsculas). Los recursos estáticos ausentes devuelven 404.
El servidor web admite solo `GET` y `HEAD`. Las solicitudes reservadas y los
demás métodos siguen el enrutamiento de Fiber y el formato JSON de error
existente. Por ejemplo, `GET /api/no-existe` devuelve 404 con
`{"message":"recurso no encontrado"}`.

La compilación sin la etiqueta `pulso_web` sirve la API y las sondas. En
desarrollo, Vite sirve la web y reenvía esas solicitudes al backend.

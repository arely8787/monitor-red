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

Las lecturas de dispositivos requieren una sesión de `admin` o `lector`.
Crear, editar y eliminar requiere `admin` y la cabecera de protección CSRF.
Los errores tienen la forma `{"message":"…"}`. El CRUD usa 400 para entradas
inválidas, 404 para IDs inexistentes, 409 para IP o hostname duplicado y
500 para errores inesperados.

## Autenticación y usuarios implementados

| Método y ruta | Acceso | Entrada y resultado |
|---|---|---|
| POST `/api/auth/login` | Público, con protección CSRF | JSON `{email,password}`. 200 con el perfil y cookie de sesión. 401 genérico para credenciales inválidas o cuenta inactiva. 429 al superar el límite. |
| POST `/api/auth/logout` | Admin y lector, con protección CSRF | Invalida la sesión en Redis y expira la cookie. 204. |
| GET `/api/auth/me` | Admin y lector | 200 con el perfil vigente. |
| GET `/api/usuarios?cursor=0&limit=50` | Admin | 200 con `{items,nextCursor}`. El límite acepta 1–100. `nextCursor` es un ID o `null`. |
| GET `/api/usuarios/:id` | Admin | 200 con el perfil consultado. |
| POST `/api/usuarios` | Admin, con protección CSRF | JSON `{email,nombre,rol,password}`. 201 con el perfil. |
| PATCH `/api/usuarios/:id` | Admin, con protección CSRF | JSON con al menos uno de `email`, `nombre`, `rol` o `activo`. 200 con el perfil actualizado. |
| PUT `/api/usuarios/:id/password` | Admin, con protección CSRF | JSON `{password}`. Reemplaza el hash e invalida sesiones. 204. |

El perfil es `{id,email,nombre,rol,activo}`. Los roles válidos son `admin`
y `lector`. Se devuelven 401 al faltar una sesión vigente y 403 por rol
insuficiente o rechazo CSRF. La API devuelve 409 para correos duplicados y al
intentar desactivar o degradar al último administrador activo. El correo se
normaliza a minúsculas. Las contraseñas nuevas se almacenan con bcrypt y
requieren al menos 12 caracteres y un máximo de 72 bytes. Cambiar el correo,
rol, contraseña o estado invalida todas las sesiones anteriores de esa cuenta.
Un cambio de nombre conserva la sesión. El límite de login es de 20 intentos
por IP y 5 por combinación de IP y correo cada 60 segundos.

La cookie `monitor_red_session` es `HttpOnly`, `SameSite=Lax`, de alcance
`/` y `Secure` con HTTPS de producción. Redis conserva la sesión durante
`SESSION_TTL` sin renovarla en cada petición. Envía
`X-CSRF-Protection: 1` en login, logout y todas las escrituras autenticadas.
Cuando el navegador envía `Origin`, debe coincidir con un origen de
`CORS_ALLOW_ORIGINS`. Usa `credentials: 'include'` al consumir la API
desde el puerto de Vite y el mismo hostname en ambas URLs. En producción
sirve Pulso y la API bajo el mismo sitio HTTPS.

Ejemplo de login con valores ilustrativos.

```http
POST /api/auth/login
Content-Type: application/json
X-CSRF-Protection: 1
Origin: http://localhost:3000

{"email":"admin@example.test","password":"<contraseña de prueba>"}
```

```json
{"id":1,"email":"admin@example.test","nombre":"Admin de prueba","rol":"admin","activo":true}
```

Ejemplo de actualización con la cookie establecida por el navegador.

```http
PATCH /api/usuarios/2
Content-Type: application/json
X-CSRF-Protection: 1

{"nombre":"Lectura de prueba","activo":false}
```

```json
{"id":2,"email":"lector@example.test","nombre":"Lectura de prueba","rol":"lector","activo":false}
```

## Dispositivos

La escritura de dispositivos acepta `nombre`, `ip`, `tipo`, `ubicacion`, `metodo`, `descripcion`, `fabricante` y `modelo`. `tipo` admite `router|switch|servidor` y `metodo` admite `ping|snmp|restconf`. Se acepta `comunidadSnmp` por compatibilidad y se descarta. La respuesta devuelve `id`, `nombre`, `ip`, `tipo`, `ubicacion`, `estado`, `cpu`, `memoria`, `uptime`, `metodo`, `fabricante`, `modelo` y `ultimoPing`. Hoy las métricas se devuelven como cero y `ultimoPing` contiene la fecha de edición. Pulso debe tratarlos como valores provisionales hasta que haya sondeo real.

## Convenciones propuestas

- Mantener JSON y el campo de error `message`. Devolver 401 sin sesión, 403 cuando el rol carezca de permiso y 404 para un recurso inexistente o fuera del alcance del usuario.
- Usar IDs numéricos y fechas ISO 8601 UTC. Las listas nuevas aceptan `limit` y `cursor`, con respuesta `{items,nextCursor}`. Mantener el arreglo actual de dispositivos hasta acordar el cambio de contrato.
- Representar mediciones ausentes con `null` y separar la hora de observación de la fecha de edición. Acotar el tamaño de las respuestas, el rango temporal y la granularidad.
- Aplicar los permisos en el servidor. Reutilizar la sesión revocable y los controles CSRF de las rutas actuales. Las respuestas excluyen hashes, contraseñas y credenciales de sondas.

## Endpoints previstos

Las rutas siguientes siguen propuestas. Los permisos se aplicarán al
implementar cada módulo.

| Método y ruta | Permiso propuesto | Entrada y resultado |
|---|---|---|
| GET `/api/dispositivos/:id/metricas` | Admin y lector | `desde`, `hasta`, `resolucion`, paginación. Muestras `{sampledAt,available,cpuPercent,memoryPercent,interfaces}`. |
| GET `/api/dashboard` | Admin y lector | `periodo=dia|semana|mes`. Devuelve totales por estado, alertas abiertas y series agregadas con fecha y valor. |
| GET `/api/topologia` | Admin y lector | `{nodos,enlaces}`. Nodos por ID de dispositivo. Enlaces con IDs de extremos, interfaces y estado observado. |
| GET `/api/alertas` | Admin y lector | Lista con filtros de dispositivo, estado y severidad. Registros con ID, dispositivo, tipo, severidad, inicio y resolución. |
| PATCH `/api/alertas/:id` | Admin | `{estado:"resuelta"}`. 200 con estado y hora de resolución. |
| GET `/api/notificaciones` | Admin y lector | Bandeja del usuario autenticado. Filtro de lectura. |
| PATCH `/api/notificaciones/:id` | Admin y lector, solo propias | `{leida:true}`. 200 con el registro actualizado. |
| POST `/api/notificaciones/leer-todas` | Admin y lector, solo propias | Marca la bandeja propia como leída. 204. |
| GET `/api/tickets` y `/api/tickets/:id` | Admin y lector | Admin consulta todos. Lector consulta tickets propios o asignados. Campos con IDs de creador y asignado, prioridad, estado y fechas. |
| POST `/api/tickets` | Admin | `{titulo,descripcion,prioridad,asignadoA}`. 201 con ticket. El servidor fija el creador. |
| PATCH `/api/tickets/:id` | Admin | Actualiza campos, asignación o estado. 200 con ticket. |
| GET `/api/tickets/:id/comentarios` | Admin y lector con acceso al ticket | Lista con `{id,authorId,texto,createdAt}`. |
| POST `/api/tickets/:id/comentarios` | Admin | `{texto}`. 201 con comentario. El servidor fija el autor. |
| GET `/api/reportes` | Admin y lector | `desde`, `hasta`, `deviceId`. JSON paginado por defecto. Se propone descarga CSV con `formato=csv` y nombre de archivo en `Content-Disposition`. PDF y XLSX quedan pendientes de acuerdo. |

La selección de permisos para el lector en tickets y comentarios queda sujeta a aprobación funcional antes de implementar esas rutas.

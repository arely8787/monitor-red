# Contrato de la API de monitor-red

## Estado actual

| Método | Ruta | Resultado |
|---|---|---|
| GET | `/healthz` | 200 con `{"status":"ok"}` si responde el proceso. |
| GET | `/readyz` | 200 con `{"status":"ok"}` si PostgreSQL responde al ping. 503 con `{"status":"unavailable"}` si falla o vence el plazo. |
| GET | `/api/dispositivos` | 200 con un arreglo. Actualmente devuelve el catálogo completo. |
| GET | `/api/dispositivos/:id` | 200 con un dispositivo. |
| POST | `/api/dispositivos` | 201 con el dispositivo creado. |
| PUT | `/api/dispositivos/:id` | 200 con el dispositivo actualizado. Recibe los campos editables completos. |
| DELETE | `/api/dispositivos/:id` | 204 sin cuerpo. La FK recuperada elimina las muestras por cascada. |

La API actual carece de control de acceso. Mantenerla en un entorno de desarrollo o una red privada. Los errores se devuelven como `{"message":"…"}`. El CRUD usa 400 para entradas inválidas, 404 para IDs inexistentes, 409 para IP o hostname duplicado y 500 para errores inesperados.

La escritura de dispositivos acepta `nombre`, `ip`, `tipo`, `ubicacion`, `metodo`, `descripcion`, `fabricante` y `modelo`. `tipo` admite `router|switch|servidor` y `metodo` admite `ping|snmp|restconf`. Se acepta `comunidadSnmp` por compatibilidad y se descarta. La respuesta devuelve `id`, `nombre`, `ip`, `tipo`, `ubicacion`, `estado`, `cpu`, `memoria`, `uptime`, `metodo`, `fabricante`, `modelo` y `ultimoPing`. Hoy las métricas se devuelven como cero y `ultimoPing` contiene la fecha de edición. Pulso debe tratarlos como valores provisionales hasta que haya sondeo real.

## Convenciones propuestas

- Mantener JSON y el campo de error `message`. Devolver 401 sin sesión, 403 cuando el rol carezca de permiso y 404 para un recurso inexistente o fuera del alcance del usuario.
- Usar IDs numéricos y fechas ISO 8601 UTC. Las listas nuevas aceptan `limit` y `cursor`, con respuesta `{items,nextCursor}`. Mantener el arreglo actual de dispositivos hasta acordar el cambio de contrato.
- Representar mediciones ausentes con `null` y separar la hora de observación de la fecha de edición. Acotar el tamaño de las respuestas, el rango temporal y la granularidad.
- Aplicar los permisos en el servidor. La sesión propuesta usa una cookie segura y revocable. Las operaciones de escritura autenticadas requieren protección CSRF. Las respuestas excluyen hashes, contraseñas y credenciales de sondas.

## Endpoints previstos

Salvo el CRUD indicado arriba, las rutas de esta tabla son propuestas. Los permisos se aplicarán al implementar autenticación.

| Método y ruta | Permiso propuesto | Entrada y resultado |
|---|---|---|
| POST `/api/auth/login` | Público | `{email,password}`. 200 con perfil `{id,email,nombre,rol}` y cookie de sesión. 401 para credenciales inválidas y 429 para solicitudes limitadas. |
| POST `/api/auth/logout` | Admin y lector | Revoca la sesión y limpia la cookie. 204. |
| GET `/api/auth/me` | Admin y lector | 200 con el perfil de la sesión. |
| GET / POST `/api/usuarios` | Admin | Lista perfiles o crea un usuario con `{email,nombre,password,rol}`. 200 o 201. 409 para email duplicado. |
| PATCH `/api/usuarios/:id` | Admin | Campos de perfil y rol editables. 200 con perfil actualizado. Los cambios de rol deben invalidar las sesiones afectadas. |
| GET `/api/dispositivos` y `/api/dispositivos/:id` | Admin y lector | CRUD existente. Se propone incluir `descripcion`, `sampledAt` y métricas anulables cuando haya telemetría. |
| POST `/api/dispositivos`, PUT y DELETE `/api/dispositivos/:id` | Admin | CRUD existente. Acordar archivo de dispositivos antes de cambiar la semántica de borrado. |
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

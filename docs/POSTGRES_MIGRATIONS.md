# Migraciones PostgreSQL

El archivo `00001_create_devices.sql` se conserva intacto. Las versiones 2 a 5
son una reconstrucción del esquema final a partir de
`monitor_red_estructura.sql`. La agrupación respeta dependencias y no representa
el orden histórico original.

| Versión | Up | Down |
|---|---|---|
| 00002 | Crea usuarios y restricciones de correo y rol. | Elimina la tabla de usuarios después de revertir sus dependientes. |
| 00003 | Agrega los cuatro campos RESTCONF a dispositivos. | Retira los cuatro campos en orden inverso. |
| 00004 | Crea muestras, su índice temporal y alertas. | Elimina alertas y muestras. |
| 00005 | Crea notificaciones, tickets, asignaciones y comentarios. | Elimina primero los comentarios y luego tickets y notificaciones. |

La versión `00006` es posterior a la reconstrucción. Agrega `active` y
`session_version` a usuarios, con valores iniciales `true` y `1` para las
cuentas existentes. Respalda y verifica un clon antes de aplicarla a una
base recuperada.

La versión `00007` permite `available=NULL` en `metric_samples` para
observaciones indeterminadas y añade `diagnostic_code`. Las muestras existentes
conservan su disponibilidad y tienen diagnóstico nulo. El Down se rechaza
mientras haya observaciones indeterminadas, ya que convertirlas a booleanos
cambiaría su significado.

La versión `00008` agrega `tickets.alert_id`, anulable y único para
cada alerta vinculada. Los tickets existentes conservan su contenido y
quedan sin vínculo. Eliminar una alerta deja el ticket y sus comentarios
intactos. El Down retira los vínculos y conserva los registros.

La versión `00016_create_monitor_settings.sql` crea `monitor_settings` con
una sola fila. Las columnas anulables guardan el intervalo en nanosegundos
(entre 1 segundo y 24 horas) y el umbral de fallos (2 a 100). La fila inicial
usa los respaldos de entorno o los valores predeterminados de la API.
La migración también incorpora `configuracion` a los recursos admitidos por
`audit_log`. Aplica el Up antes de iniciar el backend de la Tarea 14.

El Down elimina la tabla de ajustes y restaura la restricción anterior de
`audit_log` solo si no existen entradas con `recurso='configuracion'`. Si
existe alguna, PostgreSQL rechaza la reversión y conserva el esquema, la
configuración, la versión y el historial. Conserva las entradas de bitácora
al planificar cualquier cambio de esquema posterior.

La versión `00022_whatsapp_retencion.sql` agrega `whatsapp_ajustes.ultima_limpieza`
y el recurso `notificacion_whatsapp` a `audit_log`. Su Down también se rechaza
si la bitácora ya tiene entradas de ese recurso (la limpieza diaria crea una).

La versión `00023_whatsapp_niveles.sql` agrega `whatsapp_ajustes.niveles`, los
niveles que generan mensaje. Las bases existentes quedan con `medio`, `critico`
y `estable`: el nivel `bajo` deja de enviarse hasta que se active. El Down
retira la columna.

Las migraciones usan las transacciones de Goose. Los Down evitan `DROP CASCADE`
y son destructivos para las tablas o columnas retiradas. Úsalos solamente en
bases descartables. Para corregir una base recuperada después de una
verificación, planifica una migración nueva hacia adelante y una copia
restaurable. Los Down reconstruidos no deben aplicarse a bases con el historial
original.

En una base vacía, ejecuta `app migrate` antes de arrancar el servidor. En una
base que ya tiene 1–5 registradas como aplicadas, Goose omite esas versiones.
Goose administra su propia tabla de historial. Antes de conectar datos
recuperados, compara el esquema del clon autorizado con el de una base nueva y
comprueba las versiones aplicadas en lectura. Un no-op de Goose no valida el
DDL registrado.

La comparación de estructura puede reproducirse importando solo el volcado
estructural en una base descartable y comparándolo con una segunda base migrada por Goose hasta la versión 5. Genera ambos volcados con la misma versión
de `pg_dump --schema-only --no-owner --no-privileges --no-comments`. Excluye
las líneas de control `\\restrict` y `\\unrestrict` que contienen un valor
aleatorio o fija el mismo `--restrict-key` para ambos volcados. PostgreSQL
puede volver a expresar el cast de un arreglo `varchar[]` a `text[]` como
casts por elemento al restaurar un CHECK. Compara también la columna, el
operador y los valores de los CHECK de estado, método y tipo de dispositivos,
y de rol de usuarios.

Para ensayar el comportamiento con versiones 1–5 aplicadas sin
datos privados, clona la base de prueba migrada a 5 con `createdb --template` y
comprueba que `app migrate` conserva las filas de 1–5 y agrega las versiones 6–8.

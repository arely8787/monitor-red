# 02 · Plan restante

Orden recomendado: **F5 → F6 → F7 → F8 → F9**. Cada fase es un commit pequeño en
`integracion-frontend`, con `type-check`, `build-only`, revisión a 375 px y escritorio con admin y
lector, y un mensaje de handoff al final.

Referencias de patrón ya hechas: `pages/Dispositivos.vue` (lista con filtros y estados),
`pages/DispositivoDetalle.vue` (detalle con 404), `pages/Administracion.vue` (cursor "cargar
más", formularios, 409), `composables/useTablero.ts` (sondeo sin traslapes).

Capa de API ya lista y sin usar del todo: `src/api/alertas.ts` y `src/api/tickets.ts`.

---

## F5 · Alertas reales

**Archivo:** `src/pages/Alertas.vue` (hoy usa `data/mock`).

Qué hacer:

- Listar con `alertasApi.pagina()` y cursor ("cargar más"). Filtros por `estado`
  (abierta/resuelta), `severidad` y `deviceId`; los filtros viajan como query del backend, no se
  filtra solo la primera página en el cliente.
- Pestaña o resumen de **activas** con `alertasApi.activas()` (recorre todas las páginas) para que
  los conteos sean totales reales.
- Cada alerta muestra: equipo (`dispositivo`; si `deviceId` es `null`, aclarar "equipo eliminado"
  y no enlazar), tipo con `tipoAlerta()`, severidad con `severidadInfo`, `inicio`, duración (en
  vivo si sigue abierta) y `resolvedAt`.
- Enlace al equipo (`/dispositivos/:id`) y al ticket vinculado (`ticketsApi.pagina({ alertId })`,
  como ya hace `IncidentSpotlight.vue`).
- **Resolver** solo para admin (`alertasApi.resolver(id)`), con confirmación vía `lib/swal.ts`.
  Explicar que si el equipo sigue caído, el monitoreo puede abrir otra alerta.
- Estados: cargando (`.skeleton`), vacío ("Sin alertas abiertas" es buena noticia, no error),
  error distinto del vacío con reintento, 403/401 manejados por el cliente.
- Refresco: sondeo de 30 s sin traslapes y con pausa en pestaña oculta (copia el patrón de
  `useTablero`), o un botón "Actualizar" si se prefiere no sondear aquí.

Aceptación:

- Con la receta de "Datos reales en local", apagar el contenedor abre una alerta que aparece en
  Alertas sin recargar (o al actualizar), y al encenderlo se marca resuelta sola.
- El lector ve todo pero no ve el botón Resolver. Un PATCH forzado como lector devuelve 403 y la
  UI lo explica.

Commit: `feat(frontend): integrar alertas reales`

---

## F6 · Tickets reales

**Archivo:** `src/pages/Tickets.vue` (hoy usa un arreglo local).

Qué hacer:

- Lista con `ticketsApi.pagina()` y filtros del backend: `estado`, `prioridad`, `asignadoA`,
  `alertId`. Vista por estado (tablero o pestañas) respetando el diseño actual.
- Detalle con comentarios (`ticketsApi.comentarios(id)`) y alta de comentario
  (`ticketsApi.comentar`).
- Admin: crear ticket manual (`ticketsApi.crear`) y actualizar estado, prioridad y responsable
  (`ticketsApi.actualizar`, PATCH parcial). El selector de responsable usa `usuariosApi.listar()`
  (solo admin puede listarlos; el lector ve el nombre que venga en el ticket).
- Revisa en `docs/API_CONTRACT.md` qué puede hacer el lector (por ejemplo, si puede comentar). No
  supongas: si el contrato no lo dice, prueba contra el backend y documenta lo observado.
- Tickets automáticos: mostrar el origen (alerta vinculada con enlace) y que no tienen
  responsable hasta que alguien lo asigne.
- Estados de carga, vacío, error y 404 (ticket inexistente).

Aceptación:

- La caída provocada genera un ticket automático visible aquí con su alerta enlazada.
- Admin crea, cambia estado y asigna; el lector ve y, solo si el contrato lo permite, comenta.
- Nada se guarda localmente: recargar muestra lo mismo que el backend.

Commit: `feat(frontend): integrar tickets reales`

---

## F7 · Retirar datos simulados del shell

Objetivo: que **ninguna pantalla** muestre números inventados. Inventario exacto (ver tabla en
`01_ESTADO_ACTUAL.md`):

| Pieza | Cambio |
|---|---|
| `AppSidebar.vue`, `BottomNav.vue` | Insignia de alertas = número real de alertas activas. Quitar la insignia fija de notificaciones (3). |
| `NavPeek.vue` | Conteos reales (equipos por estado, alertas activas) o retirar los datos que no existan. |
| `WatchList.vue` | "Bajo vigilancia" con equipos reales en estado caído o con alerta abierta. Sin CPU: no se mide. |
| `SideMonitor.vue` | Latencia, jitter y pérdida **no existen** en la API. Retirar el componente o dejar un estado honesto ("aún no se mide"). Recomendado: retirar del sidebar. |
| `CommandPalette.vue` | Buscar equipos reales con `dispositivosApi` (con caché ligera), alertas y tickets si conviene. |
| `AppShell.vue` | Quitar la etiqueta "Datos de ejemplo" y el punto rojo fijo de la campana (ponerlo solo si hay algo real que avisar). |
| `NetworkTopology.vue`, `dashboard/PulseStrip.vue` | Ya no se usan. Borrarlos (Git los conserva en la historia). |
| `useLiveNetwork.ts`, `data/history.ts`, `data/mock.ts` | Borrar cuando la búsqueda de abajo no devuelva nada. |
| `pages/index.vue` | Borrar (ejemplo de Vuetify sin ruta). |
| `Notificaciones.vue`, `Reportes.vue` | Si F8 no se puede hacer aún, dejar estado honesto "Pendiente de API" como en Bitácora. |

Recomendación técnica: un store o composable compartido (por ejemplo `useResumenRed`) que haga
**una sola** consulta periódica de equipos y alertas activas para sidebar, barra inferior, NavPeek
y WatchList, en vez de que cada pieza sondee por su cuenta. Puede reutilizar lógica de
`useTablero`. Debe detenerse al cerrar sesión y pausarse con la pestaña oculta.

Verificación final:

```bash
cd frontend/src
grep -rn "data/mock\|data/history\|useLiveNetwork\|Math.random" --include=*.vue --include=*.ts .
# Debe quedar vacío (salvo usos legítimos de Math.random que no sean datos, documentados).
```

Aceptación: con el backend sin equipos, todo muestra vacíos honestos; con backend caído, errores
claros; en ningún caso aparecen números que la API no dio.

Commit: `refactor(frontend): retirar datos simulados del shell`

---

## F8 · Notificaciones y reportes (depende de Arely)

- **Notificaciones:** no hay endpoint. Mientras no exista, opción honesta: derivarlas de alertas
  y tickets recientes **solo si se presenta como "actividad reciente"**, sin estado leído/no leído
  inventado. Si Arely publica `/api/notificaciones`, integrar lectura y marcar como leída.
- **Reportes:** no hay endpoint. Se puede ofrecer un reporte de disponibilidad calculado en el
  cliente a partir de muestras reales (como ya hace el dashboard), con su rango y su metodología
  visibles, y exportación CSV local. Si Arely publica `/api/reportes`, migrar a eso.
- Si ninguna de las dos opciones convence a Ian, dejar "Pendiente de API" y pasar a F9.

Commit: `feat(frontend): integrar notificaciones y reportes` (o `docs` si solo se documenta).

---

## F9 · Pruebas y cierre

- Recorrido completo con admin y lector en 375 px, 768 px y escritorio.
- Backend caído, sesión vencida (borrar cookie), 403 forzado, listas vacías, listas largas (más
  de 100 elementos para probar cursores).
- Caída real provocada de punta a punta: alerta → ticket automático → resolución sola.
- `type-check`, `build-only`, `eslint` limpio en los archivos tocados.
- Actualizar `NOTAS.md` o un `frontend/README.md` con cómo correr y probar.
- Avisar a Ian para que decida actualizar `main`/`master` (avance rápido, sin forzar).

Commit: `test(frontend): validar integración completa` (o `docs(frontend): …` si solo es
documentación).

---

## Backend pendiente de Arely (B1–B6)

Del `PULSO_HANDOFF.md` original. **No los implementes tú** salvo que Ian lo pida; intégralos
cuando aparezcan en `origin/recuperacion-backend`.

| Fase | Qué | Impacto en el frontend |
|---|---|---|
| B1 | Ajustes de contrato: devolver `descripcion`, `""` en lugar de `"—"`, `createdAt` en perfiles | Quitar el aviso de `DeviceForm`, mostrar "miembro desde" |
| B2 | `/api/dashboard` (resumen en una llamada) | `useTablero` puede simplificarse |
| B3 | Métricas CPU, RAM e interfaces | Reemplazar los "aún no se mide" del Dashboard y del detalle |
| B4 | `/api/topologia` con enlaces reales | `MapaEquipos` puede dibujar enlaces |
| B5 | Notificaciones | F8 |
| B6 | Reportes, bitácora de auditoría y configuración | F8 y las pestañas de Administración |

Cuando aparezca algo nuevo: lee el diff de `docs/API_CONTRACT.md`, adapta `src/api/*`, cambia la
UI de "no se mide" a datos reales y verifica con datos reales.

---

## Datos reales en local (receta)

1. En `backend/.env` (local, nunca versionado):

   ```
   MONITOR_ENABLED=true
   MONITOR_INTERVAL=15s
   MONITOR_DEVICE_IDS=<ids de los equipos de prueba>
   MONITOR_ALLOWED_CIDRS=<IP de prueba>/32,<otra>/32
   ```

   Revisa los nombres exactos y valores por defecto en `backend/.env.example` y en el contrato.

2. Crea un contenedor objetivo en la red de Compose con IP fija:

   ```bash
   docker network ls                         # busca la red de monitor-red
   docker network inspect <red> --format '{{(index .IPAM.Config 0).Subnet}}'
   docker run -d --name pulso-prueba-objetivo --network <red> --ip <IP libre de esa subred> \
     alpine sleep infinity
   ```

3. Desde monitor-red (admin), registra equipos con prefijo **"PRUEBA"**:
   - el contenedor objetivo (responde),
   - la puerta de enlace de esa red (responde),
   - `192.0.2.10` (IP de documentación; nunca responde → `available:false`).

   Pon sus IDs en `MONITOR_DEVICE_IDS`, sus IP en `MONITOR_ALLOWED_CIDRS` y reinicia el backend:
   `docker compose --env-file backend/.env up -d backend`.

4. Espera unas muestras y luego provoca la caída:

   ```bash
   docker stop pulso-prueba-objetivo     # tras ~3 fallos: alerta crítica + ticket automático
   docker start pulso-prueba-objetivo    # la alerta se resuelve sola
   ```

   La alerta solo se abre si el equipo tuvo antes una muestra disponible.

No uses IP reales de otras redes ni equipos que no sean tuyos.

---

## Plantilla del mensaje de handoff (al terminar cada fase)

```
Fase: F#
Rama y commit: integracion-frontend @ <hash>
Qué cambió: <pantallas y archivos>
Endpoints usados: <método ruta>
Cómo probar: <pasos cortos, roles>
Resultado de pruebas: <type-check, build, navegador, móvil>
Datos simulados retirados: <lista o "ninguno">
Bloqueos o huecos del contrato: <ruta, respuesta observada, respuesta necesaria, motivo>
Siguiente fase: F#
```

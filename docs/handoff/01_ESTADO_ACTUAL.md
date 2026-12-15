# 01 · Estado actual (corte: 2 de diciembre de 2026)

## Actualización: F5–F8 hechas (2 de diciembre de 2026, tarde)

En `integracion-frontend`, sobre `95dd902`:

| Fase | Resultado |
|---|---|
| F5 | `Alertas.vue` real: cursor, filtros al backend en la URL, resumen de abiertas (todas las páginas), detalle `?alerta=ID` con 404, resolver solo admin, sondeo 30 s. |
| F6 | `Tickets.vue` real: cursor, filtros (estado, prioridad, responsable, alerta), detalle `?ticket=ID`, crear, editar, estado, prioridad, responsable y comentarios (solo admin). |
| F7 | Sin datos simulados en el marco: `useResumenRed` (una consulta compartida), insignias reales, "Bajo vigilancia" real, buscador real. Borrados `data/mock`, `data/history`, `useLiveNetwork`, `SideMonitor`, `NetworkTopology`, `PulseStrip`, `pages/index.vue`, `Pronto.vue`. |
| F8 | Notificaciones = actividad reciente real (sin leído/no leído). Reportes = incidentes calculados con alertas reales + CSV. `/perfil` con datos de la sesión. |

La búsqueda de `data/mock|data/history|useLiveNetwork|Math.random` en
`frontend/src` queda vacía. Verificado con caídas reales (alerta → ticket
automático → resolución sola y manual), admin y lector, 375 px y escritorio,
backend caído, `type-check` y `build-only`.

Huecos del contrato observados (para Arely):

1. `GET /api/alertas` no trae el ticket vinculado: hace falta una petición por
   alerta (`GET /api/tickets?alertId=`). Propuesta: agregar `ticketId`.
2. La alerta no distingue resolución automática de manual. Propuesta:
   `resueltaPor` u `origenResolucion`.
3. Los 403 responden `{"message":"Forbidden"}` en inglés.
4. El plan decía que tras resolver a mano "el monitoreo puede abrir otra
   alerta" si el equipo sigue caído. El contrato y lo observado dicen lo
   contrario: no se reabre durante la misma caída. La UI explica lo observado.
5. Siguen sin implementar `/api/notificaciones`, `/api/reportes`,
   `/api/dashboard` y `/api/topologia` (ver `frontend/README.md`).

Los apartados de abajo son el corte anterior (F1–F4) y se conservan como
referencia.

## Git: ramas y commits

Remoto: `origin = https://github.com/arely8787/monitor-red.git`. Verificado con `git fetch --all`
el 2 de diciembre de 2026.

| Rama | Commit | Situación |
|---|---|---|
| `main` | `6cd1409` | Igual que las otras tres. Contiene backend completo de Arely + frontend de monitor-red + F1–F4. |
| `master` | `6cd1409` | Idéntica a `main` (se creó el 27/11 a petición de Ian). |
| `recuperacion-backend` | `6cd1409` | Rama de trabajo de Arely. Ian subió F1–F4 encima por avance rápido; Arely debe hacer `git pull` antes de su siguiente push. |
| `integracion-frontend` | `6cd1409` | **Rama de trabajo del frontend. Aquí trabajas tú.** |
| `correcciones-frontend` | `cbd2240` | Línea vieja e independiente (sale de `f446d0a`, antes del rediseño del frontend). **Choca en 28 archivos** (backend y frontend). No se fusionó. Arely debe decidir si se archiva. Contiene una ficha de dispositivo antigua; ya se rehízo en el frontend actual (`DispositivoDetalle.vue`), así que no hace falta rescatarla. |

> Nota: el documento `PULSO_HANDOFF.md` original decía "no hacer merge a main/master hasta
> validar ambos trabajos". Ian decidió subir F1–F4 a `main`/`master` el 27/11. A partir de aquí,
> trabaja en `integracion-frontend` y deja que Ian decida cuándo actualizar `main`/`master`.

### Historia lineal (más nueva arriba)

| Commit | Autor | Qué hizo |
|---|---|---|
| `6cd1409` | Ian | feat(frontend): conectar dashboard y métricas reales (**F4**) |
| `2e17e99` | Ian | feat(frontend): integrar dispositivos y conectividad (**F3**) |
| `5427ac6` | Ian | feat(frontend): integrar permisos y administración de usuarios (**F2**) |
| `b292010` | Ian | feat(frontend): integrar cliente API y sesiones (**F1**) |
| `2b9fdd3` | Arely | fix(infra): habilitar ICMP (GID 101) y documentar pruebas reales con GNS3 |
| `4b1c7c1` | Arely | feat(tickets): tickets manuales y automáticos, migración 8 |
| `736d44d` | Arely | feat(alerts): alertas automáticas, resolución y deduplicación |
| `8185b0c` | Arely | feat(monitoring): monitoreo periódico de disponibilidad, migración 7 |
| `6cef9b8` | Arely | feat(devices): RESTCONF cifrado y pruebas seguras de conectividad |
| `1b9e5e7` | Arely | feat(auth): autenticación, usuarios y sesiones Redis, migración 6 |
| `2822436` | Arely | fix(infra): migraciones 1–5 reconstruidas, arranque HTTP separado de migrate |
| `367e250` | Arely | fix(frontend): estabilizar la navegación de Pulso |
| `bc95796` | Arely | feat: recuperar backend de dispositivos sin modificar Pulso |
| `22fb80f` | Ian | feat(frontend): rediseño "Pulso" de UX/UI |
| `f446d0a` | Ian | docs: NOTAS.md del setup inicial |
| `646d663` | Ian | feat: scaffolding inicial |

### Estado de la copia de trabajo de Ian al cortar

- Rama `integracion-frontend`, al día con `origin`, sin cambios pendientes.
- Sin versionar a propósito: `.claude/` (configuración local de la herramienta) y
  `capturas-avance/` (10 capturas de avance de Ian; no las subas salvo que él lo pida).
- Archivos locales ignorados por Git que **no existen en la otra computadora** y hay que crear:
  `backend/.env`, `backend/.env.dev-usuarios`, el binario `app` y los volúmenes de Docker.

### Sincronización al empezar cada sesión

```bash
git status -sb
git fetch origin
git log --oneline HEAD..origin/recuperacion-backend      # commits nuevos de Arely
git diff --name-status HEAD...origin/recuperacion-backend
git diff HEAD...origin/recuperacion-backend -- docs/API_CONTRACT.md
```

Si hay commits nuevos de Arely y son compatibles: `git merge origin/recuperacion-backend` dentro
de `integracion-frontend`. Si hay conflictos en archivos de backend o del contrato, detente y
avisa a Ian. No uses `ours`/`theirs` a ciegas.

## Qué funciona hoy (verificado en local el 27/11)

### Backend (Arely), publicado y probado

- **Infra:** Compose con PostgreSQL 18, Redis 8 y backend. Migraciones goose 00001–00008
  explícitas (`backend migrate`). `/healthz` y `/readyz`. ICMP sin privilegios
  (`ping_group_range 101`).
- **Auth:** login con cookie HttpOnly `monitor_red_session`, CSRF por cabecera
  `X-CSRF-Protection: 1`, límite de intentos, roles `admin`/`lector`, bootstrap del primer admin.
- **Usuarios:** CRUD admin con cursor, cambio de contraseña, protección del último admin.
- **Dispositivos:** CRUD, RESTCONF con contraseña cifrada (AES‑GCM), prueba de conectividad
  manual (`ok`, `code`, `message`).
- **Monitoreo:** colector periódico opt‑in (`MONITOR_ENABLED`, `MONITOR_DEVICE_IDS`,
  `MONITOR_ALLOWED_CIDRS`), muestras de disponibilidad con `available: true|false|null` y
  `diagnosticCode`. CPU, RAM e interfaces **no** se recolectan todavía.
- **Alertas:** se abren tras N fallos consecutivos (por defecto 3), después de una muestra
  disponible previa. Se resuelven solas al volver la disponibilidad. Resolución manual admin.
- **Tickets:** manuales (admin) y automáticos (uno por alerta, prioridad Alta, sin responsable),
  comentarios, filtros por `estado`, `prioridad`, `asignadoA` y `alertId`.
- Evidencia de laboratorio real con GNS3 y Cisco CSR1000v en `docs/PRUEBAS_GNS3.md`.

### Frontend (Ian): F1–F4 hechas

| Fase | Commit | Resultado |
|---|---|---|
| F1 | `b292010` | `src/api/client.ts` (fetch central, CSRF, timeouts, errores tipados 400/401/403/404/409/429/5xx/red, 502/504 como "no disponible"), proxy Vite, `useSesion` (me/login/logout, aviso de sesión perdida, revalidación al volver a la pestaña), `pages/Login.vue` con estado real del servidor, guarda de rutas con `redirect`. |
| F2 | `5427ac6` | Roles: el lector no ve Administración (menú, buscador ni ruta) ni acciones de escritura. `pages/Administracion.vue` con usuarios reales: lista con cursor, filtros, alta, PATCH parcial, activar/desactivar, cambio de contraseña, manejo de 409 y de cambios a la cuenta propia. Bitácora y Configuración marcadas como "sin API". |
| F3 | `2e17e99` | `pages/Dispositivos.vue` real (resumen por estado, filtros, última observación con `sampledAt`), `components/devices/DeviceForm.vue` (PUT completo, RESTCONF, avisos), `pages/DispositivoDetalle.vue` (`/dispositivos/:id`: última muestra, historial, prueba de conectividad, RESTCONF, "CPU aún no se mide", 404). |
| F4 | `6cd1409` | `composables/useTablero.ts` (sondeo cada 30 s sin traslapes, pausa con pestaña oculta, se detiene al cerrar sesión, alertas y tickets con paginación completa, muestras de 24 h por ventanas). Dashboard real: titular, gráfica de disponibilidad medida (`TrendChart`), `MapaEquipos` sin enlaces inventados, incidente desde alertas reales con ticket vinculado, actividad reciente, matriz por hora. CPU y tráfico como "no medidos". |

Verificaciones hechas: login/recarga/logout con ambos roles, backend caído, CRUD de usuarios y
dispositivos, RESTCONF con credenciales, prueba de conectividad con `ok:false`, monitoreo real
con tres equipos de prueba y **una caída real provocada** (alerta crítica + ticket automático en
unos 65 s), móvil a 375 px sin desbordes, `type-check` y `build-only` OK.

## Lo que todavía usa datos simulados

| Archivo | Qué simula | Fase que lo quita |
|---|---|---|
| `src/pages/Alertas.vue` | Lista de `data/mock` y resolución local | F5 |
| `src/pages/Tickets.vue` | Arreglo local de tickets y comentarios | F6 |
| `src/pages/Notificaciones.vue` | Arreglo local | F8 (o "pendiente" en F7) |
| `src/pages/Reportes.vue` | Arreglo local | F8 (o "pendiente" en F7) |
| `src/components/sidebar/WatchList.vue` | "Bajo vigilancia" con CPU simulada (`useLiveNetwork`) | F7 |
| `src/components/sidebar/SideMonitor.vue` | Latencia, jitter y pérdida aleatorios | F7 |
| `src/components/sidebar/NavPeek.vue` | Conteos y alertas de `data/mock` y `useLiveNetwork` | F7 |
| `src/components/sidebar/AppSidebar.vue` | Insignia de alertas desde `data/mock` (y notificaciones fija en 3) | F7 |
| `src/components/BottomNav.vue` | Insignia de alertas desde `data/mock` | F7 |
| `src/components/CommandPalette.vue` | Busca equipos en `data/mock` | F7 |
| `src/components/AppShell.vue` | Etiqueta "Datos de ejemplo" y punto rojo fijo de la campana | F7 |
| `src/components/NetworkTopology.vue`, `dashboard/PulseStrip.vue` | Ya no se usan (topología con enlaces inventados, tráfico simulado) | F7: borrar o conservar fuera de uso con nota |
| `src/composables/useLiveNetwork.ts`, `src/data/history.ts`, `src/data/mock.ts` | Generadores y datos de ejemplo | F7: borrar cuando nadie los importe |
| `src/pages/index.vue` | Ejemplo de Vuetify sin ruta | F7: borrar |

Búsqueda rápida de pendientes:

```bash
cd frontend/src
grep -rn "data/mock\|data/history\|useLiveNetwork" --include=*.vue --include=*.ts .
```

## Huecos del contrato detectados (pendientes con Arely)

1. **`descripcion` de dispositivo:** el PUT la guarda, pero GET no la devuelve, y como el PUT es
   completo, editar un equipo la borra. El formulario lo advierte. Solicitud: devolver
   `descripcion` o documentar que omitirla la conserva.
2. **Fabricante y modelo vacíos llegan como `"—"`.** El frontend los trata como vacíos
   (`limpio()` en `api/dispositivos.ts`). Solicitud: devolver `""`.
3. **Sin `/api/topologia`, `/api/dashboard`, `/api/notificaciones`, `/api/reportes`:** están en
   "Endpoints previstos" del contrato pero no implementados.
4. **Perfil sin fecha de alta (`createdAt`):** Administración no muestra "miembro desde".
5. **Sin bitácora de auditoría ni API de configuración.**
6. **Métricas de CPU, RAM e interfaces:** fase B3 de Arely.

## Entorno local que usó Ian (referencia, no se versiona)

- Windows 11, Git Bash y PowerShell, Docker Desktop 29, Node 24. Sin Go local: el binario se
  compiló en `golang:1.27`.
- El puerto 3000 estaba ocupado por otro proyecto, así que Vite corrió en **3001** y se agregó
  `http://localhost:3001` a `CORS_ALLOW_ORIGINS`.
- Monitoreo local: `MONITOR_ENABLED=true`, `MONITOR_INTERVAL=15s`, `MONITOR_DEVICE_IDS=1,4,5` y
  `MONITOR_ALLOWED_CIDRS` solo con las IP de prueba.
- Equipos de prueba (todos con prefijo "PRUEBA"): `192.0.2.10` (IP de documentación que nunca
  responde), la puerta de enlace de la red de Compose (responde) y un contenedor Alpine
  `pulso-prueba-objetivo` en `172.22.0.50` (se apaga para provocar caídas).
- Esa base local **no viaja** a la otra computadora: allá se crea desde cero.

# Pulso · frontend de monitor-red

Interfaz web de monitor-red: Vue 3, Vuetify 4, TypeScript y Vite. Todo lo que
muestra sale de la API del backend (`docs/API_CONTRACT.md`). Si la API no da un
dato, la pantalla lo dice ("aún no se mide", "pendiente de API") en lugar de
inventarlo.

## Requisitos

- Node 22 o más reciente (probado con Node 24).
- El backend corriendo en `http://127.0.0.1:8081` (ver `docs/handoff/00_ARRANQUE.md`).
- `yarn` no hace falta instalarlo: el binario viene en `.yarn/releases/`.

## Correr en local

```bash
cd frontend
node .yarn/releases/yarn-4.14.1.cjs install
node .yarn/releases/yarn-4.14.1.cjs dev        # http://localhost:3000
```

Vite reenvía `/api`, `/readyz` y `/healthz` al backend. Para otro destino:
`VITE_API_PROXY=http://host:puerto`. El origen de Vite (por ejemplo
`http://localhost:3000`) debe estar en `CORS_ALLOW_ORIGINS` del backend.

## Verificar antes de subir

```bash
node .yarn/releases/yarn-4.14.1.cjs type-check
node .yarn/releases/yarn-4.14.1.cjs build-only
node .yarn/releases/yarn-4.14.1.cjs eslint <archivos que tocaste>
```

El proyecto arrastra muchos avisos de lint antiguos: corre `eslint --fix` solo
en los archivos que crees o reescribas.

Búsqueda de datos simulados (debe quedar vacía):

```bash
cd src
grep -rn "data/mock\|data/history\|useLiveNetwork\|Math.random" --include=*.vue --include=*.ts .
```

## Probar de punta a punta

1. Sigue la receta "Datos reales en local" de `docs/handoff/02_PLAN_RESTANTE.md`
   (monitoreo activado y un contenedor de prueba que se puede apagar).
2. Entra como **admin** y como **lector** (cada rol ve y puede hacer cosas
   distintas; el backend también lo exige).
3. Apaga el contenedor: en menos de un minuto aparece la alerta en Alertas, la
   insignia del menú, "Bajo vigilancia" y un ticket automático en Tickets, sin
   recargar. Al encenderlo, la alerta se resuelve sola.
4. Revisa a 375 px (teléfono) y en escritorio.
5. Detén el backend: las pantallas muestran un error con "Reintentar", distinto
   de "no hay datos".

## Pantallas y de dónde sale cada dato

| Pantalla | Fuente |
|---|---|
| Dashboard | Equipos, muestras de disponibilidad, alertas y tickets (`useTablero`) |
| Dispositivos y ficha | `/api/dispositivos` y sus muestras |
| Alertas | `/api/alertas` y `/api/alertas/activas` (resolver: solo admin) |
| Tickets | `/api/tickets` y comentarios (crear, cambiar y comentar: solo admin) |
| Reportes | Incidentes calculados con alertas reales; CSV local |
| Notificaciones | Actividad reciente de alertas y tickets |
| Administración | `/api/usuarios` (solo admin) |
| Perfil | `/api/auth/me` |
| Menú, barra inferior, buscador | Resumen compartido (`useResumenRed`, una consulta cada 30 s) |

## Tema claro y oscuro

El botón de sol/luna en la barra superior (o "Tema claro" en el menú de
usuario) cambia el tema; la elección se guarda en el navegador y se aplica
antes de pintar (`index.html`). Los colores viven en variables de
`src/styles/pulso.scss` (`:root` y `:root[data-tema="claro"]`): no escribas
colores fijos en los componentes; usa esas variables (por ejemplo
`rgba(var(--tint), 0.04)` para un velo).

## Pendiente del backend

- `/api/notificaciones`: hoy Notificaciones muestra actividad reciente, sin
  leído o no leído. Migrar cuando exista.
- `/api/reportes`: hoy Reportes calcula en el navegador. Migrar cuando exista.
- CPU, RAM, interfaces y enlaces de topología: se muestran como "aún no se mide".
- Bitácora de auditoría y configuración: pestañas marcadas "sin API".

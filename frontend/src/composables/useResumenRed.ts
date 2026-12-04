import { computed, ref, shallowRef } from 'vue'
import { type Alerta, alertasApi, ordenAlertas } from '@/api/alertas'
import { type Dispositivo, dispositivosApi, type EstadoDispositivo } from '@/api/dispositivos'
import { notificacionesApi } from '@/api/notificaciones'
import { ticketsApi } from '@/api/tickets'
import { useSesion } from '@/composables/useSesion'

/**
 * Resumen de la red para el marco de la app (barra lateral, barra inferior,
 * vistazos, "Bajo vigilancia" y campana). Hace UNA sola consulta periódica
 * de equipos, alertas abiertas y tickets activos, compartida por todas esas
 * piezas, en lugar de que cada una sondee por su cuenta.
 *
 * - Cada 30 s, sin peticiones superpuestas.
 * - Se pausa con la pestaña oculta y se detiene al cerrar sesión.
 * - Si falla, conserva lo último bueno y lo marca como desactualizado;
 *   nunca inventa números.
 *
 * AppShell lo arranca al montarse y lo detiene al desmontarse. AppShell solo
 * existe con sesión (App.vue), así que cerrar sesión también lo detiene.
 */

const INTERVALO_MS = 30_000

const dispositivos = shallowRef<Dispositivo[]>([])
const alertasActivas = shallowRef<Alerta[]>([])
const tickets = ref<{ abiertos: number, enProgreso: number } | null>(null)
/** Notificaciones sin leer del usuario (campana y menú). */
const noLeidas = ref(0)
const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
const actualizado = ref<number | null>(null)

let activo = false
let ocupado = false
let timer: number | undefined
let ctrl: AbortController | null = null

async function vuelta () {
  if (!activo || ocupado) {
    return
  }
  if (useSesion().estado.value !== 'autenticado') {
    return
  }
  ocupado = true
  ctrl = new AbortController()
  const signal = ctrl.signal
  try {
    const [devs, activas, abiertos, enProgreso, bandeja] = await Promise.all([
      dispositivosApi.listar(signal),
      alertasApi.activas(signal),
      ticketsApi.todos({ estado: 'Abierto' }, signal),
      ticketsApi.todos({ estado: 'En progreso' }, signal),
      // Solo interesa el total sin leer (noLeidas), no la página.
      notificacionesApi.pagina({ leida: false, limit: 1 }, signal),
    ])
    dispositivos.value = devs
    // eslint-disable-next-line unicorn/no-array-sort -- arreglo propio y nuevo; el tsconfig aún no incluye toSorted
    alertasActivas.value = [...activas].sort(ordenAlertas)
    tickets.value = { abiertos: abiertos.length, enProgreso: enProgreso.length }
    noLeidas.value = bandeja.noLeidas
    estado.value = 'listo'
    actualizado.value = Date.now()
  } catch {
    if (!signal.aborted && estado.value !== 'listo') {
      estado.value = 'error'
    }
  } finally {
    ocupado = false
    programar()
  }
}

function programar () {
  clearTimeout(timer)
  if (!activo || document.hidden) {
    return
  }
  timer = window.setTimeout(vuelta, INTERVALO_MS)
}

function onVisible () {
  if (document.hidden) {
    clearTimeout(timer)
    return
  }
  if (!actualizado.value || Date.now() - actualizado.value >= INTERVALO_MS) {
    vuelta()
  } else {
    programar()
  }
}

/** Arranca el sondeo compartido (lo llama AppShell). */
export function iniciarResumenRed () {
  if (activo) {
    return
  }
  activo = true
  document.addEventListener('visibilitychange', onVisible)
  vuelta()
}

/** Detiene el sondeo y olvida los datos (cierre de sesión). */
export function detenerResumenRed () {
  activo = false
  clearTimeout(timer)
  ctrl?.abort()
  ocupado = false
  document.removeEventListener('visibilitychange', onVisible)
  dispositivos.value = []
  alertasActivas.value = []
  tickets.value = null
  noLeidas.value = 0
  estado.value = 'cargando'
  actualizado.value = null
}

/** Pide una actualización inmediata (p. ej. tras resolver una alerta). */
export function refrescarResumenRed () {
  if (activo && !ocupado) {
    clearTimeout(timer)
    vuelta()
  }
}

export function useResumenRed () {
  const conteo = computed(() => {
    const c: Record<EstadoDispositivo, number> = { online: 0, warning: 0, offline: 0, desconocido: 0 }
    for (const d of dispositivos.value) {
      c[d.estado] = (c[d.estado] ?? 0) + 1
    }
    return c
  })

  /**
   * Equipos que piden atención: caídos, con resultado indeterminado o con
   * una alerta abierta. Primero los caídos.
   */
  const bajoVigilancia = computed(() => {
    const conAlerta = new Set(alertasActivas.value.map(a => a.deviceId).filter(id => id !== null))
    const peso = (d: Dispositivo) => (d.estado === 'offline' ? 0 : (conAlerta.has(d.id) ? 1 : 2))
    const lista = dispositivos.value.filter(d => d.estado === 'offline' || d.estado === 'warning' || conAlerta.has(d.id))
    lista.sort((a, b) => peso(a) - peso(b) || a.nombre.localeCompare(b.nombre, 'es'))
    return lista.map(d => ({ dispositivo: d, alerta: alertasActivas.value.find(a => a.deviceId === d.id) ?? null }))
  })

  return {
    dispositivos: computed(() => dispositivos.value),
    alertasActivas: computed(() => alertasActivas.value),
    tickets: computed(() => tickets.value),
    noLeidas: computed(() => noLeidas.value),
    estado: computed(() => estado.value),
    actualizado: computed(() => actualizado.value),
    conteo,
    bajoVigilancia,
    refrescar: refrescarResumenRed,
  }
}

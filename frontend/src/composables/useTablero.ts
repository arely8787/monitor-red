import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { type Alerta, alertasApi, ordenAlertas, severidadInfo } from '@/api/alertas'
import { ApiError, mensajePorTipo } from '@/api/client'
import { type Dispositivo, dispositivosApi, type EstadoDispositivo, type Muestra } from '@/api/dispositivos'
import { type Ticket, ticketsApi } from '@/api/tickets'
import { useSesion } from '@/composables/useSesion'

/**
 * Datos del Dashboard, todos reales.
 *
 * - Inventario, alertas activas (todas las páginas) y tickets abiertos.
 * - Muestras de disponibilidad de las últimas 24 h por equipo, paginadas
 *   por ventanas de tiempo (el contrato limita a 500 por petición).
 * - Se actualiza cada 30 s sin peticiones superpuestas: si una vuelta
 *   sigue en curso, la siguiente espera. Se detiene al salir de la vista,
 *   al cerrar sesión o con la pestaña oculta.
 *
 * Lo que la API no ofrece (tráfico, CPU, enlaces de topología) no se
 * calcula ni se inventa aquí.
 */

const VENTANA_MS = 24 * 3600 * 1000
const INTERVALO_MS = 30_000
const PAGINAS_MAX = 15

export interface EventoActividad {
  clave: string
  t: string
  tipo: 'ok' | 'crit' | 'warn' | 'info'
  dispositivo: string
  deviceId: number | null
  texto: string
  dato?: string
}

export function useTablero () {
  const sesion = useSesion()

  const dispositivos = ref<Dispositivo[]>([])
  const alertasActivas = ref<Alerta[]>([])
  const alertasRecientes = ref<Alerta[]>([])
  const tickets = ref<Ticket[]>([])
  /** Muestras por equipo, en orden cronológico. */
  const muestras = shallowRef<Record<number, Muestra[]>>({})

  const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const error = ref('')
  /** Error de una actualización posterior: se conserva lo último bueno y se avisa. */
  const errorRefresco = ref<string | null>(null)
  const actualizado = ref<number | null>(null)
  const actualizando = ref(false)

  let ctrl: AbortController | null = null
  let timer: number | undefined
  let vivo = true

  const textoError = (e: unknown) => {
    if (!(e instanceof ApiError)) {
      return mensajePorTipo.desconocido
    }
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  /** Recorre ventanas hacia atrás: newest-first, `hasta` exclusivo. */
  async function muestrasDe (id: number, desde: string, signal: AbortSignal): Promise<Muestra[]> {
    const out: Muestra[] = []
    let hasta: string | undefined
    for (let i = 0; i < PAGINAS_MAX; i++) {
      const p = await dispositivosApi.historial(id, { limit: 500, desde, hasta }, signal)
      out.push(...p)
      if (p.length < 500) {
        break
      }
      hasta = p.at(-1)!.sampledAt
    }
    return out
  }

  async function cargarMuestras (signal: AbortSignal) {
    const corte = Date.now() - VENTANA_MS
    const previo = muestras.value
    const nuevo: Record<number, Muestra[]> = {}
    const cola = dispositivos.value.map(d => d.id)

    const trabajador = async () => {
      while (cola.length > 0 && !signal.aborted) {
        const id = cola.shift()!
        const antes = (previo[id] ?? []).filter(m => Date.parse(m.sampledAt) >= corte)
        // Incremental: solo lo posterior a la última muestra conocida (desde es inclusivo).
        const desde = antes.length > 0 ? antes.at(-1)!.sampledAt : new Date(corte).toISOString()
        const llegadas = await muestrasDe(id, desde, signal)
        const vistos = new Set(antes.map(m => m.id))
        const fusion = [...antes, ...llegadas.filter(m => !vistos.has(m.id))]

        fusion.sort((a, b) => Date.parse(a.sampledAt) - Date.parse(b.sampledAt) || a.id - b.id)
        nuevo[id] = fusion
      }
    }
    await Promise.all([trabajador(), trabajador(), trabajador()])
    if (!signal.aborted) {
      muestras.value = nuevo
    }
  }

  async function vuelta () {
    if (actualizando.value || !vivo) {
      return
    }
    if (sesion.estado.value !== 'autenticado') {
      return
    }
    actualizando.value = true
    ctrl = new AbortController()
    const signal = ctrl.signal
    try {
      const [devs, activas, recientes, abiertos, enProgreso] = await Promise.all([
        dispositivosApi.listar(signal),
        alertasApi.activas(signal),
        alertasApi.pagina({ limit: 30 }, signal),
        ticketsApi.todos({ estado: 'Abierto' }, signal),
        ticketsApi.todos({ estado: 'En progreso' }, signal),
      ])
      dispositivos.value = devs
      // eslint-disable-next-line unicorn/no-array-sort -- arreglo propio y nuevo; el tsconfig aún no incluye toSorted
      alertasActivas.value = [...activas].sort(ordenAlertas)
      alertasRecientes.value = recientes.items
      tickets.value = [...abiertos, ...enProgreso]
      await cargarMuestras(signal)
      if (signal.aborted) {
        return
      }
      estado.value = 'listo'
      errorRefresco.value = null
      actualizado.value = Date.now()
    } catch (error_) {
      if (signal.aborted) {
        return
      }
      if (estado.value === 'listo') {
        errorRefresco.value = textoError(error_)
      } else {
        error.value = textoError(error_)
        estado.value = 'error'
      }
    } finally {
      actualizando.value = false
      programar()
    }
  }

  function programar () {
    clearTimeout(timer)
    if (!vivo || document.hidden) {
      return
    }
    timer = window.setTimeout(vuelta, INTERVALO_MS)
  }

  function onVisible () {
    if (document.hidden) {
      clearTimeout(timer)
      return
    }
    // Al volver a la pestaña, si ya pasó el intervalo, se actualiza de inmediato.
    if (!actualizado.value || Date.now() - actualizado.value >= INTERVALO_MS) {
      vuelta()
    } else {
      programar()
    }
  }

  function reintentar () {
    estado.value = 'cargando'
    vuelta()
  }

  function detener () {
    vivo = false
    clearTimeout(timer)
    ctrl?.abort()
  }

  // Cerrar sesión detiene todo.
  watch(() => sesion.estado.value, e => {
    if (e !== 'autenticado') {
      detener()
    }
  })

  onMounted(() => {
    vuelta()
    document.addEventListener('visibilitychange', onVisible)
  })
  onBeforeUnmount(() => {
    detener()
    document.removeEventListener('visibilitychange', onVisible)
  })

  /* ───── Derivados ───── */

  const conteo = computed(() => {
    const c: Record<EstadoDispositivo, number> = { online: 0, warning: 0, offline: 0, desconocido: 0 }
    for (const d of dispositivos.value) {
      c[d.estado] = (c[d.estado] ?? 0) + 1
    }
    return c
  })

  const todas = computed(() => Object.values(muestras.value).flat())
  const ultimaMuestra = computed(() => {
    let max: Muestra | null = null
    for (const m of todas.value) {
      if (!max || Date.parse(m.sampledAt) > Date.parse(max.sampledAt)) {
        max = m
      }
    }
    return max
  })

  /** Disponibilidad medida en una ventana: las indeterminadas no cuentan. */
  function disponibilidad (desdeMs: number) {
    let ok = 0
    let medidas = 0
    for (const m of todas.value) {
      if (Date.parse(m.sampledAt) < desdeMs || m.available === null) {
        continue
      }
      medidas++
      if (m.available) {
        ok++
      }
    }
    return { pct: medidas ? (ok / medidas) * 100 : null, medidas }
  }

  /**
   * Serie de disponibilidad por intervalos. Solo se incluyen intervalos con
   * mediciones: un hueco sin datos no se dibuja como cero.
   */
  function serie (ventanaMs: number, cubetas: number) {
    const fin = Date.now()
    const inicio = fin - ventanaMs
    const paso = ventanaMs / cubetas
    const ok = Array.from({ length: cubetas }, () => 0)
    const tot = Array.from({ length: cubetas }, () => 0)
    for (const m of todas.value) {
      const t = Date.parse(m.sampledAt)
      if (t < inicio || m.available === null) {
        continue
      }
      const i = Math.min(cubetas - 1, Math.floor((t - inicio) / paso))
      tot[i]!++
      if (m.available) {
        ok[i]!++
      }
    }
    const values: number[] = []
    const labels: string[] = []
    for (let i = 0; i < cubetas; i++) {
      if (tot[i] === 0) {
        continue
      }
      values.push(Math.round((ok[i]! / tot[i]!) * 1000) / 10)
      const t = new Date(inicio + paso * (i + 1))
      labels.push(i === cubetas - 1 ? 'Ahora' : t.toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit', hour12: false }))
    }
    return { values, labels }
  }

  /** Matriz equipo × hora (últimas 24 h): % disponible o null si no hubo medición. */
  const matriz = computed(() => {
    const fin = Date.now()
    const inicio = fin - VENTANA_MS
    const paso = 3600 * 1000
    return dispositivos.value.map(d => {
      const ok = Array.from({ length: 24 }, () => 0)
      const tot = Array.from({ length: 24 }, () => 0)
      const ind = Array.from({ length: 24 }, () => 0)
      for (const m of muestras.value[d.id] ?? []) {
        const t = Date.parse(m.sampledAt)
        if (t < inicio) {
          continue
        }
        const i = Math.min(23, Math.floor((t - inicio) / paso))
        if (m.available === null) {
          ind[i]!++
          continue
        }
        tot[i]!++
        if (m.available) {
          ok[i]!++
        }
      }
      const horas = Array.from({ length: 24 }, (_, i) => ({
        inicio: new Date(inicio + paso * i).toISOString(),
        pct: tot[i] ? (ok[i]! / tot[i]!) * 100 : null,
        medidas: tot[i]!,
        indeterminadas: ind[i]!,
      }))
      const medidas = tot.reduce((s, x) => s + x, 0)
      const oks = ok.reduce((s, x) => s + x, 0)
      return { dispositivo: d, horas, promedio: medidas ? (oks / medidas) * 100 : null }
    })
  })

  /**
   * Actividad reciente: cambios de resultado del sondeo (no cada muestra),
   * alertas abiertas o resueltas y tickets creados.
   */
  const actividad = computed<EventoActividad[]>(() => {
    const ev: EventoActividad[] = []
    const nombre = new Map(dispositivos.value.map(d => [d.id, d.nombre]))
    for (const [idStr, lista] of Object.entries(muestras.value)) {
      const id = Number(idStr)
      let prev: boolean | null | undefined
      for (const m of lista) {
        if (m.available !== prev) {
          const n = nombre.get(id) ?? `Equipo ${id}`
          if (m.available === true) {
            ev.push({ clave: `m${m.id}`, t: m.sampledAt, tipo: 'ok', dispositivo: n, deviceId: id, texto: prev === undefined ? 'respondió al sondeo' : 'volvió a responder', dato: m.diagnosticCode ?? undefined })
          } else if (m.available === false) {
            ev.push({ clave: `m${m.id}`, t: m.sampledAt, tipo: 'crit', dispositivo: n, deviceId: id, texto: 'dejó de responder', dato: m.diagnosticCode ?? undefined })
          } else {
            ev.push({ clave: `m${m.id}`, t: m.sampledAt, tipo: 'warn', dispositivo: n, deviceId: id, texto: 'resultado indeterminado', dato: m.diagnosticCode ?? undefined })
          }
          prev = m.available
        }
      }
    }
    for (const a of alertasRecientes.value) {
      ev.push({ clave: `a${a.id}`, t: a.inicio, tipo: a.severidad === 'critica' ? 'crit' : 'warn', dispositivo: a.dispositivo, deviceId: a.deviceId, texto: 'abrió una alerta', dato: severidadInfo[a.severidad].label })
      if (a.resolvedAt) {
        ev.push({ clave: `r${a.id}`, t: a.resolvedAt, tipo: 'ok', dispositivo: a.dispositivo, deviceId: a.deviceId, texto: 'alerta resuelta' })
      }
    }
    for (const t of tickets.value) {
      ev.push({ clave: `t${t.id}`, t: t.createdAt, tipo: 'info', dispositivo: `Ticket #${t.id}`, deviceId: null, texto: t.titulo, dato: t.prioridad })
    }
    // eslint-disable-next-line unicorn/no-array-sort -- arreglo propio y nuevo; el tsconfig aún no incluye toSorted
    return ev.sort((a, b) => Date.parse(b.t) - Date.parse(a.t)).slice(0, 8)
  })

  return {
    dispositivos,
    alertasActivas,
    tickets,
    muestras,
    estado,
    error,
    errorRefresco,
    actualizado,
    actualizando,
    conteo,
    ultimaMuestra,
    matriz,
    actividad,
    disponibilidad,
    serie,
    reintentar,
    intervalo: INTERVALO_MS,
  }
}

/**
 * Historia simulada de la red para la Fase 1 (sin backend).
 *
 * Todo sale de un generador con semilla: los mismos números en cada carga,
 * para que la interfaz no "cambie de opinión" al refrescar. Cuando exista el
 * backend, estas funciones se reemplazan por llamadas reales con la misma forma.
 */

import { type Alerta, alertas, type Dispositivo, dispositivos } from '@/data/mock'

/** Momento de referencia de los datos de ejemplo (coincide con las alertas). */
export const AHORA_DATOS = new Date(2026, 8, 29, 11, 47, 0)

/* ───────────────────────── Aleatorio con semilla ───────────────────────── */

export function mulberry32 (seed: number) {
  let a = seed >>> 0
  return () => {
    a = (a + 0x6D_2B_79_F5) >>> 0
    let t = a
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4_294_967_296
  }
}

/* ───────────────────────── Disponibilidad por día ───────────────────────── */

export interface DiaUptime {
  /** Fecha del día (medianoche local). */
  fecha: Date
  /** Porcentaje de disponibilidad del equipo ese día (0–100). */
  uptime: number
  /** Minutos sin respuesta ese día. */
  minutosCaido: number
}

export interface FilaUptime {
  dispositivo: Dispositivo
  dias: DiaUptime[]
  /** Promedio del periodo. */
  promedio: number
}

const MIN_DIA = 24 * 60

/**
 * 30 días por equipo. Los equipos sanos casi siempre están al 100 %, con
 * algún tropiezo; los que hoy van al límite tienen más cortes; el que hoy
 * está caído arrastra el día actual.
 */
export function historialUptime (dias = 30): FilaUptime[] {
  return dispositivos.map(d => {
    const rnd = mulberry32(d.id * 7919)
    const lista: DiaUptime[] = []

    for (let i = dias - 1; i >= 0; i--) {
      const fecha = new Date(AHORA_DATOS)
      fecha.setHours(0, 0, 0, 0)
      fecha.setDate(fecha.getDate() - i)

      let caido = 0
      const r = rnd()
      const fragilidad = d.estado === 'warning' ? 0.22 : (d.estado === 'offline' ? 0.14 : 0.07)
      if (r < fragilidad) {
        // Corte típico: unos minutos. A veces uno largo.
        caido = rnd() < 0.2 ? 60 + Math.round(rnd() * 240) : 2 + Math.round(rnd() * 28)
      }

      // Hoy: el equipo caído lleva desde las 09:14 sin contestar.
      if (i === 0 && d.estado === 'offline') {
        caido = Math.round((AHORA_DATOS.getTime() - new Date(2026, 8, 29, 9, 14).getTime()) / 60_000)
      }

      // El 28 a la noche se cayó Dist-Switch-01 (alerta resuelta en el mock).
      if (i === 1 && d.nombre === 'Dist-Switch-01') caido = 29

      const minutosDelDia = i === 0 ? AHORA_DATOS.getHours() * 60 + AHORA_DATOS.getMinutes() : MIN_DIA
      const uptime = Math.max(0, 100 - (caido / minutosDelDia) * 100)
      lista.push({ fecha, uptime: Math.round(uptime * 100) / 100, minutosCaido: caido })
    }

    const promedio = lista.reduce((s, x) => s + x.uptime, 0) / lista.length
    return { dispositivo: d, dias: lista, promedio: Math.round(promedio * 100) / 100 }
  })
}

/* ───────────────────────── Tráfico ───────────────────────── */

export interface MuestraTrafico {
  /** Marca de tiempo (ms). */
  t: number
  entrada: number
  salida: number
  /** true si la muestra cae dentro de una ráfaga (pico sostenido de tráfico). */
  rafaga: boolean
}

/**
 * Generador de tráfico agregado (Mbps). Paseo aleatorio con ritmo de oficina
 * y ráfagas ocasionales; la salida sigue a la entrada con menos volumen.
 */
export function crearTrafico (seed = 42) {
  const rnd = mulberry32(seed)
  let entrada = 520
  let salida = 210
  let rafaga = 0

  return function siguiente (t: number): MuestraTrafico {
    if (rafaga <= 0 && rnd() < 0.035) rafaga = 6 + Math.round(rnd() * 10)
    const enRafaga = rafaga > 0
    const empuje = enRafaga ? 70 + rnd() * 90 : 0
    if (rafaga > 0) rafaga--

    entrada += (rnd() - 0.5) * 48 + (540 - entrada) * 0.08 + empuje * 0.35
    salida += (rnd() - 0.5) * 22 + (entrada * 0.38 - salida) * 0.18
    entrada = Math.max(180, Math.min(980, entrada))
    salida = Math.max(60, Math.min(520, salida))
    return { t, entrada, salida, rafaga: enRafaga }
  }
}

/* ───────────────────────── Bitácora en vivo ───────────────────────── */

export type TipoEvento = 'ok' | 'info' | 'warn' | 'crit'

export interface Evento {
  id: number
  t: Date
  tipo: TipoEvento
  dispositivo: string
  texto: string
  /** Dato principal del evento (ms, %, Mbps…). */
  dato?: string
}

let siguienteId = 1

/**
 * Produce eventos plausibles a partir del estado actual de los equipos.
 * El tono de cada evento sale del estado real: un equipo caído no "responde".
 */
export function crearBitacora (seed = 7) {
  const rnd = mulberry32(seed)
  const intentos = new Map<string, number>()

  const pick = <T>(arr: T[]) => arr[Math.floor(rnd() * arr.length)]!

  return function siguiente (equipos: Dispositivo[]): Evento {
    const d = pick(equipos)
    const t = new Date()
    const id = siguienteId++

    if (d.estado === 'offline') {
      const n = (intentos.get(d.nombre) ?? 13) + 1
      intentos.set(d.nombre, n)
      return { id, t, tipo: 'crit', dispositivo: d.nombre, texto: 'sin respuesta a ICMP', dato: `intento ${n}` }
    }

    if (d.estado === 'warning' && rnd() < 0.6) {
      return { id, t, tipo: 'warn', dispositivo: d.nombre, texto: 'CPU por encima del umbral', dato: `${d.cpu} %` }
    }

    const r = rnd()
    if (r < 0.5) {
      const ms = (1.5 + rnd() * (d.tipo === 'servidor' ? 9 : 5)).toFixed(1)
      return { id, t, tipo: 'ok', dispositivo: d.nombre, texto: 'respondió al sondeo', dato: `${ms} ms` }
    }
    if (r < 0.78) {
      const mbps = Math.round(40 + rnd() * (d.tipo === 'router' ? 520 : 260))
      return { id, t, tipo: 'info', dispositivo: d.nombre, texto: 'tráfico en la interfaz principal', dato: `${mbps} Mbps` }
    }
    if (r < 0.92) {
      return { id, t, tipo: 'info', dispositivo: d.nombre, texto: 'lectura SNMP completa', dato: `${12 + Math.round(rnd() * 30)} OIDs` }
    }
    return { id, t, tipo: 'ok', dispositivo: d.nombre, texto: 'CPU estable', dato: `${d.cpu} %` }
  }
}

/* ───────────────────────── Incidentes ───────────────────────── */

export interface Incidente {
  alerta: Alerta
  dispositivo?: Dispositivo
  inicio: Date
  /** Tiempo objetivo de respuesta según severidad (minutos). */
  slaMin: number
  impacto: string
}

const SLA = { critica: 240, advertencia: 480, info: 1440 } as const

const IMPACTO: Record<string, string> = {
  'Access-Switch-01': 'Piso 3 sin red cableada. Cerca de 40 personas afectadas.',
  'Backup-Server': 'El respaldo nocturno podría no terminar a tiempo.',
  'Core-Router-02': 'El núcleo trabaja sin redundancia mientras dure la carga.',
  'DB-Server-01': 'Consultas más lentas en las aplicaciones internas.',
}

export function parseFecha (s: string) {
  const [d, h] = s.split(' ')
  const [dd, mm, yy] = d!.split('/').map(Number)
  const [hh, mi] = h!.split(':').map(Number)
  return new Date(yy!, mm! - 1, dd, hh, mi)
}

/** Incidentes abiertos, del más grave y antiguo al menos. */
export function incidentesAbiertos (): Incidente[] {
  const orden = { critica: 0, advertencia: 1, info: 2 } as const
  return alertas
    .filter(a => a.estado === 'abierta')
    .map(a => ({
      alerta: a,
      dispositivo: dispositivos.find(d => d.nombre === a.dispositivo),
      inicio: parseFecha(a.inicio),
      slaMin: SLA[a.severidad],
      impacto: IMPACTO[a.dispositivo] ?? 'Impacto en evaluación.',
    }))
    .sort((x, y) => orden[x.alerta.severidad] - orden[y.alerta.severidad] || x.inicio.getTime() - y.inicio.getTime())
}

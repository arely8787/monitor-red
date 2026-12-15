import { api, type Pagina, todasLasPaginas } from '@/api/client'

/** Nivel de una alerta abierta. «Estable» no es un nivel: es el aviso de que se resolvió. */
export type Severidad = 'critico' | 'medio' | 'bajo'
export type EstadoAlerta = 'abierta' | 'resuelta'

export interface Alerta {
  id: number
  /** null si el equipo se eliminó; `dispositivo` conserva el nombre registrado. */
  deviceId: number | null
  dispositivo: string
  tipo: string
  severidad: Severidad
  estado: EstadoAlerta
  inicio: string
  resolvedAt: string | null
  /** Cómo se resolvió: sola (monitoreo), a mano (administrador u operador) o null si sigue abierta o es anterior al registro. */
  resolucion: 'automatica' | 'manual' | null
  /** Ticket vinculado (uno por alerta) o null. */
  ticketId: number | null
  /** Interfaz de una alerta interfaz_caida; null en los demás tipos. */
  interfaz: string | null
}

/** "sola" / "a mano" para mostrar junto a una alerta resuelta. */
export function resolucionTexto (a: Pick<Alerta, 'resolucion'>) {
  if (a.resolucion === 'automatica') {
    return 'se resolvió sola'
  }
  return a.resolucion === 'manual' ? 'resuelta a mano' : ''
}

export interface FiltrosAlertas {
  deviceId?: number
  severidad?: Severidad
  estado?: EstadoAlerta
}

export const alertasApi = {
  pagina: (f: FiltrosAlertas & { cursor?: number | null, limit?: number } = {}, signal?: AbortSignal) =>
    api<Pagina<Alerta>>('/api/alertas', { query: { ...f, cursor: f.cursor ?? undefined }, signal }),
  /** Todas las abiertas (recorre la paginación completa). */
  activas: (signal?: AbortSignal) => todasLasPaginas<Alerta>('/api/alertas/activas', {}, signal),
  obtener: (id: number, signal?: AbortSignal) => api<Alerta>(`/api/alertas/${id}`, { signal }),
  resolver: (id: number) => api<Alerta>(`/api/alertas/${id}`, { method: 'PATCH', body: { estado: 'resuelta' } }),
}

/** En orden de gravedad: crítico (rojo), medio (naranja), bajo (amarillo). */
export const severidadInfo: Record<Severidad, { label: string, plural: string, tono: 'crit' | 'warn' | 'low' }> = {
  critico: { label: 'Crítico', plural: 'Críticas', tono: 'crit' },
  medio: { label: 'Medio', plural: 'Nivel medio', tono: 'warn' },
  bajo: { label: 'Bajo', plural: 'Nivel bajo', tono: 'low' },
}

export const esSeveridad = (v: string): v is Severidad => Object.hasOwn(severidadInfo, v)

const tipos: Record<string, { nombre: string, ayuda: string }> = {
  caida_disponibilidad: { nombre: 'Caída de disponibilidad', ayuda: 'El equipo dejó de responder al sondeo varias veces seguidas.' },
  cpu_alta: { nombre: 'CPU alta', ayuda: 'La CPU estuvo en el umbral alto o más varias muestras seguidas.' },
  cpu_muy_alta: { nombre: 'CPU muy alta', ayuda: 'La CPU estuvo en el umbral muy alto o más varias muestras seguidas.' },
  memoria_alta: { nombre: 'Memoria alta', ayuda: 'La memoria estuvo en el umbral alto o más varias muestras seguidas.' },
  memoria_muy_alta: { nombre: 'Memoria muy alta', ayuda: 'La memoria estuvo en el umbral muy alto o más varias muestras seguidas.' },
  interfaz_caida: { nombre: 'Interfaz caída', ayuda: 'Una interfaz Ethernet que estaba arriba se cayó sin que nadie la apagara.' },
}

/** Tipos conocidos en palabras; los demás se muestran tal cual. */
export const tipoAlerta = (t: string) => tipos[t]?.nombre ?? t

/** Tipo en palabras y, si la alerta es de una interfaz, su nombre: «Interfaz caída · Gi2». */
export const describirAlerta = (a: Pick<Alerta, 'tipo' | 'interfaz'>) => (a.interfaz ? `${tipoAlerta(a.tipo)} · ${a.interfaz}` : tipoAlerta(a.tipo))

/** Explicación corta del tipo, o '' si no se conoce. */
export const ayudaTipoAlerta = (t: string) => tipos[t]?.ayuda ?? ''

/** Críticas primero, luego medio y bajo; dentro de cada nivel, la más antigua primero. */
export function ordenAlertas (a: Alerta, b: Alerta) {
  const o = { critico: 0, medio: 1, bajo: 2 } as const
  return o[a.severidad] - o[b.severidad] || Date.parse(a.inicio) - Date.parse(b.inicio)
}

import { api, type Pagina, todasLasPaginas } from '@/api/client'

export type Severidad = 'critica' | 'advertencia' | 'info'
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
  /** Cómo se resolvió: sola (monitoreo), a mano (admin) o null si sigue abierta o es anterior al registro. */
  resolucion: 'automatica' | 'manual' | null
  /** Ticket vinculado (uno por alerta) o null. */
  ticketId: number | null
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

export const severidadInfo: Record<Severidad, { label: string, tono: 'crit' | 'warn' | 'info' }> = {
  critica: { label: 'Crítica', tono: 'crit' },
  advertencia: { label: 'Advertencia', tono: 'warn' },
  info: { label: 'Info', tono: 'info' },
}

/** Tipos conocidos en palabras; los demás se muestran tal cual. */
export const tipoAlerta = (t: string) => ({ caida_disponibilidad: 'Caída de disponibilidad' } as Record<string, string>)[t] ?? t

/** Críticas primero; dentro de cada severidad, la más antigua primero. */
export function ordenAlertas (a: Alerta, b: Alerta) {
  const o = { critica: 0, advertencia: 1, info: 2 } as const
  return o[a.severidad] - o[b.severidad] || Date.parse(a.inicio) - Date.parse(b.inicio)
}

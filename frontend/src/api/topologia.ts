import type { EstadoDispositivo, TipoDispositivo } from '@/api/dispositivos'
import { api } from '@/api/client'

/*
 * Topología (docs/API_CONTRACT.md, "Topología implementada"). Los enlaces los
 * captura un admin; no se descubren solos. Su estado sale de las interfaces
 * que mide el colector y es "desconocido" si no hay medición vigente.
 */

export type EstadoEnlace = 'up' | 'down' | 'desconocido'

export interface NodoTopologia {
  id: number
  nombre: string
  tipo: TipoDispositivo
  ip: string
  estado: EstadoDispositivo
}

/** Extremo con dispositivo (externo=false) o equipo fuera del inventario (externo=true). */
export interface ExtremoEnlace {
  externo: boolean
  deviceId: number | null
  nombre: string | null
  interfaz: string | null
  estado: EstadoEnlace | null
  observadoEn: string | null
}

export interface Enlace {
  id: number
  descripcion: string
  estado: EstadoEnlace
  extremos: [ExtremoEnlace, ExtremoEnlace]
  createdAt: string
}

export interface Topologia {
  nodos: NodoTopologia[]
  enlaces: Enlace[]
}

/** Alta: cada extremo es {deviceId, interfaz} o {nombre} (externo). */
export type ExtremoNuevo = { deviceId: number, interfaz: string } | { nombre: string }

export const topologiaApi = {
  obtener: (signal?: AbortSignal) => api<Topologia>('/api/topologia', { signal }),
  crear: (extremos: [ExtremoNuevo, ExtremoNuevo], descripcion: string) =>
    api<Enlace>('/api/enlaces', { method: 'POST', body: { extremos, descripcion } }),
  eliminar: (id: number) => api<void>(`/api/enlaces/${id}`, { method: 'DELETE' }),
}

export const estadoEnlaceInfo: Record<EstadoEnlace, { label: string, tono: 'ok' | 'crit' | 'mute' }> = {
  up: { label: 'Arriba', tono: 'ok' },
  down: { label: 'Caído', tono: 'crit' },
  desconocido: { label: 'Sin medir', tono: 'mute' },
}

/** "R1 · Gi1" o "Host Linux (externo)". */
export function textoExtremo (e: ExtremoEnlace, nombres: Map<number, string>) {
  if (e.externo) {
    return `${e.nombre ?? 'Externo'} (externo)`
  }
  const equipo = e.deviceId === null ? 'Equipo' : (nombres.get(e.deviceId) ?? `Equipo ${e.deviceId}`)
  return e.interfaz ? `${equipo} · ${e.interfaz}` : equipo
}

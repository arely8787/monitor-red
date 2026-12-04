import type { Alerta } from '@/api/alertas'
import { api } from '@/api/client'

/*
 * Reporte de incidentes por rango (docs/API_CONTRACT.md, "Reportes
 * implementados"). Lo calcula el servidor; el CSV también lo genera él.
 */

export interface IncidenteReporte extends Alerta {
  /** Tiempo del incidente dentro del rango, en milisegundos. */
  msEnRango: number
}

export interface ReporteIncidentes {
  desde: string
  hasta: string
  resumen: {
    incidentes: number
    equiposAfectados: number
    msTotal: number
    masLargo: { alertId: number, deviceId: number | null, dispositivo: string, ms: number } | null
  }
  porEquipo: {
    deviceId: number | null
    dispositivo: string
    incidentes: number
    msTotal: number
    msMax: number
    ultimoInicio: string
  }[]
  items: IncidenteReporte[]
  nextCursor: number | null
}

export interface FiltrosReporte {
  desde: string
  hasta?: string
  deviceId?: number
}

export const reportesApi = {
  pagina: (f: FiltrosReporte & { cursor?: number | null, limit?: number }, signal?: AbortSignal) =>
    api<ReporteIncidentes>('/api/reportes', { query: { ...f, cursor: f.cursor ?? undefined }, signal, timeout: 30_000 }),
  /** Enlace al CSV completo del rango (el servidor manda el archivo con su nombre). */
  urlCsv: (f: FiltrosReporte) => {
    const qs = new URLSearchParams({ formato: 'csv', desde: f.desde })
    if (f.hasta) {
      qs.set('hasta', f.hasta)
    }
    if (f.deviceId !== undefined) {
      qs.set('deviceId', String(f.deviceId))
    }
    return `/api/reportes?${qs.toString()}`
  },
}

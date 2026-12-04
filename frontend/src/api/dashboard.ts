import { api } from '@/api/client'

/* Resumen del tablero en una llamada (docs/API_CONTRACT.md, "Dashboard implementado"). */

export type PeriodoDashboard = 'dia' | 'semana' | 'mes'

/** Un intervalo de la serie. `valor` es null si no hubo mediciones (nunca 0 por falta de datos). */
export interface PuntoSerie {
  /** Inicio del intervalo (ISO 8601 UTC). */
  t: string
  /** Porcentaje 0–100 de muestras disponibles sobre las medidas. */
  valor: number | null
  /** Muestras con available no nulo en el intervalo. */
  muestras: number
}

export interface ResumenDashboard {
  periodo: PeriodoDashboard
  desde: string
  hasta: string
  intervaloSegundos: number
  equipos: { total: number, online: number, warning: number, offline: number, desconocido: number }
  alertasAbiertas: number
  disponibilidad: { valor: number | null, muestras: number }
  /** Del más antiguo al más reciente; el último es el intervalo en curso. */
  serie: PuntoSerie[]
}

export const dashboardApi = {
  resumen: (periodo: PeriodoDashboard, signal?: AbortSignal) =>
    api<ResumenDashboard>('/api/dashboard', { query: { periodo }, signal }),
}

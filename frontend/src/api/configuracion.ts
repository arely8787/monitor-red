import type { NivelAviso } from '@/api/historialWhatsapp'
import { api } from '@/api/client'

/*
 * Ajustes del monitoreo (docs/API_CONTRACT.md, "Configuración del monitoreo").
 * Solo admin y con X-CSRF-Protection incluso en el GET. Se aplican sin
 * reiniciar el backend y quedan en la bitácora.
 */

export interface ConfiguracionMonitoreo {
  /** Duración de Go normalizada, por ejemplo "1m30s" (de 1s a 24h). */
  intervaloMonitoreo: string
  /** Fallos seguidos para abrir una alerta (2 a 100). */
  umbralFallosAlerta: number
  /** CPU o memoria (%) que abre la alerta de nivel bajo (1 a 99, menor que umbralMuyAltoPct). */
  umbralAltoPct: number
  /** CPU o memoria (%) que abre la alerta de nivel medio (2 a 100). */
  umbralMuyAltoPct: number
  /** Muestras seguidas sobre el umbral para abrir (1 a 100). */
  muestrasUmbral: number
  /** Puntos por debajo del umbral para resolver (1 a 99, menor que umbralAltoPct). */
  margenResolucionPct: number
  /** Muestras seguidas por debajo de umbral − margen para resolver (1 a 100). */
  muestrasResolucion: number
}

export const configuracionApi = {
  obtener: (signal?: AbortSignal) => api<ConfiguracionMonitoreo>('/api/configuracion', { signal, csrf: true }),
  actualizar: (c: Partial<ConfiguracionMonitoreo>) => api<ConfiguracionMonitoreo>('/api/configuracion', { method: 'PATCH', body: c }),
}

/** Ajustes de WhatsApp: el servidor los lee de la base en cada aviso. */
export interface AjustesWhatsapp {
  /** Switch global. */
  activo: boolean
  /** Niveles que generan mensaje; al menos uno distinto de estable. */
  niveles: NivelAviso[]
  /** 0 a 1440; 0 lo desactiva. */
  antispamMinutos: number
}

export const ajustesWhatsappApi = {
  obtener: (signal?: AbortSignal) => api<AjustesWhatsapp>('/api/configuracion/whatsapp', { signal, csrf: true }),
  actualizar: (c: Partial<AjustesWhatsapp>) => api<AjustesWhatsapp>('/api/configuracion/whatsapp', { method: 'PATCH', body: c }),
}

/** Segundos de una duración de Go ("1m30s", "90s", "1.5m", "2h"), o null si no es válida. */
export function segundosDe (d: string): number | null {
  const t = d.trim()
  if (!/^(?:\d+(?:\.\d+)?(?:ms|[smh]))+$/.test(t)) {
    return null
  }
  const factor: Record<string, number> = { h: 3600, m: 60, s: 1, ms: 0.001 }
  let total = 0
  for (const m of t.matchAll(/(\d+(?:\.\d+)?)(ms|[smh])/g)) {
    total += Number(m[1]) * (factor[m[2]!] ?? 0)
  }
  return total
}

/** "1 min 30 s", "15 s", "2 h". */
export function intervaloTexto (d: string) {
  const s = segundosDe(d)
  if (s === null) {
    return d
  }
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const seg = Math.round((s % 60) * 10) / 10
  return [h ? `${h} h` : '', m ? `${m} min` : '', seg ? `${seg} s` : ''].filter(Boolean).join(' ') || '0 s'
}

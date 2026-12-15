import type { EstadoEnvio } from '@/api/historialWhatsapp'
import { type Severidad, severidadInfo } from '@/api/alertas'
import { api } from '@/api/client'

/*
 * Bandeja de notificaciones del usuario de la sesión (docs/API_CONTRACT.md,
 * "Notificaciones implementadas"). El servidor las crea; aquí solo se leen y
 * se marcan como leídas (no se pueden volver a marcar como no leídas).
 */

export type TipoNotificacion = 'alerta_abierta' | 'alerta_resuelta' | 'ticket_asignado'

export interface Notificacion {
  id: number
  /** null en notificaciones anteriores al registro de tipo. */
  tipo: TipoNotificacion | null
  titulo: string
  mensaje: string
  leida: boolean
  alertId: number | null
  ticketId: number | null
  createdAt: string
  /** Nivel de la alerta vinculada; null si no hay alerta o se eliminó. */
  severidad: Severidad | null
  /** Estado del mensaje de WhatsApp de este aviso; null si no se mandó o ya no está en el historial. */
  whatsapp: EstadoEnvio | null
}

export interface PaginaNotificaciones {
  items: Notificacion[]
  nextCursor: number | null
  /** Total sin leer de toda la bandeja, sin importar filtro ni página. */
  noLeidas: number
}

export const notificacionesApi = {
  pagina: (f: { leida?: boolean, cursor?: number | null, limit?: number } = {}, signal?: AbortSignal) =>
    api<PaginaNotificaciones>('/api/notificaciones', { query: { ...f, cursor: f.cursor ?? undefined }, signal }),
  marcarLeida: (id: number) => api<Notificacion>(`/api/notificaciones/${id}`, { method: 'PATCH', body: { leida: true } }),
  leerTodas: () => api<void>('/api/notificaciones/leer-todas', { method: 'POST' }),
}

export const tipoNotificacionInfo: Record<TipoNotificacion, { icono: string, tono: 'crit' | 'ok' | 'info' }> = {
  alerta_abierta: { icono: 'mdi-alert-octagon-outline', tono: 'crit' },
  alerta_resuelta: { icono: 'mdi-check-circle-outline', tono: 'ok' },
  ticket_asignado: { icono: 'mdi-ticket-confirmation-outline', tono: 'info' },
}

/**
 * Color del ícono: una alerta abierta usa el color de su nivel (rojo crítico,
 * naranja medio, amarillo bajo); una resuelta, verde.
 */
export function tonoNotificacion (n: Notificacion) {
  if (!n.tipo) {
    return 'info'
  }
  if (n.tipo === 'alerta_abierta' && n.severidad) {
    return severidadInfo[n.severidad].tono
  }
  return tipoNotificacionInfo[n.tipo].tono
}

/** Cómo le fue al mensaje de WhatsApp del mismo aviso. */
export const whatsappTexto: Record<EstadoEnvio, string> = {
  pendiente: 'WhatsApp en camino',
  enviado: 'Enviado por WhatsApp',
  fallido: 'No se pudo enviar por WhatsApp',
}

/** A dónde lleva una notificación al abrirla. */
export function destinoNotificacion (n: Notificacion) {
  if (n.tipo === 'ticket_asignado' && n.ticketId !== null) {
    return `/tickets?ticket=${n.ticketId}`
  }
  if (n.alertId !== null) {
    return `/alertas?estado=todas&alerta=${n.alertId}`
  }
  if (n.ticketId !== null) {
    return `/tickets?ticket=${n.ticketId}`
  }
  return null
}

import { api, type Pagina } from '@/api/client'

/* Bitácora de acciones de administración (docs/API_CONTRACT.md, "Auditoría implementada"). Solo admin. */

export type RecursoAuditoria = 'usuario' | 'dispositivo' | 'alerta' | 'ticket' | 'enlace' | 'configuracion' | 'notificacion_whatsapp'

export interface EntradaAuditoria {
  id: number
  /** 0 es el sistema (tareas automáticas), con usuarioNombre "Sistema". */
  usuarioId: number | null
  usuarioNombre: string | null
  accion: string
  recurso: RecursoAuditoria
  recursoId: number | null
  /** Datos como estaban en ese momento; nunca contraseñas ni credenciales. */
  detalle: Record<string, unknown> | null
  createdAt: string
}

export interface FiltrosAuditoria {
  usuarioId?: number
  recurso?: RecursoAuditoria
  recursoId?: number
}

export const auditoriaApi = {
  pagina: (f: FiltrosAuditoria & { cursor?: number | null, limit?: number } = {}, signal?: AbortSignal) =>
    api<Pagina<EntradaAuditoria>>('/api/auditoria', { query: { ...f, cursor: f.cursor ?? undefined }, signal }),
}

export const recursoLabel: Record<RecursoAuditoria, string> = {
  usuario: 'Usuario',
  dispositivo: 'Dispositivo',
  alerta: 'Alerta',
  ticket: 'Ticket',
  enlace: 'Enlace',
  configuracion: 'Configuración',
  notificacion_whatsapp: 'Historial de WhatsApp',
}

const acciones: Record<string, string> = {
  'usuario.crear': 'Creó un usuario',
  'usuario.editar': 'Editó un usuario',
  'usuario.cambiar_password': 'Cambió una contraseña',
  'dispositivo.crear': 'Agregó un dispositivo',
  'dispositivo.editar': 'Editó un dispositivo',
  'dispositivo.eliminar': 'Eliminó un dispositivo',
  'alerta.resolver': 'Resolvió una alerta',
  'ticket.crear': 'Creó un ticket',
  'ticket.editar': 'Editó un ticket',
  'ticket.comentar': 'Comentó un ticket',
  'enlace.crear': 'Agregó un enlace',
  'enlace.eliminar': 'Eliminó un enlace',
  'configuracion.editar': 'Cambió la configuración del monitoreo',
  'configuracion.editar_whatsapp': 'Cambió la configuración de WhatsApp',
  'notificacion_whatsapp.editar': 'Editó una notificación',
  'notificacion_whatsapp.eliminar': 'Eliminó una notificación',
  'notificacion_whatsapp.limpiar': 'Limpieza automática',
}

/** Acción en palabras; las desconocidas se muestran tal cual. */
export const accionTexto = (a: string) => acciones[a] ?? a

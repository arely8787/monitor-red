import { type Severidad, severidadInfo } from '@/api/alertas'
import { api, type Pagina } from '@/api/client'

/* Historial de WhatsApp (docs/API_CONTRACT.md). Administradores y operadores ven todo. El lector solo ve sus avisos. */

export type NivelAviso = Severidad | 'estable'
export type EstadoEnvio = 'pendiente' | 'enviado' | 'fallido'
export type EstadoAtencion = 'sin_revisar' | 'en_revision' | 'atendida'

export interface RegistroWhatsapp {
  id: number
  alertaId: number | null
  deviceId: number | null
  /** Sin alerta, es el texto que llevaba el mensaje («R1 (192.0.2.10)» o «Mensaje de prueba»). */
  dispositivo: string | null
  /** null si el usuario se eliminó. */
  usuarioId: number | null
  usuarioNombre: string | null
  /** Ya viene enmascarado: +52771****567. */
  telefono: string
  nivel: NivelAviso
  descripcion: string
  estadoEnvio: EstadoEnvio
  intentos: number
  ultimoError: string | null
  estadoAtencion: EstadoAtencion
  nota: string
  creadoEn: string
  enviadoEn: string | null
  actualizadoEn: string
}

export interface DetalleWhatsapp extends RegistroWhatsapp {
  recomendacion: string
  /** Texto tal cual se envió; no se edita. */
  mensaje: string
  idExterno: string | null
}

export interface FiltrosWhatsapp {
  desde?: string
  hasta?: string
  nivel?: NivelAviso
  estadoEnvio?: EstadoEnvio
  estadoAtencion?: EstadoAtencion
}

export interface CambiosWhatsapp {
  estadoAtencion?: EstadoAtencion
  nota?: string
}

const ruta = '/api/notificaciones-whatsapp'

export const historialWhatsappApi = {
  pagina: (f: FiltrosWhatsapp & { cursor?: number | null, limit?: number } = {}, signal?: AbortSignal) =>
    api<Pagina<RegistroWhatsapp>>(ruta, { query: { ...f, cursor: f.cursor ?? undefined }, signal }),
  obtener: (id: number, signal?: AbortSignal) => api<DetalleWhatsapp>(`${ruta}/${id}`, { signal }),
  editar: (id: number, cambios: CambiosWhatsapp) => api<DetalleWhatsapp>(`${ruta}/${id}`, { method: 'PATCH', body: cambios }),
  eliminar: (id: number) => api<void>(`${ruta}/${id}`, { method: 'DELETE' }),
  /** Deja un mensaje de prueba en la cola para el número de quien tiene la sesión. */
  prueba: () => api<DetalleWhatsapp>(`${ruta}/prueba`, { method: 'POST' }),
}

interface Etiqueta { label: string, tono: 'crit' | 'warn' | 'low' | 'ok' | 'info' | 'mute' }

export const nivelInfo: Record<NivelAviso, Etiqueta> = {
  ...severidadInfo,
  estable: { label: 'Estable', tono: 'ok' },
}

export const envioInfo: Record<EstadoEnvio, Etiqueta & { icono: string }> = {
  pendiente: { label: 'Pendiente', tono: 'info', icono: 'mdi-clock-outline' },
  enviado: { label: 'Enviado', tono: 'ok', icono: 'mdi-check' },
  fallido: { label: 'Fallido', tono: 'crit', icono: 'mdi-alert-circle-outline' },
}

export const atencionInfo: Record<EstadoAtencion, Etiqueta> = {
  sin_revisar: { label: 'Sin revisar', tono: 'warn' },
  en_revision: { label: 'En revisión', tono: 'info' },
  atendida: { label: 'Atendida', tono: 'ok' },
}

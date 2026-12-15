import { api } from '@/api/client'

export type Rol = 'admin' | 'operador' | 'lector'

export interface SeleccionRol {
  seleccionarRol: true
  roles: Rol[]
  tokenSeleccion: string
}

export interface Perfil {
  id: number
  email: string
  nombre: string
  rol: Rol
  roles: Rol[]
  activo: boolean
  /** Fecha de alta de la cuenta (ISO 8601 UTC). */
  createdAt: string
  /** E.164 (`+527711234567`) o null si la cuenta aún no lo registra. */
  telefonoWhatsapp: string | null
  /** Si recibe avisos de alertas por WhatsApp. */
  whatsappActivo: boolean
}

/** Lo único que cada usuario cambia de sí mismo (PATCH /api/auth/me). */
export type CambiosPerfil = Partial<Pick<Perfil, 'whatsappActivo'>> & { telefonoWhatsapp?: string }

export const authApi = {
  /** 401 genérico ante credenciales inválidas o cuenta inactiva; 429 al superar el límite. */
  login: (email: string, password: string) =>
    api<Perfil | SeleccionRol>('/api/auth/login', { method: 'POST', body: { email, password }, silencio401: true }),

  elegirRol: (tokenSeleccion: string, rol: Rol) =>
    api<Perfil>('/api/auth/login/rol', { method: 'POST', body: { tokenSeleccion, rol }, silencio401: true }),

  me: (signal?: AbortSignal) =>
    api<Perfil>('/api/auth/me', { signal, silencio401: true }),

  /** 400 si el teléfono no es válido o se activan avisos sin teléfono. */
  actualizarPerfil: (cambios: CambiosPerfil) =>
    api<Perfil>('/api/auth/me', { method: 'PATCH', body: cambios }),

  logout: () =>
    api<void>('/api/auth/logout', { method: 'POST', silencio401: true }),
}

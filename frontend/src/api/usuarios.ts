import type { Perfil, Rol } from '@/api/auth'
import { api, type Pagina } from '@/api/client'

export type Usuario = Omit<Perfil, 'rol'>

/** Alta: `{email,nombre,roles,password,telefonoWhatsapp}`; `whatsappActivo` vale true si se omite. */
export interface NuevoUsuario {
  email: string
  nombre: string
  roles: Rol[]
  password: string
  telefonoWhatsapp: string
  whatsappActivo?: boolean
}

/** Edición parcial: al menos uno de los campos. El teléfono no se puede borrar. */
export type CambiosUsuario = Partial<Pick<Usuario, 'email' | 'nombre' | 'roles' | 'activo' | 'whatsappActivo'>> & { telefonoWhatsapp?: string }

/** Reglas del contrato para contraseñas nuevas. */
export const PASSWORD_MIN = 12
export const PASSWORD_MAX_BYTES = 72
export const bytesUtf8 = (s: string) => new TextEncoder().encode(s).length

export function validarPassword (p: string): string | null {
  if (p.length < PASSWORD_MIN) {
    return `Usa al menos ${PASSWORD_MIN} caracteres.`
  }
  if (bytesUtf8(p) > PASSWORD_MAX_BYTES) {
    return `Máximo ${PASSWORD_MAX_BYTES} bytes (los acentos y emojis cuentan doble o más).`
  }
  return null
}

export type UsuarioAsignable = Pick<Perfil, 'id' | 'nombre'>

export const usuariosApi = {
  asignables: () => api<{ items: UsuarioAsignable[] }>('/api/usuarios/asignables'),

  /** Solo admin. `limit` 1–100; `nextCursor` es un ID o null. */
  listar: (cursor: number | null, signal?: AbortSignal) =>
    api<Pagina<Usuario>>('/api/usuarios', { query: { cursor: cursor ?? 0, limit: 50 }, signal }),

  obtener: (id: number) => api<Usuario>(`/api/usuarios/${id}`),

  crear: (u: NuevoUsuario) => api<Usuario>('/api/usuarios', { method: 'POST', body: u }),

  /** Cambiar correo, roles o estado invalida todas las sesiones de esa cuenta. */
  actualizar: (id: number, cambios: CambiosUsuario) =>
    api<Usuario>(`/api/usuarios/${id}`, { method: 'PATCH', body: cambios }),

  /** Reemplaza la contraseña e invalida las sesiones de la cuenta. 204. */
  cambiarPassword: (id: number, password: string) =>
    api<void>(`/api/usuarios/${id}/password`, { method: 'PUT', body: { password } }),
}

import { api } from '@/api/client'

/** Perfil según el contrato: `{id,email,nombre,rol,activo,createdAt}`. */
export type Rol = 'admin' | 'lector'

export interface Perfil {
  id: number
  email: string
  nombre: string
  rol: Rol
  activo: boolean
  /** Fecha de alta de la cuenta (ISO 8601 UTC). */
  createdAt: string
}

export const authApi = {
  /** 401 genérico ante credenciales inválidas o cuenta inactiva; 429 al superar el límite. */
  login: (email: string, password: string) =>
    api<Perfil>('/api/auth/login', { method: 'POST', body: { email, password }, silencio401: true }),

  me: (signal?: AbortSignal) =>
    api<Perfil>('/api/auth/me', { signal, silencio401: true }),

  logout: () =>
    api<void>('/api/auth/logout', { method: 'POST', silencio401: true }),
}

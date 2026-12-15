import type { Rol } from '@/api/auth'

export const detallesRol = {
  admin: { nombre: 'Administrador', descripcion: 'Todo, incluidos usuarios y configuración.' },
  operador: { nombre: 'Operador', descripcion: 'Atiende alertas y tickets.' },
  lector: { nombre: 'Lector', descripcion: 'Consulta y gestiona sus propios avisos.' },
} satisfies Record<Rol, { nombre: string, descripcion: string }>

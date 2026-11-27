import { api, type Pagina, todasLasPaginas } from '@/api/client'

export type Prioridad = 'Alta' | 'Media' | 'Baja'
export type EstadoTicket = 'Abierto' | 'En progreso' | 'Cerrado'

export interface Ticket {
  id: number
  titulo: string
  descripcion: string
  prioridad: Prioridad
  estado: EstadoTicket
  creadoPor: number | null
  creadoPorNombre: string | null
  asignadoA: number | null
  asignadoNombre: string | null
  alertId: number | null
  createdAt: string
  updatedAt: string
}

export interface Comentario {
  id: number
  ticketId: number
  authorId: number | null
  authorName: string | null
  texto: string
  createdAt: string
}

export interface FiltrosTickets {
  estado?: EstadoTicket
  prioridad?: Prioridad
  asignadoA?: number
  alertId?: number
}

export interface NuevoTicket {
  titulo: string
  descripcion: string
  prioridad: Prioridad
  asignadoA: number | null
}

export type CambiosTicket = Partial<{ titulo: string, descripcion: string, prioridad: Prioridad, estado: EstadoTicket, asignadoA: number | null }>

export const ticketsApi = {
  pagina: (f: FiltrosTickets & { cursor?: number | null, limit?: number } = {}, signal?: AbortSignal) =>
    api<Pagina<Ticket>>('/api/tickets', { query: { ...f, cursor: f.cursor ?? undefined }, signal }),
  todos: (f: FiltrosTickets = {}, signal?: AbortSignal) => todasLasPaginas<Ticket>('/api/tickets', { ...f }, signal),
  obtener: (id: number, signal?: AbortSignal) => api<Ticket>(`/api/tickets/${id}`, { signal }),
  crear: (t: NuevoTicket) => api<Ticket>('/api/tickets', { method: 'POST', body: t }),
  actualizar: (id: number, c: CambiosTicket) => api<Ticket>(`/api/tickets/${id}`, { method: 'PATCH', body: c }),
  comentarios: (id: number, signal?: AbortSignal) => todasLasPaginas<Comentario>(`/api/tickets/${id}/comentarios`, {}, signal),
  comentar: (id: number, texto: string) => api<Comentario>(`/api/tickets/${id}/comentarios`, { method: 'POST', body: { texto } }),
}

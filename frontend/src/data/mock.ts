export type EstadoDispositivo = 'online' | 'warning' | 'offline'
export type Severidad = 'critica' | 'advertencia' | 'info'

export interface Dispositivo {
  id: number
  nombre: string
  ip: string
  tipo: 'router' | 'switch' | 'servidor'
  ubicacion: string
  estado: EstadoDispositivo
  cpu: number
  ultimoPing: string
}

export interface Alerta {
  id: number
  dispositivo: string
  tipo: string
  severidad: Severidad
  estado: 'abierta' | 'resuelta'
  inicio: string
  descripcion: string
}

export const dispositivos: Dispositivo[] = [
  { id: 1, nombre: 'Core-Router-01', ip: '10.0.0.1', tipo: 'router', ubicacion: 'Sala de servidores', estado: 'online', cpu: 34, ultimoPing: 'hace 5 s' },
  { id: 2, nombre: 'Core-Router-02', ip: '10.0.0.2', tipo: 'router', ubicacion: 'Sala de servidores', estado: 'warning', cpu: 83, ultimoPing: 'hace 10 s' },
  { id: 3, nombre: 'Dist-Switch-01', ip: '10.0.1.1', tipo: 'switch', ubicacion: 'Piso 1', estado: 'online', cpu: 12, ultimoPing: 'hace 8 s' },
  { id: 4, nombre: 'Dist-Switch-02', ip: '10.0.1.2', tipo: 'switch', ubicacion: 'Piso 2', estado: 'online', cpu: 8, ultimoPing: 'hace 12 s' },
  { id: 5, nombre: 'Access-Switch-01', ip: '10.0.2.1', tipo: 'switch', ubicacion: 'Piso 3', estado: 'offline', cpu: 0, ultimoPing: 'hace 5 min' },
  { id: 6, nombre: 'Web-Server-01', ip: '10.0.3.1', tipo: 'servidor', ubicacion: 'Centro de datos', estado: 'online', cpu: 67, ultimoPing: 'hace 3 s' },
  { id: 7, nombre: 'DB-Server-01', ip: '10.0.3.2', tipo: 'servidor', ubicacion: 'Centro de datos', estado: 'online', cpu: 45, ultimoPing: 'hace 6 s' },
  { id: 8, nombre: 'Backup-Server', ip: '10.0.3.3', tipo: 'servidor', ubicacion: 'Centro de datos', estado: 'warning', cpu: 91, ultimoPing: 'hace 15 s' },
]

export const alertas: Alerta[] = [
  { id: 1, dispositivo: 'Access-Switch-01', tipo: 'Caída', severidad: 'critica', estado: 'abierta', inicio: '29/09/2026 09:14', descripcion: 'Sin respuesta a solicitudes ICMP ping' },
  { id: 2, dispositivo: 'Core-Router-02', tipo: 'CPU alta', severidad: 'advertencia', estado: 'abierta', inicio: '29/09/2026 10:32', descripcion: 'CPU superó el umbral del 80%' },
  { id: 3, dispositivo: 'Backup-Server', tipo: 'CPU crítica', severidad: 'critica', estado: 'abierta', inicio: '29/09/2026 11:05', descripcion: 'Proceso de respaldo utilizando 91% CPU' },
  { id: 4, dispositivo: 'DB-Server-01', tipo: 'RAM alta', severidad: 'advertencia', estado: 'abierta', inicio: '29/09/2026 08:50', descripcion: 'Uso de memoria RAM por encima del 85%' },
  { id: 5, dispositivo: 'Dist-Switch-01', tipo: 'Caída', severidad: 'critica', estado: 'resuelta', inicio: '28/09/2026 22:15', descripcion: 'Enlace restablecido exitosamente' },
  { id: 6, dispositivo: 'Core-Router-01', tipo: 'CPU alta', severidad: 'advertencia', estado: 'resuelta', inicio: '27/09/2026 14:00', descripcion: 'Pico de tráfico normalizado' },
]
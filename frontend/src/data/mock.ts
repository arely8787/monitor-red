import { reactive } from 'vue'

export type EstadoDispositivo = 'desconocido' | 'online' | 'warning' | 'offline'
export type MetodoMonitorizacion = 'snmp' | 'restconf' | 'ping'
export type Severidad = 'critica' | 'advertencia' | 'info'

export interface Dispositivo {
  id: number
  nombre: string
  ip: string
  tipo: 'router' | 'switch' | 'servidor'
  ubicacion: string
  estado: EstadoDispositivo
  cpu: number
  memoria: number
  uptime: number
  metodo: MetodoMonitorizacion
  fabricante: string
  modelo: string
  ultimoPing: string
}

export interface DispositivoForm {
  id?: number
  nombre: string
  ip: string
  tipo: Dispositivo['tipo']
  ubicacion: string
  metodo: MetodoMonitorizacion
  descripcion: string
  comunidadSnmp: string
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

export interface Notificacion {
  id: number
  titulo: string
  mensaje: string
  hora: string
  leida: boolean
  icon: string
  color: string
}

export const METODOS: MetodoMonitorizacion[] = ['snmp', 'restconf', 'ping']

export const METODO_ETIQUETAS: Record<MetodoMonitorizacion, string> = {
  snmp: 'SNMP',
  restconf: 'RESTCONF',
  ping: 'ICMP'
}

const pingHace = (segundos: number) => new Date(Date.now() - segundos * 1000).toISOString()

export const dispositivos: Dispositivo[] = [
  { id: 1, nombre: 'Core-Router-01', ip: '10.0.0.1', tipo: 'router', ubicacion: 'Sala de servidores', estado: 'online', cpu: 34, memoria: 48, uptime: 2629743, metodo: 'snmp', fabricante: 'Cisco', modelo: 'ISR 4451', ultimoPing: pingHace(5) },
  { id: 2, nombre: 'Core-Router-02', ip: '10.0.0.2', tipo: 'router', ubicacion: 'Sala de servidores', estado: 'warning', cpu: 83, memoria: 71, uptime: 1804421, metodo: 'snmp', fabricante: 'Cisco', modelo: 'ISR 4451', ultimoPing: pingHace(10) },
  { id: 3, nombre: 'Dist-Switch-01', ip: '10.0.1.1', tipo: 'switch', ubicacion: 'Piso 1', estado: 'online', cpu: 12, memoria: 33, uptime: 864012, metodo: 'restconf', fabricante: 'Cisco', modelo: 'Catalyst 9300', ultimoPing: pingHace(8) },
  { id: 4, nombre: 'Dist-Switch-02', ip: '10.0.1.2', tipo: 'switch', ubicacion: 'Piso 2', estado: 'online', cpu: 8, memoria: 29, uptime: 864012, metodo: 'restconf', fabricante: 'Cisco', modelo: 'Catalyst 9300', ultimoPing: pingHace(12) },
  { id: 5, nombre: 'Access-Switch-01', ip: '10.0.2.1', tipo: 'switch', ubicacion: 'Piso 3', estado: 'offline', cpu: 0, memoria: 0, uptime: 0, metodo: 'ping', fabricante: 'Ubiquiti', modelo: 'USW-Pro-24', ultimoPing: pingHace(300) },
  { id: 6, nombre: 'Web-Server-01', ip: '10.0.3.1', tipo: 'servidor', ubicacion: 'Centro de datos', estado: 'online', cpu: 67, memoria: 74, uptime: 604800, metodo: 'ping', fabricante: 'Dell', modelo: 'PowerEdge R640', ultimoPing: pingHace(3) },
  { id: 7, nombre: 'DB-Server-01', ip: '10.0.3.2', tipo: 'servidor', ubicacion: 'Centro de datos', estado: 'online', cpu: 45, memoria: 88, uptime: 1209600, metodo: 'snmp', fabricante: 'Dell', modelo: 'PowerEdge R750', ultimoPing: pingHace(6) },
  { id: 8, nombre: 'Backup-Server', ip: '10.0.3.3', tipo: 'servidor', ubicacion: 'Centro de datos', estado: 'warning', cpu: 91, memoria: 82, uptime: 432000, metodo: 'ping', fabricante: 'Supermicro', modelo: 'SYS-1029U', ultimoPing: pingHace(15) },
]

export const alertas: Alerta[] = [
  { id: 1, dispositivo: 'Access-Switch-01', tipo: 'Caída', severidad: 'critica', estado: 'abierta', inicio: '29/09/2026 09:14', descripcion: 'Sin respuesta a solicitudes ICMP ping' },
  { id: 2, dispositivo: 'Core-Router-02', tipo: 'CPU alta', severidad: 'advertencia', estado: 'abierta', inicio: '29/09/2026 10:32', descripcion: 'CPU superó el umbral del 80%' },
  { id: 3, dispositivo: 'Backup-Server', tipo: 'CPU crítica', severidad: 'critica', estado: 'abierta', inicio: '29/09/2026 11:05', descripcion: 'Proceso de respaldo utilizando 91% CPU' },
  { id: 4, dispositivo: 'DB-Server-01', tipo: 'RAM alta', severidad: 'advertencia', estado: 'abierta', inicio: '29/09/2026 08:50', descripcion: 'Uso de memoria RAM por encima del 85%' },
  { id: 5, dispositivo: 'Dist-Switch-01', tipo: 'Caída', severidad: 'critica', estado: 'resuelta', inicio: '28/09/2026 22:15', descripcion: 'Enlace restablecido exitosamente' },
  { id: 6, dispositivo: 'Core-Router-01', tipo: 'CPU alta', severidad: 'advertencia', estado: 'resuelta', inicio: '27/09/2026 14:00', descripcion: 'Pico de tráfico normalizado' },
]

export const notificaciones = reactive<Notificacion[]>([
  {
    id: 1,
    titulo: 'Alerta crítica: Access-Switch-01',
    mensaje: 'El dispositivo no responde a ping. Se generó ticket TKT-001.',
    hora: '09:14',
    leida: false,
    icon: 'mdi-alert-outline',
    color: '#ef4444'
  },
  {
    id: 2,
    titulo: 'Alerta crítica: Backup-Server',
    mensaje: 'CPU al 91%. Se generó ticket TKT-002.',
    hora: '11:05',
    leida: false,
    icon: 'mdi-alert-outline',
    color: '#ef4444'
  },
  {
    id: 3,
    titulo: 'Alerta: Core-Router-02',
    mensaje: 'CPU al 83%. Por encima del umbral configurado.',
    hora: '10:32',
    leida: false,
    icon: 'mdi-alert-outline',
    color: '#ef4444'
  },
  {
    id: 4,
    titulo: 'Ticket TKT-002 asignado',
    mensaje: 'Se te asignó el ticket de Backup-Server.',
    hora: '11:08',
    leida: true,
    icon: 'mdi-checkbox-blank-outline',
    color: '#0ea5e9'
  },
  {
    id: 5,
    titulo: 'Alerta resuelta: Dist-Switch-01',
    mensaje: 'El equipo volvió en línea. Duración: 29 min.',
    hora: 'Ayer',
    leida: true,
    icon: 'mdi-check-circle-outline',
    color: '#22c55e'
  }
])

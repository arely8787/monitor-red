import { api } from '@/api/client'

/* ───── Tipos según docs/API_CONTRACT.md ───── */

export type TipoDispositivo = 'router' | 'switch' | 'servidor'
export type MetodoDispositivo = 'ping' | 'restconf' | 'snmp'
export type EstadoDispositivo = 'desconocido' | 'online' | 'warning' | 'offline'

export interface RestconfInfo {
  port: number
  /** Solo se devuelve a admin y se omite si está vacío. */
  username?: string
  insecureTls: boolean
  /** Hay credenciales guardadas para host/puerto/usuario vigentes. NO significa que funcionen. */
  credentialsConfigured: boolean
}

export interface Dispositivo {
  id: number
  nombre: string
  ip: string
  tipo: TipoDispositivo
  ubicacion: string
  /** `""` si está vacía. El PUT es completo: hay que reenviarla para conservarla. */
  descripcion: string
  estado: EstadoDispositivo
  /** CPU (%) de la última muestra, o null si no se midió (solo equipos RESTCONF). */
  cpu: number | null
  /** Memoria (%) de la última muestra, o null si no se midió. */
  memoria: number | null
  /** null mientras no se mida (nunca 0). */
  uptime: number | null
  metodo: MetodoDispositivo
  fabricante: string
  modelo: string
  /** Provisional: fecha de edición, NO la hora del último ping. */
  ultimoPing: string
  restconf?: RestconfInfo
}

export interface RestconfEntrada {
  port?: number
  username?: string
  /** Vacía u omitida conserva la credencial existente. */
  password?: string
}

/** Cuerpo de POST y PUT (el PUT es completo). */
export interface DispositivoEntrada {
  nombre: string
  ip: string
  tipo: TipoDispositivo
  ubicacion: string
  metodo: MetodoDispositivo
  descripcion: string
  fabricante: string
  modelo: string
  restconf?: RestconfEntrada
}

/** Memoria del pool `Processor` (el porcentaje sale solo de ese pool). */
export interface MemoriaMuestra {
  porcentaje: number
  totalBytes: number
  usadaBytes: number
  pools: { nombre: string, totalBytes: number, usadaBytes: number, libreBytes: number }[]
}

/** Interfaz física. Contadores acumulados; un valor faltante llega como null, no 0. */
export interface InterfazMuestra {
  nombre: string
  tipo: string | null
  estadoAdmin: string | null
  estadoOper: string | null
  velocidadBps: number | null
  mac: string | null
  bytesEntrada: number | null
  bytesSalida: number | null
  erroresEntrada: number | null
  erroresSalida: number | null
  descartesEntrada: number | null
  descartesSalida: number | null
  /** Si cambia entre dos muestras, los contadores se reiniciaron. */
  contadoresDesde: string | null
}

/**
 * Muestra del monitoreo. `available` null = indeterminado.
 * `cpu`, `memoria` e `interfaces` solo se miden en equipos RESTCONF; si no
 * se midieron llegan como null (nunca 0).
 */
export interface Muestra {
  id: number
  deviceId: number
  sampledAt: string
  available: boolean | null
  diagnosticCode: string | null
  cpu?: number | null
  memoria?: MemoriaMuestra | null
  interfaces?: InterfazMuestra[] | null
}

export interface EstadoActual {
  deviceId: number
  estado: EstadoDispositivo
  latest: Muestra | null
}

/** Resultado de la prueba manual. HTTP 200 puede traer ok:false. */
export interface ResultadoConectividad {
  method: string
  ok: boolean
  code: string
  message: string
}

/* ───── Llamadas ───── */

export const dispositivosApi = {
  listar: (signal?: AbortSignal) => api<Dispositivo[]>('/api/dispositivos', { signal }),
  obtener: (id: number, signal?: AbortSignal) => api<Dispositivo>(`/api/dispositivos/${id}`, { signal }),
  crear: (d: DispositivoEntrada) => api<Dispositivo>('/api/dispositivos', { method: 'POST', body: d }),
  actualizar: (id: number, d: DispositivoEntrada) => api<Dispositivo>(`/api/dispositivos/${id}`, { method: 'PUT', body: d }),
  eliminar: (id: number) => api<void>(`/api/dispositivos/${id}`, { method: 'DELETE' }),

  estado: (id: number, signal?: AbortSignal) => api<EstadoActual>(`/api/dispositivos/${id}/estado`, { signal }),
  ultimaMuestra: (id: number, signal?: AbortSignal) => api<Muestra | null>(`/api/dispositivos/${id}/metricas/ultima`, { signal }),
  /** De la más reciente a la más antigua. `limit` 1–500 (100 por defecto). */
  historial: (id: number, params: { limit?: number, desde?: string, hasta?: string } = {}, signal?: AbortSignal) =>
    api<Muestra[]>(`/api/dispositivos/${id}/metricas`, { query: params, signal }),

  /** Diagnóstico manual (sin cuerpo). 429 si se alcanzó el límite de sondas. */
  probar: (id: number) => api<ResultadoConectividad>(`/api/dispositivos/${id}/conectividad`, { method: 'POST', timeout: 30_000 }),
}

/**
 * Fabricante y modelo llegan como `""` cuando están vacíos. Versiones viejas
 * del backend mandaban "—": también se trata como vacío.
 */
export const limpio = (v: string | null | undefined) => (!v || v.trim() === '—' ? '' : v)

/** Para mostrar: el guion lo pone la interfaz, no el servidor. */
export const oGuion = (v: string | null | undefined) => limpio(v) || '—'

/* ───── Lenguaje compartido ───── */

export const tipoLabel: Record<TipoDispositivo, string> = { router: 'Router', switch: 'Switch', servidor: 'Servidor' }
export const metodoLabel: Record<MetodoDispositivo, string> = { ping: 'Ping (ICMP)', restconf: 'RESTCONF', snmp: 'SNMP' }

export const estadoInfo: Record<EstadoDispositivo, { label: string, tono: 'ok' | 'warn' | 'crit' | 'mute' }> = {
  online: { label: 'En línea', tono: 'ok' },
  warning: { label: 'Advertencia', tono: 'warn' },
  offline: { label: 'Caído', tono: 'crit' },
  desconocido: { label: 'Sin medición', tono: 'mute' },
}

/** Códigos de diagnóstico del contrato, explicados. */
export const diagnostico: Record<string, string> = {
  ok: 'Eco ICMP recibido o respuesta HTTPS correcta de RESTCONF.',
  destination_denied: 'El destino está fuera de las redes o puertos autorizados para monitoreo.',
  resolution: 'No se pudo resolver o verificar el destino de forma segura.',
  unreachable: 'No hubo conexión con el equipo.',
  timeout: 'El equipo no respondió dentro del tiempo límite.',
  permission: 'El servidor no tiene permiso para enviar pings (sockets ICMP).',
  tls: 'Falló la validación o negociación TLS (certificado no confiable o configuración insegura).',
  authentication: 'El equipo rechazó las credenciales (HTTP 401/403).',
  restconf: 'Respuesta HTTP inesperada de RESTCONF (incluida una redirección).',
  credentials_required: 'Faltan credenciales utilizables para este destino.',
  configuration: 'Falta configuración en el servidor (por ejemplo, la clave de cifrado).',
  unsupported: 'SNMP todavía no tiene prueba de disponibilidad.',
  busy: 'Se alcanzó el límite de pruebas simultáneas. Intenta en unos segundos.',
}

export function explicarCodigo (code: string | null | undefined) {
  return code ? (diagnostico[code] ?? `Código «${code}».`) : 'Sin código de diagnóstico.'
}

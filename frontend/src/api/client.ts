/**
 * Cliente HTTP único para la API de monitor-red.
 *
 * Reglas del contrato (docs/API_CONTRACT.md):
 * - Rutas relativas (/api/…): en desarrollo pasan por el proxy de Vite y en
 *   producción Pulso y la API viven en el mismo sitio.
 * - La sesión es una cookie HttpOnly: el frontend nunca guarda tokens ni
 *   contraseñas. Se envían credenciales del mismo origen.
 * - Login, logout y toda escritura llevan `X-CSRF-Protection: 1`.
 * - Los errores llegan como `{"message": "…"}`. Aquí se traducen a un
 *   ApiError con un tipo estable; nunca se convierten en datos ficticios.
 */

export type TipoError
  = | 'sin-sesion' // 401
    | 'prohibido' // 403: rol insuficiente o CSRF
    | 'no-encontrado' // 404
    | 'conflicto' // 409
    | 'invalido' // 400
    | 'limite' // 429
    | 'no-disponible' // 503
    | 'servidor' // otros 5xx
    | 'red' // sin respuesta (backend caído, sin internet, tiempo agotado)
    | 'desconocido'

export class ApiError extends Error {
  readonly status: number
  readonly tipo: TipoError

  constructor (status: number, tipo: TipoError, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.tipo = tipo
  }
}

function tipoPorStatus (s: number): TipoError {
  if (s === 400) {
    return 'invalido'
  }
  if (s === 401) {
    return 'sin-sesion'
  }
  if (s === 403) {
    return 'prohibido'
  }
  if (s === 404) {
    return 'no-encontrado'
  }
  if (s === 409) {
    return 'conflicto'
  }
  if (s === 429) {
    return 'limite'
  }
  // 502/504: el proxy (Vite o el de producción) no alcanzó al backend.
  if ([502, 503, 504].includes(s)) {
    return 'no-disponible'
  }
  if (s >= 500) {
    return 'servidor'
  }
  return 'desconocido'
}

/** Mensaje en español para cada tipo, cuando el backend no da uno útil. */
export const mensajePorTipo: Record<TipoError, string> = {
  'sin-sesion': 'Tu sesión terminó. Vuelve a entrar.',
  'prohibido': 'No tienes permiso para hacer esto.',
  'no-encontrado': 'No encontramos lo que buscas.',
  'conflicto': 'Ya existe un registro con esos datos.',
  'invalido': 'Revisa los datos e inténtalo de nuevo.',
  'limite': 'Demasiados intentos. Espera un minuto.',
  'no-disponible': 'El servicio no está disponible por ahora.',
  'servidor': 'El servidor tuvo un problema.',
  'red': 'No pudimos contactar al servidor.',
  'desconocido': 'Algo salió mal.',
}

/* ── Aviso de sesión vencida ──
   Si una petición autenticada responde 401, la sesión dejó de ser válida
   (expiró, se revocó o cambió el rol). El módulo de sesión se suscribe. */
type Oyente = () => void
const alPerderSesion = new Set<Oyente>()
export function onSesionPerdida (fn: Oyente) {
  alPerderSesion.add(fn)
  return () => alPerderSesion.delete(fn)
}

export interface Opciones {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  body?: unknown
  query?: Record<string, string | number | boolean | null | undefined>
  signal?: AbortSignal
  /** Tiempo máximo en ms (por defecto 15 s). */
  timeout?: number
  /** No avisar de sesión perdida ante 401 (login y /auth/me lo manejan solos). */
  silencio401?: boolean
  /** Enviar X-CSRF-Protection también en un GET (GET /api/configuracion lo exige). */
  csrf?: boolean
}

function armarUrl (ruta: string, query?: Opciones['query']) {
  if (!query) {
    return ruta
  }
  const qs = new URLSearchParams()
  for (const [k, v] of Object.entries(query)) {
    if (v !== undefined && v !== null && v !== '') {
      qs.set(k, String(v))
    }
  }
  const s = qs.toString()
  return s ? `${ruta}?${s}` : ruta
}

export async function api<T> (ruta: string, op: Opciones = {}): Promise<T> {
  const method = op.method ?? 'GET'
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (op.body !== undefined) {
    headers['Content-Type'] = 'application/json'
  }
  if (method !== 'GET' || op.csrf) {
    headers['X-CSRF-Protection'] = '1'
  }

  // Combina la cancelación externa con el tiempo máximo.
  const ctrl = new AbortController()
  const timer = window.setTimeout(() => ctrl.abort(new DOMException('timeout', 'TimeoutError')), op.timeout ?? 15_000)
  const onAbort = () => ctrl.abort(op.signal?.reason)
  op.signal?.addEventListener('abort', onAbort, { once: true })

  let res: Response
  try {
    res = await fetch(armarUrl(ruta, op.query), {
      method,
      headers,
      body: op.body === undefined ? undefined : JSON.stringify(op.body),
      credentials: 'same-origin',
      signal: ctrl.signal,
    })
  } catch (error) {
    // Una cancelación pedida por quien llama se propaga tal cual.
    if (op.signal?.aborted) {
      throw error
    }
    throw new ApiError(0, 'red', mensajePorTipo.red)
  } finally {
    clearTimeout(timer)
    op.signal?.removeEventListener('abort', onAbort)
  }

  if (res.status === 204) {
    return undefined as T
  }

  const texto = await res.text()
  let datos: unknown = null
  if (texto) {
    try {
      datos = JSON.parse(texto)
    } catch {
      datos = null
    }
  }

  if (!res.ok) {
    const tipo = tipoPorStatus(res.status)
    const msg = (datos && typeof datos === 'object' && 'message' in datos && typeof datos.message === 'string')
      ? datos.message
      : mensajePorTipo[tipo]
    if (tipo === 'sin-sesion' && !op.silencio401) {
      for (const fn of alPerderSesion) {
        fn()
      }
    }
    throw new ApiError(res.status, tipo, msg)
  }

  return datos as T
}

/** Página del contrato: `{items,nextCursor}`. */
export interface Pagina<T> {
  items: T[]
  nextCursor: number | null
}

/**
 * Recorre todas las páginas de un listado con cursor. Sirve para totales
 * (el dashboard no debe contar solo la primera página).
 */
export async function todasLasPaginas<T> (ruta: string, query: Opciones['query'] = {}, signal?: AbortSignal, max = 50): Promise<T[]> {
  const out: T[] = []
  let cursor: number | null = null
  for (let i = 0; i < max; i++) {
    const p: Pagina<T> = await api<Pagina<T>>(ruta, { query: { ...query, limit: 100, cursor: cursor ?? undefined }, signal })
    out.push(...p.items)
    if (p.nextCursor === null) {
      return out
    }
    cursor = p.nextCursor
  }
  return out
}

/** Estado de dependencias del backend (PostgreSQL y Redis). */
export async function backendListo (signal?: AbortSignal): Promise<boolean> {
  try {
    await api<{ status: string }>('/readyz', { signal, timeout: 5000, silencio401: true })
    return true
  } catch {
    return false
  }
}

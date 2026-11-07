const baseUrl = import.meta.env.VITE_API_URL || '/api'

export const useMock = import.meta.env.VITE_USE_MOCK === 'true'

export class ApiError extends Error {
  readonly status: number

  constructor (status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

const mensajeDeError = async (res: Response): Promise<string> => {
  try {
    const cuerpo = await res.json() as { message?: string; error?: string }

    return cuerpo.message || cuerpo.error || `Error ${res.status} al llamar a la API`
  } catch {
    return `Error ${res.status} al llamar a la API`
  }
}

export async function apiFetch<T> (ruta: string, options: RequestInit = {}): Promise<T> {
  let res: Response

  try {
    res = await fetch(`${baseUrl}${ruta}`, {
      ...options,
      headers: { 'Content-Type': 'application/json', ...options.headers }
    })
  } catch {
    throw new ApiError(0, 'No hay conexión con el servidor de la API')
  }

  if (!res.ok) throw new ApiError(res.status, await mensajeDeError(res))
  if (res.status === 204) return undefined as T

  return res.json() as Promise<T>
}

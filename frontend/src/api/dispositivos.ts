import { apiFetch, ApiError, useMock } from '@/api/client'
import { dispositivos as dispositivosMock, type Dispositivo, type DispositivoForm } from '@/data/mock'

const SIN_DATO = '—'
const LATENCIA_MOCK = 150

const esperar = () => new Promise<void>(resolve => setTimeout(resolve, LATENCIA_MOCK))

let store: Dispositivo[] | null = null

const obtenerStore = (): Dispositivo[] => {
  store ??= structuredClone(dispositivosMock)

  return store
}

const copiar = (lista: Dispositivo[]): Dispositivo[] => structuredClone(lista)

const desdeFormulario = (form: DispositivoForm): Omit<Dispositivo, 'id'> => ({
  nombre: form.nombre,
  ip: form.ip,
  tipo: form.tipo,
  ubicacion: form.ubicacion,
  metodo: form.metodo,
  estado: 'online',
  cpu: 0,
  memoria: 0,
  uptime: 0,
  fabricante: SIN_DATO,
  modelo: SIN_DATO,
  ultimoPing: new Date().toISOString()
})

const siguienteId = (lista: Dispositivo[]): number =>
  lista.length ? Math.max(...lista.map(d => d.id)) + 1 : 1

export async function listar (): Promise<Dispositivo[]> {
  if (useMock) {
    await esperar()

    return copiar(obtenerStore())
  }

  return apiFetch<Dispositivo[]>('/dispositivos')
}

export async function obtener (id: number): Promise<Dispositivo> {
  if (useMock) {
    await esperar()

    const encontrado = obtenerStore().find(d => d.id === id)

    if (!encontrado) throw new ApiError(404, `No se encontró el dispositivo #${id}`)

    return structuredClone(encontrado)
  }

  return apiFetch<Dispositivo>(`/dispositivos/${id}`)
}

export async function crear (form: DispositivoForm): Promise<Dispositivo> {
  if (useMock) {
    await esperar()

    const nuevo: Dispositivo = { ...desdeFormulario(form), id: siguienteId(obtenerStore()) }

    obtenerStore().push(nuevo)

    return structuredClone(nuevo)
  }

  return apiFetch<Dispositivo>('/dispositivos', {
    method: 'POST',
    body: JSON.stringify(form)
  })
}

export async function editar (id: number, form: DispositivoForm): Promise<Dispositivo> {
  if (useMock) {
    await esperar()

    const lista = obtenerStore()
    const indice = lista.findIndex(d => d.id === id)

    if (indice === -1) throw new ApiError(404, `No se encontró el dispositivo #${id}`)

    const actualizado: Dispositivo = {
      ...lista[indice],
      ...desdeFormulario(form),
      id,
      estado: lista[indice].estado,
      cpu: lista[indice].cpu,
      memoria: lista[indice].memoria,
      uptime: lista[indice].uptime,
      fabricante: lista[indice].fabricante,
      modelo: lista[indice].modelo
    }

    lista[indice] = actualizado

    return structuredClone(actualizado)
  }

  return apiFetch<Dispositivo>(`/dispositivos/${id}`, {
    method: 'PUT',
    body: JSON.stringify(form)
  })
}

export async function eliminar (id: number): Promise<void> {
  if (useMock) {
    await esperar()

    const lista = obtenerStore()
    const indice = lista.findIndex(d => d.id === id)

    if (indice === -1) throw new ApiError(404, `No se encontró el dispositivo #${id}`)

    lista.splice(indice, 1)

    return
  }

  await apiFetch<void>(`/dispositivos/${id}`, { method: 'DELETE' })
}

export const dispositivosApi = { listar, obtener, crear, editar, eliminar }

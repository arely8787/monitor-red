const SEGUNDO = 1000
const MINUTO = 60
const HORA = 60 * MINUTO
const DIA = 24 * HORA

export function tiempoRelativo(iso: string, ahora = Date.now()): string {
  const marca = new Date(iso).getTime()

  if (Number.isNaN(marca)) return '—'

  const segundos = Math.max(0, Math.floor((ahora - marca) / SEGUNDO))

  if (segundos < MINUTO) return `hace ${segundos} s`
  if (segundos < HORA) return `hace ${Math.floor(segundos / MINUTO)} min`
  if (segundos < DIA) return `hace ${Math.floor(segundos / HORA)} h`

  return `hace ${Math.floor(segundos / DIA)} d`
}

export function formatearUptime(segundos: number): string {
  if (segundos <= 0) return '—'

  const dias = Math.floor(segundos / DIA)
  const horas = Math.floor((segundos % DIA) / HORA)
  const minutos = Math.floor((segundos % HORA) / MINUTO)

  if (dias > 0) return `${dias} d ${horas} h ${minutos} min`
  if (horas > 0) return `${horas} h ${minutos} min`

  return `${minutos} min`
}

export function formatearFechaHora(fecha: Date): string {
  return new Intl.DateTimeFormat('es-MX', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  }).format(fecha)
}

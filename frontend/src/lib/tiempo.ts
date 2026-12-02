/**
 * Fechas de la API (ISO 8601 UTC) dichas como persona, en la zona local.
 */

const rtf = new Intl.RelativeTimeFormat('es-MX', { numeric: 'auto' })

/** "hace 3 min", "hace 2 h", "ayer"… Devuelve '' si la fecha no es válida. */
export function hace (iso: string | null | undefined, ahora = Date.now()): string {
  if (!iso) {
    return ''
  }
  const t = Date.parse(iso)
  if (Number.isNaN(t)) {
    return ''
  }
  const s = Math.round((t - ahora) / 1000)
  const abs = Math.abs(s)
  if (abs < 45) {
    return 'hace un momento'
  }
  if (abs < 3600) {
    return rtf.format(Math.round(s / 60), 'minute')
  }
  if (abs < 86_400) {
    return rtf.format(Math.round(s / 3600), 'hour')
  }
  if (abs < 86_400 * 30) {
    return rtf.format(Math.round(s / 86_400), 'day')
  }
  return fechaCorta(iso)
}

/** "27 nov 2026, 17:20" en hora local. */
export function fechaCorta (iso: string | null | undefined): string {
  if (!iso) {
    return ''
  }
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) {
    return ''
  }
  return d.toLocaleString('es-MX', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit', hour12: false })
}

/**
 * Tiempo transcurrido entre una fecha ISO y `hasta` (ms), dicho corto:
 * "45 s", "3 min 05 s", "2 h 07 min", "3 d 4 h". Con `segundos=false`
 * omite los segundos a partir del primer minuto.
 */
export function duracion (desde: string, hasta: number, segundos = true): string {
  const t = Date.parse(desde)
  if (Number.isNaN(t)) {
    return ''
  }
  let s = Math.max(0, Math.floor((hasta - t) / 1000))
  const d = Math.floor(s / 86_400)
  s %= 86_400
  const h = Math.floor(s / 3600)
  s %= 3600
  const m = Math.floor(s / 60)
  s %= 60
  const dos = (n: number) => String(n).padStart(2, '0')
  if (d > 0) {
    return `${d} d ${h} h`
  }
  if (h > 0) {
    return `${h} h ${dos(m)} min`
  }
  if (m > 0) {
    return segundos ? `${m} min ${dos(s)} s` : `${m} min`
  }
  return `${s} s`
}

/** "17:20:05" en hora local. */
export function hora (iso: string): string {
  return new Date(iso).toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false })
}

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

/** "17:20:05" en hora local. */
export function hora (iso: string): string {
  return new Date(iso).toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false })
}

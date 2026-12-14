/**
 * Número de WhatsApp: mismas reglas que `auth.Phone` en el backend
 * (docs/API_CONTRACT.md). El backend vuelve a validar; esto solo adelanta el
 * aviso mientras se escribe.
 */

export const AYUDA_TELEFONO = '10 dígitos, ej. 7711234567'

/** Quita espacios, guiones, puntos y paréntesis. */
const limpiar = (v: string) => v.trim().replace(/[\s\-.()]/g, '')

/** El número en E.164 (+527711234567) o un mensaje de error en español. */
export function normalizarTelefono (valor: string): { ok: true, valor: string } | { ok: false, error: string } {
  const v = limpiar(valor ?? '')
  if (!v) {
    return { ok: false, error: 'El número de WhatsApp es obligatorio.' }
  }
  const internacional = v.startsWith('+')
  const digitos = internacional ? v.slice(1) : v
  if (!/^\d+$/.test(digitos)) {
    return { ok: false, error: 'Solo dígitos y, al inicio, el signo +.' }
  }
  if (!internacional) {
    return digitos.length === 10 && digitos[0] !== '0'
      ? { ok: true, valor: `+52${digitos}` }
      : { ok: false, error: `Escribe ${AYUDA_TELEFONO}, o el número con + y código de país.` }
  }
  if (digitos.startsWith('52')) {
    let nacional = digitos.slice(2)
    // +521 + 10 dígitos: formato anterior de celulares mexicanos.
    if (nacional.length === 11 && nacional[0] === '1') {
      nacional = nacional.slice(1)
    }
    return nacional.length === 10 && nacional[0] !== '0'
      ? { ok: true, valor: `+52${nacional}` }
      : { ok: false, error: 'Un número de México lleva +52 y 10 dígitos.' }
  }
  return digitos.length >= 8 && digitos.length <= 15 && digitos[0] !== '0'
    ? { ok: true, valor: `+${digitos}` }
    : { ok: false, error: 'El formato internacional lleva + y de 8 a 15 dígitos.' }
}

/** Regla para `v-text-field`. */
export function reglaTelefono (v: string) {
  const r = normalizarTelefono(v)
  return r.ok || r.error
}

/** +527711234567 → +52771****567 (igual que la bitácora). */
export function enmascararTelefono (t: string | null | undefined): string {
  if (!t) {
    return ''
  }
  return t.length < 10 ? '****' : `${t.slice(0, 6)}****${t.slice(-3)}`
}

/** +527711234567 → 771 123 4567 para mostrar el número propio; otros países quedan igual. */
export function telefonoLegible (t: string | null | undefined): string {
  if (!t) {
    return ''
  }
  const m = /^\+52(\d{3})(\d{3})(\d{4})$/.exec(t)
  return m ? `${m[1]} ${m[2]} ${m[3]}` : t
}

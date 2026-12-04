/**
 * Envoltura de SweetAlert2 con la piel de Pulso.
 *
 * Las páginas siguen llamando `Swal.fire({...})` igual que antes. Aquí se
 * ignoran los colores sueltos (background / color) y el `confirmButtonColor`
 * se traduce a la variable CSS del botón, para que todos los diálogos
 * compartan forma, tipografía y ritmo.
 */

import type { SweetAlertOptions, SweetAlertResult } from 'sweetalert2'
import BaseSwal from 'sweetalert2'

const base = BaseSwal.mixin({
  buttonsStyling: false,
  reverseButtons: true,
  focusCancel: false,
  showClass: { popup: 'pulso-swal-in', backdrop: 'swal2-backdrop-show' },
  hideClass: { popup: 'pulso-swal-out', backdrop: 'swal2-backdrop-hide' },
  customClass: {
    popup: 'pulso-swal',
    confirmButton: 'pulso-swal-btn pulso-swal-btn--confirm',
    cancelButton: 'pulso-swal-btn pulso-swal-btn--cancel',
  },
})

const toast = BaseSwal.mixin({
  toast: true,
  position: 'bottom-end',
  showConfirmButton: false,
  timer: 2400,
  timerProgressBar: false,
  // Sin fondo oscuro: un aviso breve no debe tapar la página.
  backdrop: false,
  showClass: { popup: 'pulso-toast-in' },
  hideClass: { popup: 'pulso-toast-out' },
  customClass: { popup: 'pulso-swal' },
})

// Mapea los colores que las páginas ya usan a los tokens del tema.
const tokenFor: Record<string, string> = {
  '#FF4D2E': 'var(--accent)',
  '#3DCF8E': 'var(--ok)',
  '#FF5D73': 'var(--crit)',
  '#E6A23C': 'var(--warn)',
}

function fire (options: SweetAlertOptions): Promise<SweetAlertResult> {
  const { background: _bg, color: _color, confirmButtonColor, toast: isToast, position: _pos, ...rest } = options as SweetAlertOptions & Record<string, unknown>

  if (isToast) {
    return toast.fire(rest as SweetAlertOptions)
  }

  const confirmToken = confirmButtonColor ? (tokenFor[String(confirmButtonColor).toUpperCase()] ?? String(confirmButtonColor)) : undefined

  return base.fire({
    ...(rest as SweetAlertOptions),
    didOpen: popup => {
      if (confirmToken) {
        popup.style.setProperty('--swal-confirm', confirmToken)
      }
    },
  })
}

export default { fire }

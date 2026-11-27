import { ref, watch } from 'vue'

/**
 * Estado compartido de la barra lateral.
 *
 * - `collapsed`: modo riel (solo íconos). Se recuerda entre visitas.
 * - `reduceMotion`: preferencia de movimiento elegida dentro de la app; se
 *   suma a la del sistema operativo, nunca la contradice.
 * - `shortcutsOpen`: diálogo de atajos de teclado.
 */

const KEY_RAIL = 'mr-sidebar-riel'
const KEY_MOTION = 'mr-movimiento-reducido'

const leer = (k: string) => {
  try {
    return localStorage.getItem(k) === '1'
  } catch {
    return false
  }
}

const guardar = (k: string, v: boolean) => {
  try {
    localStorage.setItem(k, v ? '1' : '0')
  } catch {
    // Almacenamiento bloqueado (modo privado estricto): la preferencia dura la sesión.
  }
}

const collapsed = ref(leer(KEY_RAIL))
const reduceMotion = ref(leer(KEY_MOTION))
const shortcutsOpen = ref(false)

watch(collapsed, v => guardar(KEY_RAIL, v))

watch(reduceMotion, v => {
  guardar(KEY_MOTION, v)
  document.documentElement.classList.toggle('reduce-motion', v)
}, { immediate: true })

export function useSidebar () {
  return {
    collapsed,
    reduceMotion,
    shortcutsOpen,
    toggle: () => (collapsed.value = !collapsed.value),
  }
}

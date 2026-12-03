import { computed, ref } from 'vue'
import { useTheme } from 'vuetify'

/**
 * Tema claro u oscuro. La elección se guarda en este navegador.
 *
 * - `index.html` lee la elección antes de pintar (sin parpadeo) y pone
 *   `<html data-tema="claro">`; los colores salen de las variables de
 *   `styles/pulso.scss`.
 * - Vuetify arranca con el tema correspondiente (`plugins/vuetify.ts`).
 * - Sin elección guardada se usa el oscuro, que es el diseño original.
 */

export type Tema = 'oscuro' | 'claro'

const CLAVE = 'pulso-tema'
export const TEMA_VUETIFY: Record<Tema, string> = { oscuro: 'pulso', claro: 'pulsoClaro' }
const FONDO: Record<Tema, string> = { oscuro: '#0B0C10', claro: '#F3F0EA' }

/** Tema con el que arranca la página (lo fijó index.html). */
export function temaInicial (): Tema {
  if (typeof document !== 'undefined' && document.documentElement.dataset.tema === 'claro') {
    return 'claro'
  }
  return 'oscuro'
}

const tema = ref<Tema>(temaInicial())

export function useTema () {
  const vuetify = useTheme()

  function poner (t: Tema) {
    tema.value = t
    const html = document.documentElement
    if (t === 'claro') {
      html.dataset.tema = 'claro'
    } else {
      delete html.dataset.tema
    }
    document.querySelector('meta[name="theme-color"]')?.setAttribute('content', FONDO[t])
    vuetify.change(TEMA_VUETIFY[t])
    try {
      localStorage.setItem(CLAVE, t)
    } catch {
      // Sin almacenamiento (modo privado estricto): el cambio dura esta visita.
    }
  }

  return {
    tema: computed(() => tema.value),
    esClaro: computed(() => tema.value === 'claro'),
    poner,
    alternar: () => poner(tema.value === 'claro' ? 'oscuro' : 'claro'),
  }
}

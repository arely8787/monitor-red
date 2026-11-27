import Lenis from 'lenis'
import 'lenis/dist/lenis.css'
import { onBeforeUnmount, onMounted } from 'vue'
import { type Router } from 'vue-router'

/**
 * Scroll con suavizado ligero (Lenis). Sigue a la rueda casi 1:1: no frena ni
 * pone su propio ritmo, solo quita el escalón entre muescas.
 *
 * - Desactivado con prefers-reduced-motion y en pantallas táctiles (el dedo
 *   ya tiene su propia inercia nativa).
 * - Se pausa mientras un diálogo de Vuetify bloquea el scroll de la página.
 * - Los contenedores con scroll propio (menús, listas del buscador) se dejan
 *   en paz.
 */
let activo: Lenis | undefined

/** Lleva un elemento a la vista con el mismo suavizado del scroll. */
export function scrollToElement (el: HTMLElement, offset = -96) {
  if (activo) {
    activo.scrollTo(el, { offset, duration: 1.2, easing: (t: number) => 1 - Math.pow(1 - t, 4) })
  } else {
    const y = el.getBoundingClientRect().top + window.scrollY + offset
    window.scrollTo({ top: y, behavior: 'smooth' })
  }
}

export function useSmoothScroll (router: Router) {
  let lenis: Lenis | undefined
  let raf = 0

  onMounted(() => {
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    const coarse = window.matchMedia('(pointer: coarse)').matches
    if (reduce || coarse) return

    lenis = new Lenis({
      lerp: 0.16,
      wheelMultiplier: 1,
      prevent: node => !!(node as HTMLElement).closest?.('.v-overlay, .cmdk__list, .v-table__wrapper'),
    })
    activo = lenis

    const html = document.documentElement
    const loop = (t: number) => {
      // Vuetify marca <html> cuando un diálogo bloquea el scroll.
      if (html.classList.contains('v-overlay-scroll-blocked')) {
        lenis!.stop()
      } else {
        lenis!.start()
      }
      lenis!.raf(t)
      raf = requestAnimationFrame(loop)
    }
    raf = requestAnimationFrame(loop)

    // Al cambiar de vista, arriba sin animación: la vista nueva entra limpia.
    router.afterEach(() => lenis?.scrollTo(0, { immediate: true }))
  })

  onBeforeUnmount(() => {
    cancelAnimationFrame(raf)
    lenis?.destroy()
    activo = undefined
  })
}

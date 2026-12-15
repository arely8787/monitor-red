import type { Router } from 'vue-router'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useSesion } from '@/composables/useSesion'
import { useSidebar } from '@/composables/useSidebar'
import { navPara } from '@/data/nav'

/**
 * Atajos de teclado al estilo "ir a": se presiona G y luego la letra de la
 * sección (G → D lleva al Dashboard). Mientras G está "armada", la barra
 * lateral muestra las letras junto a cada sección para que no haya que
 * memorizarlas.
 *
 *   G + letra   ir a la sección
 *   [           colapsar / expandir la barra lateral
 *   ?           ver todos los atajos
 */

export const letraDe: Record<string, string> = {
  '/dashboard': 'D',
  '/dispositivos': 'E',
  '/alertas': 'A',
  '/tickets': 'T',
  '/reportes': 'R',
  '/notificaciones': 'N',
  '/historial-whatsapp': 'W',
  '/administracion': 'S',
}

export interface Atajo {
  teclas: string[]
  accion: string
  grupo: 'Navegación' | 'Interfaz'
}

const pantallas = computed(() => navPara(useSesion().esAdmin.value))

export const atajos = computed<Atajo[]>(() => [
  ...pantallas.value.map(n => ({ teclas: ['G', letraDe[n.to]!], accion: `Ir a ${n.titulo}`, grupo: 'Navegación' as const })),
  { teclas: ['Ctrl', 'K'], accion: 'Buscar equipos y pantallas', grupo: 'Interfaz' },
  { teclas: ['['], accion: 'Colapsar o expandir la barra lateral', grupo: 'Interfaz' },
  { teclas: ['?'], accion: 'Mostrar esta lista', grupo: 'Interfaz' },
  { teclas: ['Esc'], accion: 'Cerrar lo que esté abierto', grupo: 'Interfaz' },
])

/** G armada: se comparte para que la barra lateral muestre las letras. */
const armed = ref(false)

function escribiendo (el: EventTarget | null) {
  const t = el as HTMLElement | null
  if (!t) {
    return false
  }
  return t.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(t.tagName)
}

export function useShortcuts (router?: Router) {
  const { toggle, shortcutsOpen } = useSidebar()
  let timer: number | undefined

  function desarmar () {
    armed.value = false
    clearTimeout(timer)
  }

  function onKey (e: KeyboardEvent) {
    if (!router) {
      return
    }
    if (escribiendo(e.target)) {
      return
    }

    // "[" y "?" se aceptan con modificadores: en teclados en español salen
    // con AltGr o Shift, y AltGr llega como Ctrl + Alt.
    if (e.key === '[' && !armed.value) {
      e.preventDefault()
      toggle()
      return
    }
    if (e.key === '?' && !armed.value) {
      e.preventDefault()
      shortcutsOpen.value = !shortcutsOpen.value
      return
    }

    if (e.metaKey || e.ctrlKey || e.altKey) {
      return
    }
    // Con un diálogo abierto, el teclado es del diálogo.
    if (document.documentElement.classList.contains('v-overlay-scroll-blocked')) {
      return
    }

    const k = e.key.toUpperCase()

    if (armed.value) {
      const destino = pantallas.value.find(n => letraDe[n.to] === k)?.to
      desarmar()
      if (destino) {
        e.preventDefault()
        router.push(destino)
      }
      return
    }

    if (k === 'G') {
      armed.value = true
      // Si no llega la segunda tecla, se olvida sin hacer ruido.
      timer = window.setTimeout(desarmar, 1400)
      return
    }
  }

  onMounted(() => router && window.addEventListener('keydown', onKey))
  onBeforeUnmount(() => {
    window.removeEventListener('keydown', onKey)
    clearTimeout(timer)
  })

  return { armed }
}

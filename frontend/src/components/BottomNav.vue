<template>
  <!--
    Navegación móvil: una pastilla flotante con las cuatro secciones de uso
    diario y "Más" para el resto. El indicador se desliza con resorte, la
    barra se esconde al bajar (para leer) y regresa en cuanto subes.
  -->
  <nav
    ref="root"
    aria-label="Navegación principal"
    class="bnav"
    :class="{ 'is-hidden': oculto }"
  >
    <span class="bnav__ink" :style="ink" />

    <router-link
      v-for="item in items"
      :key="item.to"
      v-slot="{ href, navigate }"
      custom
      :to="item.to"
    >
      <a
        :aria-current="enSeccion(item.to) ? 'page' : undefined"
        class="bnav__item"
        :class="{ 'is-active': enSeccion(item.to) }"
        :data-to="item.to"
        :href="href"
        @click="tap($event, navigate)"
      >
        <span class="bnav__icon">
          <v-icon :icon="item.icono" size="21" />
          <i v-if="item.badge" class="bnav__badge font-mono">{{ item.badge }}</i>
        </span>
        <span class="bnav__label">{{ item.corto }}</span>
      </a>
    </router-link>

    <button class="bnav__item" :class="{ 'is-active': masActivo }" type="button" @click="mas">
      <span class="bnav__icon"><v-icon icon="mdi-dots-grid" size="21" /></span>
      <span class="bnav__label">Más</span>
    </button>
  </nav>
</template>

<script lang="ts" setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useResumenRed } from '@/composables/useResumenRed'

const emit = defineEmits<{ more: [] }>()
const route = useRoute()
/** Una sección sigue activa en sus subrutas (p. ej. /dispositivos/12). */
const enSeccion = (to: string) => route.path === to || route.path.startsWith(`${to}/`)

// La insignia de alertas es el número real de alertas abiertas (0 = sin insignia).
const resumen = useResumenRed()
const items = computed(() => [
  { to: '/dashboard', corto: 'Inicio', icono: 'mdi-pulse', badge: 0 },
  { to: '/dispositivos', corto: 'Equipos', icono: 'mdi-router-network', badge: 0 },
  { to: '/alertas', corto: 'Alertas', icono: 'mdi-alert-octagon-outline', badge: resumen.alertasActivas.value.length },
  { to: '/tickets', corto: 'Tickets', icono: 'mdi-ticket-confirmation-outline', badge: 0 },
])

const masActivo = computed(() => !items.value.some(i => route.path.startsWith(i.to)))

/* ── Indicador deslizante ── */
const root = ref<HTMLElement>()
const ink = ref<Record<string, string>>({ opacity: '0' })

function colocar () {
  const host = root.value
  if (!host) return
  const el = host.querySelector<HTMLElement>('.bnav__item.is-active')
  if (!el) {
    ink.value = { ...ink.value, opacity: '0' }
    return
  }
  ink.value = { transform: `translateX(${el.offsetLeft}px)`, width: `${el.offsetWidth}px`, opacity: '1' }
}

watch(() => route.path, () => nextTick(colocar))

/* ── Toque: respuesta física y, en Android, un pulso háptico mínimo ── */
function tap (e: MouseEvent, navigate: (e?: MouseEvent) => void) {
  try {
    navigator.vibrate?.(6)
  } catch {
    // Algunos navegadores bloquean la vibración; no pasa nada.
  }
  navigate(e)
}

function mas () {
  try {
    navigator.vibrate?.(6)
  } catch {
    // idem
  }
  emit('more')
}

/* ── Se esconde al bajar, regresa al subir ── */
const oculto = ref(false)
let ultimoY = 0
let acumulado = 0

function onScroll () {
  const y = window.scrollY
  const dy = y - ultimoY
  ultimoY = y
  // Un umbral evita que tiemble con desplazamientos mínimos.
  acumulado = Math.sign(dy) === Math.sign(acumulado) ? acumulado + dy : dy
  if (y < 40) oculto.value = false
  else if (acumulado > 24) oculto.value = true
  else if (acumulado < -16) oculto.value = false
}

let ro: ResizeObserver | undefined
onMounted(() => {
  nextTick(colocar)
  document.fonts?.ready.then(colocar)
  window.addEventListener('scroll', onScroll, { passive: true })
  if (root.value) {
    ro = new ResizeObserver(colocar)
    ro.observe(root.value)
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  ro?.disconnect()
})

// Al cambiar de vista, la barra siempre vuelve a la vista.
watch(() => route.path, () => (oculto.value = false))
</script>

<style scoped>
.bnav {
  position: fixed;
  left: 50%;
  bottom: calc(12px + env(safe-area-inset-bottom, 0px));
  z-index: 1010;
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  width: min(calc(100% - 24px), 440px);
  height: 62px;
  padding: 5px;
  border-radius: var(--radius);
  background: rgba(var(--panel-rgb), 0.82);
  backdrop-filter: blur(22px) saturate(1.6);
  -webkit-backdrop-filter: blur(22px) saturate(1.6);
  border: 1px solid var(--line-strong);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.06),
    0 18px 40px -12px rgba(var(--shade), calc(0.85 * var(--shade-k)));
  transform: translateX(-50%);
  transition: transform var(--dur-native) var(--ease-native), opacity 0.3s;
}

.bnav.is-hidden {
  transform: translate(-50%, calc(100% + 24px + env(safe-area-inset-bottom, 0px)));
}

.bnav__ink {
  position: absolute;
  top: 5px;
  bottom: 5px;
  left: 0;
  border-radius: 3px;
  background: linear-gradient(180deg, rgba(255, 77, 46, 0.16), rgba(255, 77, 46, 0.07));
  box-shadow: inset 0 0 0 1px rgba(255, 77, 46, 0.2);
  pointer-events: none;
  transition:
    transform 0.55s cubic-bezier(0.32, 1.12, 0.5, 1),
    width 0.55s cubic-bezier(0.32, 1.12, 0.5, 1),
    opacity 0.3s;
}

.bnav__item {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  min-width: 0;
  border-radius: 3px;
  color: var(--fg-3);
  text-decoration: none;
  -webkit-tap-highlight-color: transparent;
  transition: color 0.25s, transform 0.4s cubic-bezier(0.34, 1.4, 0.64, 1);
}

.bnav__item:active {
  transform: scale(0.9);
  transition-duration: 0.08s;
}

.bnav__item.is-active {
  color: var(--fg-1);
}

.bnav__icon {
  position: relative;
  display: grid;
  place-items: center;
}

.bnav__item.is-active .bnav__icon .v-icon {
  color: var(--accent);
  animation: arrive 0.55s cubic-bezier(0.34, 1.4, 0.64, 1);
}

@keyframes arrive {
  0% { transform: translateY(2px) scale(0.85); }
  50% { transform: translateY(-1px) scale(1.12); }
  100% { transform: none; }
}

.bnav__badge {
  position: absolute;
  top: -5px;
  right: -9px;
  min-width: 16px;
  height: 15px;
  padding: 0 4px;
  border-radius: 3px;
  display: grid;
  place-items: center;
  font-size: 9.5px;
  font-style: normal;
  font-weight: 600;
  color: #fff;
  background: var(--crit);
  box-shadow: 0 0 0 2px var(--panel);
}

.bnav__label {
  font-size: 10.5px;
  font-weight: 550;
  letter-spacing: -0.005em;
  white-space: nowrap;
}

@media (min-width: 960px) {
  .bnav {
    display: none;
  }
}
</style>

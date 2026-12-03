<template>
  <v-app class="shell">
    <!-- ───────── Barra lateral ───────── -->
    <v-navigation-drawer
      v-model="drawer"
      class="drawer"
      color="transparent"
      floating
      :permanent="!isMobile"
      :temporary="isMobile"
      :width="rail ? 76 : 264"
    >
      <AppSidebar
        :armed="armed"
        :mobile="isMobile"
        :rail="rail"
        @navigate="isMobile && (drawer = false)"
        @search="palette = true"
        @toggle="toggle"
      />
    </v-navigation-drawer>

    <!-- ───────── Contenido ───────── -->
    <v-main ref="mainRef" class="main">
      <!-- ───────── Barra superior ───────── -->
      <header class="topbar">
        <!-- En móvil, la marca toma el lugar del menú: la navegación vive abajo. -->
        <router-link v-if="isMobile" aria-label="Inicio" class="topbar__mark" to="/dashboard">
          <PulseMark :size="30" />
        </router-link>
        <div class="crumbs">
          <span class="crumbs__root text-faint">monitor-red</span>
          <span class="crumbs__sep">/</span>
          <Transition mode="out-in" name="crumb">
            <span :key="tituloActual" class="crumbs__here">{{ tituloActual }}</span>
          </Transition>
        </div>

        <v-spacer />

        <!-- El punto refleja la conexión real con el servidor, no un adorno. -->
        <div class="live" :title="conexion.titulo">
          <span class="live__dot" :class="`is-${conexion.tono}`" />
          <span class="font-mono tabular">{{ reloj }}</span>
        </div>

        <v-btn v-if="isMobile" aria-label="Buscar" class="topbar__btn" icon="mdi-magnify" variant="text" @click="palette = true" />

        <v-btn
          :aria-label="esClaro ? 'Cambiar a tema oscuro' : 'Cambiar a tema claro'"
          class="topbar__btn"
          icon
          :title="esClaro ? 'Tema oscuro' : 'Tema claro'"
          variant="text"
          @click="alternarTema"
        >
          <v-icon :icon="esClaro ? 'mdi-weather-night' : 'mdi-white-balance-sunny'" size="19" />
        </v-btn>

        <v-btn
          :aria-label="alertasAbiertas > 0 ? `Actividad: ${alertasAbiertas} alertas abiertas` : 'Actividad reciente'"
          class="bell topbar__btn"
          icon
          to="/notificaciones"
          variant="text"
        >
          <v-icon icon="mdi-bell-outline" size="19" />
          <!-- Solo hay punto si algo real pide atención: una alerta abierta. -->
          <span v-if="alertasAbiertas > 0" class="bell__dot" />
        </v-btn>
      </header>

      <router-view v-slot="{ Component, route }">
        <Transition mode="out-in" name="page">
          <div v-if="Component" :key="route.path">
            <component :is="Component" />
          </div>
        </Transition>
      </router-view>
    </v-main>

    <BottomNav v-if="isMobile" @more="drawer = true" />
    <CommandPalette v-model="palette" />
    <ShortcutsDialog />
    <BrandIntro />
  </v-app>
</template>

<script lang="ts" setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useDisplay } from 'vuetify'
import BottomNav from '@/components/BottomNav.vue'
import BrandIntro from '@/components/BrandIntro.vue'
import PulseMark from '@/components/PulseMark.vue'
import CommandPalette from '@/components/CommandPalette.vue'
import AppSidebar from '@/components/sidebar/AppSidebar.vue'
import ShortcutsDialog from '@/components/sidebar/ShortcutsDialog.vue'
import { detenerResumenRed, iniciarResumenRed, useResumenRed } from '@/composables/useResumenRed'
import { useShortcuts } from '@/composables/useShortcuts'
import { useTema } from '@/composables/useTema'
import { useSidebar } from '@/composables/useSidebar'
import { useSmoothScroll } from '@/composables/useSmoothScroll'
import { navItems } from '@/data/nav'

const { smAndDown } = useDisplay()
const isMobile = computed(() => smAndDown.value)
const drawer = ref(!smAndDown.value)
const palette = ref(false)
const route = useRoute()
const router = useRouter()
useSmoothScroll(router)

const { collapsed, toggle } = useSidebar()
const rail = computed(() => collapsed.value && !isMobile.value)

/*
 * Maximizar / minimizar sin re-maquetar en cada cuadro.
 * El cajón cambia de ancho de una vez (el contenido se acomoda en un solo
 * paso) y luego el contenido se desliza desde donde estaba hasta su lugar
 * nuevo con el mismo resorte que la máscara de la barra: una sola pieza.
 */
const mainRef = ref<{ $el: HTMLElement }>()
const RAIL_DELTA = 264 - 76
let flip: Animation | undefined

watch(rail, (now, before) => {
  const el = mainRef.value?.$el
  if (!el || now === before || typeof el.animate !== 'function') return
  if (document.documentElement.classList.contains('reduce-motion')) return
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return

  // Si se interrumpe a medio camino, parte desde donde va (no salta).
  let desde = now ? RAIL_DELTA : -RAIL_DELTA
  if (flip && flip.playState === 'running') {
    const actual = new DOMMatrixReadOnly(getComputedStyle(el).transform).m41
    desde += actual
    flip.cancel()
  }

  const easing = getComputedStyle(document.documentElement).getPropertyValue('--ease-native').trim() || 'cubic-bezier(0.25, 1, 0.3, 1)'
  flip = el.animate(
    [{ transform: `translate3d(${desde}px, 0, 0)` }, { transform: 'translate3d(0, 0, 0)' }],
    { duration: 620, easing },
  )
})
const { armed } = useShortcuts(router)

const tituloActual = computed(() => navItems.find(n => route.path.startsWith(n.to))?.titulo ?? (route.path.startsWith('/perfil') ? 'Perfil' : ''))

/* Reloj de la barra superior */
const reloj = ref('')
function tick () {
  reloj.value = new Date().toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false })
}

/* Luz de borde: posición del cursor relativa al panel que señala. */
function onPointer (e: PointerEvent) {
  const el = (e.target as HTMLElement | null)?.closest?.<HTMLElement>('.v-card, .lit')
  if (!el) return
  const r = el.getBoundingClientRect()
  el.style.setProperty('--mx', `${e.clientX - r.left}px`)
  el.style.setProperty('--my', `${e.clientY - r.top}px`)
}

/* Tema claro u oscuro (se guarda en este navegador). */
const { esClaro, alternar: alternarTema } = useTema()

/* Resumen compartido de la red (una sola consulta para todo el marco). */
const resumen = useResumenRed()
const alertasAbiertas = computed(() => resumen.alertasActivas.value.length)
const ahora = ref(Date.now())
const conexion = computed(() => {
  const t = resumen.actualizado.value
  if (t === null) {
    return resumen.estado.value === 'error'
      ? { tono: 'mute', titulo: 'Sin conexión con el servidor' }
      : { tono: 'mute', titulo: 'Conectando…' }
  }
  // Más de dos vueltas sin respuesta: los datos ya no son recientes.
  return ahora.value - t > 75_000
    ? { tono: 'warn', titulo: 'Sin respuesta reciente del servidor; los datos pueden estar desactualizados' }
    : { tono: 'ok', titulo: 'Conectado al servidor' }
})

let t1: number | undefined
onMounted(() => {
  window.addEventListener('pointermove', onPointer, { passive: true })
  tick()
  t1 = window.setInterval(() => {
    tick()
    ahora.value = Date.now()
  }, 1000)
  iniciarResumenRed()
})

onBeforeUnmount(() => {
  clearInterval(t1)
  window.removeEventListener('pointermove', onPointer)
  detenerResumenRed()
})
</script>

<style scoped>
.shell {
  background:
    radial-gradient(900px 500px at 85% -10%, rgba(255, 77, 46, 0.035), transparent 70%),
    var(--ink-1) !important;
}

/* ── Barra lateral ── */
/* El cajón no anima su ancho: la máscara de la barra y el deslizamiento del
   contenido hacen el movimiento. Así nada se re-maqueta cuadro por cuadro. */
.drawer {
  border: 0 !important;
  overflow: visible !important;
}

.drawer:not(.v-navigation-drawer--temporary) {
  transition: none !important;
}

.drawer :deep(.v-navigation-drawer__content) {
  overflow: visible;
}

/* ── Barra superior ── */
.topbar {
  position: sticky;
  top: 0;
  z-index: 5;
  display: flex;
  align-items: center;
  gap: 12px;
  height: 56px;
  padding: 0 clamp(16px, 3vw, 40px);
  background: rgba(var(--bg-rgb), 0.78);
  backdrop-filter: blur(16px) saturate(1.3);
  border-bottom: 1px solid var(--line);
}

.crumbs {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
}

.crumbs__sep {
  color: var(--fg-4);
}

.crumbs__here {
  display: inline-block;
  color: var(--fg-1);
  font-weight: 550;
}

.crumb-enter-active,
.crumb-leave-active {
  transition: opacity 0.22s, transform 0.35s var(--ease-out), filter 0.22s;
}

.crumb-enter-from {
  opacity: 0;
  transform: translateY(5px);
  filter: blur(3px);
}

.crumb-leave-to {
  opacity: 0;
  transform: translateY(-5px);
  filter: blur(3px);
}

.live {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--fg-3);
}

.live__dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--ok);
  box-shadow: 0 0 0 3px rgba(61, 207, 142, 0.15);
  transition: background-color 0.4s, box-shadow 0.4s;
}

.live__dot.is-warn {
  background: var(--warn);
  box-shadow: 0 0 0 3px var(--warn-soft);
}

.live__dot.is-mute {
  background: var(--fg-4);
  box-shadow: none;
}

.bell {
  position: relative;
}

.bell__dot {
  position: absolute;
  top: 7px;
  right: 8px;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--crit);
  box-shadow: 0 0 0 2px var(--ink-1);
}

/* ── Contenido ── */
.main {
  min-height: 100svh;
  /* Vuetify anima el padding del main; aquí lo hace el deslizamiento. */
  transition: none !important;
  overflow-x: clip;
}

/* Mientras el contenido se desliza, la barra superior se extiende hacia la
   derecha para que nunca se vea su final. */
.topbar::after {
  content: '';
  position: absolute;
  top: 0;
  bottom: -1px;
  left: 100%;
  width: 260px;
  background: inherit;
  border-bottom: 1px solid var(--line);
}

.main :deep(.page) {
  max-width: 1480px;
  margin: 0 auto;
  padding: clamp(20px, 3vw, 40px) clamp(16px, 3vw, 40px) 64px;
}

/* Transición entre vistas: la vista saliente se disuelve, la nueva sube y enfoca. */
.page-enter-active {
  transition:
    opacity 0.45s var(--ease-out),
    transform 0.6s var(--ease-out),
    filter 0.45s var(--ease-out);
}

.page-leave-active {
  transition: opacity 0.16s ease, filter 0.16s ease;
}

.page-enter-from {
  opacity: 0;
  transform: translateY(12px);
  filter: blur(6px);
}

.page-leave-to {
  opacity: 0;
  filter: blur(4px);
}

.bell .v-icon {
  transform-origin: 50% 10%;
}

.bell:hover .v-icon {
  animation: bell 0.7s cubic-bezier(0.36, 0, 0.3, 1);
}

@keyframes bell {
  0%, 100% { transform: rotate(0); }
  20% { transform: rotate(14deg); }
  40% { transform: rotate(-10deg); }
  60% { transform: rotate(6deg); }
  80% { transform: rotate(-3deg); }
}

/* ── Móvil ── */
.topbar__mark {
  display: grid;
  place-items: center;
  margin-left: -2px;
}

.topbar__btn {
  width: 36px !important;
  height: 36px !important;
}

@media (max-width: 960px) {
  .topbar {
    height: calc(56px + env(safe-area-inset-top, 0px));
    padding-top: env(safe-area-inset-top, 0px);
    padding-left: max(16px, env(safe-area-inset-left, 0px));
    padding-right: max(10px, env(safe-area-inset-right, 0px));
    gap: 10px;
  }

  .topbar__btn {
    width: 42px !important;
    height: 42px !important;
  }

  .crumbs__root,
  .crumbs__sep {
    display: none;
  }

  .crumbs__here {
    font-family: var(--font-display);
    font-size: 16px;
    font-weight: 600;
    letter-spacing: -0.025em;
  }

  /* Espacio para la barra inferior flotante. */
  .main :deep(.page) {
    padding-bottom: calc(110px + env(safe-area-inset-bottom, 0px));
  }

  .bell__dot {
    top: 10px;
    right: 11px;
  }

  .live {
    display: none;
  }
}
</style>

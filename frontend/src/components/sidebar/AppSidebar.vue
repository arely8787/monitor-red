<template>
  <!--
    Maximizar / minimizar. La barra nunca cambia de tamaño por dentro: siempre
    mide 264 px y una máscara la recorta a 76. Los íconos ya están centrados
    en esos 76 px, así que no se mueven; solo la máscara, el filo y el
    contenido de la derecha viajan, todos con el mismo resorte.
  -->
  <div class="host" :class="{ 'is-rail': rail }">
    <!-- Filo derecho y asa: viven fuera de la máscara para viajar con ella. -->
    <span class="host__rule" />
    <button
      :aria-label="rail ? 'Expandir barra lateral' : 'Colapsar barra lateral'"
      class="edge"
      :title="rail ? 'Expandir  [' : 'Colapsar  ['"
      type="button"
      @click="emit('toggle')"
    >
      <v-icon class="edge__icon" icon="mdi-chevron-left" size="14" />
    </button>

  <div
    class="side"
    :class="{ 'is-rail': rail, 'is-armed': armed }"
    @mouseleave="leaveNav"
  >
    <!-- ───────── Marca ───────── -->
    <div class="brand-row">
      <router-link class="brand" to="/dashboard" @mouseenter="redibujar++">
        <PulseMark :key="redibujar" :size="34" />
        <span class="brand__text">
          <span class="brand__name">Monitor de Red</span>
          <span class="brand__tag font-serif">la red, en vivo.</span>
        </span>
      </router-link>
    </div>

    <!-- ───────── Buscar ───────── -->
    <button class="search" :title="rail ? 'Buscar  Ctrl K' : undefined" type="button" @click="emit('search')">
      <v-icon icon="mdi-magnify" size="16" />
      <span class="search__label">Buscar</span>
      <kbd class="search__kbd">{{ modKey }} K</kbd>
    </button>

    <!-- G armada: la barra enseña sus letras -->
    <Transition name="armed">
      <div v-if="armed && !rail" class="armed">
        <kbd>G</kbd>
        <span>¿A dónde vamos?</span>
      </div>
    </Transition>

    <!-- Zona central: si la pantalla es baja, solo esta parte se desplaza. -->
    <div class="side__scroll" data-lenis-prevent @scroll="cerrarPeek(true)">
    <!-- ───────── Navegación ───────── -->
    <nav ref="navRef" class="nav" @mouseleave="hoverY = null">
      <div
        class="nav__indicator"
        :style="{ transform: `translateY(${indicator.y}px)`, height: `${indicator.h}px`, opacity: indicator.h ? 1 : 0 }"
      />
      <div
        class="nav__hover"
        :style="{ transform: `translateY(${hoverY ?? indicator.y}px)`, opacity: hoverY === null ? 0 : 1 }"
      />

      <template v-for="grupo in grupos" :key="grupo.id">
        <div class="nav__group">
          <span class="eyebrow nav__group-label">{{ grupo.label }}</span>
          <span class="nav__group-rule" />
        </div>
        <router-link
          v-for="item in grupo.items"
          :key="item.to"
          v-slot="{ href, navigate }"
          custom
          :to="item.to"
        >
          <a
            :ref="el => enSeccion(item.to) && (activeEl = el as HTMLElement)"
            :aria-label="item.titulo"
            class="nav__item"
            :class="{ 'is-active': enSeccion(item.to) }"
            :href="href"
            @click="navigate($event); cerrarPeek(true); emit('navigate')"
            @focus="enterItem(item, $event)"
            @mouseenter="enterItem(item, $event)"
          >
            <span class="nav__icon">
              <v-icon :icon="item.icono" size="18" />
              <i v-if="badges[item.to]" class="nav__pip" :class="`is-${badges[item.to]!.tone}`" />
            </span>
            <span class="nav__label">{{ item.titulo }}</span>

            <Transition mode="out-in" name="slot">
              <kbd v-if="armed" :key="'k' + item.to" class="nav__letter">{{ letraDe[item.to] }}</kbd>
              <span
                v-else-if="badges[item.to]"
                :key="'b' + badges[item.to]!.n"
                class="nav__badge"
                :class="`nav__badge--${badges[item.to]!.tone}`"
              >{{ badges[item.to]!.n }}</span>
            </Transition>
          </a>
        </router-link>
      </template>
    </nav>

    <!-- ───────── Bajo vigilancia ───────── -->
    <WatchList :rail="rail" />
    </div>

    <!-- ───────── Pie ───────── -->
    <div class="foot">
      <UserMenu :rail="rail" />
    </div>

    <NavPeek
      v-if="peeksOn"
      :activo="peek.item?.to === route.path"
      :item="peek.item"
      :left="peek.left"
      :notch="peek.notch"
      :rail="rail"
      :top="peek.top"
      @keep="keepPeek"
      @leave="cerrarPeek()"
    />
  </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import PulseMark from '@/components/PulseMark.vue'
import NavPeek from '@/components/sidebar/NavPeek.vue'
import UserMenu from '@/components/sidebar/UserMenu.vue'
import WatchList from '@/components/sidebar/WatchList.vue'
import { useResumenRed } from '@/composables/useResumenRed'
import { useSesion } from '@/composables/useSesion'
import { letraDe } from '@/composables/useShortcuts'
import { type NavItem, navPara } from '@/data/nav'

const props = defineProps<{ rail: boolean, armed: boolean, mobile: boolean }>()
const emit = defineEmits<{ toggle: [], search: [], navigate: [] }>()

const route = useRoute()
/** Una sección sigue activa en sus subrutas (p. ej. /dispositivos/12). */
const enSeccion = (to: string) => route.path === to || route.path.startsWith(`${to}/`)
const modKey = typeof navigator !== 'undefined' && /mac/i.test(navigator.platform) ? '⌘' : 'Ctrl'
const redibujar = ref(0)

// El lector no ve secciones de administración (el router y el backend también lo impiden).
const { esAdmin } = useSesion()
const grupos = computed(() => {
  const visibles = navPara(esAdmin.value)
  return [
    { id: 'operacion', label: 'Operación', items: visibles.filter(n => n.grupo === 'operacion') },
    { id: 'sistema', label: 'Sistema', items: visibles.filter(n => n.grupo === 'sistema') },
  ]
})

// Insignias con datos reales: solo se muestran si hay algo que contar.
const resumen = useResumenRed()
const badges = computed<Record<string, { n: number, tone: string } | undefined>>(() => {
  const abiertas = resumen.alertasActivas.value.length
  const noLeidas = resumen.noLeidas.value
  return {
    '/alertas': abiertas > 0 ? { n: abiertas, tone: 'crit' } : undefined,
    '/notificaciones': noLeidas > 0 ? { n: noLeidas, tone: 'mute' } : undefined,
  }
})

/* ── Indicador activo que se desliza con resorte ── */
const navRef = ref<HTMLElement>()
const activeEl = ref<HTMLElement | null>(null)
const indicator = reactive({ y: 0, h: 0 })
const hoverY = ref<number | null>(null)

function measure () {
  const el = activeEl.value
  if (!el || !navRef.value || !el.isConnected) {
    indicator.h = 0
    return
  }
  indicator.y = el.offsetTop
  indicator.h = el.offsetHeight
}

watch(() => route.path, async () => {
  activeEl.value = null
  await nextTick()
  measure()
})

// Al cambiar de forma, el vistazo se cierra: apuntaría a un lugar que se mueve.
watch(() => props.rail, () => cerrarPeek(true))

/* ── Vistazo: intención antes de abrir, cambio instantáneo entre opciones ── */
const peeksOn = computed(() => !props.mobile && !coarse.value)
const coarse = ref(false)
const peek = reactive<{ item: NavItem | null, top: number, left: number, notch: number }>({ item: null, top: 0, left: 0, notch: 0 })
let openTimer: number | undefined
let closeTimer: number | undefined
let cerradoEn = 0

function posicionar (el: HTMLElement) {
  const r = el.getBoundingClientRect()
  const drawer = el.closest('.v-navigation-drawer') ?? el.closest('.host')!
  const side = drawer.getBoundingClientRect()
  const centro = r.top + r.height / 2
  // El vistazo mide ~250 px: se mantiene dentro de la pantalla y la muesca
  // sigue apuntando a la opción aunque el panel se haya tenido que mover.
  const top = Math.min(window.innerHeight - 150, Math.max(150, centro))
  peek.top = top
  peek.left = side.right + 12
  peek.notch = centro - top
}

function enterItem (item: NavItem, e: Event) {
  const el = e.currentTarget as HTMLElement
  hoverY.value = el.offsetTop
  if (!peeksOn.value) return
  clearTimeout(closeTimer)
  clearTimeout(openTimer)

  const abierto = peek.item !== null
  const reciente = Date.now() - cerradoEn < 300
  if (abierto || reciente) {
    posicionar(el)
    peek.item = item
    return
  }
  openTimer = window.setTimeout(() => {
    posicionar(el)
    peek.item = item
  }, 380)
}

function keepPeek () {
  clearTimeout(closeTimer)
}

function cerrarPeek (ya = false) {
  clearTimeout(openTimer)
  clearTimeout(closeTimer)
  const cerrar = () => {
    if (peek.item) cerradoEn = Date.now()
    peek.item = null
  }
  if (ya) cerrar()
  else closeTimer = window.setTimeout(cerrar, 180)
}

function leaveNav () {
  hoverY.value = null
  cerrarPeek()
}

function onEsc (e: KeyboardEvent) {
  if (e.key === 'Escape') cerrarPeek(true)
}

let ro: ResizeObserver | undefined
onMounted(() => {
  coarse.value = window.matchMedia('(pointer: coarse)').matches
  nextTick(measure)
  document.fonts?.ready.then(measure)
  if (navRef.value) {
    ro = new ResizeObserver(measure)
    ro.observe(navRef.value)
  }
  window.addEventListener('keydown', onEsc)
})

onBeforeUnmount(() => {
  ro?.disconnect()
  clearTimeout(openTimer)
  clearTimeout(closeTimer)
  window.removeEventListener('keydown', onEsc)
})
</script>

<style scoped>
.host {
  --rail-cut: 188px;
  position: relative;
  width: 264px;
  height: 100%;
  /* En riel, la parte recortada no debe tapar clics del contenido. */
  pointer-events: none;
}

.side,
.edge {
  pointer-events: auto;
}

.side {
  position: relative;
  display: flex;
  flex-direction: column;
  width: 264px;
  height: 100%;
  padding: 18px 14px 12px;
  background:
    radial-gradient(140% 40% at 0% 0%, rgba(255, 77, 46, 0.035), transparent 60%),
    var(--bg-2);
  overflow: hidden;
  clip-path: inset(0 0 0 0);
  transition: clip-path var(--dur-native) var(--ease-native);
}

.host.is-rail .side {
  clip-path: inset(0 var(--rail-cut) 0 0);
}

/* Filo: la línea del borde viaja con la máscara. */
.host__rule {
  position: absolute;
  top: 0;
  bottom: 0;
  left: 263px;
  z-index: 2;
  width: 1px;
  background: var(--line);
  transition: transform var(--dur-native) var(--ease-native);
}

.host.is-rail .host__rule {
  transform: translateX(calc(-1 * var(--rail-cut)));
}

.side > * {
  flex-shrink: 0;
}

.side > .side__scroll {
  flex: 1 1 auto;
  min-height: 0;
  margin: 0 -14px;
  padding: 0 14px;
  overflow-y: auto;
  overflow-x: hidden;
  scrollbar-width: none;
  /* Si hay más abajo, el borde inferior se desvanece en lugar de cortar. */
  mask-image: linear-gradient(180deg, #000 calc(100% - 18px), transparent);
}

.side__scroll::-webkit-scrollbar {
  display: none;
}

/* ── Marca ── */
.brand-row {
  display: flex;
  align-items: center;
  margin-bottom: 18px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 2px 6px;
  min-width: 0;
  text-decoration: none;
}

.brand__text,
.search__label,
.search__kbd,
.nav__label,
.nav__group-label {
  white-space: nowrap;
}

.brand :deep(.pulse-mark) {
  flex: none;
}

.brand__text {
  display: flex;
  flex-direction: column;
}

.brand__name {
  font-family: var(--font-display);
  font-weight: 650;
  font-size: 15.5px;
  letter-spacing: -0.03em;
  color: var(--fg-1);
  line-height: 1.1;
}

.brand__tag {
  font-size: 14px;
  color: var(--fg-3);
  line-height: 1.15;
}

/* ── Asa del borde ── */
.edge {
  position: absolute;
  top: 26px;
  left: 248px;
  z-index: 3;
  width: 16px;
  height: 28px;
  display: grid;
  place-items: center;
  border-radius: 3px 0 0 3px;
  color: var(--fg-3);
  background: var(--raised);
  box-shadow: inset 0 0 0 1px var(--line-strong);
  opacity: 0;
  transition:
    opacity 0.25s,
    transform var(--dur-native) var(--ease-native),
    color 0.2s,
    background-color 0.2s;
}

.host:hover .edge,
.edge:focus-visible {
  opacity: 1;
}

.host.is-rail .edge {
  transform: translateX(calc(-1 * var(--rail-cut)));
}

.edge:hover {
  color: var(--fg-1);
  background: var(--ink-4);
}

/* La flecha gira en vez de cambiar de ícono: es la misma asa. */
.edge__icon {
  transition: transform var(--dur-native) var(--ease-native);
}

.host.is-rail .edge__icon {
  transform: rotate(180deg);
}

/* ── Buscar ── */
.search {
  display: flex;
  align-items: center;
  gap: 9px;
  height: 36px;
  padding: 0 8px 0 15px;
  margin-bottom: 14px;
  border-radius: var(--radius);
  color: var(--fg-3);
  font-size: 13px;
  background: rgba(var(--tint), 0.03);
  box-shadow: inset 0 0 0 1px var(--line);
  overflow: hidden;
  transition: background-color 0.25s, color 0.25s;
}

.search:hover {
  background: rgba(var(--tint), 0.055);
  color: var(--fg-2);
}

.search__label {
  flex: 1;
  text-align: left;
}

kbd {
  font: 500 10px / 1 var(--font-mono);
  color: var(--fg-3);
  padding: 4px 6px;
  border-radius: 3px;
  background: rgba(var(--tint), 0.04);
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

.search:hover .search__kbd {
  color: var(--fg-1);
}

/* ── G armada ── */
.armed {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: -4px 0 10px;
  padding: 8px 10px;
  border-radius: var(--radius);
  font-size: 12.5px;
  color: var(--fg-1);
  background: var(--accent-soft);
  box-shadow: inset 0 0 0 1px rgba(255, 77, 46, 0.25);
}

.armed kbd {
  color: var(--on-accent);
  background: var(--accent);
  box-shadow: none;
}

.armed-enter-active {
  transition: opacity 0.25s, transform 0.45s cubic-bezier(0.32, 1.06, 0.5, 1), filter 0.25s;
}

.armed-leave-active {
  transition: opacity 0.15s, filter 0.15s;
}

.armed-enter-from {
  opacity: 0;
  transform: translateY(-6px);
  filter: blur(4px);
}

.armed-leave-to {
  opacity: 0;
  filter: blur(3px);
}

/* ── Navegación ── */
.nav {
  position: relative;
}

.nav__group {
  position: relative;
  display: flex;
  align-items: center;
  height: 30px;
  padding: 6px 10px 0;
}

.nav__group:first-of-type {
  height: 22px;
  padding-top: 0;
}

.nav__group-label {
  font-size: 10px;
  color: var(--fg-4);
}

.nav__group-rule {
  position: absolute;
  left: 15px;
  width: 18px;
  height: 1px;
  background: var(--line-strong);
  opacity: 0;
  transition: opacity 0.3s;
}

.nav__item {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 12px;
  height: 38px;
  padding: 0 10px 0 15px;
  margin-bottom: 2px;
  border-radius: var(--radius);
  color: var(--fg-3);
  font-size: 13.5px;
  font-weight: 500;
  text-decoration: none;
  outline: none;
  transition: color 0.25s var(--ease-out);
}

.nav__item:hover,
.nav__item:focus-visible,
.nav__item.is-active {
  color: var(--fg-1);
}

.nav__icon {
  position: relative;
  display: grid;
  place-items: center;
  flex: none;
}

.nav__icon .v-icon {
  transition: color 0.3s, transform 0.45s var(--ease-spring);
}

.nav__item:hover .nav__icon .v-icon {
  transform: scale(1.08);
}

.nav__item.is-active .nav__icon .v-icon {
  color: var(--accent);
  animation: nav-arrive 0.6s cubic-bezier(0.34, 1.4, 0.64, 1);
}

@keyframes nav-arrive {
  0% { transform: scale(0.8); }
  45% { transform: scale(1.18); }
  100% { transform: scale(1); }
}

.nav__label {
  flex: 1;
}

.nav__indicator,
.nav__hover {
  position: absolute;
  left: 0;
  right: 0;
  top: 0;
  height: 38px;
  border-radius: var(--radius);
  pointer-events: none;
}

.nav__indicator {
  background: linear-gradient(90deg, rgba(255, 77, 46, 0.13), rgba(255, 77, 46, 0.03));
  box-shadow: inset 0 0 0 1px rgba(255, 77, 46, 0.16);
  transition:
    transform 0.55s cubic-bezier(0.32, 1.12, 0.5, 1),
    height 0.4s var(--ease-out),
    opacity 0.3s;
}

.nav__indicator::before {
  content: '';
  position: absolute;
  left: -14px;
  top: 10px;
  bottom: 10px;
  width: 3px;
  border-radius: 0 3px 3px 0;
  background: var(--accent);
  box-shadow: 0 0 12px rgba(255, 77, 46, 0.6);
}

.nav__hover {
  background: rgba(var(--tint), 0.035);
  transition:
    transform 0.4s var(--ease-out),
    opacity 0.25s;
}

.nav__badge,
.nav__letter {
  min-width: 20px;
  height: 18px;
  padding: 0 6px;
  border-radius: 3px;
  display: inline-grid;
  place-items: center;
  font: 600 10.5px / 1 var(--font-mono);
}

.nav__badge--crit {
  color: #fff;
  background: rgba(255, 93, 115, 0.9);
  box-shadow: 0 0 0 3px rgba(255, 93, 115, 0.12);
}

.nav__badge--mute {
  color: var(--fg-2);
  background: rgba(var(--tint), 0.07);
}

.nav__letter {
  color: var(--bg);
  background: var(--fg-1);
  box-shadow: none;
}

.nav__item.is-active .nav__letter {
  background: var(--accent);
}

.slot-enter-active {
  transition: opacity 0.2s, transform 0.4s cubic-bezier(0.34, 1.5, 0.64, 1);
}

.slot-leave-active {
  transition: opacity 0.12s, transform 0.15s;
}

.slot-enter-from {
  opacity: 0;
  transform: scale(0.5);
}

.slot-leave-to {
  opacity: 0;
  transform: scale(0.8);
}

/* Con G armada, cada opción "se ofrece" un poco hacia la derecha. */
.is-armed .nav__item:not(.is-active) {
  color: var(--fg-2);
}

.nav__pip {
  position: absolute;
  top: -3px;
  right: -4px;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  box-shadow: 0 0 0 2px var(--bg-2);
}

.nav__pip.is-crit { background: var(--crit); }
.nav__pip.is-mute { background: var(--fg-3); }

/* ── Pie ── */
.foot {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-top: 8px;
}

/* ───────── Riel ─────────
   Coreografía: al minimizar, los textos se van primero (rápido) y luego la
   máscara cierra; al maximizar, la máscara abre y los textos llegan un
   instante después, cuando ya hay espacio. Nada cambia de tamaño. */
.brand__text,
.search__label,
.search__kbd,
.nav__label,
.nav__group-label,
.nav__badge {
  transition:
    opacity 0.32s var(--ease-out) 0.14s,
    transform 0.5s var(--ease-native) 0.1s;
}

.is-rail .brand__text,
.is-rail .search__label,
.is-rail .search__kbd,
.is-rail .nav__label,
.is-rail .nav__group-label,
.is-rail .nav__badge {
  opacity: 0;
  transform: translateX(-6px);
  pointer-events: none;
  transition:
    opacity 0.14s ease 0s,
    transform 0.3s var(--ease-out) 0s;
}

/* El buscador, el indicador y el hover se cierran a una pastilla de 48 px
   alrededor del ícono, con su propio recorte y el mismo resorte. */
.search,
.nav__indicator,
.nav__hover {
  clip-path: inset(0 0 0 0 round 4px);
}

.search {
  transition:
    clip-path var(--dur-native) var(--ease-native),
    background-color 0.25s,
    color 0.25s;
}

.nav__indicator {
  transition:
    transform 0.55s cubic-bezier(0.32, 1.12, 0.5, 1),
    height 0.4s var(--ease-out),
    opacity 0.3s,
    clip-path var(--dur-native) var(--ease-native);
}

.nav__hover {
  transition:
    transform 0.4s var(--ease-out),
    opacity 0.25s,
    clip-path var(--dur-native) var(--ease-native);
}

.is-rail .search,
.is-rail .nav__indicator,
.is-rail .nav__hover {
  clip-path: inset(0 calc(100% - 48px) 0 0 round 4px);
}

.is-rail .nav__group-rule {
  opacity: 1;
}

/* El punto sobre el ícono solo aparece cuando el número ya no se ve. */
.nav__pip {
  opacity: 0;
  transform: scale(0.4);
  transition: opacity 0.2s, transform 0.4s cubic-bezier(0.34, 1.5, 0.64, 1);
}

.is-rail .nav__pip {
  opacity: 1;
  transform: none;
  transition-delay: 0.2s;
}

@media (prefers-reduced-motion: reduce) {
  .nav__indicator,
  .nav__hover {
    transition: none;
  }
}
</style>

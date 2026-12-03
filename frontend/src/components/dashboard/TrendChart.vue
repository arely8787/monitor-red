<template>
  <!--
    Tendencia. Una curva honesta (no inventa picos), una línea de referencia
    que dice qué es "bueno" y una lectura al señalar que explica el número:
    cuánto cambió, contra qué y si está bien o mal.

    Ratón: pasa por encima. Dedo: arrastra. Teclado: ← → para recorrer,
    Inicio/Fin para los extremos, Esc para soltar.
  -->
  <article
    class="trend lit"
    :class="{ 'is-reading': cursor !== null }"
    :style="{ '--c': color, '--c-soft': colorSoft }"
  >
    <header class="trend__head">
      <div class="trend__titles">
        <div class="eyebrow">{{ eyebrow }}</div>
        <h3 class="trend__title">{{ titulo }}</h3>
        <Transition mode="out-in" name="fade-up">
          <p :key="periodoLabel" class="trend__period font-serif">{{ periodoLabel }}</p>
        </Transition>
      </div>

      <div class="trend__now">
        <div class="trend__value font-display tabular">
          <RollingNumber :decimals="1" :value="ultimo" /><small>{{ unidad }}</small>
        </div>
        <div class="trend__delta" :class="`is-${tonoDelta(deltaPeriodo)}`">
          <v-icon :icon="deltaPeriodo >= 0 ? 'mdi-arrow-top-right' : 'mdi-arrow-bottom-right'" size="13" />
          <span class="font-mono tabular">{{ formatoDelta(deltaPeriodo) }}</span>
          <span class="trend__delta-ctx">vs. {{ labels[0] }}</span>
        </div>
      </div>
    </header>

    <!-- ───────── Gráfica ───────── -->
    <div
      ref="plot"
      :aria-label="`${titulo}. Último valor ${ultimo.toFixed(1)}${unidad}. Usa las flechas para recorrer.`"
      class="trend__plot"
      role="img"
      tabindex="0"
      @blur="soltar"
      @focus="enfocar"
      @keydown="onKey"
      @pointerdown="onPointer"
      @pointerleave="onLeave"
      @pointermove="onPointer"
    >
      <svg v-if="w > 0" class="trend__svg" :height="H" :viewBox="`0 0 ${w} ${H}`" :width="w">
        <defs>
          <linearGradient :id="`${uid}-area`" x1="0" x2="0" y1="0" y2="1">
            <stop offset="0" :stop-color="color" stop-opacity="0.26" />
            <stop offset="0.7" :stop-color="color" stop-opacity="0.05" />
            <stop offset="1" :stop-color="color" stop-opacity="0" />
          </linearGradient>
          <pattern :id="`${uid}-hatch`" height="6" patternTransform="rotate(45)" patternUnits="userSpaceOnUse" width="6">
            <line :stroke="zonaColor" stroke-opacity="0.22" stroke-width="1" x1="0" x2="0" y1="0" y2="6" />
          </pattern>
          <clipPath :id="`${uid}-read`">
            <rect :height="H" :width="cursor === null ? w : Math.max(0, cursorX)" x="0" y="0" />
          </clipPath>
        </defs>

        <!-- Rejilla: cuatro referencias, casi invisibles -->
        <g class="trend__grid">
          <line v-for="g in rejilla" :key="g" :x1="0" :x2="w" :y1="y(g)" :y2="y(g)" />
        </g>

        <!-- Zona de alerta: dónde empieza a estar mal -->
        <rect
          v-if="referencia"
          class="trend__zone"
          :fill="`url(#${uid}-hatch)`"
          :height="zona.h"
          :width="w"
          x="0"
          :y="zona.y"
        />

        <!-- Área: completa tenue y, al leer, intensa hasta el cursor -->
        <path class="trend__area trend__area--base" :d="paths.area" :fill="`url(#${uid}-area)`" />
        <path class="trend__area trend__area--read" :clip-path="`url(#${uid}-read)`" :d="paths.area" :fill="`url(#${uid}-area)`" />

        <!-- Referencia -->
        <line
          v-if="referencia"
          class="trend__ref"
          :x1="0"
          :x2="w"
          :y1="y(referencia.valor)"
          :y2="y(referencia.valor)"
        />

        <!-- Línea: la parte leída a todo color, la otra un poco más quieta -->
        <path class="trend__line trend__line--base" :d="paths.line" />
        <path class="trend__line trend__line--read" :clip-path="`url(#${uid}-read)`" :d="paths.line" />

        <!-- Muestras: aparecen al leer, para saber dónde hay dato real -->
        <g class="trend__samples">
          <circle
            v-for="(v, i) in values"
            :key="i"
            :class="{ 'is-on': cursor === i }"
            :cx="xOf(i)"
            :cy="y(v)"
            r="2.5"
          />
        </g>

        <!-- Cursor -->
        <g v-if="cursor !== null" class="trend__cursor">
          <line :x1="cursorX" :x2="cursorX" :y1="0" :y2="H" />
          <circle class="trend__halo" :cx="cursorX" :cy="cursorY" r="10" />
          <circle class="trend__dot" :cx="cursorX" :cy="cursorY" r="4.5" />
        </g>
      </svg>

      <!-- Etiqueta de la referencia, a la derecha de su línea -->
      <span
        v-if="referencia && w > 0"
        class="trend__ref-tag font-mono"
        :class="{ 'is-hidden': cursor !== null && cursorX > w - 140 }"
        :style="{ top: `${y(referencia.valor)}px` }"
      >{{ referencia.etiqueta }} {{ referencia.valor }}{{ unidad }}</span>

      <!-- Extremos del periodo -->
      <template v-if="w > 0 && values.length > 2">
        <span
          class="trend__mark font-mono"
          :class="{ 'is-hidden': cursor !== null }"
          :style="marcaEstilo(extremos.max, 'arriba')"
        >máx {{ fmt(values[extremos.max]!) }}</span>
        <span
          class="trend__mark trend__mark--min font-mono"
          :class="{ 'is-hidden': cursor !== null }"
          :style="marcaEstilo(extremos.min, 'abajo')"
        >mín {{ fmt(values[extremos.min]!) }}</span>
      </template>

      <!-- Lectura -->
      <Transition name="tip">
        <div
          v-if="cursor !== null && w > 0"
          class="trend__tip"
          :class="{ 'is-left': cursorX > w * 0.62 }"
          :style="{ transform: `translateX(${cursorX}px)` }"
        >
          <div class="trend__tip-card">
            <div class="trend__tip-top">
              <span class="eyebrow">{{ labels[cursor] }}</span>
              <span class="trend__tip-state" :class="`is-${estado(values[cursor]!).tono}`">
                <i />{{ estado(values[cursor]!).texto }}
              </span>
            </div>
            <div class="trend__tip-value font-display tabular">
              {{ fmt(values[cursor]!) }}<small>{{ unidad }}</small>
            </div>
            <div class="trend__tip-rows">
              <div v-if="cursor > 0" class="trend__tip-row">
                <span>vs. anterior</span>
                <b :class="`is-${tonoDelta(values[cursor]! - values[cursor - 1]!)}`">
                  {{ formatoDelta(values[cursor]! - values[cursor - 1]!) }}
                </b>
              </div>
              <div class="trend__tip-row">
                <span>vs. promedio</span>
                <b :class="`is-${tonoDelta(values[cursor]! - stats.prom)}`">{{ formatoDelta(values[cursor]! - stats.prom) }}</b>
              </div>
              <div v-if="referencia" class="trend__tip-row">
                <span>{{ referencia.etiqueta }}</span>
                <b class="trend__tip-plain">{{ distanciaRef(values[cursor]!) }}</b>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </div>

    <!-- Eje: la etiqueta leída se enciende -->
    <div class="trend__axis font-mono" :style="{ '--n': labels.length }">
      <span
        v-for="(l, i) in labels"
        :key="`${periodoLabel}-${i}`"
        :class="{ 'is-on': cursor === i, 'is-skip': labels.length > 7 && i % 2 === 1 && cursor !== i }"
        :style="{ left: `${(xOf(i) / Math.max(1, w)) * 100}%` }"
      >{{ l }}</span>
    </div>

    <!-- Resumen del periodo -->
    <footer class="trend__stats">
      <div class="trend__stat">
        <span class="eyebrow">Promedio</span>
        <b class="font-display tabular"><RollingNumber :decimals="1" :value="stats.prom" /><small>{{ unidad }}</small></b>
      </div>
      <div class="trend__stat">
        <span class="eyebrow">Mínimo</span>
        <b class="font-display tabular"><RollingNumber :decimals="1" :value="stats.min" /><small>{{ unidad }}</small></b>
      </div>
      <div class="trend__stat">
        <span class="eyebrow">Máximo</span>
        <b class="font-display tabular"><RollingNumber :decimals="1" :value="stats.max" /><small>{{ unidad }}</small></b>
      </div>
      <div v-if="referencia" class="trend__stat trend__stat--wide">
        <span class="eyebrow">{{ referencia.resumen }}</span>
        <b class="trend__stat-ratio">
          <span class="font-display tabular" :class="{ 'is-bad': fuera > 0 }">{{ fuera }}</span>
          <span class="text-faint">de {{ values.length }} lecturas</span>
        </b>
        <span class="trend__bars">
          <i v-for="(v, i) in values" :key="i" :class="{ 'is-bad': malo(v), 'is-on': cursor === i }" />
        </span>
      </div>
    </footer>
  </article>
</template>

<script lang="ts" setup>
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, useId, watch } from 'vue'
import RollingNumber from '@/components/RollingNumber.vue'
import { useTema } from '@/composables/useTema'
import { monotona, remuestrear, suave, trazo } from '@/lib/curves'

interface Referencia {
  valor: number
  etiqueta: string
  /** Título del resumen, p. ej. "Bajo el objetivo". */
  resumen: string
}

const props = withDefaults(defineProps<{
  eyebrow: string
  titulo: string
  periodoLabel: string
  values: number[]
  labels: string[]
  color: string
  unidad?: string
  min?: number
  max?: number
  /** true si un valor más alto es mejor (disponibilidad); false si es peor (CPU). */
  mejorAlto?: boolean
  referencia?: Referencia
}>(), { unidad: '%', min: 0, max: 100, mejorAlto: true })

const uid = `trend${useId()?.replace(/[^\w-]/g, '') ?? ''}`
const H = 200
const PAD_TOP = 18
const PAD_BOTTOM = 6
const K = 96

/* ── Medidas reales: se dibuja en píxeles, sin estirar trazos ni texto ── */
const plot = ref<HTMLElement>()
const w = ref(0)
let ro: ResizeObserver | undefined

const y = (v: number) => PAD_TOP + (1 - (v - props.min) / (props.max - props.min)) * (H - PAD_TOP - PAD_BOTTOM)
const xOf = (i: number) => (props.values.length <= 1 ? 0 : (i / (props.values.length - 1)) * w.value)

const colorSoft = computed(() => `${props.color}26`)
const rejilla = computed(() => [25, 50, 75, 100].map(p => props.min + ((props.max - props.min) * p) / 100))

/* ── Curva dibujada: K puntos que se transforman entre periodos ── */
const dibujada = shallowRef<number[]>(Array.from({ length: K }, () => props.min))
let raf = 0

function animarHacia (destino: number[], entrada = false) {
  cancelAnimationFrame(raf)
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    || document.documentElement.classList.contains('reduce-motion')
  if (reduce) {
    dibujada.value = destino
    return
  }
  const origen = dibujada.value
  const dur = entrada ? 1300 : 820
  const t0 = performance.now()
  const paso = (now: number) => {
    const p = Math.min(1, (now - t0) / dur)
    dibujada.value = origen.map((o, j) => {
      // Entrada: una ola de izquierda a derecha. Cambio de periodo: todo a la vez.
      const local = entrada ? Math.min(1, Math.max(0, (p - (j / (K - 1)) * 0.38) / 0.62)) : p
      return o + (destino[j]! - o) * suave(local)
    })
    if (p < 1) raf = requestAnimationFrame(paso)
  }
  raf = requestAnimationFrame(paso)
}

let montado = false
watch(() => props.values, v => {
  if (montado) animarHacia(remuestrear(v, K))
  if (cursor.value !== null) cursor.value = Math.min(cursor.value, v.length - 1)
}, { deep: true })

const paths = computed(() => {
  if (!w.value) return { line: '', area: '' }
  const pts = dibujada.value.map((v, j) => [(j / (K - 1)) * w.value, y(v)] as [number, number])
  const line = trazo(pts)
  return { line, area: `${line}L${w.value} ${H}L0 ${H}Z` }
})

/* ── Estadísticas del periodo ── */
const ultimo = computed(() => props.values.at(-1) ?? 0)
const deltaPeriodo = computed(() => ultimo.value - (props.values[0] ?? 0))
const stats = computed(() => {
  const v = props.values
  return {
    prom: v.reduce((s, x) => s + x, 0) / Math.max(1, v.length),
    min: Math.min(...v),
    max: Math.max(...v),
  }
})
const extremos = computed(() => {
  const v = props.values
  return { max: v.indexOf(Math.max(...v)), min: v.indexOf(Math.min(...v)) }
})

const malo = (v: number) => !!props.referencia && (props.mejorAlto ? v < props.referencia.valor : v > props.referencia.valor)
const fuera = computed(() => props.values.filter(malo).length)

/** Zona rayada: debajo del objetivo (si alto es bueno) o arriba del umbral. */
const zona = computed(() => {
  const r = props.referencia
  if (!r) return { y: 0, h: 0 }
  return props.mejorAlto ? { y: y(r.valor), h: H - y(r.valor) } : { y: 0, h: y(r.valor) }
})
// Los colores van dentro del SVG (no aceptan var()): se eligen según el tema.
const { esClaro } = useTema()
const zonaColor = computed(() => (props.mejorAlto ? (esClaro.value ? '#C72A45' : '#FF5D73') : (esClaro.value ? '#9A5B00' : '#E6A23C')))

/* ── Formato y lenguaje ── */
const fmt = (v: number) => (Math.round(v * 10) / 10).toFixed(1).replace(/\.0$/, '')
const formatoDelta = (d: number) => `${d >= 0 ? '+' : '−'}${Math.abs(d).toFixed(1)} pts`

function tonoDelta (d: number) {
  if (Math.abs(d) < 0.05) return 'flat'
  const bueno = props.mejorAlto ? d > 0 : d < 0
  return bueno ? 'good' : 'bad'
}

function estado (v: number) {
  const r = props.referencia
  if (!r) return { tono: 'ok', texto: 'Normal' }
  if (props.mejorAlto) {
    if (v >= r.valor) return { tono: 'ok', texto: 'En objetivo' }
    if (v >= r.valor - 10) return { tono: 'warn', texto: 'Bajo objetivo' }
    return { tono: 'crit', texto: 'Muy por debajo' }
  }
  if (v <= r.valor - 15) return { tono: 'ok', texto: 'Holgado' }
  if (v <= r.valor) return { tono: 'warn', texto: 'Cerca del umbral' }
  return { tono: 'crit', texto: 'Sobre el umbral' }
}

function distanciaRef (v: number) {
  const r = props.referencia!
  const d = v - r.valor
  if (Math.abs(d) < 0.05) return 'justo en la línea'
  return `${Math.abs(d).toFixed(1)} pts ${d > 0 ? 'arriba' : 'abajo'}`
}

function marcaEstilo (i: number, lado: 'arriba' | 'abajo') {
  const x = xOf(i)
  const yy = y(props.values[i]!)
  const left = Math.min(w.value - 40, Math.max(28, x))
  return { left: `${left}px`, top: `${lado === 'arriba' ? yy - 22 : yy + 10}px` }
}

/* ── Lectura: el cursor salta a la muestra, pero viaja con resorte ── */
const cursor = ref<number | null>(null)
const cursorX = ref(0)
let objetivoX = 0
let rafCursor = 0
let ultimoT = 0

const interpol = computed(() => {
  const n = props.values.length
  return monotona(props.values.map((_, i) => (n <= 1 ? 0 : i / (n - 1))), props.values)
})
const cursorY = computed(() => y(interpol.value(w.value ? cursorX.value / w.value : 0)))

function seguir (t: number) {
  const dt = ultimoT ? Math.min(64, t - ultimoT) : 16
  ultimoT = t
  // Resorte críticamente amortiguado aproximado: sin rebote, sin retraso torpe.
  const k = 1 - Math.exp(-dt / 55)
  cursorX.value += (objetivoX - cursorX.value) * k
  if (Math.abs(objetivoX - cursorX.value) > 0.2) {
    rafCursor = requestAnimationFrame(seguir)
  } else {
    cursorX.value = objetivoX
    rafCursor = 0
    ultimoT = 0
  }
}

function irA (i: number, inmediato = false) {
  const n = props.values.length
  const idx = Math.max(0, Math.min(n - 1, i))
  const primera = cursor.value === null
  cursor.value = idx
  objetivoX = xOf(idx)
  if (primera || inmediato) {
    cursorX.value = objetivoX
    return
  }
  if (!rafCursor) rafCursor = requestAnimationFrame(seguir)
}

function onPointer (e: PointerEvent) {
  const r = plot.value!.getBoundingClientRect()
  const fx = (e.clientX - r.left) / r.width
  irA(Math.round(fx * (props.values.length - 1)))
}

function onLeave (e: PointerEvent) {
  // En táctil la lectura se queda hasta tocar otra cosa: el dedo tapa la gráfica.
  if (e.pointerType !== 'touch') soltar()
}

function soltar () {
  cursor.value = null
}

function enfocar () {
  if (cursor.value === null) irA(props.values.length - 1, true)
}

function onKey (e: KeyboardEvent) {
  const n = props.values.length
  const actual = cursor.value ?? n - 1
  const mapa: Record<string, number> = { ArrowLeft: actual - 1, ArrowRight: actual + 1, Home: 0, End: n - 1 }
  if (e.key in mapa) {
    e.preventDefault()
    irA(mapa[e.key]!)
  } else if (e.key === 'Escape') {
    soltar()
    plot.value?.blur()
  }
}

function fueraDeLaGrafica (e: PointerEvent) {
  if (cursor.value !== null && plot.value && !plot.value.contains(e.target as Node)) soltar()
}

onMounted(() => {
  if (plot.value) {
    ro = new ResizeObserver(([entry]) => {
      w.value = Math.round(entry!.contentRect.width)
      if (cursor.value !== null) irA(cursor.value, true)
    })
    ro.observe(plot.value)
  }
  montado = true
  animarHacia(remuestrear(props.values, K), true)
  document.addEventListener('pointerdown', fueraDeLaGrafica)
})

onBeforeUnmount(() => {
  ro?.disconnect()
  cancelAnimationFrame(raf)
  cancelAnimationFrame(rafCursor)
  document.removeEventListener('pointerdown', fueraDeLaGrafica)
})
</script>

<style scoped>
.trend {
  position: relative;
  padding: 22px 24px 18px;
  border-radius: var(--radius);
  border: 1px solid var(--line);
  background:
    radial-gradient(90% 60% at 100% 0%, var(--c-soft), transparent 60%),
    linear-gradient(180deg, rgba(255, 255, 255, 0.02), transparent 40%),
    var(--panel);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.035);
  background-blend-mode: normal;
}

/* ── Encabezado ── */
.trend__head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  margin-bottom: 18px;
}

.trend__title {
  font-family: var(--font-display);
  font-size: 17px;
  font-weight: 600;
  letter-spacing: -0.025em;
  color: var(--fg-1);
  margin: 10px 0 2px;
}

.trend__period {
  font-size: 17px;
  color: var(--fg-3);
  margin: 0;
}

.trend__now {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
}

.trend__value {
  font-size: clamp(34px, 3.2vw, 44px);
  font-weight: 600;
  letter-spacing: -0.055em;
  line-height: 1;
  color: var(--c);
}

.trend__value small {
  font-size: 0.45em;
  margin-left: 2px;
  opacity: 0.7;
}

.trend__delta {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 22px;
  padding: 0 8px;
  border-radius: 3px;
  font-size: 11.5px;
  background: rgba(var(--tint), 0.04);
  box-shadow: inset 0 0 0 1px var(--line);
}

.trend__delta-ctx {
  color: var(--fg-4);
  font-size: 11px;
}

.is-good { color: var(--ok); }
.is-bad { color: var(--crit); }
.is-flat { color: var(--fg-3); }

/* ── Gráfica ── */
.trend__plot {
  position: relative;
  height: 200px;
  outline: none;
  cursor: crosshair;
  touch-action: pan-y;
  -webkit-tap-highlight-color: transparent;
}

.trend__plot:focus-visible {
  box-shadow: 0 0 0 1px var(--line-strong);
  border-radius: 3px;
}

.trend__svg {
  position: absolute;
  inset: 0;
  overflow: visible;
}

.trend__grid line {
  stroke: rgba(var(--tint-fg), 0.05);
  shape-rendering: crispEdges;
}

.trend__zone {
  opacity: 0.9;
}

.trend__ref {
  stroke: var(--fg-3);
  stroke-opacity: 0.55;
  stroke-dasharray: 4 5;
  shape-rendering: crispEdges;
}

.trend__area--base {
  transition: opacity 0.35s var(--ease-out);
}

.trend__area--read {
  opacity: 0;
  transition: opacity 0.35s var(--ease-out);
}

.is-reading .trend__area--base {
  opacity: 0.35;
}

.is-reading .trend__area--read {
  opacity: 1;
}

.trend__line {
  fill: none;
  stroke: var(--c);
  stroke-width: 2;
  stroke-linejoin: round;
  stroke-linecap: round;
}

.trend__line--base {
  transition: stroke-opacity 0.35s var(--ease-out);
}

.trend__line--read {
  opacity: 0;
  stroke-width: 2.25;
  transition: opacity 0.35s var(--ease-out);
}

.is-reading .trend__line--base {
  stroke-opacity: 0.35;
}

.is-reading .trend__line--read {
  opacity: 1;
}

.trend__samples circle {
  fill: var(--panel);
  stroke: var(--c);
  stroke-width: 1.5;
  opacity: 0;
  transform-box: fill-box;
  transform-origin: center;
  transform: scale(0.4);
  transition: opacity 0.3s var(--ease-out), transform 0.4s var(--ease-spring);
}

.is-reading .trend__samples circle {
  opacity: 0.85;
  transform: none;
}

.trend__samples circle.is-on {
  opacity: 0;
}

.trend__cursor line {
  stroke: rgba(var(--tint-fg), 0.28);
  stroke-width: 1;
  shape-rendering: crispEdges;
}

.trend__halo {
  fill: var(--c);
  opacity: 0.16;
}

.trend__dot {
  fill: var(--c);
  stroke: var(--panel);
  stroke-width: 2.5;
}

/* Etiquetas sobre la gráfica */
.trend__ref-tag {
  position: absolute;
  right: 0;
  transform: translateY(-120%);
  padding: 2px 6px;
  border-radius: 3px;
  font-size: 10px;
  color: var(--fg-2);
  background: rgba(var(--panel-rgb), 0.9);
  box-shadow: inset 0 0 0 1px var(--line-strong);
  pointer-events: none;
  transition: opacity 0.25s;
}

.trend__mark {
  position: absolute;
  transform: translateX(-50%);
  padding: 2px 5px;
  border-radius: 3px;
  font-size: 10px;
  color: var(--fg-2);
  background: rgba(var(--panel-rgb), 0.85);
  pointer-events: none;
  white-space: nowrap;
  transition: opacity 0.25s, top 0.8s var(--ease-out), left 0.8s var(--ease-out);
  animation: mark-in 0.6s var(--ease-out) 1.1s both;
}

@keyframes mark-in {
  from {
    opacity: 0;
    filter: blur(3px);
  }
}

.trend__ref-tag.is-hidden,
.trend__mark.is-hidden {
  opacity: 0;
}

/* ── Lectura ── */
.trend__tip {
  position: absolute;
  top: -6px;
  left: 0;
  width: 0;
  z-index: 3;
  pointer-events: none;
}

.trend__tip-card {
  position: absolute;
  left: 16px;
  width: 214px;
  padding: 12px 14px 10px;
  border-radius: var(--radius);
  background: rgba(var(--glass), 0.94);
  backdrop-filter: blur(16px) saturate(1.4);
  border: 1px solid var(--line-strong);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.05),
    0 22px 44px -16px rgba(var(--shade), calc(0.9 * var(--shade-k)));
  transition: left 0.4s var(--ease-native), transform 0.4s var(--ease-native);
}

.trend__tip.is-left .trend__tip-card {
  left: auto;
  right: 16px;
}

.trend__tip-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.trend__tip-state {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  font-weight: 550;
}

.trend__tip-state i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.trend__tip-state.is-ok { color: var(--ok); }
.trend__tip-state.is-warn { color: var(--warn); }
.trend__tip-state.is-crit { color: var(--crit); }

.trend__tip-value {
  font-size: 30px;
  font-weight: 600;
  letter-spacing: -0.05em;
  line-height: 1;
  color: var(--fg-1);
  margin: 10px 0 10px;
}

.trend__tip-value small {
  font-size: 0.5em;
  color: var(--fg-3);
  margin-left: 2px;
}

.trend__tip-rows {
  border-top: 1px solid var(--line);
  padding-top: 6px;
}

.trend__tip-row {
  display: flex;
  justify-content: space-between;
  height: 22px;
  align-items: center;
  font-size: 11.5px;
  color: var(--fg-3);
}

.trend__tip-row span,
.trend__tip-row b {
  white-space: nowrap;
}

.trend__tip-row b {
  font-family: var(--font-mono);
  font-weight: 500;
  font-size: 11.5px;
}

.trend__tip-plain {
  color: var(--fg-1);
}

.tip-enter-active {
  transition: opacity 0.25s var(--ease-out), filter 0.25s;
}

.tip-leave-active {
  transition: opacity 0.18s ease, filter 0.18s;
}

.tip-enter-from,
.tip-leave-to {
  opacity: 0;
  filter: blur(4px);
}

/* ── Eje ── */
.trend__axis {
  position: relative;
  height: 18px;
  margin-top: 10px;
  font-size: 10px;
}

.trend__axis span {
  position: absolute;
  top: 0;
  transform: translateX(-50%);
  color: var(--fg-4);
  white-space: nowrap;
  transition: color 0.2s, opacity 0.2s;
}

.trend__axis span:first-child {
  transform: none;
}

.trend__axis span:last-child {
  transform: translateX(-100%);
}

.trend__axis span.is-skip {
  opacity: 0;
}

.trend__axis span.is-on {
  color: var(--fg-1);
}

/* ── Resumen ── */
.trend__stats {
  display: grid;
  grid-template-columns: repeat(3, auto) 1fr;
  gap: 18px 26px;
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid var(--line);
}

.trend__stat {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}

.trend__stat b {
  font-size: 19px;
  font-weight: 600;
  letter-spacing: -0.04em;
  color: var(--fg-1);
}

.trend__stat b small {
  font-size: 0.55em;
  color: var(--fg-3);
  margin-left: 1px;
}

.trend__stat--wide {
  align-items: flex-end;
  text-align: right;
}

.trend__stat-ratio {
  display: inline-flex;
  align-items: baseline;
  gap: 6px;
}

.trend__stat-ratio .text-faint {
  font-family: var(--font-body);
  font-size: 11.5px;
  font-weight: 400;
  letter-spacing: 0;
}

.trend__stat-ratio .is-bad {
  color: var(--crit);
}

/* Una rayita por lectura: la que se sale de rango, en rojo. */
.trend__bars {
  display: flex;
  gap: 3px;
  height: 12px;
}

.trend__bars i {
  width: 4px;
  border-radius: 1px;
  background: rgba(var(--tint-fg), 0.14);
  transition: background-color 0.2s, transform 0.3s var(--ease-spring);
  transform-origin: bottom;
}

.trend__bars i.is-bad {
  background: var(--crit);
}

.trend__bars i.is-on {
  transform: scaleY(1.4);
  background: var(--fg-1);
}

.fade-up-enter-active,
.fade-up-leave-active {
  transition: opacity 0.25s, transform 0.35s var(--ease-out), filter 0.25s;
}

.fade-up-enter-from {
  opacity: 0;
  transform: translateY(5px);
  filter: blur(3px);
}

.fade-up-leave-to {
  opacity: 0;
  transform: translateY(-5px);
  filter: blur(3px);
}

@media (max-width: 700px) {
  .trend {
    padding: 20px 18px 16px;
  }

  .trend__delta-ctx {
    display: none;
  }

  .trend__stats {
    grid-template-columns: repeat(3, 1fr);
  }

  .trend__stat--wide {
    grid-column: 1 / -1;
    flex-direction: row;
    align-items: center;
    justify-content: space-between;
  }

  .trend__tip-card {
    width: 190px;
  }
}
</style>

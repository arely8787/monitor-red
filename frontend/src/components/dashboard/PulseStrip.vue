<template>
  <!--
    Pulso de tráfico. Dos minutos de la red, corriendo de forma continua.

    Leer una gráfica que se mueve es imposible, así que al señalarla se
    PAUSA (los datos siguen llegando por detrás) y al soltarla se pone al
    día avanzando rápido hasta el presente, sin saltos.
  -->
  <section
    class="strip lit"
    :class="{ 'is-reading': cursor !== null, 'is-catching': estado === 'poniendose' }"
  >
    <header class="strip__head">
      <div class="strip__lead">
        <div class="strip__eyebrow-row">
          <span class="eyebrow">02 · Tráfico de la red</span>
          <Transition mode="out-in" name="chip">
            <span :key="estado" class="strip__live" :class="`is-${estado}`">
              <i />{{ estadoTexto }}
            </span>
          </Transition>
        </div>

        <div class="strip__now">
          <div class="strip__figure">
            <span class="strip__big font-display tabular">
              <RollingNumber :duration="450" :value="Math.round(ultima.entrada)" />
            </span>
            <span class="strip__unit">Mbps<br><span class="text-faint">de entrada</span></span>
          </div>
          <span class="strip__sep" />
          <div class="strip__figure">
            <span class="strip__mid font-display tabular">
              <RollingNumber :duration="450" :value="Math.round(ultima.salida)" />
            </span>
            <span class="strip__unit">Mbps<br><span class="text-faint">de salida</span></span>
          </div>
        </div>
      </div>

      <!-- Uso del enlace: qué tan lleno va el tubo -->
      <div class="cap">
        <div class="cap__row">
          <span class="eyebrow">Uso del enlace · 1 Gbps</span>
          <span class="cap__pct font-display tabular" :class="`is-${tonoUso(usoActual)}`">
            <RollingNumber :duration="450" :value="Math.round(usoActual)" /><small>%</small>
          </span>
        </div>
        <div class="cap__meter">
          <span class="cap__fill" :class="`is-${tonoUso(usoActual)}`" :style="{ transform: `scaleX(${usoActual / 100})` }" />
          <span v-for="t in 11" :key="t" class="cap__tick" :class="{ 'is-major': (t - 1) % 5 === 0 }" :style="{ left: `${(t - 1) * 10}%` }" />
          <span class="cap__limit" :style="{ left: `${(UMBRAL / CAP) * 100}%` }" />
        </div>
        <div class="cap__legend">
          <span><i class="sw sw--in" />Entrada</span>
          <span><i class="sw sw--out" />Salida</span>
          <span><i class="sw sw--burst" />Ráfaga</span>
        </div>
      </div>
    </header>

    <!-- ───────── Gráfica ───────── -->
    <div
      ref="plot"
      aria-label="Tráfico de los últimos dos minutos. Señala para pausar y leer."
      class="strip__plot"
      role="img"
      tabindex="0"
      @blur="soltar"
      @keydown="onKey"
      @pointerdown="onPointer"
      @pointerleave="onLeave"
      @pointermove="onPointer"
      @pointerup="onUp"
    >
      <svg v-if="w > 0" class="strip__svg" :class="{ 'is-in': ready }" :height="h" :viewBox="`0 0 ${w} ${h}`" :width="w">
        <defs>
          <linearGradient :id="`${uid}-area`" x1="0" x2="0" y1="0" y2="1">
            <stop offset="0" stop-color="#9EB6FF" stop-opacity="0.24" />
            <stop offset="0.75" stop-color="#9EB6FF" stop-opacity="0.04" />
            <stop offset="1" stop-color="#9EB6FF" stop-opacity="0" />
          </linearGradient>
          <linearGradient :id="`${uid}-edge`" x1="0" x2="1" y1="0" y2="0">
            <stop offset="0" stop-color="#fff" stop-opacity="0" />
            <stop offset="0.06" stop-color="#fff" stop-opacity="1" />
            <stop offset="1" stop-color="#fff" stop-opacity="1" />
          </linearGradient>
          <mask :id="`${uid}-fade`" maskUnits="userSpaceOnUse">
            <rect :fill="`url(#${uid}-edge)`" :height="h" :width="drawW" x="0" y="-20" />
          </mask>
          <clipPath :id="`${uid}-plot`">
            <rect :height="h + 20" :width="drawW" x="0" y="-10" />
          </clipPath>
          <clipPath :id="`${uid}-read`">
            <rect :height="h + 20" :width="cursor === null ? drawW : Math.max(0, cursorX)" x="0" y="-10" />
          </clipPath>
          <pattern :id="`${uid}-hatch`" height="6" patternTransform="rotate(45)" patternUnits="userSpaceOnUse" width="6">
            <line stroke="#E6A23C" stroke-opacity="0.2" stroke-width="1" x1="0" x2="0" y1="0" y2="6" />
          </pattern>
        </defs>

        <!-- Rejilla -->
        <g class="strip__grid">
          <line v-for="g in rejilla" :key="g" :x1="0" :x2="drawW" :y1="y(g)" :y2="y(g)" />
        </g>

        <!-- Zona de saturación -->
        <rect :fill="`url(#${uid}-hatch)`" :height="y(UMBRAL)" :width="drawW" x="0" y="0" />
        <line class="strip__limit" :x1="0" :x2="drawW" :y1="y(UMBRAL)" :y2="y(UMBRAL)" />

        <g :clip-path="`url(#${uid}-plot)`" :mask="`url(#${uid}-fade)`">
          <!-- Ráfagas: marcas al pie, justo debajo del tramo que ocurrió -->
          <rect
            v-for="(r, i) in rafagas"
            :key="i"
            class="strip__burst"
            :height="3"
            :width="Math.max(2, r.x2 - r.x1)"
            :x="r.x1"
            :y="h - 3"
          />

          <g class="strip__layer strip__layer--base">
            <path class="strip__area" :d="paths.area" :fill="`url(#${uid}-area)`" />
            <path class="strip__out" :d="paths.salida" />
            <path class="strip__in" :d="paths.entrada" />
          </g>
          <g class="strip__layer strip__layer--read" :clip-path="`url(#${uid}-read)`">
            <path class="strip__area" :d="paths.area" :fill="`url(#${uid}-area)`" />
            <path class="strip__out" :d="paths.salida" />
            <path class="strip__in" :d="paths.entrada" />
          </g>
        </g>

        <!-- Punta: donde la línea se está escribiendo ahora -->
        <g class="strip__head-mark" :class="{ 'is-hidden': cursor !== null }">
          <circle class="strip__head-halo" :cx="drawW" :cy="y(actual.entrada)" r="9" />
          <circle class="strip__head-dot" :cx="drawW" :cy="y(actual.entrada)" r="4" />
        </g>

        <!-- Cursor -->
        <g v-if="cursor !== null" class="strip__cursor">
          <line :x1="cursorX" :x2="cursorX" :y1="-4" :y2="h" />
          <circle class="strip__pin strip__pin--out" :cx="cursorX" :cy="y(lectura!.salida)" r="3.5" />
          <circle class="strip__pin-halo" :cx="cursorX" :cy="y(lectura!.entrada)" r="10" />
          <circle class="strip__pin strip__pin--in" :cx="cursorX" :cy="y(lectura!.entrada)" r="4.5" />
        </g>
      </svg>

      <!-- Eje vertical en su propio canal: nunca se encima con la línea -->
      <div class="strip__gutter font-mono">
        <span v-for="g in rejilla" :key="g" :style="{ top: `${y(g)}px` }">{{ g }}</span>
      </div>

      <span class="strip__limit-tag font-mono" :class="{ 'is-hidden': cursor !== null && cursorX < 170 }" :style="{ top: `${y(UMBRAL)}px` }">
        Saturación · {{ UMBRAL }} Mbps
      </span>

      <!-- Lectura -->
      <Transition name="read">
        <div
          v-if="cursor !== null && lectura"
          class="strip__read"
          :class="{ 'is-left': cursorX > drawW * 0.66 }"
          :style="{ transform: `translateX(${cursorX}px)` }"
        >
          <div class="strip__card">
            <div class="strip__card-top">
              <span class="eyebrow">{{ hace(lectura.t) }}</span>
              <span class="font-mono strip__clock">{{ reloj(lectura.t) }}</span>
            </div>
            <div class="strip__card-main">
              <div>
                <div class="strip__card-big font-display tabular">{{ Math.round(lectura.entrada) }}</div>
                <div class="strip__card-lbl"><i class="sw sw--in" />entrada</div>
              </div>
              <div>
                <div class="strip__card-mid font-display tabular">{{ Math.round(lectura.salida) }}</div>
                <div class="strip__card-lbl"><i class="sw sw--out" />salida</div>
              </div>
            </div>
            <div class="strip__card-rows">
              <div class="strip__card-row">
                <span>Uso del enlace</span>
                <b :class="`is-${tonoUso(uso(lectura.entrada))}`">{{ Math.round(uso(lectura.entrada)) }} %</b>
              </div>
              <div class="strip__card-row">
                <span>vs. ahora</span>
                <b>{{ formatoDelta(lectura.entrada - ultima.entrada) }}</b>
              </div>
              <div v-if="lectura.rafaga" class="strip__card-burst">
                <i class="sw sw--burst" />Dentro de una ráfaga
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </div>

    <!-- Eje de tiempo, alineado con el área de dibujo -->
    <div class="strip__axis font-mono" :style="{ width: `${drawW}px` }">
      <span v-for="m in marcasTiempo" :key="m.s" :class="{ 'is-now': m.s === 0 }" :style="{ left: `${m.pct}%` }">
        <i v-if="m.s === 0" class="live-dot" />{{ m.label }}
      </span>
    </div>

    <!-- Resumen de los dos minutos -->
    <footer class="strip__stats">
      <div class="strip__stat">
        <span class="eyebrow">Promedio</span>
        <b class="font-display tabular"><RollingNumber :value="Math.round(resumen.prom)" /><small>Mbps</small></b>
      </div>
      <div class="strip__stat">
        <span class="eyebrow">Pico</span>
        <b class="font-display tabular"><RollingNumber :value="Math.round(resumen.pico.entrada)" /><small>Mbps</small></b>
        <span class="strip__stat-note">{{ hace(resumen.pico.t).toLowerCase() }}</span>
      </div>
      <div class="strip__stat">
        <span class="eyebrow">Mínimo</span>
        <b class="font-display tabular"><RollingNumber :value="Math.round(resumen.min)" /><small>Mbps</small></b>
      </div>
      <div class="strip__stat">
        <span class="eyebrow">Ráfagas</span>
        <b class="font-display tabular"><RollingNumber :value="rafagas.length" /></b>
        <span class="strip__stat-note">en 2 min</span>
      </div>
      <div class="strip__stat">
        <span class="eyebrow">Proporción</span>
        <b class="font-display tabular">{{ resumen.ratio.toFixed(2) }}<small>sal/ent</small></b>
      </div>
    </footer>
  </section>
</template>

<script lang="ts" setup>
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, useId } from 'vue'
import RollingNumber from '@/components/RollingNumber.vue'
import { crearTrafico, type MuestraTrafico } from '@/data/history'
import { trazoSuave } from '@/lib/curves'

const uid = `strip${useId()?.replace(/[^\w-]/g, '') ?? ''}`
const CAP = 1000
const UMBRAL = 800
const N = 121
const STEP_MS = 1000
const CATCHUP_MS = 120
const GUTTER = 46
const rejilla = [250, 500, 750, 1000]

/* ── Medidas reales ── */
const plot = ref<HTMLElement>()
const w = ref(0)
const h = ref(170)
const drawW = computed(() => Math.max(0, w.value - GUTTER))
let ro: ResizeObserver | undefined

const y = (v: number) => 6 + (1 - Math.min(CAP, v) / CAP) * (h.value - 12)
const step = computed(() => drawW.value / (N - 2))

/* ── Datos: ventana visible + cola de lo que llega mientras lees ── */
const gen = crearTrafico(42)
const inicio = Date.now()
const muestras = shallowRef<MuestraTrafico[]>(
  Array.from({ length: N }, (_, i) => ({ ...gen(0), t: inicio - (N - 1 - i) * STEP_MS })),
)
const cola: MuestraTrafico[] = []
let proximaMuestra = inicio + STEP_MS
const phase = ref(0)
const ready = ref(false)
const enCola = ref(0)

const lerp = (a: number, b: number, t: number) => a + (b - a) * t
const actual = computed(() => {
  const m = muestras.value
  const a = m.at(-2)!
  const b = m.at(-1)!
  return { entrada: lerp(a.entrada, b.entrada, phase.value), salida: lerp(a.salida, b.salida, phase.value) }
})
// Las cifras grandes cambian una vez por muestra; la línea, en cada cuadro.
const ultima = computed(() => muestras.value.at(-1)!)

const xOf = (i: number) => drawW.value - (N - 2 - i + phase.value) * step.value

const paths = computed(() => {
  if (!drawW.value) return { entrada: '', salida: '', area: '' }
  const m = muestras.value
  const pin: [number, number][] = []
  const pout: [number, number][] = []
  for (let i = 0; i < N - 1; i++) {
    const x = xOf(i)
    if (x < -step.value * 2) continue
    pin.push([x, y(m[i]!.entrada)])
    pout.push([x, y(m[i]!.salida)])
  }
  pin.push([drawW.value, y(actual.value.entrada)])
  pout.push([drawW.value, y(actual.value.salida)])
  const entrada = trazoSuave(pin)
  const salida = trazoSuave(pout)
  return { entrada, salida, area: `${entrada}L${drawW.value} ${h.value}L${pin[0]![0].toFixed(1)} ${h.value}Z` }
})

/* Tramos de ráfaga, en píxeles */
const rafagas = computed(() => {
  const m = muestras.value
  const tramos: { x1: number, x2: number }[] = []
  let abierto: number | null = null
  for (let i = 0; i < N; i++) {
    const r = m[i]!.rafaga
    if (r && abierto === null) abierto = i
    if ((!r || i === N - 1) && abierto !== null) {
      tramos.push({ x1: Math.max(0, xOf(abierto)), x2: Math.min(drawW.value, xOf(r ? i : i - 1)) })
      abierto = null
    }
  }
  return tramos.filter(t => t.x2 > 0)
})

const resumen = computed(() => {
  const m = muestras.value
  const ent = m.map(x => x.entrada)
  const pico = m.reduce((a, b) => (b.entrada > a.entrada ? b : a))
  const prom = ent.reduce((s, v) => s + v, 0) / ent.length
  const promSal = m.reduce((s, x) => s + x.salida, 0) / m.length
  return { prom, pico, min: Math.min(...ent), ratio: promSal / prom }
})

const uso = (mbps: number) => (mbps / CAP) * 100
const usoActual = computed(() => uso(ultima.value.entrada))
const tonoUso = (p: number) => (p >= 80 ? 'crit' : p >= 65 ? 'warn' : 'ok')

/* ── Estado: en vivo, leyendo (pausa) o poniéndose al día ── */
const cursor = ref<number | null>(null)
const estado = computed(() => (cursor.value !== null ? 'pausa' : enCola.value > 1 ? 'poniendose' : 'vivo'))
const estadoTexto = computed(() => ({
  vivo: 'En vivo',
  pausa: `En pausa · ${enCola.value} s por ver`,
  poniendose: 'Poniéndose al día',
})[estado.value])

/* ── Reloj ── */
let raf = 0
let ultimoT = 0
function frame (t: number) {
  const dt = ultimoT ? Math.min(100, t - ultimoT) : 16
  ultimoT = t

  // Los datos llegan con el reloj de pared, se esté leyendo o no.
  const ahora = Date.now()
  while (ahora >= proximaMuestra) {
    cola.push({ ...gen(0), t: proximaMuestra })
    proximaMuestra += STEP_MS
  }
  // Tras una pausa larga no tiene caso recorrer más de una ventana completa.
  if (cola.length > N) cola.splice(0, cola.length - N)
  enCola.value = cola.length

  if (cursor.value === null) {
    // Con atraso, avanza rápido (todo el atraso se recupera en ~1.5 s);
    // al día, al ritmo de la red.
    const dur = cola.length > 1 ? Math.max(16, Math.min(CATCHUP_MS, 1500 / cola.length)) : STEP_MS
    let p = phase.value + dt / dur
    while (p >= 1) {
      const sig = cola.shift()
      if (!sig) {
        p = 1
        break
      }
      muestras.value = [...muestras.value.slice(1), sig]
      p -= 1
    }
    phase.value = p
  }
  raf = requestAnimationFrame(frame)
}

/* ── Lectura ── */
const cursorX = ref(0)
let objetivoX = 0
let rafCursor = 0
let ultimoC = 0

const lectura = computed(() => (cursor.value === null ? null : muestras.value[cursor.value] ?? null))

function seguir (t: number) {
  const dt = ultimoC ? Math.min(64, t - ultimoC) : 16
  ultimoC = t
  cursorX.value += (objetivoX - cursorX.value) * (1 - Math.exp(-dt / 50))
  if (Math.abs(objetivoX - cursorX.value) > 0.2) {
    rafCursor = requestAnimationFrame(seguir)
  } else {
    cursorX.value = objetivoX
    rafCursor = 0
    ultimoC = 0
  }
}

function irA (i: number) {
  const idx = Math.max(0, Math.min(N - 1, i))
  const primera = cursor.value === null
  cursor.value = idx
  objetivoX = Math.max(0, Math.min(drawW.value, xOf(idx)))
  if (primera) {
    cursorX.value = objetivoX
    return
  }
  if (!rafCursor) rafCursor = requestAnimationFrame(seguir)
}

function onPointer (e: PointerEvent) {
  const r = plot.value!.getBoundingClientRect()
  const x = Math.min(drawW.value, Math.max(0, e.clientX - r.left))
  // Inversa de xOf: qué muestra cae bajo el dedo.
  irA(Math.round(N - 2 + phase.value - (drawW.value - x) / step.value))
  clearTimeout(soltarTimer)
}

let soltarTimer: number | undefined
function onLeave (e: PointerEvent) {
  if (e.pointerType !== 'touch') soltar()
}

function onUp (e: PointerEvent) {
  // En táctil la lectura se queda un momento después de levantar el dedo.
  if (e.pointerType === 'touch') {
    clearTimeout(soltarTimer)
    soltarTimer = window.setTimeout(soltar, 1800)
  }
}

function soltar () {
  cursor.value = null
}

function onKey (e: KeyboardEvent) {
  const actualIdx = cursor.value ?? N - 1
  const mapa: Record<string, number> = { ArrowLeft: actualIdx - 1, ArrowRight: actualIdx + 1, Home: 0, End: N - 1 }
  if (e.key in mapa) {
    e.preventDefault()
    irA(mapa[e.key]!)
  } else if (e.key === 'Escape') {
    soltar()
  }
}

/* ── Lenguaje ── */
function hace (t: number) {
  const s = Math.max(0, Math.round((ultima.value.t - t) / 1000))
  if (s < 1) return 'Ahora'
  if (s < 60) return `Hace ${s} s`
  return `Hace ${Math.floor(s / 60)} min ${s % 60 ? `${s % 60} s` : ''}`.trim()
}

const reloj = (t: number) => new Date(t).toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false })
const formatoDelta = (d: number) => `${d >= 0 ? '+' : '−'}${Math.abs(Math.round(d))} Mbps`

const marcasTiempo = [120, 90, 60, 30, 0].map(s => ({
  s,
  pct: Math.max(0, 100 - (s / ((N - 2) * (STEP_MS / 1000))) * 100),
  label: s === 0 ? 'ahora' : s === 90 ? '−90 s' : s >= 60 ? `−${s / 60} min` : `−${s} s`,
}))

let interval: number | undefined
onMounted(() => {
  if (plot.value) {
    ro = new ResizeObserver(([entry]) => {
      w.value = Math.round(entry!.contentRect.width)
      h.value = Math.round(entry!.contentRect.height)
    })
    ro.observe(plot.value)
  }
  requestAnimationFrame(() => (ready.value = true))
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    || document.documentElement.classList.contains('reduce-motion')
  if (reduce) {
    interval = window.setInterval(() => {
      if (cursor.value !== null) return
      muestras.value = [...muestras.value.slice(1), { ...gen(0), t: Date.now() }]
    }, STEP_MS)
    phase.value = 1
  } else {
    raf = requestAnimationFrame(frame)
  }
})

onBeforeUnmount(() => {
  ro?.disconnect()
  cancelAnimationFrame(raf)
  cancelAnimationFrame(rafCursor)
  clearInterval(interval)
  clearTimeout(soltarTimer)
})
</script>

<style scoped>
.strip {
  position: relative;
  padding: 22px 24px 18px;
  border-radius: var(--radius);
  border: 1px solid var(--line);
  background:
    radial-gradient(70% 60% at 85% 0%, rgba(158, 182, 255, 0.06), transparent 65%),
    linear-gradient(180deg, rgba(255, 255, 255, 0.02), transparent 40%),
    var(--panel);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.035);
  margin-bottom: 16px;
}

/* ── Encabezado ── */
.strip__head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 24px;
  flex-wrap: wrap;
  margin-bottom: 22px;
}

.strip__eyebrow-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 14px;
}

.strip__eyebrow-row .eyebrow {
  white-space: nowrap;
}

.strip__live {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 20px;
  padding: 0 8px;
  border-radius: 3px;
  font: 500 10px / 1 var(--font-mono);
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--fg-2);
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

.strip__live i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--info);
}

.strip__live.is-vivo i {
  animation: live 2s var(--ease-out) infinite;
}

.strip__live.is-pausa {
  color: var(--fg-1);
  background: rgba(243, 239, 230, 0.06);
}

.strip__live.is-pausa i {
  border-radius: 1px;
  background: var(--fg-1);
}

.strip__live.is-poniendose {
  color: var(--info);
}

@keyframes live {
  0% { box-shadow: 0 0 0 0 rgba(158, 182, 255, 0.6); }
  70%, 100% { box-shadow: 0 0 0 6px rgba(158, 182, 255, 0); }
}

.chip-enter-active,
.chip-leave-active {
  transition: opacity 0.2s, filter 0.2s, transform 0.3s var(--ease-out);
}

.chip-enter-from,
.chip-leave-to {
  opacity: 0;
  filter: blur(3px);
  transform: translateY(3px);
}

.strip__now {
  display: flex;
  align-items: center;
  gap: 18px;
  margin-top: 14px;
}

.strip__figure {
  display: flex;
  align-items: center;
  gap: 12px;
}

.strip__big {
  font-size: clamp(44px, 4.6vw, 62px);
  font-weight: 600;
  letter-spacing: -0.06em;
  color: var(--fg-1);
  line-height: 1;
}

.strip__mid {
  font-size: clamp(28px, 2.8vw, 38px);
  font-weight: 600;
  letter-spacing: -0.05em;
  color: var(--fg-2);
  line-height: 1;
}

.strip__unit {
  font-size: 11.5px;
  line-height: 1.3;
  color: var(--fg-3);
}

.strip__sep {
  width: 1px;
  height: 38px;
  background: var(--line-strong);
}

/* ── Capacidad ── */
.cap {
  width: min(320px, 100%);
}

.cap__row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 10px;
}

.cap__pct {
  font-size: 26px;
  font-weight: 600;
  letter-spacing: -0.05em;
  line-height: 1;
}

.cap__pct small {
  font-size: 0.5em;
  margin-left: 1px;
  opacity: 0.7;
}

.cap__pct.is-ok { color: var(--fg-1); }
.cap__pct.is-warn { color: var(--warn); }
.cap__pct.is-crit { color: var(--crit); }

.cap__meter {
  position: relative;
  height: 16px;
}

.cap__meter::before {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 1px;
  background: var(--line-strong);
}

.cap__fill {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 4px;
  border-radius: 1px;
  transform-origin: left;
  background: var(--info);
  transition: transform 1s var(--ease-out), background-color 0.4s;
}

.cap__fill.is-warn { background: var(--warn); }
.cap__fill.is-crit { background: var(--crit); }

.cap__tick {
  position: absolute;
  bottom: 0;
  width: 1px;
  height: 5px;
  background: var(--fg-4);
}

.cap__tick.is-major {
  height: 9px;
  background: var(--fg-3);
}

.cap__limit {
  position: absolute;
  bottom: 0;
  width: 2px;
  height: 16px;
  margin-left: -1px;
  background: var(--warn);
}

.cap__legend {
  display: flex;
  gap: 14px;
  margin-top: 12px;
  font-size: 11.5px;
  color: var(--fg-3);
}

.cap__legend span,
.strip__card-lbl,
.strip__card-burst {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.sw {
  display: inline-block;
  width: 12px;
  height: 2px;
  border-radius: 2px;
}

.sw--in { background: var(--info); }
.sw--out { background: var(--fg-3); }
.sw--burst { height: 3px; background: var(--warn); }

/* ── Gráfica ── */
.strip__plot {
  position: relative;
  height: clamp(150px, 20svh, 210px);
  touch-action: pan-y;
  cursor: crosshair;
  outline: none;
  -webkit-tap-highlight-color: transparent;
}

.strip__plot:focus-visible {
  box-shadow: 0 0 0 1px var(--line-strong);
  border-radius: 3px;
}

.strip__svg {
  position: absolute;
  inset: 0;
  overflow: visible;
  clip-path: inset(-20px 100% -20px 0);
  transition: clip-path 1.6s cubic-bezier(0.65, 0, 0.35, 1) 0.2s;
}

.strip__svg.is-in {
  clip-path: inset(-20px -20px -20px 0);
}

.strip__grid line {
  stroke: rgba(243, 239, 230, 0.05);
  shape-rendering: crispEdges;
}

.strip__limit {
  stroke: var(--warn);
  stroke-opacity: 0.5;
  stroke-dasharray: 4 5;
  shape-rendering: crispEdges;
}

.strip__in,
.strip__out {
  fill: none;
  stroke-linejoin: round;
  stroke-linecap: round;
}

.strip__in {
  stroke: var(--info);
  stroke-width: 1.75;
}

.strip__out {
  stroke: var(--fg-3);
  stroke-width: 1.25;
  stroke-opacity: 0.75;
}

.strip__burst {
  fill: var(--warn);
  opacity: 0.85;
  rx: 1;
}

/* Al leer: lo recorrido a todo color, lo demás en reposo. */
.strip__layer {
  transition: opacity 0.35s var(--ease-out);
}

.strip__layer--read {
  opacity: 0;
}

.is-reading .strip__layer--base {
  opacity: 0.3;
}

.is-reading .strip__layer--read {
  opacity: 1;
}

.strip__head-mark {
  transition: opacity 0.3s;
}

.strip__head-mark.is-hidden {
  opacity: 0;
}

.strip__head-halo {
  fill: rgba(158, 182, 255, 0.16);
}

.strip__head-dot {
  fill: var(--info);
  stroke: var(--panel);
  stroke-width: 2;
}

.strip__cursor line {
  stroke: rgba(243, 239, 230, 0.3);
  shape-rendering: crispEdges;
}

.strip__pin {
  stroke: var(--panel);
  stroke-width: 2;
}

.strip__pin--in { fill: var(--info); }
.strip__pin--out { fill: var(--fg-3); }

.strip__pin-halo {
  fill: rgba(158, 182, 255, 0.16);
}

/* Canal del eje: a la derecha, fuera del área de dibujo. */
.strip__gutter {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  width: 40px;
  pointer-events: none;
}

.strip__gutter span {
  position: absolute;
  right: 0;
  transform: translateY(-50%);
  font-size: 10px;
  color: var(--fg-4);
}

.strip__limit-tag {
  position: absolute;
  left: 0;
  transform: translateY(-130%);
  padding: 2px 6px;
  border-radius: 3px;
  font-size: 10px;
  color: var(--warn);
  background: rgba(22, 24, 31, 0.88);
  box-shadow: inset 0 0 0 1px rgba(230, 162, 60, 0.25);
  pointer-events: none;
  transition: opacity 0.25s;
}

.strip__limit-tag.is-hidden {
  opacity: 0;
}

/* ── Lectura ── */
.strip__read {
  position: absolute;
  top: -8px;
  left: 0;
  width: 0;
  z-index: 3;
  pointer-events: none;
}

.strip__card {
  position: absolute;
  left: 16px;
  width: 232px;
  padding: 12px 14px 10px;
  border-radius: var(--radius);
  background: rgba(28, 31, 40, 0.95);
  backdrop-filter: blur(16px) saturate(1.4);
  border: 1px solid var(--line-strong);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.05),
    0 22px 44px -16px rgba(0, 0, 0, 0.9);
}

.strip__read.is-left .strip__card {
  left: auto;
  right: 16px;
}

.strip__card-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.strip__clock {
  font-size: 11px;
  color: var(--fg-3);
}

.strip__card-main {
  display: flex;
  align-items: flex-end;
  gap: 20px;
  margin: 10px 0 10px;
}

.strip__card-big {
  font-size: 30px;
  font-weight: 600;
  letter-spacing: -0.05em;
  line-height: 1;
  color: var(--fg-1);
}

.strip__card-mid {
  font-size: 20px;
  font-weight: 600;
  letter-spacing: -0.04em;
  line-height: 1;
  color: var(--fg-2);
}

.strip__card-lbl {
  margin-top: 5px;
  font-size: 11px;
  color: var(--fg-3);
}

.strip__card-rows {
  border-top: 1px solid var(--line);
  padding-top: 6px;
}

.strip__card-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 22px;
  font-size: 11.5px;
  color: var(--fg-3);
  white-space: nowrap;
}

.strip__card-row b {
  font-family: var(--font-mono);
  font-weight: 500;
  color: var(--fg-1);
}

.strip__card-row b.is-warn { color: var(--warn); }
.strip__card-row b.is-crit { color: var(--crit); }

.strip__card-burst {
  margin-top: 4px;
  font-size: 11.5px;
  color: var(--warn);
}

.read-enter-active,
.read-leave-active {
  transition: opacity 0.22s var(--ease-out), filter 0.22s;
}

.read-enter-from,
.read-leave-to {
  opacity: 0;
  filter: blur(4px);
}

/* ── Eje de tiempo ── */
.strip__axis {
  position: relative;
  height: 16px;
  margin-top: 10px;
  font-size: 10px;
  color: var(--fg-4);
}

.strip__axis span {
  position: absolute;
  top: 0;
  transform: translateX(-50%);
  white-space: nowrap;
}

.strip__axis span:first-child {
  transform: none;
}

.strip__axis span.is-now {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  transform: translateX(-100%);
  color: var(--fg-2);
}

.live-dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--info);
}

/* ── Resumen ── */
.strip__stats {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 18px 20px;
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid var(--line);
}

.strip__stat {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}

.strip__stat b {
  font-size: 20px;
  font-weight: 600;
  letter-spacing: -0.04em;
  color: var(--fg-1);
  line-height: 1;
}

.strip__stat b small {
  font-family: var(--font-body);
  font-size: 10.5px;
  font-weight: 500;
  letter-spacing: 0;
  color: var(--fg-3);
  margin-left: 4px;
}

.strip__stat-note {
  margin-top: -2px;
  font-size: 11px;
  color: var(--fg-4);
}

@media (max-width: 960px) {
  .cap {
    width: 100%;
  }

  .strip__stats {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 600px) {
  .strip {
    padding: 20px 18px 16px;
  }

  .strip__now {
    gap: 14px;
  }

  .strip__axis span:nth-child(2),
  .strip__axis span:nth-child(4) {
    display: none;
  }

  .strip__card {
    width: 200px;
  }

  .strip__stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .strip__stat:last-child {
    display: none;
  }
}

@media (prefers-reduced-motion: reduce) {
  .strip__svg {
    clip-path: none;
    transition: none;
  }
}
</style>

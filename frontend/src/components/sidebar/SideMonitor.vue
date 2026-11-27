<template>
  <!--
    Monitor del pie. Tres signos vitales de la red (latencia, jitter y
    pérdida) y una sola línea que dibuja el que elijas. La línea corre de
    forma continua y la punta escribe entre muestras, como un monitor cardiaco.
  -->
  <section class="mon" :class="{ 'is-rail': rail }">
    <div class="mon__full" :aria-hidden="rail">
      <div class="mon__tabs" role="tablist">
        <button
          v-for="m in metricas"
          :key="m.id"
          :aria-selected="sel === m.id"
          class="mon__tab"
          :class="{ 'is-on': sel === m.id, [`is-${tonoDe(m.id)}`]: true }"
          role="tab"
          :tabindex="rail ? -1 : 0"
          type="button"
          @click="sel = m.id"
        >
          <span class="mon__label">{{ m.label }}</span>
          <span class="mon__value font-mono tabular">{{ formato(m.id) }}<small>{{ m.unidad }}</small></span>
        </button>
      </div>

      <svg class="mon__svg" preserveAspectRatio="none" viewBox="0 0 200 40">
        <defs>
          <linearGradient :id="`${uid}-fade`" x1="0" x2="1" y1="0" y2="0">
            <stop offset="0" :stop-color="color" stop-opacity="0" />
            <stop offset="0.35" :stop-color="color" stop-opacity="0.5" />
            <stop offset="1" :stop-color="color" stop-opacity="1" />
          </linearGradient>
          <clipPath :id="`${uid}-clip`"><rect height="44" width="204" y="-2" /></clipPath>
        </defs>
        <line class="mon__base" x1="0" x2="200" :y1="H - 2" :y2="H - 2" />
        <Transition mode="out-in" name="mon-line">
          <g :key="sel">
            <path
              :clip-path="`url(#${uid}-clip)`"
              :d="path"
              fill="none"
              :stroke="`url(#${uid}-fade)`"
              stroke-linejoin="round"
              stroke-width="1.5"
              vector-effect="non-scaling-stroke"
            />
          </g>
        </Transition>
        <circle class="mon__head" cx="200" :cy="headY" :fill="color" r="2.4" />
      </svg>

      <div class="mon__note">
        <span>{{ nota }}</span>
        <span class="font-mono">ICMP · 1.2 s</span>
      </div>
    </div>

    <!-- Riel: solo la latencia, en vertical. Comparte celda con la vista
         completa; la caja no cambia de alto, solo se cruzan. -->
    <div class="mon__rail" :aria-hidden="!rail" :title="`Latencia ${formato('lat')} ms`">
      <span class="mon__rail-dot" :class="`is-${tonoDe('lat')}`" />
      <span class="font-mono tabular">{{ formato('lat') }}</span>
      <small>ms</small>
    </div>
  </section>
</template>

<script lang="ts" setup>
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, useId } from 'vue'

defineProps<{ rail: boolean }>()

const uid = `mon${useId()?.replace(/[^\w-]/g, '') ?? ''}`
type Id = 'lat' | 'jit' | 'loss'

const metricas: { id: Id, label: string, unidad: string, max: number }[] = [
  { id: 'lat', label: 'Latencia', unidad: 'ms', max: 40 },
  { id: 'jit', label: 'Jitter', unidad: 'ms', max: 14 },
  { id: 'loss', label: 'Pérdida', unidad: '%', max: 8 },
]

const sel = ref<Id>('lat')
const N = 42
const SAMPLE_MS = 1200
const H = 40

interface Muestra { lat: number, jit: number, loss: number }

function siguiente (prev: Muestra): Muestra {
  // Paseo aleatorio con picos ocasionales: así se ve una red real.
  let lat = prev.lat + (Math.random() - 0.5) * 3 + (13 - prev.lat) * 0.15
  if (Math.random() < 0.08) lat += 10 + Math.random() * 14
  lat = Math.max(4, lat)
  const jit = Math.min(14, Math.abs(lat - prev.lat) * 0.8 + Math.random() * 1.2)
  const loss = Math.random() < 0.06 ? 1 + Math.random() * 4 : Math.max(0, prev.loss * 0.4)
  return { lat, jit, loss }
}

const muestras = shallowRef<Muestra[]>((() => {
  const arr: Muestra[] = [{ lat: 13, jit: 1, loss: 0 }]
  for (let i = 1; i < N; i++) arr.push(siguiente(arr[i - 1]!))
  return arr
})())

const phase = ref(0)
const lerp = (a: number, b: number, t: number) => a + (b - a) * t
const ultima = computed(() => muestras.value.at(-1)!)
const meta = computed(() => metricas.find(m => m.id === sel.value)!)

const valor = (id: Id) => ultima.value[id]
function formato (id: Id) {
  const v = valor(id)
  return id === 'loss' ? v.toFixed(1) : Math.round(v).toString()
}

/* Umbrales: qué cuenta como sano, tenso o malo para cada signo. */
function tonoDe (id: Id) {
  const v = valor(id)
  const [w, c] = id === 'lat' ? [25, 40] : id === 'jit' ? [6, 10] : [1, 3]
  return v >= c ? 'crit' : v >= w ? 'warn' : 'ok'
}

const color = computed(() => ({ ok: '#9EB6FF', warn: '#E6A23C', crit: '#FF5D73' })[tonoDe(sel.value)])

const yFor = (v: number) => H - 3 - Math.min(1, v / meta.value.max) * (H - 8)
const headValue = computed(() => {
  const m = muestras.value
  return lerp(m.at(-2)![sel.value], m.at(-1)![sel.value], phase.value)
})
const headY = computed(() => yFor(headValue.value))

const path = computed(() => {
  const m = muestras.value
  const step = 200 / (N - 2)
  const pts: string[] = []
  for (let i = 0; i < N - 1; i++) {
    const x = 200 - (N - 2 - i + phase.value) * step
    if (x < -step) continue
    pts.push(`${pts.length ? 'L' : 'M'}${x.toFixed(2)} ${yFor(m[i]![sel.value]).toFixed(2)}`)
  }
  pts.push(`L200 ${headY.value.toFixed(2)}`)
  return pts.join(' ')
})

const nota = computed(() => {
  const t = tonoDe(sel.value)
  if (t === 'ok') return 'Dentro de lo normal'
  if (t === 'warn') return 'Por encima de lo habitual'
  return 'Fuera de rango'
})

let raf = 0
let t0 = 0
let interval: number | undefined

function avanzar () {
  muestras.value = [...muestras.value.slice(1), siguiente(muestras.value.at(-1)!)]
}

function frame (t: number) {
  if (!t0) t0 = t
  let p = (t - t0) / SAMPLE_MS
  if (p >= 1) {
    avanzar()
    t0 = t
    p = 0
  }
  phase.value = p
  raf = requestAnimationFrame(frame)
}

onMounted(() => {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    interval = window.setInterval(avanzar, SAMPLE_MS)
  } else {
    raf = requestAnimationFrame(frame)
  }
})

onBeforeUnmount(() => {
  cancelAnimationFrame(raf)
  clearInterval(interval)
})
</script>

<style scoped>
.mon {
  display: grid;
  padding: 10px;
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.022);
  box-shadow: inset 0 0 0 1px var(--line);
  /* La caja se cierra a 48 px alrededor del ícono, como el resto del riel. */
  clip-path: inset(0 0 0 0 round 4px);
  transition: clip-path var(--dur-native) var(--ease-native);
}

.mon.is-rail {
  clip-path: inset(0 calc(100% - 48px) 0 0 round 4px);
}

.mon__full,
.mon__rail {
  grid-area: 1 / 1;
}

.mon__full {
  transition: opacity 0.32s var(--ease-out) 0.14s, transform 0.5s var(--ease-native) 0.1s;
}

.mon.is-rail .mon__full {
  opacity: 0;
  transform: translateX(-6px);
  pointer-events: none;
  transition: opacity 0.14s ease, transform 0.3s var(--ease-out);
}

.mon__tabs {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 2px;
  margin-bottom: 8px;
}

.mon__tab {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  padding: 6px 6px 7px;
  border-radius: 3px;
  text-align: left;
  transition: background-color 0.25s;
}

.mon__tab:hover {
  background: rgba(255, 255, 255, 0.03);
}

.mon__tab.is-on {
  background: rgba(255, 255, 255, 0.05);
  box-shadow: inset 0 -1px 0 var(--fg-1);
}

.mon__label {
  font: 500 9px / 1 var(--font-mono);
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--fg-4);
  transition: color 0.25s;
}

.mon__tab.is-on .mon__label {
  color: var(--fg-2);
}

.mon__value {
  font-size: 13.5px;
  color: var(--fg-2);
  transition: color 0.3s;
}

.mon__value small {
  font-size: 9.5px;
  color: var(--fg-4);
  margin-left: 1px;
}

.mon__tab.is-on .mon__value { color: var(--fg-1); }
.mon__tab.is-warn .mon__value { color: var(--warn); }
.mon__tab.is-crit .mon__value { color: var(--crit); }

.mon__svg {
  display: block;
  width: 100%;
  height: 40px;
  overflow: visible;
}

.mon__base {
  stroke: rgba(243, 239, 230, 0.06);
  stroke-dasharray: 2 3;
  vector-effect: non-scaling-stroke;
}

.mon__head {
  filter: drop-shadow(0 0 4px currentColor);
  transition: fill 0.3s;
}

.mon-line-enter-active,
.mon-line-leave-active {
  transition: opacity 0.25s var(--ease-out);
}

.mon-line-enter-from,
.mon-line-leave-to {
  opacity: 0;
}

.mon__note {
  display: flex;
  justify-content: space-between;
  margin-top: 6px;
  font-size: 10.5px;
  color: var(--fg-4);
}

/* ── Riel ── */
.mon__rail {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  width: 28px;
  margin-left: 0;
  font-size: 13px;
  color: var(--fg-1);
  opacity: 0;
  transform: scale(0.9);
  pointer-events: none;
  transition: opacity 0.14s ease, transform 0.3s var(--ease-out);
}

.mon.is-rail .mon__rail {
  opacity: 1;
  transform: none;
  pointer-events: auto;
  transition: opacity 0.3s var(--ease-out) 0.18s, transform 0.5s var(--ease-native) 0.12s;
}

.mon__rail small {
  font-size: 9px;
  color: var(--fg-4);
}

.mon__rail-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  margin-bottom: 2px;
  background: var(--info);
}

.mon__rail-dot.is-warn { background: var(--warn); }
.mon__rail-dot.is-crit { background: var(--crit); }
</style>

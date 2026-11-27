<template>
  <!--
    Topología viva.

    - Cada nodo es un equipo real: la forma dice su tipo, el color su estado
      y el anillo su CPU.
    - Cada enlace dice qué es (subida a Internet, núcleo, principal o
      respaldo) y cuánto trabaja: grosor y velocidad del flujo salen de su
      tráfico, no del estado de sus extremos.
    - Señalar un equipo dibuja su RUTA A INTERNET; si la ruta está rota, el
      tramo roto se pinta.
    - Clic o toque: la cámara se acerca al equipo y deja su ficha fija.
      Esc, "Ver toda la red" o tocar el fondo regresan.
  -->
  <div class="topo" :class="{ 'has-focus': focusId !== null, 'is-zoomed': zoomed }">
    <div
      ref="stage"
      class="topo__stage"
      @click="soltarPin"
      @keydown.esc="soltarPin(); hoverId = null"
      @mouseleave="hoverId = null; hoverLink = null"
    >
      <svg
        aria-label="Topología de la red"
        class="topo__svg"
        preserveAspectRatio="xMidYMid meet"
        role="img"
        :viewBox="`${cam.x} ${cam.y} ${cam.w} ${cam.h}`"
      >
        <defs>
          <pattern :id="`${uid}-grid`" height="24" patternUnits="userSpaceOnUse" width="24">
            <circle cx="1" cy="1" fill="rgba(243,239,230,0.13)" r="0.9" />
          </pattern>
          <radialGradient :id="`${uid}-fade`" cx="50%" cy="55%" r="62%">
            <stop offset="0" stop-color="#fff" stop-opacity="1" />
            <stop offset="1" stop-color="#fff" stop-opacity="0" />
          </radialGradient>
          <mask :id="`${uid}-mask`">
            <rect :fill="`url(#${uid}-fade)`" :height="H + 200" :width="W + 200" x="-100" y="-100" />
          </mask>
        </defs>

        <rect :fill="`url(#${uid}-grid)`" :height="H + 200" :mask="`url(#${uid}-mask)`" :width="W + 200" x="-100" y="-100" />

        <!-- ───── Enlaces ───── -->
        <g class="links">
          <g
            v-for="l in links"
            :key="l.key"
            class="link"
            :class="[`link--${l.kind}`, `link--${l.state}`, { 'is-route': ruta.links.has(l.key), 'is-near': cerca.has(l.key), 'is-dim': atenuar(l.key), 'is-hover': hoverLink === l.key }]"
            :style="{ '--d': `${l.delay}ms`, '--w': l.ancho, '--dur': `${l.dur}s` }"
          >
            <path class="link__cable" :d="l.d" :pathLength="l.state === 'down' || l.kind === 'respaldo' ? undefined : 1" />
            <!-- Flujo: cometas que viajan a la velocidad del tráfico -->
            <path
              v-if="l.state !== 'down' && !reduceMotion"
              class="link__flow"
              :class="{ 'is-up': l.subida }"
              :d="l.d"
              pathLength="100"
            />
            <!-- Zona de lectura: más ancha que el cable para no tener que atinarle -->
            <path
              class="link__hit"
              :d="l.d"
              @click.stop="pinLink(l.key, $event)"
              @mouseenter="hoverLink = l.key"
              @mouseleave="hoverLink = null"
              @mousemove="moverLectura"
            />
          </g>
        </g>

        <!-- ───── Nodos ───── -->
        <g
          v-for="n in nodes"
          :key="n.id"
          :aria-label="`${n.label}${n.device ? `, ${estadoLabel[n.device.estado]}` : ''}`"
          class="node"
          :class="[`node--${n.state}`, `node--${n.kind}`, { 'is-focus': focusId === n.id, 'is-route': ruta.nodes.has(n.id), 'is-dim': focusId !== null && !ruta.nodes.has(n.id) && !vecinos.has(n.id) }]"
          role="button"
          tabindex="0"
          :transform="`translate(${n.x} ${n.y})`"
          @blur="hoverId = null"
          @click.stop="togglePin(n.id)"
          @focus="hoverId = n.id"
          @keydown.enter.prevent="togglePin(n.id)"
          @mouseenter="hoverId = n.id"
        >
          <g class="node__inner" :style="{ '--d': `${n.delay}ms` }">
            <circle class="node__hit" r="30" />
            <circle v-if="n.state === 'down'" class="node__beacon" r="14" />
            <circle class="node__ring" r="17" />
            <!-- Anillo de carga: la CPU del equipo, como la esfera de un reloj -->
            <circle v-if="n.device && n.state !== 'down'" class="node__track" r="17" />
            <circle
              v-if="n.device && n.state !== 'down'"
              class="node__load"
              :class="`is-${cpuTone(n.device)}`"
              pathLength="100"
              r="17"
              :stroke-dasharray="`${n.device.cpu} 100`"
            />
            <circle v-if="n.kind === 'router' || n.kind === 'wan'" class="node__core" :r="n.kind === 'wan' ? 9 : 7.5" />
            <rect v-else-if="n.kind === 'switch'" class="node__core" height="12" rx="3" transform="rotate(45)" width="12" x="-6" y="-6" />
            <rect v-else class="node__core" height="15" rx="3" width="11" x="-5.5" y="-7.5" />
            <!-- Etiquetas con halo del color del panel: los cables pasan por detrás -->
            <text class="node__name" text-anchor="middle" :y="n.kind === 'wan' ? -28 : 36">{{ n.label }}</text>
            <text v-if="n.ip" class="node__ip" text-anchor="middle" y="50">{{ n.ip }}</text>
          </g>
        </g>
      </svg>

      <!-- Regresar a la vista completa -->
      <Transition name="fade">
        <button v-if="zoomed" class="topo__reset" type="button" @click.stop="soltarPin">
          <v-icon icon="mdi-arrow-collapse" size="14" />
          Ver toda la red
        </button>
      </Transition>

      <!-- ───── Ficha del equipo ───── -->
      <Transition name="card">
        <div
          v-if="focusNode && focusNode.device"
          :key="focusNode.id"
          class="card"
          :class="[cardPlacement.cls, { 'is-pinned': pinnedId === focusNode.id }]"
          :style="cardPlacement.style"
          @click.stop
        >
          <div class="card__head">
            <span class="pill" :class="`pill--${tone[focusNode.device.estado]}`">{{ estadoLabel[focusNode.device.estado] }}</span>
            <span class="eyebrow">{{ focusNode.device.tipo }}</span>
          </div>
          <div class="card__name font-display">{{ focusNode.device.nombre }}</div>
          <div class="card__ip font-mono">{{ focusNode.device.ip }} · {{ focusNode.device.ubicacion }}</div>

          <div class="card__vitals">
            <div class="card__dial">
              <svg viewBox="0 0 44 44">
                <circle class="card__dial-track" cx="22" cy="22" r="18" />
                <circle
                  v-if="focusNode.device.estado !== 'offline'"
                  class="card__dial-value"
                  :class="`is-${cpuTone(focusNode.device)}`"
                  cx="22"
                  cy="22"
                  pathLength="100"
                  r="18"
                  :stroke-dasharray="`${focusNode.device.cpu} 100`"
                />
              </svg>
              <span class="card__dial-num font-mono tabular">{{ focusNode.device.estado === 'offline' ? '—' : focusNode.device.cpu }}</span>
            </div>
            <dl class="card__facts">
              <div><dt>CPU</dt><dd class="font-mono">{{ focusNode.device.estado === 'offline' ? 'sin datos' : `${focusNode.device.cpu} %` }}</dd></div>
              <div><dt>Último ping</dt><dd class="font-mono">{{ focusNode.device.ultimoPing }}</dd></div>
              <div><dt>Disponibilidad 30 d</dt><dd class="font-mono">{{ uptime30(focusNode.device.nombre) }}</dd></div>
            </dl>
          </div>

          <div class="card__route">
            <div class="eyebrow">Ruta a Internet</div>
            <div class="card__hops">
              <template v-for="(hop, i) in ruta.saltos" :key="hop.id">
                <span class="hop" :class="{ 'is-broken': hop.roto }">{{ nombre(hop.id) }}</span>
                <v-icon v-if="i < ruta.saltos.length - 1" class="hop__arrow" :class="{ 'is-broken': hop.roto }" icon="mdi-arrow-right" size="12" />
              </template>
            </div>
            <div class="card__note" :class="{ 'is-bad': ruta.rota }">
              {{ ruta.rota ? 'Ruta interrumpida: el equipo no tiene salida.' : `${ruta.saltos.length - 1} saltos · ${ruta.latencia.toFixed(1)} ms de ida` }}
            </div>
          </div>

          <div v-if="dependientes(focusNode.id).length" class="card__deps">
            <span class="eyebrow">Dependen de él</span>
            <span class="card__deps-list">{{ dependientes(focusNode.id).join(', ') }}</span>
          </div>

          <router-link v-if="pinnedId === focusNode.id" class="card__go link-arrow" to="/dispositivos">
            Ver en el inventario <v-icon icon="mdi-arrow-right" size="14" />
          </router-link>
          <div v-else class="card__hint">{{ tactil ? 'Toca para acercarte' : 'Clic para acercarte y fijar' }}</div>
        </div>
      </Transition>

      <!-- ───── Lectura de enlace ───── -->
      <Transition name="fade">
        <div
          v-if="enlaceLeido && !focusNode"
          class="ltip"
          :style="{ left: `${lecturaPos.x}px`, top: `${lecturaPos.y}px` }"
        >
          <div class="ltip__head">
            <span class="eyebrow">{{ kindLabel[enlaceLeido.kind] }}</span>
            <span v-if="enlaceLeido.state === 'down'" class="pill pill--crit pill--plain">Caído</span>
            <span v-else-if="enlaceLeido.kind === 'respaldo'" class="pill pill--plain pill--mute">En espera</span>
          </div>
          <div class="ltip__name">{{ nombre(enlaceLeido.a) }} <span class="text-faint">↔</span> {{ nombre(enlaceLeido.b) }}</div>
          <template v-if="enlaceLeido.state !== 'down'">
            <div class="ltip__row"><span>Tráfico</span><b class="font-mono tabular">{{ enlaceLeido.mbps }} Mbps</b></div>
            <div class="ltip__bar"><i :class="`is-${utilTone(enlaceLeido.util)}`" :style="{ width: `${Math.round(enlaceLeido.util * 100)}%` }" /></div>
            <div class="ltip__row"><span>Uso</span><b class="font-mono tabular">{{ Math.round(enlaceLeido.util * 100) }} %</b></div>
            <div class="ltip__row"><span>Latencia</span><b class="font-mono tabular">{{ enlaceLeido.lat.toFixed(1) }} ms</b></div>
          </template>
          <div v-else class="ltip__down">Sin tráfico desde que {{ caido?.nombre ?? 'el equipo' }} dejó de contestar.</div>
        </div>
      </Transition>
    </div>

    <!-- ───── Pie: qué significa cada línea y cómo está la red ───── -->
    <footer class="foot">
      <div class="foot__legend">
        <span><i class="ln ln--subida" />Subida a Internet</span>
        <span><i class="ln ln--principal" />Principal</span>
        <span><i class="ln ln--respaldo" />Respaldo</span>
        <span><i class="ln ln--down" />Caído</span>
      </div>
      <div class="foot__stats">
        <div><span class="eyebrow">Enlaces</span><b class="font-display tabular">{{ resumen.activos }}<small>/ {{ links.length }} activos</small></b></div>
        <div><span class="eyebrow">Salida a Internet</span><b class="font-display tabular">{{ (resumen.mbps / 1000).toFixed(2) }}<small>Gbps</small></b></div>
        <div><span class="eyebrow">Latencia media</span><b class="font-display tabular">{{ resumen.lat.toFixed(1) }}<small>ms</small></b></div>
        <div><span class="eyebrow">Redundancia</span><b class="font-display" :class="{ 'is-ok': resumen.redundante }">{{ resumen.redundante ? 'Completa' : 'Parcial' }}</b></div>
      </div>
    </footer>
  </div>
</template>

<script lang="ts" setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref, useId, watch } from 'vue'
import { historialUptime, mulberry32 } from '@/data/history'
import type { Dispositivo } from '@/data/mock'

const props = defineProps<{
  devices: Dispositivo[]
  /** Iluminar un equipo sin mover la cámara (listas, bitácora…). */
  highlight?: string | null
  /** Acercar la cámara a un equipo y fijar su ficha ("Ver en el mapa"). */
  focus?: string | null
}>()
const emit = defineEmits<{ hover: [id: string | null] }>()

const uid = `topo${useId()?.replace(/[^\w-]/g, '') ?? ''}`
const W = 1000
const H = 470

const tone = { online: 'ok', warning: 'warn', offline: 'crit' } as const
const estadoLabel = { online: 'En línea', warning: 'Advertencia', offline: 'Caído' } as const
const cpuTone = (d: Dispositivo) => (d.cpu >= 85 ? 'crit' : d.cpu >= 70 ? 'warn' : 'ok')
const utilTone = (u: number) => (u >= 0.8 ? 'crit' : u >= 0.6 ? 'warn' : 'ok')

type Kind = 'wan' | 'router' | 'switch' | 'servidor'
type State = 'ok' | 'warn' | 'down'
type LinkKind = 'subida' | 'nucleo' | 'principal' | 'respaldo'

const kindLabel: Record<LinkKind, string> = {
  subida: 'Subida a Internet',
  nucleo: 'Enlace de núcleo',
  principal: 'Enlace principal',
  respaldo: 'Enlace de respaldo',
}

/* ───── Plano de la red ───── */
const layout: Record<string, [number, number]> = {
  'WAN': [500, 56],
  'Core-Router-01': [350, 160],
  'Core-Router-02': [650, 160],
  'Dist-Switch-01': [250, 285],
  'Dist-Switch-02': [750, 285],
  'Access-Switch-01': [130, 405],
  'Web-Server-01': [380, 405],
  'DB-Server-01': [620, 405],
  'Backup-Server': [870, 405],
}

const edges: [string, string, LinkKind][] = [
  ['WAN', 'Core-Router-01', 'subida'],
  ['WAN', 'Core-Router-02', 'subida'],
  ['Core-Router-01', 'Core-Router-02', 'nucleo'],
  ['Core-Router-01', 'Dist-Switch-01', 'principal'],
  ['Core-Router-02', 'Dist-Switch-02', 'principal'],
  ['Core-Router-01', 'Dist-Switch-02', 'respaldo'],
  ['Core-Router-02', 'Dist-Switch-01', 'respaldo'],
  ['Dist-Switch-01', 'Access-Switch-01', 'principal'],
  ['Dist-Switch-01', 'Web-Server-01', 'principal'],
  ['Dist-Switch-02', 'DB-Server-01', 'principal'],
  ['Dist-Switch-02', 'Backup-Server', 'principal'],
]

const stateOf = (d?: Dispositivo): State => (!d ? 'ok' : d.estado === 'offline' ? 'down' : d.estado === 'warning' ? 'warn' : 'ok')

// La red se arma de arriba hacia abajo: Internet, núcleo, distribución, acceso.
const tierDelay = (y: number) => Math.round(120 + ((y - 56) / 350) * 520)

const nodes = computed(() => {
  const list: { id: string, label: string, ip?: string, x: number, y: number, kind: Kind, state: State, delay: number, device?: Dispositivo }[] = [
    { id: 'WAN', label: 'Internet', x: layout.WAN![0], y: layout.WAN![1], kind: 'wan', state: 'ok', delay: tierDelay(layout.WAN![1]) },
  ]
  props.devices.forEach((d, i) => {
    const pos = layout[d.nombre] ?? [120 + (i * 110) % 760, 450]
    list.push({ id: d.nombre, label: d.nombre, ip: d.ip, x: pos[0], y: pos[1], kind: d.tipo, state: stateOf(d), delay: tierDelay(pos[1]), device: d })
  })
  return list
})

const byId = computed(() => new Map(nodes.value.map(n => [n.id, n])))
const nombre = (id: string) => (id === 'WAN' ? 'Internet' : id)
const caido = computed(() => props.devices.find(d => d.estado === 'offline'))

/* ───── Enlaces con tráfico propio ───── */
const semilla = mulberry32(2026)
const ruido = edges.map(() => semilla())

const links = computed(() =>
  edges
    .filter(([a, b]) => byId.value.has(a) && byId.value.has(b))
    .map(([a, b, kind], i) => {
      const A = byId.value.get(a)!
      const B = byId.value.get(b)!
      const state: State = A.state === 'down' || B.state === 'down' ? 'down' : 'ok'

      // Curvas: los cables bajan como cables; el núcleo se arquea entre routers.
      const my = (A.y + B.y) / 2
      const d = A.y === B.y
        ? `M${A.x} ${A.y} Q${(A.x + B.x) / 2} ${A.y - 34} ${B.x} ${B.y}`
        : `M${A.x} ${A.y} C${A.x} ${my} ${B.x} ${my} ${B.x} ${B.y}`

      // Tráfico: lo dicta la carga del equipo de abajo y el tipo de enlace.
      const abajo = A.y > B.y ? A : B
      const carga = (abajo.device?.cpu ?? 45) / 100
      let util = kind === 'subida'
        ? 0.42 + carga * 0.35 + ruido[i]! * 0.1
        : kind === 'nucleo'
          ? 0.3 + ruido[i]! * 0.15
          : kind === 'respaldo'
            ? 0.03 + ruido[i]! * 0.04
            : 0.12 + carga * 0.7 + ruido[i]! * 0.08
      if (state === 'down') util = 0
      util = Math.min(0.97, util)

      const mbps = Math.round(util * 1000)
      const lat = kind === 'subida' ? 8 + ruido[i]! * 6 : 0.3 + ruido[i]! * 1.4
      const ancho = state === 'down' ? 1.2 : kind === 'respaldo' ? 1 : +(1.1 + util * 2.6).toFixed(2)
      // Más tráfico, flujo más rápido. Respaldo: apenas un goteo.
      const dur = kind === 'respaldo' ? 9 : +(4.2 - util * 3).toFixed(2)
      // En las subidas el flujo dominante va hacia Internet; en el resto, hacia abajo.
      const subida = kind === 'subida'

      return { key: `${i}`, a, b, kind, d, state, util, mbps, lat, ancho, dur, subida, delay: tierDelay(Math.min(A.y, B.y)) + 120 }
    }),
)

const linkPor = computed(() => new Map(links.value.map(l => [l.key, l])))

/* ───── Ruta a Internet (Dijkstra con preferencia por enlaces principales) ───── */
const peso: Record<LinkKind, number> = { subida: 1, nucleo: 2, principal: 1, respaldo: 3 }

interface Ruta { links: Set<string>, nodes: Set<string>, saltos: { id: string, roto: boolean }[], rota: boolean, latencia: number }

function rutaDesde (origen: string): Ruta {
  const dist = new Map<string, number>([[origen, 0]])
  const prev = new Map<string, { nodo: string, link: string }>()
  const visitados = new Set<string>()

  for (;;) {
    let u: string | null = null
    let best = Infinity
    for (const [k, v] of dist) {
      if (!visitados.has(k) && v < best) {
        best = v
        u = k
      }
    }
    if (u === null || u === 'WAN') break
    visitados.add(u)
    for (const l of links.value) {
      if (l.a !== u && l.b !== u) continue
      const v = l.a === u ? l.b : l.a
      // Un equipo caído no reenvía nada (salvo el origen: así se ve dónde se rompe).
      if (byId.value.get(v)?.state === 'down' && v !== origen) continue
      // Un enlace caído cuesta mucho: solo se usa si no hay otro camino.
      const costo = best + peso[l.kind] + (l.state === 'down' ? 100 : 0)
      if (costo < (dist.get(v) ?? Infinity)) {
        dist.set(v, costo)
        prev.set(v, { nodo: u, link: l.key })
      }
    }
  }

  if (!prev.has('WAN')) {
    return { links: new Set(), nodes: new Set([origen]), saltos: [{ id: origen, roto: true }], rota: true, latencia: 0 }
  }

  const usados = new Set<string>()
  const orden: string[] = ['WAN']
  const rotos = new Set<string>()
  let latencia = 0
  let cur = 'WAN'
  while (cur !== origen) {
    const p = prev.get(cur)!
    const l = linkPor.value.get(p.link)!
    usados.add(p.link)
    latencia += l.lat
    if (l.state === 'down') {
      rotos.add(p.nodo)
      rotos.add(cur)
    }
    cur = p.nodo
    orden.unshift(cur)
  }

  // `orden` ya va del equipo hacia Internet: así se lee la ruta.
  return {
    links: usados,
    nodes: new Set(orden),
    saltos: orden.map(id => ({ id, roto: rotos.has(id) && id === origen })),
    rota: rotos.size > 0,
    latencia,
  }
}

/* ───── Foco ───── */
const hoverId = ref<string | null>(null)
const pinnedId = ref<string | null>(null)
const hoverLink = ref<string | null>(null)
const focusId = computed(() => hoverId.value ?? pinnedId.value ?? props.highlight ?? null)
const focusNode = computed(() => (focusId.value ? byId.value.get(focusId.value) : undefined))

watch(hoverId, id => emit('hover', id))

const vacia: Ruta = { links: new Set(), nodes: new Set(), saltos: [], rota: false, latencia: 0 }
const ruta = computed<Ruta>(() => (focusId.value && focusId.value !== 'WAN' ? rutaDesde(focusId.value) : vacia))

const vecinos = computed(() => {
  const s = new Set<string>()
  if (!focusId.value) return s
  for (const l of links.value) {
    if (l.a === focusId.value) s.add(l.b)
    if (l.b === focusId.value) s.add(l.a)
  }
  return s
})

const cerca = computed(() => {
  const s = new Set<string>()
  if (!focusId.value) return s
  for (const l of links.value) {
    if ((l.a === focusId.value || l.b === focusId.value) && !ruta.value.links.has(l.key)) s.add(l.key)
  }
  return s
})

const atenuar = (key: string) =>
  (focusId.value !== null && !ruta.value.links.has(key) && !cerca.value.has(key))
  || (hoverLink.value !== null && focusId.value === null && hoverLink.value !== key)

/** Equipos que cuelgan de este por enlaces principales (se quedarían sin salida). */
function dependientes (id: string) {
  const y0 = byId.value.get(id)?.y ?? 0
  return links.value
    .filter(l => l.kind === 'principal' && (l.a === id || l.b === id))
    .map(l => (l.a === id ? l.b : l.a))
    .filter(v => (byId.value.get(v)?.y ?? 0) > y0)
}

const uptimes = new Map(historialUptime(30).map(f => [f.dispositivo.nombre, f.promedio]))
const uptime30 = (n: string) => `${(uptimes.get(n) ?? 100).toFixed(2)} %`

/* ───── Cámara: acercarse con resorte ───── */
const cam = reactive({ x: 0, y: 0, w: W, h: H })
const objetivo = { x: 0, y: 0, w: W, h: H }
const zoomed = ref(false)
const reduceMotion = ref(false)
let rafCam = 0
let tCam = 0

function moverCamara () {
  if (reduceMotion.value) {
    Object.assign(cam, objetivo)
    return
  }
  if (!rafCam) {
    tCam = 0
    rafCam = requestAnimationFrame(pasoCamara)
  }
}

function pasoCamara (t: number) {
  const dt = tCam ? Math.min(64, t - tCam) : 16
  tCam = t
  // Seguimiento exponencial: arranque decidido, llegada suave, sin rebote.
  const k = 1 - Math.exp(-dt / 120)
  let quieto = true
  for (const p of ['x', 'y', 'w', 'h'] as const) {
    cam[p] += (objetivo[p] - cam[p]) * k
    if (Math.abs(objetivo[p] - cam[p]) > 0.15) quieto = false
  }
  if (quieto) {
    Object.assign(cam, objetivo)
    rafCam = 0
    return
  }
  rafCam = requestAnimationFrame(pasoCamara)
}

function acercarA (id: string) {
  const n = byId.value.get(id)
  if (!n) return
  const z = 1.65
  const w = W / z
  const h = H / z
  objetivo.w = w
  objetivo.h = h
  objetivo.x = Math.min(W - w, Math.max(0, n.x - w / 2))
  objetivo.y = Math.min(H - h, Math.max(0, n.y - h * 0.46))
  zoomed.value = true
  moverCamara()
}

function alejar () {
  Object.assign(objetivo, { x: 0, y: 0, w: W, h: H })
  zoomed.value = false
  moverCamara()
}

function togglePin (id: string) {
  if (pinnedId.value === id) {
    soltarPin()
    return
  }
  pinnedId.value = id
  if (id !== 'WAN') acercarA(id)
}

function soltarPin () {
  pinnedId.value = null
  hoverLink.value = null
  alejar()
}

watch(() => props.focus, id => {
  if (id) {
    pinnedId.value = id
    acercarA(id)
  }
})

/* ───── Ficha: se coloca junto al nodo, en coordenadas de la cámara ───── */
const toPct = (x: number, y: number) => ({ px: ((x - cam.x) / cam.w) * 100, py: ((y - cam.y) / cam.h) * 100 })

const cardPlacement = computed(() => {
  const n = focusNode.value
  if (!n) return { cls: '', style: {} }
  const { px, py } = toPct(n.x, n.y)
  return {
    cls: [px > 58 ? 'is-left' : 'is-right', py < 42 ? 'is-below' : 'is-above'].join(' '),
    style: { left: `${px}%`, top: `${py}%` },
  }
})

/* ───── Lectura de enlaces ───── */
const stage = ref<HTMLElement>()
const lecturaPos = reactive({ x: 0, y: 0 })
const enlaceLeido = computed(() => (hoverLink.value ? linkPor.value.get(hoverLink.value) : undefined))

function moverLectura (e: MouseEvent) {
  const r = stage.value!.getBoundingClientRect()
  lecturaPos.x = Math.min(r.width - 220, Math.max(8, e.clientX - r.left + 14))
  lecturaPos.y = Math.max(8, e.clientY - r.top - 20)
}

function pinLink (key: string, e: MouseEvent) {
  hoverLink.value = hoverLink.value === key ? null : key
  moverLectura(e)
}

/* ───── Resumen ───── */
const resumen = computed(() => {
  const vivos = links.value.filter(l => l.state !== 'down')
  const subidas = vivos.filter(l => l.kind === 'subida')
  const respaldos = vivos.filter(l => l.kind === 'respaldo')
  return {
    activos: vivos.length,
    mbps: subidas.reduce((s, l) => s + l.mbps, 0),
    lat: vivos.reduce((s, l) => s + l.lat, 0) / Math.max(1, vivos.length),
    redundante: subidas.length >= 2 && respaldos.length >= 2,
  }
})

const tactil = ref(false)
onMounted(() => {
  reduceMotion.value = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    || document.documentElement.classList.contains('reduce-motion')
  tactil.value = window.matchMedia('(hover: none)').matches
})

onBeforeUnmount(() => cancelAnimationFrame(rafCam))
</script>

<style scoped>
.topo {
  position: relative;
  width: 100%;
  user-select: none;
}

.topo__stage {
  position: relative;
  outline: none;
}

.topo__svg {
  display: block;
  width: 100%;
  height: auto;
  overflow: hidden;
}

/* ───── Enlaces ───── */
.link {
  transition: opacity 0.4s var(--ease-out);
}

.link__cable {
  fill: none;
  stroke: rgba(243, 239, 230, 0.22);
  stroke-width: var(--w, 1.2);
  stroke-linecap: round;
  transition: stroke 0.4s var(--ease-out), stroke-width 0.4s var(--ease-out);
}

.link--subida .link__cable { stroke: rgba(158, 182, 255, 0.32); }
.link--nucleo .link__cable { stroke: rgba(243, 239, 230, 0.28); }

/* Respaldo: línea fina punteada. Existe, pero hoy casi no carga tráfico. */
.link--respaldo .link__cable {
  stroke: rgba(243, 239, 230, 0.17);
  stroke-dasharray: 2 6;
}

.link--down .link__cable {
  stroke: rgba(255, 93, 115, 0.6);
  stroke-dasharray: 3 6;
}

.link.is-route .link__cable {
  stroke: rgba(158, 182, 255, 0.85);
  stroke-width: calc(var(--w, 1.2) + 0.8);
}

.link--down.is-route .link__cable {
  stroke: var(--crit);
  stroke-width: 2;
}

.link.is-near .link__cable {
  stroke: rgba(243, 239, 230, 0.38);
}

.link.is-hover .link__cable {
  stroke: rgba(243, 239, 230, 0.6);
}

.link.is-dim {
  opacity: 0.18;
}

/* Flujo: cometas de 1.6 unidades cada 25; viajan a la velocidad del tráfico. */
.link__flow {
  fill: none;
  stroke: #c3d2ff;
  stroke-width: calc(var(--w, 1.2) + 0.6);
  stroke-linecap: round;
  stroke-dasharray: 1.6 23.4;
  opacity: 0.85;
  animation:
    link-fade 0.6s ease calc(var(--d) + 900ms) both,
    flujo var(--dur, 3s) linear infinite;
}

.link__flow.is-up {
  animation:
    link-fade 0.6s ease calc(var(--d) + 900ms) both,
    flujo var(--dur, 3s) linear infinite reverse;
}

.link--respaldo .link__flow {
  stroke: rgba(243, 239, 230, 0.45);
  stroke-width: 1.5;
  stroke-dasharray: 0.8 49.2;
}

@keyframes flujo {
  from { stroke-dashoffset: 0; }
  to { stroke-dashoffset: -25; }
}

.link__hit {
  fill: none;
  stroke: transparent;
  stroke-width: 16;
  cursor: help;
  pointer-events: stroke;
}

/* ───── Nodos ───── */
.node {
  cursor: pointer;
  outline: none;
  transition: opacity 0.4s var(--ease-out);
}

.node.is-dim {
  opacity: 0.3;
}

.node__hit {
  fill: transparent;
}

.node__ring {
  fill: var(--panel);
  stroke: rgba(243, 239, 230, 0.18);
  stroke-width: 1;
  transform-box: fill-box;
  transform-origin: center;
  transition: transform 0.5s var(--ease-spring), stroke 0.3s, fill 0.3s;
}

.node__track {
  fill: none;
  stroke: rgba(243, 239, 230, 0.07);
  stroke-width: 2.5;
}

.node__load {
  fill: none;
  stroke-width: 2.5;
  stroke-linecap: round;
  stroke: var(--ok);
  transform: rotate(-90deg);
  transition:
    stroke-dasharray 1.1s var(--ease-out),
    stroke 0.5s;
}

.node__load.is-warn { stroke: var(--warn); }
.node__load.is-crit { stroke: var(--crit); }

.node__core {
  fill: var(--ok);
  transform-box: fill-box;
  transform-origin: center;
  transition: transform 0.5s var(--ease-spring), fill 0.6s;
}

.node--wan .node__core {
  fill: none;
  stroke: var(--fg-2);
  stroke-width: 1.6;
}

.node--wan .node__ring {
  stroke-dasharray: 2 3;
}

.node--warn .node__core { fill: var(--warn); }
.node--down .node__core { fill: var(--crit); }
.node--down .node__ring { stroke: rgba(255, 93, 115, 0.55); }

.node:hover .node__ring,
.node.is-focus .node__ring,
.node:focus-visible .node__ring {
  stroke: rgba(158, 182, 255, 0.8);
  fill: #1c1f28;
  transform: scale(1.12);
}

.node--down.is-focus .node__ring {
  stroke: var(--crit);
  fill: #2a1318;
}

.node.is-focus .node__core {
  transform: scale(1.15);
}

.node__beacon {
  fill: none;
  stroke: var(--crit);
  stroke-width: 1.2;
  transform-box: fill-box;
  transform-origin: center;
  animation: beacon 2.4s var(--ease-out) infinite;
}

@keyframes beacon {
  from { transform: scale(1); opacity: 0.8; }
  to { transform: scale(2.6); opacity: 0; }
}

/* Halo del color del panel detrás del texto: los cables pasan por debajo. */
.node__name,
.node__ip {
  paint-order: stroke;
  stroke: var(--panel);
  stroke-width: 5px;
  stroke-linejoin: round;
}

.node__name {
  font: 550 12.5px var(--font-body);
  letter-spacing: -0.01em;
  fill: var(--fg-2);
  transition: fill 0.3s;
}

.node.is-focus .node__name,
.node.is-route .node__name {
  fill: var(--fg-1);
}

.node--down .node__name {
  fill: #ff9aa9;
}

.node__ip {
  font: 400 10.5px var(--font-mono);
  fill: var(--fg-4);
}

/* ───── Se forma al aparecer ───── */
.link:not(.link--down):not(.link--respaldo) .link__cable {
  stroke-dasharray: 1;
  stroke-dashoffset: 1;
  animation: link-draw 1.1s var(--ease-out) var(--d) forwards;
}

.link--down .link__cable,
.link--respaldo .link__cable {
  animation: link-fade 0.8s var(--ease-out) var(--d) both;
}

@keyframes link-draw {
  to { stroke-dashoffset: 0; }
}

@keyframes link-fade {
  from { opacity: 0; }
}

.node__inner {
  animation: node-in 0.8s cubic-bezier(0.34, 1.3, 0.64, 1) var(--d) both;
}

@keyframes node-in {
  from {
    opacity: 0;
    transform: scale(0.4);
  }
}

/* ───── Volver ───── */
/* Abajo a la izquierda: lejos de la ficha, que se abre junto al equipo. */
.topo__reset {
  position: absolute;
  bottom: 8px;
  left: 6px;
  z-index: 4;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 36px;
  padding: 0 12px;
  border-radius: var(--radius);
  font-size: 12.5px;
  font-weight: 550;
  color: var(--fg-1);
  background: rgba(28, 31, 40, 0.9);
  backdrop-filter: blur(12px);
  box-shadow: inset 0 0 0 1px var(--line-strong), 0 10px 24px -10px rgba(0, 0, 0, 0.8);
  transition: background-color 0.2s, transform 0.4s var(--ease-spring);
}

.topo__reset:hover {
  background: rgba(38, 42, 53, 0.95);
}

.topo__reset:active {
  transform: scale(0.96);
}

/* ───── Ficha ───── */
.card {
  position: absolute;
  z-index: 3;
  width: 272px;
  padding: 14px 16px 12px;
  border-radius: var(--radius);
  background: rgba(28, 31, 40, 0.94);
  backdrop-filter: blur(18px) saturate(1.4);
  border: 1px solid var(--line-strong);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.05),
    0 26px 52px -18px rgba(0, 0, 0, 0.9);
  pointer-events: none;
  --dx: 34px;
  --dy: 0px;
  transform: translate(var(--dx), var(--dy));
}

.card.is-pinned {
  pointer-events: auto;
}

.card.is-right { --dx: 34px; }
.card.is-left { --dx: calc(-100% - 34px); }
.card.is-below { --dy: -24px; }
.card.is-above { --dy: calc(-100% + 24px); }

.card-enter-active {
  transition: opacity 0.3s var(--ease-out), transform 0.45s var(--ease-out), filter 0.3s;
}

.card-leave-active {
  transition: opacity 0.16s, filter 0.16s;
}

.card-enter-from {
  opacity: 0;
  filter: blur(6px);
  transform: translate(var(--dx), calc(var(--dy) + 6px)) scale(0.97);
}

.card-leave-to {
  opacity: 0;
  filter: blur(4px);
}

.card__head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.card__name {
  font-size: 19px;
  font-weight: 600;
  letter-spacing: -0.035em;
  color: var(--fg-1);
}

.card__ip {
  font-size: 11.5px;
  color: var(--fg-3);
  margin: 2px 0 12px;
}

.card__vitals {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 10px 0;
  border-top: 1px solid var(--line);
}

.card__dial {
  position: relative;
  width: 46px;
  height: 46px;
  flex: none;
}

.card__dial svg {
  width: 100%;
  height: 100%;
}

.card__dial-track {
  fill: none;
  stroke: rgba(243, 239, 230, 0.08);
  stroke-width: 3;
}

.card__dial-value {
  fill: none;
  stroke-width: 3;
  stroke-linecap: round;
  stroke: var(--ok);
  transform: rotate(-90deg);
  transform-origin: 22px 22px;
  transition: stroke-dasharray 1s var(--ease-out);
}

.card__dial-value.is-warn { stroke: var(--warn); }
.card__dial-value.is-crit { stroke: var(--crit); }

.card__dial-num {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  font-size: 12px;
  color: var(--fg-1);
}

.card__facts {
  flex: 1;
  margin: 0;
}

.card__facts div {
  display: flex;
  justify-content: space-between;
  height: 20px;
  align-items: center;
  font-size: 11.5px;
}

.card__facts dt {
  color: var(--fg-3);
}

.card__facts dd {
  margin: 0;
  color: var(--fg-1);
  font-size: 11px;
}

.card__route {
  padding: 10px 0;
  border-top: 1px solid var(--line);
}

.card__hops {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  margin: 8px 0 6px;
}

.hop {
  padding: 2px 6px;
  border-radius: 3px;
  font: 500 10.5px / 1.4 var(--font-mono);
  color: var(--info);
  background: var(--info-soft);
}

.hop.is-broken {
  color: var(--crit);
  background: var(--crit-soft);
}

.hop__arrow {
  color: var(--fg-4);
}

.hop__arrow.is-broken {
  color: var(--crit);
}

.card__note {
  font-size: 11.5px;
  color: var(--fg-3);
}

.card__note.is-bad {
  color: var(--crit);
}

.card__deps {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 0 2px;
  border-top: 1px solid var(--line);
}

.card__deps-list {
  font-size: 12px;
  color: var(--fg-2);
}

.card__go {
  margin-top: 8px;
}

.card__hint {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--line);
  font-size: 11px;
  color: var(--fg-4);
}

/* ───── Lectura de enlace ───── */
.ltip {
  position: absolute;
  z-index: 3;
  width: 208px;
  padding: 11px 13px 10px;
  border-radius: var(--radius);
  background: rgba(28, 31, 40, 0.95);
  backdrop-filter: blur(16px);
  border: 1px solid var(--line-strong);
  box-shadow: 0 20px 40px -14px rgba(0, 0, 0, 0.9);
  pointer-events: none;
  transform: translateY(-100%);
}

.ltip__head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.ltip__name {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--fg-1);
  margin: 6px 0 8px;
}

.ltip__row {
  display: flex;
  justify-content: space-between;
  height: 20px;
  align-items: center;
  font-size: 11.5px;
  color: var(--fg-3);
}

.ltip__row b {
  font-weight: 500;
  color: var(--fg-1);
}

.ltip__bar {
  height: 3px;
  margin: 2px 0 4px;
  border-radius: 2px;
  background: rgba(255, 255, 255, 0.07);
  overflow: hidden;
}

.ltip__bar i {
  display: block;
  height: 100%;
  background: var(--info);
  transition: width 0.5s var(--ease-out);
}

.ltip__bar i.is-warn { background: var(--warn); }
.ltip__bar i.is-crit { background: var(--crit); }

.ltip__down {
  font-size: 11.5px;
  color: var(--crit);
  line-height: 1.4;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s var(--ease-out), filter 0.2s;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
  filter: blur(3px);
}

/* ───── Pie ───── */
.foot {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px 24px;
  margin-top: 10px;
  padding-top: 14px;
  border-top: 1px solid var(--line);
}

.foot__legend {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 16px;
  font-size: 11.5px;
  color: var(--fg-3);
}

.foot__legend span {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}

.ln {
  display: inline-block;
  width: 18px;
  height: 0;
  border-top: 2px solid;
}

.ln--subida { border-color: rgba(158, 182, 255, 0.7); }
.ln--principal { border-color: rgba(243, 239, 230, 0.45); }
.ln--respaldo { border-top: 2px dotted rgba(243, 239, 230, 0.4); }
.ln--down { border-top: 2px dashed rgba(255, 93, 115, 0.8); }

.foot__stats {
  display: flex;
  gap: 24px;
}

.foot__stats > div {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.foot__stats b {
  font-size: 18px;
  font-weight: 600;
  letter-spacing: -0.04em;
  color: var(--fg-1);
  line-height: 1;
}

.foot__stats b small {
  font-family: var(--font-body);
  font-size: 10.5px;
  font-weight: 500;
  letter-spacing: 0;
  color: var(--fg-3);
  margin-left: 3px;
}

.foot__stats b.is-ok {
  color: var(--ok);
}

/* ───── Móvil ───── */
@media (max-width: 700px) {
  .node__ip {
    display: none;
  }

  .node__name {
    font-size: 21px;
    stroke-width: 7px;
  }

  .is-zoomed .node__name {
    font-size: 19px;
  }

  .is-zoomed .node__ip {
    display: block;
    font-size: 14px;
    transform: translateY(6px);
  }

  /* En el teléfono la ficha va debajo del mapa: el botón sube a la esquina del mapa. */
  .topo__reset {
    top: 4px;
    right: 4px;
    bottom: auto;
    left: auto;
  }

  /* La ficha deja de flotar: se acomoda debajo del mapa, a todo lo ancho. */
  .card {
    position: relative;
    left: auto !important;
    top: auto !important;
    width: 100%;
    margin-top: 10px;
    transform: none;
    --dx: 0px !important;
    --dy: 0px !important;
  }

  .ltip {
    display: none;
  }

  .foot__stats {
    width: 100%;
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 14px;
  }

  .link__hit {
    pointer-events: none;
  }
}

@media (prefers-reduced-motion: reduce) {
  .link__cable {
    stroke-dashoffset: 0 !important;
  }
}
</style>

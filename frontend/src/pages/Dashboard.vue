<template>
  <AppFrame>
    <!-- ───────── Titular: el estado de la red dicho como lo diría una persona ───────── -->
    <header class="hero-head rise">
      <div>
        <div class="eyebrow mb-3">
          <span :key="lastPoll" class="poll-dot" />
          01 · {{ saludo }} · {{ fechaHoy }} · actualizado hace <span class="tabular">{{ secondsSincePoll }}</span> s
        </div>
        <h1 class="headline">
          <!-- El titular se escribe palabra por palabra: nada aparece porque sí. -->
          <span class="headline__main" :aria-label="titular.main">
            <span v-for="(w, i) in titular.main.split(' ')" :key="`m${i}${w}`" aria-hidden="true" class="w" :style="{ '--i': i }">{{ w }}</span>
          </span>
          <span class="headline__aside font-serif" :aria-label="titular.aside">
            <span v-for="(w, i) in titular.aside.split(' ')" :key="`a${i}${w}`" aria-hidden="true" class="w" :style="{ '--i': i + 3 }">{{ w }}</span>
          </span>
        </h1>
      </div>
      <SegmentedControl v-model="periodo" :options="periodos" />
    </header>

    <!-- ───────── 02 · Pulso de tráfico ───────── -->
    <PulseStrip class="rise" style="--i: 1" />

    <!-- ───────── 03 · Escena principal: topología + signos vitales ───────── -->
    <section id="topologia" ref="stageRef" class="stage rise" style="--i: 2">
      <div class="stage__map lit">
        <div class="stage__map-head">
          <div>
            <div class="eyebrow mb-2">03 · Topología</div>
            <div class="panel-title">Así está conectada tu red</div>
            <div class="text-muted text-caption">
              <span class="hint-mouse">Señala un equipo para ver su ruta a Internet; clic para acercarte.</span>
              <span class="hint-touch">Toca un equipo para acercarte y ver su ruta.</span>
            </div>
          </div>
          <div class="legend">
            <span><i class="lg lg--router" />Router</span>
            <span><i class="lg lg--switch" />Switch</span>
            <span><i class="lg lg--server" />Servidor</span>
          </div>
        </div>
        <NetworkTopology :devices="devices" :focus="located" :highlight="linked" @hover="onMapHover" />
      </div>

      <aside class="vitals">
        <div class="vital vital--hero lit">
          <div class="eyebrow">Disponibilidad · {{ periodoLabel }}</div>
          <div class="vital__big font-display tabular">
            <RollingNumber :decimals="1" :value="dispActual" /><span class="vital__unit">%</span>
          </div>
          <div class="cells" :aria-label="`${enLinea} de ${totalDispositivos} equipos en línea`">
            <span
              v-for="(d, i) in dispositivosOrdenados"
              :key="d.id"
              class="cell"
              :class="[`cell--${tone[d.estado]}`, { 'is-linked': linked === d.nombre, 'is-dim': linked && linked !== d.nombre }]"
              :style="{ '--i': i }"
              :title="`${d.nombre} · ${estadoLabel[d.estado]}`"
              @mouseenter="linked = d.nombre"
              @mouseleave="linked = null"
            />
          </div>
          <div class="cells-legend">
            <span><i class="dot dot--ok" />{{ enLinea }} en línea</span>
            <span><i class="dot dot--warn" />{{ advertencias }} al límite</span>
            <span><i class="dot dot--crit" />{{ caidos }} caído</span>
          </div>
        </div>

        <div class="vital-grid">
          <router-link class="vital vital--link lit" to="/alertas">
            <div class="eyebrow">Alertas activas</div>
            <div class="vital__mid font-display tabular" :class="{ 'is-crit': alertasActivas > 0 }"><RollingNumber :value="alertasActivas" /></div>
            <div class="vital__note">{{ alertasCriticas }} críticas</div>
          </router-link>
          <router-link class="vital vital--link lit" to="/dispositivos">
            <div class="eyebrow">CPU promedio</div>
            <div class="vital__mid font-display tabular"><RollingNumber :decimals="1" :value="cpuPromedio" /><small>%</small></div>
            <div class="vital__note">pico {{ cpuPico }}% en {{ cpuPicoEquipo }}</div>
          </router-link>
        </div>
      </aside>
    </section>

    <!-- ───────── 04 · Incidente en curso + 05 · Bitácora ───────── -->
    <section class="ops">
      <IncidentSpotlight class="rise" style="--i: 3" @hover="linked = $event" @locate="locate" />
      <LiveLog class="rise" :devices="devices" style="--i: 4" @hover="linked = $event" />
    </section>

    <!-- ───────── 06 · Tendencias ───────── -->
    <div class="section-label eyebrow">06 · Tendencias</div>
    <section class="trends">
      <TrendChart
        class="rise"
        color="#3DCF8E"
        eyebrow="Disponibilidad"
        :labels="etiquetas[periodo]"
        :periodo-label="periodoLabel"
        :referencia="{ valor: 90, etiqueta: 'Objetivo', resumen: 'Bajo el objetivo' }"
        style="--i: 2"
        titulo="Disponibilidad general"
        :values="datasetDisponibilidad[periodo]"
      />
      <TrendChart
        class="rise"
        color="#9EB6FF"
        eyebrow="Carga"
        :labels="etiquetas[periodo]"
        :mejor-alto="false"
        :periodo-label="periodoLabel"
        :referencia="{ valor: 80, etiqueta: 'Umbral', resumen: 'Sobre el umbral' }"
        style="--i: 3"
        titulo="CPU promedio de la red"
        :values="cpuSerie"
      />
    </section>

    <!-- ───────── 07 · Disponibilidad de 30 días ───────── -->
    <UptimeMatrix class="rise" style="--i: 5" @hover="linked = $event" />

    <!-- ───────── 08 · Lo que pide atención + inventario rápido ───────── -->
    <div class="section-label eyebrow">08 · Atención e inventario</div>
    <section class="lists">
      <v-card class="list-card rise" style="--i: 4">
        <div class="panel-head">
          <div>
            <div class="panel-title">Pide tu atención</div>
            <div class="text-muted text-caption">Alertas abiertas, de la más grave a la menos.</div>
          </div>
          <router-link class="link-arrow" to="/alertas">Ver todas <v-icon icon="mdi-arrow-right" size="14" /></router-link>
        </div>

        <router-link
          v-for="a in alertasAbiertas"
          :key="a.id"
          class="row"
          :class="{ 'is-linked': linked === a.dispositivo }"
          to="/alertas"
          @mouseenter="linked = a.dispositivo"
          @mouseleave="linked = null"
        >
          <span class="row__sev" :class="`row__sev--${sevTone[a.severidad]}`" />
          <div class="row__body">
            <div class="row__title">
              <span>{{ a.dispositivo }}</span>
              <span class="pill pill--plain" :class="`pill--${sevTone[a.severidad]}`">{{ a.tipo }}</span>
            </div>
            <div class="row__desc">{{ a.descripcion }}</div>
          </div>
          <div class="row__time font-mono">{{ hace(a.inicio) }}</div>
          <v-icon class="row__go" icon="mdi-arrow-right" size="16" />
        </router-link>

        <div v-if="!alertasAbiertas.length" class="empty">
          <span class="font-serif">Nada pendiente.</span>
          <span class="text-muted">Disfruta el silencio.</span>
        </div>
      </v-card>

      <v-card class="list-card rise" style="--i: 5">
        <div class="panel-head">
          <div>
            <div class="panel-title">Equipos</div>
            <div class="text-muted text-caption">Ordenados por carga de CPU.</div>
          </div>
          <router-link class="link-arrow" to="/dispositivos">Inventario <v-icon icon="mdi-arrow-right" size="14" /></router-link>
        </div>

        <TransitionGroup class="dev-list" name="dev" tag="div">
          <div
            v-for="d in dispositivosPorCarga"
            :key="d.id"
            class="dev"
            :class="{ 'is-linked': linked === d.nombre }"
            @mouseenter="linked = d.nombre"
            @mouseleave="linked = null"
          >
          <span class="dot" :class="`dot--${tone[d.estado]}`" />
          <div class="dev__name">
            <div>{{ d.nombre }}</div>
            <div class="font-mono text-faint">{{ d.ip }}</div>
          </div>
          <div class="dev__load">
            <div class="meter">
              <span :class="`meter--${d.estado === 'offline' ? 'none' : d.cpu >= 85 ? 'crit' : d.cpu >= 70 ? 'warn' : 'ok'}`" :style="{ width: `${d.estado === 'offline' ? 0 : d.cpu}%` }" />
            </div>
            <span class="font-mono tabular dev__pct">
              <template v-if="d.estado === 'offline'">—</template>
              <template v-else><RollingNumber :value="d.cpu" />%</template>
            </span>
          </div>
          </div>
        </TransitionGroup>
      </v-card>
    </section>

    <!-- Firma -->
    <footer class="signature">
      <PulseMark :size="22" />
      <span class="signature__name">Monitor de Red</span>
      <span class="signature__sep" />
      <span class="font-serif signature__line">Hecho con calma y criterio.</span>
      <v-spacer />
      <span class="font-mono text-faint">v1.0 · Fase 1 · sondeo cada 4 s</span>
    </footer>
  </AppFrame>
</template>

<script lang="ts" setup>
import { computed, nextTick, onMounted, ref } from 'vue'
  import { useRoute } from 'vue-router'
import AppFrame from '@/components/AppFrame.vue'
import IncidentSpotlight from '@/components/dashboard/IncidentSpotlight.vue'
import LiveLog from '@/components/dashboard/LiveLog.vue'
import PulseStrip from '@/components/dashboard/PulseStrip.vue'
import TrendChart from '@/components/dashboard/TrendChart.vue'
import UptimeMatrix from '@/components/dashboard/UptimeMatrix.vue'
import NetworkTopology from '@/components/NetworkTopology.vue'
import PulseMark from '@/components/PulseMark.vue'
import SegmentedControl from '@/components/SegmentedControl.vue'
import RollingNumber from '@/components/RollingNumber.vue'
import { useLiveNetwork } from '@/composables/useLiveNetwork'
import { scrollToElement } from '@/composables/useSmoothScroll'
import { alertas } from '@/data/mock'


type Periodo = 'dia' | 'semana' | 'mes'
const periodo = ref<Periodo>('dia')
const periodos: { label: string, value: Periodo }[] = [
  { label: 'Día', value: 'dia' },
  { label: 'Semana', value: 'semana' },
  { label: 'Mes', value: 'mes' },
]
const periodoLabel = computed(() => ({ dia: 'Últimas 24 horas', semana: 'Últimos 7 días', mes: 'Últimos 30 días' })[periodo.value])

const { devices, lastPoll, secondsSincePoll, cpuPromedio } = useLiveNetwork()
const dispositivos = devices

/* Hover enlazado: lo que señalas en una lista se ilumina en el mapa, y al revés. */
const linked = ref<string | null>(null)

/* "Ver en el mapa": baja a la topología y deja fijo el equipo del incidente. */
const located = ref<string | null>(null)
const stageRef = ref<HTMLElement>()
  const route = useRoute()

  onMounted(() => {
    if (route.hash === '#topologia' && stageRef.value) {
      scrollToElement(stageRef.value)
    }
  })
function locate (nombre: string) {
  // Se reinicia para que "Ver en el mapa" funcione aunque sea el mismo equipo.
  located.value = null
  nextTick(() => (located.value = nombre))
  if (stageRef.value) scrollToElement(stageRef.value)
}

function onMapHover (id: string | null) {
  linked.value = id
}

/* Bienvenida: la hora del día y la fecha, dichas como persona. */
const hora = new Date().getHours()
const saludo = hora < 12 ? 'Buenos días' : hora < 19 ? 'Buenas tardes' : 'Buenas noches'
const fechaHoy = new Date().toLocaleDateString('es-MX', { weekday: 'long', day: 'numeric', month: 'long' })

const tone = { online: 'ok', warning: 'warn', offline: 'crit' } as const
const sevTone = { critica: 'crit', advertencia: 'warn', info: 'info' } as const
const estadoLabel = { online: 'En línea', warning: 'Advertencia', offline: 'Caído' } as const

/* Métricas */
const totalDispositivos = computed(() => dispositivos.length)
const enLinea = computed(() => dispositivos.filter(d => d.estado === 'online').length)
const advertencias = computed(() => dispositivos.filter(d => d.estado === 'warning').length)
const caidos = computed(() => dispositivos.filter(d => d.estado === 'offline').length)
const alertasActivas = computed(() => alertas.filter(a => a.estado === 'abierta').length)
const alertasCriticas = computed(() => alertas.filter(a => a.estado === 'abierta' && a.severidad === 'critica').length)

const orden = { offline: 0, warning: 1, online: 2 } as const
const dispositivosOrdenados = computed(() => [...dispositivos].sort((a, b) => orden[b.estado] - orden[a.estado]))
const dispositivosPorCarga = computed(() => [...dispositivos].sort((a, b) => {
  if (a.estado === 'offline') return -1
  if (b.estado === 'offline') return 1
  return b.cpu - a.cpu
}))

const pico = computed(() => dispositivos.filter(d => d.estado !== 'offline').reduce((m, d) => (d.cpu > m.cpu ? d : m)))
const cpuPico = computed(() => pico.value.cpu)
const cpuPicoEquipo = computed(() => pico.value.nombre)

const sevOrden = { critica: 0, advertencia: 1, info: 2 } as const
const alertasAbiertas = computed(() =>
  alertas.filter(a => a.estado === 'abierta').sort((a, b) => sevOrden[a.severidad] - sevOrden[b.severidad]),
)

/* El titular cambia según lo que pasa en la red. */
const plural = (n: number, s: string, p: string) => `${n} ${n === 1 ? s : p}`
const titular = computed(() => {
  if (!caidos.value && !advertencias.value) {
    return { main: 'Todo en calma.', aside: 'Los equipos contestan y nadie va forzado.' }
  }
  const partes: string[] = []
  if (caidos.value) partes.push(`${plural(caidos.value, 'equipo no contesta', 'equipos no contestan')}`)
  if (advertencias.value) partes.push(`${plural(advertencias.value, 'va', 'van')} al límite`)
  return { main: 'La red respira.', aside: `Pero ${partes.join(' y ')}.` }
})

/* Series */
const etiquetas: Record<Periodo, string[]> = {
  dia: ['00:00', '03:00', '06:00', '09:00', '12:00', '15:00', '18:00', '21:00', 'Ahora'],
  semana: ['Vie', 'Sáb', 'Dom', 'Lun', 'Mar', 'Mié', 'Hoy'],
  mes: ['S1', 'S2', 'S3', 'S4', 'Hoy'],
}

const datasetDisponibilidad: Record<Periodo, number[]> = {
  dia: [96, 94, 68, 81, 92, 75, 88, 90, 92.4],
  semana: [85, 88, 91, 90, 89, 93, 92.4],
  mes: [90, 91, 89, 93, 92.4],
}

const datasetCpu: Record<Periodo, number[]> = {
  dia: [15, 12, 62, 48, 38, 44, 55, 51, 47.2],
  semana: [40, 36, 31, 50, 42, 60, 47.2],
  mes: [35, 45, 52, 48, 47.2],
}

const dispActual = computed(() => datasetDisponibilidad[periodo.value].at(-1)!)

// El último punto de CPU es el promedio en vivo: la gráfica respira con el sondeo.
const cpuSerie = computed(() => {
  const serie = [...datasetCpu[periodo.value]]
  serie[serie.length - 1] = Math.round(cpuPromedio.value * 10) / 10
  return serie
})

/* "hace 2 h 37 min" relativo al momento de los datos de ejemplo */
const ahora = new Date(2026, 8, 29, 11, 47)
function hace (fecha: string) {
  const [d, h] = fecha.split(' ')
  const [dd, mm, yy] = d!.split('/').map(Number)
  const [hh, mi] = h!.split(':').map(Number)
  const min = Math.max(0, Math.round((ahora.getTime() - new Date(yy!, mm! - 1, dd, hh, mi).getTime()) / 60_000))
  if (min < 60) return `hace ${min} min`
  const hrs = Math.floor(min / 60)
  if (hrs < 24) return `hace ${hrs} h ${min % 60 ? `${min % 60} min` : ''}`.trim()
  return `hace ${Math.floor(hrs / 24)} d`
}
</script>

<style scoped>
/* ── Titular ── */
.hero-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 24px;
  flex-wrap: wrap;
  margin-bottom: 28px;
}

.headline {
  display: flex;
  flex-direction: column;
  margin: 0;
  line-height: 0.98;
}

.headline__main {
  font-family: var(--font-display);
  font-size: clamp(36px, min(5.2vw, 8svh), 64px);
  font-weight: 650;
  letter-spacing: -0.045em;
  color: var(--fg-1);
}

.headline__aside {
  font-size: clamp(26px, min(3.6vw, 6svh), 44px);
  color: var(--fg-3);
  margin-top: 6px;
  letter-spacing: -0.02em;
}

/* ── Escena ── */
.stage {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 340px;
  gap: 16px;
  margin-bottom: 16px;
}

.stage__map {
  position: relative;
  padding: 20px 22px 14px;
  border-radius: var(--radius);
  border: 1px solid var(--line);
  background:
    radial-gradient(80% 70% at 50% 60%, rgba(158, 182, 255, 0.04), transparent 70%),
    linear-gradient(180deg, rgba(255, 255, 255, 0.02), transparent 30%),
    var(--ink-2);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.035);
}

.stage__map-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 14px;
}

.legend {
  display: flex;
  gap: 14px;
  font-size: 11.5px;
  color: var(--fg-3);
}

.legend span {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.lg {
  display: inline-block;
  width: 9px;
  height: 9px;
  background: var(--fg-3);
}

.lg--router { border-radius: 50%; }
.lg--switch { border-radius: 2px; transform: rotate(45deg) scale(0.85); }
.lg--server { width: 7px; height: 10px; border-radius: 2px; }

.hint-touch {
  display: none;
}

@media (hover: none) {
  .hint-mouse { display: none; }
  .hint-touch { display: inline; }
}

/* ── Signos vitales ── */
.vitals {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.vital {
  display: block;
  padding: 20px;
  border-radius: var(--radius);
  border: 1px solid var(--line);
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.022), transparent 40%),
    var(--ink-2);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.035);
  text-decoration: none;
  color: inherit;
}

.vital--hero {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.vital__big {
  font-size: clamp(56px, 6vw, 84px);
  font-weight: 600;
  letter-spacing: -0.06em;
  line-height: 1;
  color: var(--fg-1);
  margin: 14px 0 auto;
  padding-bottom: 22px;
}

.vital__unit {
  font-size: 0.42em;
  color: var(--fg-3);
  letter-spacing: -0.02em;
  margin-left: 4px;
}

.cells {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(0, 1fr));
  grid-auto-flow: column;
  gap: 4px;
  height: 30px;
  margin-bottom: 12px;
}

.cell {
  border-radius: var(--radius);
  background: var(--ok);
  opacity: 0.85;
  transform-origin: bottom;
  animation: grow 0.7s var(--ease-out) both;
  animation-delay: calc(300ms + var(--i) * 45ms);
  transition: opacity 0.2s, transform 0.4s var(--ease-spring);
}

.cell:hover {
  opacity: 1;
  transform: scaleY(1.12);
}

.cell--warn { background: var(--warn); }
.cell--crit {
  background: repeating-linear-gradient(-45deg, var(--crit) 0 3px, rgba(255, 93, 115, 0.55) 3px 6px);
}

@keyframes grow {
  from { transform: scaleY(0); opacity: 0; }
}

.cells-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 14px;
  font-size: 12px;
  color: var(--fg-3);
}

.cells-legend span {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.cells-legend .dot {
  width: 6px;
  height: 6px;
}

.vital-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.vital--link {
  padding: 16px 16px 14px;
  transition: border-color 0.3s, transform 0.5s var(--ease-spring), background-color 0.3s;
}

.vital--link:hover {
  border-color: var(--line-strong);
  transform: translateY(-2px);
}

.vital__mid {
  font-size: 34px;
  font-weight: 600;
  letter-spacing: -0.05em;
  color: var(--fg-1);
  margin: 10px 0 4px;
  line-height: 1;
}

.vital__mid small {
  font-size: 0.5em;
  color: var(--fg-3);
  margin-left: 2px;
}

.vital__mid.is-crit {
  color: var(--crit);
}

.vital__note {
  font-size: 11.5px;
  color: var(--fg-3);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* ── Tendencias ── */
.trends {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  margin-bottom: 16px;
}






/* ── Listas ── */
.lists {
  display: grid;
  grid-template-columns: 1.25fr 1fr;
  gap: 16px;
}

.list-card {
  padding: 20px;
  border-radius: var(--radius) !important;
}

.row {
  position: relative;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 12px 12px 12px 14px;
  margin: 0 -12px;
  border-radius: var(--radius);
  text-decoration: none;
  color: inherit;
  transition: background-color 0.25s;
}

.row + .row::before {
  content: '';
  position: absolute;
  top: 0;
  left: 14px;
  right: 14px;
  height: 1px;
  background: var(--line);
}

.row:hover {
  background: rgba(255, 255, 255, 0.03);
}

.row__sev {
  width: 3px;
  align-self: stretch;
  border-radius: 3px;
  background: var(--fg-4);
}

.row__sev--crit { background: var(--crit); box-shadow: 0 0 10px rgba(255, 93, 115, 0.5); }
.row__sev--warn { background: var(--warn); }

.row__body {
  flex: 1;
  min-width: 0;
}

.row__title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  color: var(--fg-1);
  font-size: 14px;
  letter-spacing: -0.015em;
}

.row__desc {
  font-size: 12.5px;
  color: var(--fg-3);
  margin-top: 2px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.row__time {
  font-size: 11.5px;
  color: var(--fg-4);
  white-space: nowrap;
  transition: transform 0.4s var(--ease-out);
}

.row__go {
  color: var(--accent) !important;
  opacity: 0;
  margin-left: -26px;
  transform: translateX(-6px);
  transition: opacity 0.25s, transform 0.4s var(--ease-out), margin 0.4s var(--ease-out);
}

.row:hover .row__go {
  opacity: 1;
  margin-left: 0;
  transform: none;
}

.dev {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 9px 0;
}

.dev + .dev {
  border-top: 1px solid var(--line);
}

.dev__name {
  flex: 1;
  min-width: 0;
  font-size: 13.5px;
  font-weight: 550;
  color: var(--fg-1);
  letter-spacing: -0.01em;
}

.dev__name .font-mono {
  font-size: 11px;
  font-weight: 400;
}

.dev__load {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 44%;
}

.meter {
  flex: 1;
  height: 4px;
  border-radius: 4px;
  background: rgba(255, 255, 255, 0.06);
  overflow: hidden;
}

.meter span {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: var(--ok);
  animation: fill 1s var(--ease-out) 0.4s both;
  transform-origin: left;
}

.meter .meter--warn { background: var(--warn); }
.meter .meter--crit { background: var(--crit); }

@keyframes fill {
  from { transform: scaleX(0); }
}

.dev__pct {
  width: 36px;
  text-align: right;
  font-size: 12px;
  color: var(--fg-2);
}

.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 28px 0;
  font-size: 13px;
}

.empty .font-serif {
  font-size: 26px;
  color: var(--fg-1);
}

/* ── Vida: sondeo, enlaces entre piezas y reordenamiento ── */

/* Cada sondeo enciende el punto un instante y lo deja reposar. */
.poll-dot {
  display: inline-block;
  width: 6px;
  height: 6px;
  margin-right: 8px;
  border-radius: 50%;
  vertical-align: 1px;
  background: var(--ok);
  animation: poll 1.6s var(--ease-out) both;
}

@keyframes poll {
  0% { box-shadow: 0 0 0 0 rgba(61, 207, 142, 0.7); transform: scale(1.5); }
  60% { box-shadow: 0 0 0 7px rgba(61, 207, 142, 0); transform: scale(1); }
  100% { box-shadow: 0 0 0 0 rgba(61, 207, 142, 0); }
}

.cell {
  cursor: default;
}

.cell.is-linked {
  opacity: 1;
  transform: scaleY(1.18);
}

.cell.is-dim {
  opacity: 0.35;
}

.row.is-linked,
.dev.is-linked {
  background: rgba(158, 182, 255, 0.05);
}

.dev {
  position: relative;
  margin: 0 -10px;
  padding-left: 10px;
  padding-right: 10px;
  border-radius: var(--radius);
  transition: background-color 0.25s;
}

.dev:hover {
  background: rgba(255, 255, 255, 0.025);
}

.dev .dot {
  transition: transform 0.45s var(--ease-spring), box-shadow 0.3s;
}

.dev.is-linked .dot {
  transform: scale(1.5);
}

/* Cuando la carga cambia el orden, las filas se deslizan a su lugar. */
.dev-move {
  transition: transform 0.75s cubic-bezier(0.32, 1.06, 0.5, 1);
}

.meter span {
  transition: width 1.1s var(--ease-out), background-color 0.4s;
}

/* Las tarjetas que llevan a otra vista anticipan el salto con una flecha. */
.vital--link {
  position: relative;
}

.vital--link::after {
  content: '→';
  position: absolute;
  top: 14px;
  right: 16px;
  font-size: 14px;
  color: var(--accent);
  opacity: 0;
  transform: translateX(-6px);
  transition: opacity 0.25s, transform 0.45s var(--ease-out);
}

.vital--link:hover::after {
  opacity: 1;
  transform: none;
}

.vital__big .roll,
.vital__mid .roll {
  vertical-align: baseline;
}



/* ── Titular por palabras ── */
.headline__main,
.headline__aside {
  display: flex;
  flex-wrap: wrap;
  column-gap: 0.24em;
  overflow: hidden;
  padding-bottom: 0.1em;
  margin-bottom: -0.1em;
}

.headline__aside {
  column-gap: 0.22em;
}

.w {
  display: inline-block;
  animation: word-rise 1s cubic-bezier(0.22, 1, 0.36, 1) both;
  animation-delay: calc(120ms + var(--i) * 60ms);
}

@keyframes word-rise {
  from {
    transform: translateY(100%);
    opacity: 0;
  }
}

/* ── Operación: incidente + bitácora ── */
.ops {
  display: grid;
  grid-template-columns: 1.15fr 1fr;
  gap: 16px;
  margin-bottom: 40px;
}

.section-label {
  display: flex;
  align-items: center;
  gap: 14px;
  margin: 8px 0 14px;
}

.section-label::after {
  content: '';
  flex: 1;
  height: 1px;
  background: var(--line);
}

.trends {
  margin-bottom: 40px !important;
}

/* ── Firma ── */
.signature {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 56px;
  padding-top: 22px;
  border-top: 1px solid var(--line);
  font-size: 12px;
}

.signature__name {
  font-family: var(--font-display);
  font-weight: 600;
  letter-spacing: -0.02em;
  color: var(--fg-2);
}

.signature__sep {
  width: 1px;
  height: 14px;
  background: var(--line-strong);
}

.signature__line {
  font-size: 16px;
  color: var(--fg-3);
}

.signature .font-mono {
  font-size: 11px;
}

@media (max-width: 1200px) {
  .stage {
    grid-template-columns: 1fr;
  }

  .vitals {
    display: grid;
    grid-template-columns: 1.3fr 1fr;
  }
}

@media (max-width: 960px) {
  .signature .font-mono,
  .signature v-spacer {
    display: none;
  }

  .trends,
  .ops,
  .lists,
  .vitals {
    grid-template-columns: 1fr;
  }

  .legend {
    display: none;
  }
}
</style>

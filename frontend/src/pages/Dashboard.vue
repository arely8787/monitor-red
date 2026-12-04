<template>
  <AppFrame>
    <!-- ───────── 01 · Titular: el estado real de la red dicho como persona ───────── -->
    <header class="hero-head rise">
      <div>
        <div class="eyebrow mb-3">
          <span v-if="t.actualizado.value" :key="t.actualizado.value" class="poll-dot" />
          01 · {{ saludo }} · {{ fechaHoy }}
          <template v-if="t.actualizado.value"> · actualizado {{ hace(new Date(t.actualizado.value).toISOString(), ahora) }}</template>
        </div>

        <h1 class="headline">
          <span :aria-label="titular.main" class="headline__main">
            <span
              v-for="(w, i) in titular.main.split(' ')"
              :key="`m${i}${w}`"
              aria-hidden="true"
              class="w"
              :style="{ '--i': i }"
            >{{ w }}</span>
          </span>

          <span :aria-label="titular.aside" class="headline__aside font-serif">
            <span
              v-for="(w, i) in titular.aside.split(' ')"
              :key="`a${i}${w}`"
              aria-hidden="true"
              class="w"
              :style="{ '--i': i + 3 }"
            >{{ w }}</span>
          </span>
        </h1>
      </div>

      <SegmentedControl v-if="t.estado.value === 'listo' && hayEquipos" v-model="periodo" :options="periodos" />
    </header>

    <!-- Una actualización falló: se conserva lo último bueno y se avisa. -->
    <p v-if="t.errorRefresco.value" class="note is-warn refresh-warn">
      <v-icon icon="mdi-sync-alert" size="15" />
      No pudimos actualizar: {{ t.errorRefresco.value }} Mostramos los últimos datos recibidos.
    </p>

    <!-- Cargando -->
    <div v-if="t.estado.value === 'cargando'" class="skeleton" style="padding: 0;">
      <span v-for="i in 4" :key="i" class="skeleton__row" :style="{ '--i': i, height: i === 1 ? '220px' : '140px' }" />
    </div>

    <!-- Error de carga inicial -->
    <v-card v-else-if="t.estado.value === 'error'" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title">No pudimos cargar el tablero.</div>
      <p class="state__text">{{ t.error.value }}</p>
      <v-btn class="btn-ghost" @click="t.reintentar()">Reintentar</v-btn>
    </v-card>

    <!-- Sin equipos -->
    <v-card v-else-if="!hayEquipos" class="state">
      <v-icon class="state__icon" icon="mdi-router-network" size="28" />
      <div class="state__title">Todavía no hay equipos que vigilar.</div>
      <p class="state__text">El tablero se llena con el inventario y las muestras del sondeo. Empieza agregando equipos.</p>
      <v-btn class="btn-ghost" to="/dispositivos">Ir a Dispositivos</v-btn>
    </v-card>

    <template v-else>
      <!-- ───────── 02 · Disponibilidad medida ───────── -->
      <section class="trends">
        <TrendChart
          v-if="serieActual.values.length >= 2"
          class="rise"
          :color="esClaro ? '#13804F' : '#3DCF8E'"
          eyebrow="02 · Disponibilidad medida"
          :labels="serieActual.labels"
          :periodo-label="periodoLabel"
          style="--i: 1"
          titulo="Equipos que respondieron al sondeo"
          :values="serieActual.values"
        />

        <v-card v-else-if="resumenEstado === 'cargando'" class="state rise" style="--i: 1">
          <div class="eyebrow">02 · Disponibilidad medida</div>

          <div class="skeleton" style="padding: 0; width: 100%;">
            <span v-for="i in 3" :key="i" class="skeleton__row" :style="{ '--i': i }" />
          </div>
        </v-card>

        <v-card v-else-if="resumenEstado === 'error'" class="state rise" style="--i: 1">
          <div class="eyebrow">02 · Disponibilidad medida</div>
          <div class="state__title">No pudimos cargar la disponibilidad.</div>
          <p class="state__text">{{ resumenError }}</p>
          <v-btn class="btn-ghost" @click="cargarResumen(true)">Reintentar</v-btn>
        </v-card>

        <v-card v-else class="state rise" style="--i: 1">
          <div class="eyebrow">02 · Disponibilidad medida</div>
          <div class="state__title">Aún no hay suficientes mediciones.</div>

          <p class="state__text">
            La gráfica necesita muestras del sondeo en al menos dos intervalos ({{ periodoLabel.toLowerCase() }}).
            Si el monitoreo periódico está desactivado en el servidor, aquí no habrá datos.
          </p>
        </v-card>

        <!-- Carga: CPU y memoria de la última muestra (solo equipos RESTCONF). -->
        <v-card v-if="conCarga.length > 0" class="pa-4 rise carga" style="--i: 2">
          <div class="eyebrow">Carga · ahora</div>

          <router-link v-for="d in conCarga" :key="d.id" class="carga__row" :to="`/dispositivos/${d.id}`">
            <span class="carga__name">{{ d.nombre }}</span>

            <span class="carga__m">
              <span class="carga__l">CPU</span>
              <span class="carga__bar"><i :style="{ width: d.cpu === null ? '0%' : `${Math.min(100, d.cpu)}%` }" /></span>
              <span class="carga__v font-mono tabular">{{ d.cpu === null ? '—' : `${d.cpu}%` }}</span>
            </span>

            <span class="carga__m">
              <span class="carga__l">Mem</span>
              <span class="carga__bar"><i :style="{ width: d.memoria === null ? '0%' : `${Math.min(100, d.memoria)}%` }" /></span>
              <span class="carga__v font-mono tabular">{{ d.memoria === null ? '—' : `${d.memoria.toFixed(0)}%` }}</span>
            </span>
          </router-link>

          <p class="carga__foot">Solo equipos RESTCONF; «—» si no se midió en la última muestra.</p>
        </v-card>

        <v-card v-else class="state rise unmeasured" style="--i: 2">
          <div class="eyebrow">Carga</div>
          <div class="state__title">Sin CPU ni memoria todavía.</div>

          <p class="state__text">
            {{ hayRestconf
              ? 'Los equipos RESTCONF aún no reportan métricas. Aparecerán tras el siguiente sondeo que responda.'
              : 'Solo se miden en equipos con método RESTCONF, y ninguno del inventario lo usa.' }}
          </p>
        </v-card>
      </section>

      <!-- ───────── 03 · Equipos + signos vitales ───────── -->
      <section id="topologia" ref="stageRef" class="stage rise" style="--i: 3">
        <div class="stage__map lit">
          <div class="stage__map-head">
            <div>
              <div class="eyebrow mb-2">03 · Equipos</div>
              <div class="panel-title">Así está tu red ahora</div>

              <div class="text-muted text-caption">
                <span class="hint-mouse">Señala un equipo para ver su ficha; clic para fijarla.</span>
                <span class="hint-touch">Toca un equipo para ver su ficha.</span>
              </div>
            </div>
          </div>

          <MapaEquipos
            :dispositivos="t.dispositivos.value"
            :enlaces="enlaces"
            :focus="located"
            :highlight="linked"
            :muestras="t.muestras.value"
            @hover="linked = $event"
          />
        </div>

        <aside class="vitals">
          <div class="vital vital--hero lit">
            <div class="eyebrow">Disponibilidad · últimas 24 horas</div>

            <div v-if="disp24.pct !== null" class="vital__big font-display tabular">
              <RollingNumber :decimals="1" :value="disp24.pct" /><span class="vital__unit">%</span>
            </div>

            <div v-else class="vital__big vital__big--none font-display">Sin medir</div>

            <div class="vital__note vital__note--under">
              {{ disp24.medidas ? `${disp24.medidas.toLocaleString('es-MX')} muestras medidas` : 'El sondeo no ha registrado muestras' }}
            </div>

            <div :aria-label="`${t.conteo.value.online} de ${t.dispositivos.value.length} equipos en línea`" class="cells">
              <span
                v-for="(d, i) in ordenados"
                :key="d.id"
                class="cell"
                :class="[`cell--${estadoInfo[d.estado].tono}`, { 'is-linked': linked === d.nombre, 'is-dim': linked && linked !== d.nombre }]"
                :style="{ '--i': i }"
                :title="`${d.nombre} · ${estadoInfo[d.estado].label}`"
                @mouseenter="linked = d.nombre"
                @mouseleave="linked = null"
              />
            </div>

            <div class="cells-legend">
              <span><i class="dot dot--ok" />{{ t.conteo.value.online }} en línea</span>
              <span v-if="t.conteo.value.warning"><i class="dot dot--warn" />{{ t.conteo.value.warning }} advertencia</span>
              <span v-if="t.conteo.value.offline"><i class="dot dot--crit" />{{ t.conteo.value.offline }} {{ t.conteo.value.offline === 1 ? 'caído' : 'caídos' }}</span>
              <span v-if="t.conteo.value.desconocido"><i class="dot" />{{ t.conteo.value.desconocido }} sin medición</span>
            </div>
          </div>

          <div class="vital-grid">
            <router-link class="vital vital--link lit" to="/alertas">
              <div class="eyebrow">Alertas activas</div>
              <div class="vital__mid font-display tabular" :class="{ 'is-crit': criticas > 0 }"><RollingNumber :value="t.alertasActivas.value.length" /></div>
              <div class="vital__note">{{ criticas }} {{ criticas === 1 ? 'crítica' : 'críticas' }}</div>
            </router-link>

            <router-link class="vital vital--link lit" to="/tickets">
              <div class="eyebrow">Tickets abiertos</div>
              <div class="vital__mid font-display tabular"><RollingNumber :value="t.tickets.value.length" /></div>
              <div class="vital__note">{{ sinAsignar }} sin asignar</div>
            </router-link>
          </div>
        </aside>
      </section>

      <!-- ───────── 04 · Incidente + 05 · Actividad ───────── -->
      <section class="ops">
        <IncidentSpotlight
          :alertas="t.alertasActivas.value"
          class="rise"
          :dispositivos="t.dispositivos.value"
          style="--i: 4"
          @hover="linked = $event"
          @locate="locate"
        />

        <LiveLog
          :actualizado="t.actualizado.value"
          class="rise"
          :eventos="t.actividad.value"
          :intervalo="t.intervalo"
          style="--i: 5"
          :ultima-muestra="t.ultimaMuestra.value?.sampledAt ?? null"
          @hover="linked = $event"
        />
      </section>

      <!-- ───────── 06 · Disponibilidad por hora ───────── -->
      <UptimeMatrix class="rise" :filas="t.matriz.value" style="--i: 6" @hover="linked = $event" />

      <!-- ───────── 07 · Atención e inventario ───────── -->
      <div class="section-label eyebrow">07 · Atención e inventario</div>

      <section class="lists">
        <v-card class="list-card rise" style="--i: 7">
          <div class="panel-head">
            <div>
              <div class="panel-title">Pide tu atención</div>
              <div class="text-muted text-caption">Alertas abiertas, de la más grave a la menos.</div>
            </div>

            <router-link class="link-arrow" to="/alertas">Ver todas <v-icon icon="mdi-arrow-right" size="14" /></router-link>
          </div>

          <router-link
            v-for="a in t.alertasActivas.value.slice(0, 6)"
            :key="a.id"
            class="row"
            :class="{ 'is-linked': linked === a.dispositivo }"
            to="/alertas"
            @mouseenter="linked = a.dispositivo"
            @mouseleave="linked = null"
          >
            <span class="row__sev" :class="`row__sev--${severidadInfo[a.severidad].tono}`" />

            <div class="row__body">
              <div class="row__title">
                <span>{{ a.dispositivo }}</span>
                <span class="pill pill--plain" :class="`pill--${severidadInfo[a.severidad].tono}`">{{ severidadInfo[a.severidad].label }}</span>
              </div>

              <div class="row__desc">{{ tipoAlerta(a.tipo) }}</div>
            </div>

            <div class="row__time font-mono">{{ hace(a.inicio, ahora) }}</div>
            <v-icon class="row__go" icon="mdi-arrow-right" size="16" />
          </router-link>

          <div v-if="t.alertasActivas.value.length === 0" class="empty">
            <span class="font-serif">Nada pendiente.</span>
            <span class="text-muted">No hay alertas abiertas.</span>
          </div>
        </v-card>

        <v-card class="list-card rise" style="--i: 8">
          <div class="panel-head">
            <div>
              <div class="panel-title">Equipos</div>
              <div class="text-muted text-caption">Primero los que no están bien.</div>
            </div>

            <router-link class="link-arrow" to="/dispositivos">Inventario <v-icon icon="mdi-arrow-right" size="14" /></router-link>
          </div>

          <TransitionGroup class="dev-list" name="dev" tag="div">
            <router-link
              v-for="d in ordenados.slice(0, 8)"
              :key="d.id"
              class="dev"
              :class="{ 'is-linked': linked === d.nombre }"
              :to="`/dispositivos/${d.id}`"
              @mouseenter="linked = d.nombre"
              @mouseleave="linked = null"
            >
              <span class="dot" :class="`dot--${estadoInfo[d.estado].tono}`" />

              <div class="dev__name">
                <div>{{ d.nombre }}</div>
                <div class="font-mono text-faint">{{ d.ip }}</div>
              </div>

              <div class="dev__obs">
                <span class="pill" :class="`pill--${estadoInfo[d.estado].tono}`">{{ estadoInfo[d.estado].label }}</span>
                <span class="text-faint">{{ ultimaDe(d.id) }}</span>
              </div>
            </router-link>
          </TransitionGroup>
        </v-card>
      </section>
    </template>

    <!-- Firma -->
    <footer class="signature">
      <PulseMark :size="22" />
      <span class="signature__name">Monitor de Red</span>
      <span class="signature__sep" />
      <span class="font-serif signature__line">Hecho con calma y criterio.</span>
      <v-spacer />
      <span class="font-mono text-faint">se actualiza cada {{ Math.round(t.intervalo / 1000) }} s</span>
    </footer>
  </AppFrame>
</template>

<script lang="ts" setup>
  import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
  import { useRoute } from 'vue-router'
  import { severidadInfo, tipoAlerta } from '@/api/alertas'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { dashboardApi, type PeriodoDashboard, type ResumenDashboard } from '@/api/dashboard'
  import { type Enlace, topologiaApi } from '@/api/topologia'
  import { type EstadoDispositivo, estadoInfo } from '@/api/dispositivos'
  import AppFrame from '@/components/AppFrame.vue'
  import IncidentSpotlight from '@/components/dashboard/IncidentSpotlight.vue'
  import LiveLog from '@/components/dashboard/LiveLog.vue'
  import MapaEquipos from '@/components/dashboard/MapaEquipos.vue'
  import TrendChart from '@/components/dashboard/TrendChart.vue'
  import UptimeMatrix from '@/components/dashboard/UptimeMatrix.vue'
  import PulseMark from '@/components/PulseMark.vue'
  import RollingNumber from '@/components/RollingNumber.vue'
  import SegmentedControl from '@/components/SegmentedControl.vue'
  import { scrollToElement } from '@/composables/useSmoothScroll'
  import { useTablero } from '@/composables/useTablero'
  import { useTema } from '@/composables/useTema'
  import { hace } from '@/lib/tiempo'

  const t = useTablero()
  // La gráfica dibuja en SVG con un color sólido: verde más oscuro en el tema claro.
  const { esClaro } = useTema()
  const route = useRoute()

  /* Reloj para los "hace X" */
  const ahora = ref(Date.now())
  let reloj: number | undefined
  onMounted(() => (reloj = window.setInterval(() => (ahora.value = Date.now()), 5000)))
  onBeforeUnmount(() => clearInterval(reloj))

  /* Saludo */
  const hora = new Date().getHours()
  const saludo = hora < 12 ? 'Buenos días' : (hora < 19 ? 'Buenas tardes' : 'Buenas noches')
  const fechaHoy = new Date().toLocaleDateString('es-MX', { weekday: 'long', day: 'numeric', month: 'long' })

  const hayEquipos = computed(() => t.dispositivos.value.length > 0)

  /* El titular sale del estado real de la red */
  const plural = (n: number, s: string, p: string) => `${n} ${n === 1 ? s : p}`
  const titular = computed(() => {
    if (t.estado.value !== 'listo') {
      return { main: 'Revisando la red.', aside: 'Un momento.' }
    }
    if (!hayEquipos.value) {
      return { main: 'Aún no hay red.', aside: 'Agrega tu primer equipo.' }
    }
    const c = t.conteo.value
    const partes: string[] = []
    if (c.offline) {
      partes.push(plural(c.offline, 'equipo no responde', 'equipos no responden'))
    }
    if (c.warning) {
      partes.push(plural(c.warning, 'tiene advertencia', 'tienen advertencia'))
    }
    if (partes.length > 0) {
      return { main: 'La red respira.', aside: `Pero ${partes.join(' y ')}.` }
    }
    if (c.desconocido === t.dispositivos.value.length) {
      return { main: 'Sin medición todavía.', aside: 'El sondeo aún no registra estos equipos.' }
    }
    if (c.desconocido) {
      return { main: 'Todo en calma.', aside: `Aunque ${plural(c.desconocido, 'equipo sigue', 'equipos siguen')} sin medición.` }
    }
    return { main: 'Todo en calma.', aside: 'Todos los equipos responden.' }
  })

  /*
   * Gráfica de disponibilidad: la calcula el servidor (GET /api/dashboard)
   * por día (24 h por hora), semana (7 días por 6 h) o mes (30 días por día).
   * Se vuelve a pedir al cambiar el periodo y en cada actualización del tablero.
   */
  const periodo = ref<PeriodoDashboard>('dia')
  const periodos: { label: string, value: PeriodoDashboard }[] = [
    { label: 'Día', value: 'dia' },
    { label: 'Semana', value: 'semana' },
    { label: 'Mes', value: 'mes' },
  ]
  const periodoLabel = computed(() => ({ dia: 'Últimas 24 horas', semana: 'Últimos 7 días', mes: 'Últimos 30 días' })[periodo.value])

  const resumen = ref<ResumenDashboard | null>(null)
  const resumenEstado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const resumenError = ref('')
  let ctrlResumen: AbortController | null = null

  async function cargarResumen (reiniciar = false) {
    ctrlResumen?.abort()
    ctrlResumen = new AbortController()
    const signal = ctrlResumen.signal
    const pedido = periodo.value
    if (reiniciar || !resumen.value || resumen.value.periodo !== pedido) {
      resumenEstado.value = 'cargando'
    }
    try {
      const r = await dashboardApi.resumen(pedido, signal)
      if (signal.aborted) return
      resumen.value = r
      resumenEstado.value = 'listo'
    } catch (error_) {
      if (signal.aborted) return
      resumenError.value = error_ instanceof ApiError && (error_.tipo === 'red' || error_.tipo === 'no-disponible')
        ? mensajePorTipo[error_.tipo]
        : (error_ instanceof ApiError ? error_.message : mensajePorTipo.desconocido)
      // Si ya había una serie de este periodo se conserva; si no, se explica el error.
      if (resumen.value?.periodo !== pedido) resumenEstado.value = 'error'
    }
  }

  /* Enlaces de la topología (capturados por un admin); se refrescan con el tablero. */
  const enlaces = ref<Enlace[]>([])
  let ctrlTopo: AbortController | null = null
  async function cargarTopologia () {
    ctrlTopo?.abort()
    ctrlTopo = new AbortController()
    try {
      enlaces.value = (await topologiaApi.obtener(ctrlTopo.signal)).enlaces
    } catch {
      // Sin topología el mapa sigue mostrando los equipos; se reintenta en la siguiente vuelta.
    }
  }

  onMounted(() => {
    cargarResumen()
    cargarTopologia()
  })
  onBeforeUnmount(() => {
    ctrlResumen?.abort()
    ctrlTopo?.abort()
  })
  watch(periodo, () => cargarResumen(true))
  // El tablero se actualiza cada 30 s: la serie y los enlaces también.
  watch(() => t.actualizado.value, () => {
    cargarResumen()
    cargarTopologia()
  })

  const fmtHora = new Intl.DateTimeFormat('es-MX', { hour: '2-digit', minute: '2-digit', hour12: false })
  const fmtSemana = new Intl.DateTimeFormat('es-MX', { weekday: 'short', hour: '2-digit', hour12: false })
  const fmtMes = new Intl.DateTimeFormat('es-MX', { day: 'numeric', month: 'short' })

  /** Solo intervalos con mediciones: un hueco sin datos no se dibuja como cero. */
  const serieActual = computed(() => {
    const r = resumen.value
    if (!r || r.periodo !== periodo.value) return { values: [] as number[], labels: [] as string[] }
    const values: number[] = []
    const labels: string[] = []
    for (const [i, p] of r.serie.entries()) {
      if (p.valor === null) continue
      values.push(p.valor)
      const d = new Date(p.t)
      if (i === r.serie.length - 1) labels.push(r.periodo === 'mes' ? 'Hoy' : 'Ahora')
      else if (r.periodo === 'dia') labels.push(fmtHora.format(d))
      else if (r.periodo === 'semana') labels.push(`${fmtSemana.format(d)} h`)
      else labels.push(fmtMes.format(d))
    }
    return { values, labels }
  })
  const disp24 = computed(() => {
    void t.muestras.value
    return t.disponibilidad(Date.now() - 24 * 3600e3)
  })

  const orden: Record<EstadoDispositivo, number> = { offline: 0, warning: 1, desconocido: 2, online: 3 }
  // Copia + sort: el tsconfig del proyecto aún no incluye ES2023 (toSorted).
  // eslint-disable-next-line unicorn/no-array-sort
  const ordenados = computed(() => [...t.dispositivos.value].sort((a, b) => orden[a.estado] - orden[b.estado] || a.nombre.localeCompare(b.nombre)))

  /* Carga: equipos RESTCONF con CPU o memoria medidas en su última muestra. */
  const hayRestconf = computed(() => t.dispositivos.value.some(d => d.metodo === 'restconf'))
  const conCarga = computed(() => t.dispositivos.value
    .filter(d => d.metodo === 'restconf' && (d.cpu !== null || d.memoria !== null))
    .slice(0, 6))

  const criticas = computed(() => t.alertasActivas.value.filter(a => a.severidad === 'critica').length)
  const sinAsignar = computed(() => t.tickets.value.filter(x => x.asignadoA === null).length)

  function ultimaDe (id: number) {
    const m = t.muestras.value[id]?.at(-1)
    return m ? hace(m.sampledAt, ahora.value) : 'sin muestras'
  }

  /* Hover enlazado y "Ver en el mapa" */
  const linked = ref<string | null>(null)
  const located = ref<string | null>(null)
  const stageRef = ref<HTMLElement>()

  function locate (nombre: string) {
    located.value = null
    nextTick(() => (located.value = nombre))
    if (stageRef.value) {
      scrollToElement(stageRef.value)
    }
  }

  onMounted(() => {
    if (route.hash !== '#topologia') {
      return
    }
    // Espera a que el tablero termine de cargar para bajar a los equipos.
    const esperar = window.setInterval(() => {
      if (stageRef.value) {
        scrollToElement(stageRef.value)
        clearInterval(esperar)
      }
    }, 200)
    window.setTimeout(() => clearInterval(esperar), 8000)
  })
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
  background: rgba(var(--tint), 0.03);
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
  background: rgba(var(--tint), 0.06);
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
  background: rgba(var(--tint), 0.025);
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
/* ── Datos reales: estados y piezas sin medición ── */
.refresh-warn {
  margin: -10px 0 18px;
}

.trends {
  grid-template-columns: 1.6fr 1fr;
}

.unmeasured {
  justify-content: center;
}

.carga {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.carga__row {
  display: grid;
  gap: 6px;
  padding: 8px 0;
  border-bottom: 1px solid var(--line);
  text-decoration: none;
}

.carga__name {
  font-weight: 600;
  font-size: 13.5px;
  color: var(--fg-1);
}

.carga__row:hover .carga__name {
  color: var(--accent);
}

.carga__m {
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr) 44px;
  align-items: center;
  gap: 8px;
}

.carga__l {
  font: 500 10.5px / 1 var(--font-mono);
  color: var(--fg-4);
}

.carga__bar {
  height: 6px;
  border-radius: 2px;
  background: rgba(var(--tint), 0.08);
  overflow: hidden;
}

.carga__bar i {
  display: block;
  height: 100%;
  background: var(--info);
}

.carga__v {
  font-size: 12px;
  text-align: right;
  color: var(--fg-2);
}

.carga__foot {
  margin: 0;
  font-size: 12px;
  color: var(--fg-4);
}

.vital__big--none {
  font-size: clamp(34px, 3.6vw, 48px) !important;
  color: var(--fg-3) !important;
  padding-bottom: 6px !important;
}

.vital__note--under {
  margin: -14px 0 16px;
}

.cell--mute {
  background: rgba(var(--tint-fg), 0.16);
}

.dev {
  text-decoration: none;
  color: inherit;
}

.dev__obs {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12px;
}

@media (max-width: 960px) {
  .trends {
    grid-template-columns: 1fr;
  }

  .dev__obs .text-faint {
    display: none;
  }
}
</style>

<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="page-head">
      <div>
        <div class="page-eyebrow eyebrow">05 · Operación · reporte de incidentes · {{ rangoTexto }}</div>
        <h1 class="page-title">Reportes</h1>
        <p class="page-sub font-serif">La historia completa de cada incidente.</p>
      </div>

      <div class="head-actions">
        <SegmentedControl v-model="rango" :options="rangos" />

        <v-btn
          color="primary"
          density="comfortable"
          :disabled="estado !== 'listo' || incidentes.length === 0"
          prepend-icon="mdi-download"
          @click="exportarCsv"
        >
          Descargar CSV
        </v-btn>
      </div>
    </div>

    <p class="note is-muted method">
      <v-icon icon="mdi-information-outline" size="15" />

      <span>
        Calculado con las alertas reales de caída del rango elegido. El tiempo caído va desde que el monitoreo confirmó la caída hasta que se resolvió
        (o hasta ahora, si sigue abierta), recortado al rango. No cuenta los primeros fallos antes de confirmar ni los resultados indeterminados.
      </span>
    </p>

    <div v-if="estado === 'cargando'" class="skeleton" style="padding: 0;">
      <span v-for="i in 3" :key="i" class="skeleton__row" :style="{ '--i': i, height: i === 1 ? '96px' : '160px' }" />
    </div>

    <v-card v-else-if="estado === 'error'" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title">No pudimos armar el reporte.</div>
      <p class="state__text">{{ error }}</p>
      <v-btn class="btn-ghost" @click="cargar">Reintentar</v-btn>
    </v-card>

    <template v-else>
      <!-- Resumen -->
      <div class="tiles">
        <div class="tile">
          <span class="tile__n font-display tabular" :class="{ 'is-crit': incidentes.length > 0 }">{{ incidentes.length }}</span>
          <span class="tile__l">{{ incidentes.length === 1 ? 'Incidente' : 'Incidentes' }}</span>
        </div>

        <div class="tile">
          <span class="tile__n font-display tabular">{{ porEquipo.length }}</span>
          <span class="tile__l">{{ porEquipo.length === 1 ? 'Equipo afectado' : 'Equipos afectados' }}</span>
        </div>

        <div class="tile">
          <span class="tile__n font-display tabular">{{ incidentes.length > 0 ? fmtMs(totalMs) : '0' }}</span>
          <span class="tile__l">Tiempo caído (suma)</span>
        </div>

        <div class="tile">
          <span class="tile__n font-display tabular">{{ masLargo ? fmtMs(masLargo.ms) : '—' }}</span>
          <span class="tile__l">{{ masLargo ? `Más largo · ${masLargo.alerta.dispositivo}` : 'Incidente más largo' }}</span>
        </div>
      </div>

      <v-card v-if="incidentes.length === 0" class="state">
        <v-icon class="state__icon is-ok" icon="mdi-check-circle-outline" size="28" />
        <div class="state__title">Sin incidentes en {{ rangoTexto }}.</div>
        <p class="state__text">Ningún equipo monitoreado tuvo una caída confirmada en este periodo.</p>
      </v-card>

      <template v-else>
        <!-- Por equipo -->
        <h2 class="section-title">Por equipo</h2>

        <v-card class="mb-6">
          <v-data-table
            class="bg-transparent"
            :headers="headersEquipo"
            hide-default-footer
            :items="porEquipo"
            :items-per-page="-1"
          >
            <template #item.nombre="{ item }">
              <router-link v-if="item.deviceId !== null" class="who" :to="`/dispositivos/${item.deviceId}`">{{ item.nombre }}</router-link>
              <span v-else class="who">{{ item.nombre }} <span class="who__sub">· equipo eliminado</span></span>
            </template>

            <template #item.ms="{ item }">
              <span class="font-mono">{{ fmtMs(item.ms) }}</span>
            </template>

            <template #item.maxMs="{ item }">
              <span class="font-mono">{{ fmtMs(item.maxMs) }}</span>
            </template>

            <template #item.ultimo="{ item }">
              <span class="font-mono muted">{{ fechaCorta(item.ultimo) }}</span>
            </template>
          </v-data-table>
        </v-card>

        <!-- Incidentes -->
        <h2 class="section-title">Incidentes</h2>

        <v-card>
          <v-data-table
            class="bg-transparent"
            :headers="headersIncidente"
            hide-default-footer
            :items="incidentes"
            :items-per-page="-1"
          >
            <template #item.dispositivo="{ item }">
              <router-link class="who" :to="`/alertas?estado=todas&alerta=${item.alerta.id}`">
                {{ item.alerta.dispositivo }}
                <span class="who__sub">#{{ item.alerta.id }} · {{ tipoAlerta(item.alerta.tipo) }}</span>
              </router-link>
            </template>

            <template #item.inicio="{ item }">
              <span class="font-mono muted">{{ fechaCorta(item.alerta.inicio) }}</span>
            </template>

            <template #item.fin="{ item }">
              <span v-if="item.alerta.resolvedAt" class="font-mono muted">{{ fechaCorta(item.alerta.resolvedAt) }}</span>
              <span v-else class="pill pill--crit">Sigue abierta</span>
            </template>

            <template #item.ms="{ item }">
              <span class="font-mono" :class="{ 'is-live': !item.alerta.resolvedAt }">{{ fmtMs(item.ms) }}</span>
            </template>
          </v-data-table>
        </v-card>

        <p v-if="truncado" class="note is-warn mt-4">
          <v-icon icon="mdi-alert-outline" size="15" />
          El rango tiene demasiadas alertas; el reporte incluye las {{ alertas.length }} más recientes.
        </p>
      </template>
    </template>
  </AppFrame>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
  import { type Alerta, alertasApi, tipoAlerta } from '@/api/alertas'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import AppFrame from '@/components/AppFrame.vue'
  import SegmentedControl from '@/components/SegmentedControl.vue'
  import Swal from '@/lib/swal'
  import { duracion, fechaCorta } from '@/lib/tiempo'

  /*
   * Reporte de incidentes calculado en el navegador con alertas reales.
   * El contrato prevé /api/reportes (con CSV desde el servidor), pero no
   * está implementado; cuando exista, esta pantalla debe migrar a él.
   */

  type Rango = '24h' | '7d' | '30d'
  const rangos: { label: string, value: Rango }[] = [
    { label: '24 h', value: '24h' },
    { label: '7 días', value: '7d' },
    { label: '30 días', value: '30d' },
  ]
  const rangoMs: Record<Rango, number> = { '24h': 86_400_000, '7d': 7 * 86_400_000, '30d': 30 * 86_400_000 }
  const rangoNombre: Record<Rango, string> = { '24h': 'las últimas 24 horas', '7d': 'los últimos 7 días', '30d': 'los últimos 30 días' }

  const rango = ref<Rango>('7d')
  const rangoTexto = computed(() => rangoNombre[rango.value])

  const PAGINAS_MAX = 30

  const alertas = shallowRef<Alerta[]>([])
  const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const error = ref('')
  const truncado = ref(false)
  /** Momento del cálculo: fija "ahora" para que el reporte sea coherente. */
  const corte = ref(Date.now())
  let ctrl: AbortController | null = null

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  /**
   * Las alertas vienen de la más nueva a la más vieja. Se avanza hasta pasar
   * el inicio del rango y una página más (por caídas largas que empezaron
   * antes y terminaron dentro); las abiertas se suman aparte.
   */
  async function cargar () {
    ctrl?.abort()
    ctrl = new AbortController()
    const signal = ctrl.signal
    estado.value = 'cargando'
    truncado.value = false
    const ahora = Date.now()
    const desde = ahora - rangoMs[rango.value]
    try {
      const out = new Map<number, Alerta>()
      let cursor: number | null = null
      let extra = 1
      let paginas = 0
      for (; paginas < PAGINAS_MAX; paginas++) {
        const p = await alertasApi.pagina({ cursor, limit: 100 }, signal)
        for (const a of p.items) out.set(a.id, a)
        cursor = p.nextCursor
        if (cursor === null) break
        const ultimo = p.items.at(-1)
        if (ultimo && Date.parse(ultimo.inicio) < desde) {
          if (extra === 0) break
          extra--
        }
      }
      truncado.value = paginas >= PAGINAS_MAX && cursor !== null
      for (const a of await alertasApi.activas(signal)) out.set(a.id, a)
      if (signal.aborted) return
      alertas.value = [...out.values()]
      corte.value = ahora
      estado.value = 'listo'
    } catch (error_) {
      if (signal.aborted) return
      error.value = textoError(error_)
      estado.value = 'error'
    }
  }

  watch(rango, cargar)
  onMounted(cargar)
  onBeforeUnmount(() => ctrl?.abort())

  /* ───── Cálculo ───── */
  interface Incidente { alerta: Alerta, ms: number }

  const incidentes = computed<Incidente[]>(() => {
    const fin = corte.value
    const desde = fin - rangoMs[rango.value]
    const out: Incidente[] = []
    for (const a of alertas.value) {
      const ini = Date.parse(a.inicio)
      const res = a.resolvedAt ? Date.parse(a.resolvedAt) : fin
      if (res < desde || ini > fin) continue
      out.push({ alerta: a, ms: Math.max(0, Math.min(res, fin) - Math.max(ini, desde)) })
    }
    // eslint-disable-next-line unicorn/no-array-sort -- arreglo propio y nuevo
    return out.sort((x, y) => Date.parse(y.alerta.inicio) - Date.parse(x.alerta.inicio))
  })

  const totalMs = computed(() => incidentes.value.reduce((s, i) => s + i.ms, 0))
  const masLargo = computed(() => incidentes.value.reduce<Incidente | null>((m, i) => (!m || i.ms > m.ms ? i : m), null))

  const porEquipo = computed(() => {
    const m = new Map<string, { clave: string, deviceId: number | null, nombre: string, n: number, ms: number, maxMs: number, ultimo: string }>()
    for (const { alerta: a, ms } of incidentes.value) {
      const clave = a.deviceId === null ? `n:${a.dispositivo}` : `d:${a.deviceId}`
      const fila = m.get(clave) ?? { clave, deviceId: a.deviceId, nombre: a.dispositivo, n: 0, ms: 0, maxMs: 0, ultimo: a.inicio }
      fila.n++
      fila.ms += ms
      fila.maxMs = Math.max(fila.maxMs, ms)
      if (Date.parse(a.inicio) > Date.parse(fila.ultimo)) fila.ultimo = a.inicio
      m.set(clave, fila)
    }
    // eslint-disable-next-line unicorn/no-array-sort -- arreglo nuevo
    return [...m.values()].sort((x, y) => y.ms - x.ms)
  })

  const fmtMs = (ms: number) => duracion(new Date(0).toISOString(), ms, false)

  const headersEquipo = [
    { title: 'Equipo', key: 'nombre' },
    { title: 'Incidentes', key: 'n', align: 'end' },
    { title: 'Tiempo caído', key: 'ms', align: 'end' },
    { title: 'Más largo', key: 'maxMs', align: 'end' },
    { title: 'Último', key: 'ultimo', align: 'end' },
  ] as const

  const headersIncidente = [
    { title: 'Equipo', key: 'dispositivo', sortable: false },
    { title: 'Inicio', key: 'inicio', sortable: false },
    { title: 'Fin', key: 'fin', sortable: false },
    { title: 'Tiempo en el rango', key: 'ms', sortable: false, align: 'end' },
  ] as const

  /* ───── Exportar ───── */
  function exportarCsv () {
    const campo = (v: string | number) => {
      const s = String(v)
      // Evita fórmulas al abrir en hojas de cálculo y escapa comillas.
      const seguro = /^[=+\-@]/.test(s) ? `'${s}` : s
      return `"${seguro.replaceAll('"', '""')}"`
    }
    const filas = [
      ['alerta_id', 'equipo', 'equipo_id', 'tipo', 'severidad', 'estado', 'inicio_utc', 'fin_utc', 'segundos_en_rango'],
      ...incidentes.value.map(({ alerta: a, ms }) => [
        a.id, a.dispositivo, a.deviceId ?? '', a.tipo, a.severidad, a.estado, a.inicio, a.resolvedAt ?? '', Math.round(ms / 1000),
      ]),
    ]
    // Marca BOM para que Excel abra bien los acentos.
    const csv = String.fromCodePoint(0xFE_FF) + filas.map(f => f.map(v => campo(v)).join(',')).join('\r\n')
    const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }))
    const a = document.createElement('a')
    const fecha = new Date(corte.value).toISOString().slice(0, 10)
    a.href = url
    a.download = `incidentes-${rango.value}-${fecha}.csv`
    document.body.append(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(url)
    Swal.fire({ toast: true, icon: 'success', title: 'Reporte descargado' })
  }
</script>

<style scoped>
.method {
  margin: -6px 0 18px;
}

.head-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

@media (max-width: 599px) {
  .head-actions {
    width: 100%;
  }

  .head-actions .v-btn {
    flex: 1 1 100%;
  }
}

.note.is-muted {
  color: var(--fg-3);
  background: rgba(255, 255, 255, 0.03);
}

.tiles {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 22px;
}

.tile {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
  padding: 14px 16px;
  border-radius: var(--radius);
  background: var(--panel);
  box-shadow: inset 0 0 0 1px var(--line);
}

.tile__n {
  font-size: 26px;
  font-weight: 600;
  letter-spacing: -0.05em;
  line-height: 1;
  color: var(--fg-1);
}

.tile__n.is-crit {
  color: var(--crit);
}

.tile__l {
  overflow: hidden;
  font-size: 12px;
  color: var(--fg-3);
  white-space: nowrap;
  text-overflow: ellipsis;
}

.section-title {
  margin: 0 0 10px;
  font: 600 15px / 1.3 var(--font-display);
  letter-spacing: -0.02em;
  color: var(--fg-1);
}

.who {
  display: inline-flex;
  flex-direction: column;
  gap: 2px;
  font-weight: 600;
  color: var(--fg-1);
  text-decoration: none;
}

a.who:hover {
  color: var(--accent);
}

.who__sub {
  font-weight: 400;
  font-size: 12px;
  color: var(--fg-4);
}

.muted {
  font-size: 12.5px;
  color: var(--fg-3);
}

.is-live {
  color: var(--crit);
}

.state__icon.is-ok {
  color: var(--ok);
}

@media (max-width: 700px) {
  .tiles {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>

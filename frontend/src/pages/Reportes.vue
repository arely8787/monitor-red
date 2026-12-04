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
          :disabled="estado !== 'listo' || !reporte || reporte.resumen.incidentes === 0"
          download
          :href="urlCsv ?? undefined"
          prepend-icon="mdi-download"
        >
          Descargar CSV
        </v-btn>
      </div>
    </div>

    <div class="filters">
      <v-select
        v-model="equipo"
        class="filters__field"
        clearable
        density="compact"
        :disabled="equipos === null"
        hide-details
        :items="opcionesEquipo"
        :label="equipos === null ? 'Equipo (no se pudo cargar la lista)' : 'Todos los equipos'"
      />
    </div>

    <p class="note is-muted method">
      <v-icon icon="mdi-information-outline" size="15" />

      <span>
        Lo calcula el servidor con las alertas de caída del rango. El tiempo caído va desde que el monitoreo confirmó la caída hasta que se resolvió
        (o hasta ahora, si sigue abierta), recortado al rango. No cuenta los primeros fallos antes de confirmar ni los resultados indeterminados.
      </span>
    </p>

    <div v-if="estado === 'cargando'" class="skeleton" style="padding: 0;">
      <span v-for="i in 3" :key="i" class="skeleton__row" :style="{ '--i': i, height: i === 1 ? '96px' : '160px' }" />
    </div>

    <v-card v-else-if="estado === 'error' || !reporte" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title">No pudimos armar el reporte.</div>
      <p class="state__text">{{ error }}</p>
      <v-btn class="btn-ghost" @click="cargar">Reintentar</v-btn>
    </v-card>

    <template v-else>
      <!-- Resumen (de todo el rango, no solo de la página) -->
      <div class="tiles">
        <div class="tile">
          <span class="tile__n font-display tabular" :class="{ 'is-crit': reporte.resumen.incidentes > 0 }">{{ reporte.resumen.incidentes }}</span>
          <span class="tile__l">{{ reporte.resumen.incidentes === 1 ? 'Incidente' : 'Incidentes' }}</span>
        </div>

        <div class="tile">
          <span class="tile__n font-display tabular">{{ reporte.resumen.equiposAfectados }}</span>
          <span class="tile__l">{{ reporte.resumen.equiposAfectados === 1 ? 'Equipo afectado' : 'Equipos afectados' }}</span>
        </div>

        <div class="tile">
          <span class="tile__n font-display tabular">{{ reporte.resumen.incidentes > 0 ? fmtMs(reporte.resumen.msTotal) : '0' }}</span>
          <span class="tile__l">Tiempo caído (suma)</span>
        </div>

        <div class="tile">
          <span class="tile__n font-display tabular">{{ reporte.resumen.masLargo ? fmtMs(reporte.resumen.masLargo.ms) : '—' }}</span>
          <span class="tile__l">{{ reporte.resumen.masLargo ? `Más largo · ${reporte.resumen.masLargo.dispositivo}` : 'Incidente más largo' }}</span>
        </div>
      </div>

      <v-card v-if="reporte.resumen.incidentes === 0" class="state">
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
            :items="reporte.porEquipo"
            :items-per-page="-1"
          >
            <template #item.dispositivo="{ item }">
              <router-link v-if="item.deviceId !== null" class="who" :to="`/dispositivos/${item.deviceId}`">{{ item.dispositivo }}</router-link>
              <span v-else class="who">{{ item.dispositivo }} <span class="who__sub">· equipo eliminado</span></span>
            </template>

            <template #item.msTotal="{ item }">
              <span class="font-mono">{{ fmtMs(item.msTotal) }}</span>
            </template>

            <template #item.msMax="{ item }">
              <span class="font-mono">{{ fmtMs(item.msMax) }}</span>
            </template>

            <template #item.ultimoInicio="{ item }">
              <span class="font-mono muted">{{ fechaCorta(item.ultimoInicio) }}</span>
            </template>
          </v-data-table>
        </v-card>

        <!-- Incidentes (paginados) -->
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
              <router-link class="who" :to="`/alertas?estado=todas&alerta=${item.id}`">
                {{ item.dispositivo }}
                <span class="who__sub">#{{ item.id }} · {{ tipoAlerta(item.tipo) }}<template v-if="resolucionTexto(item)"> · {{ resolucionTexto(item) }}</template></span>
              </router-link>
            </template>

            <template #item.inicio="{ item }">
              <span class="font-mono muted">{{ fechaCorta(item.inicio) }}</span>
            </template>

            <template #item.fin="{ item }">
              <span v-if="item.resolvedAt" class="font-mono muted">{{ fechaCorta(item.resolvedAt) }}</span>
              <span v-else class="pill pill--crit">Sigue abierta</span>
            </template>

            <template #item.msEnRango="{ item }">
              <span class="font-mono" :class="{ 'is-live': !item.resolvedAt }">{{ fmtMs(item.msEnRango) }}</span>
            </template>
          </v-data-table>

          <div v-if="reporte.nextCursor !== null" class="more">
            <v-btn class="btn-ghost" :loading="cargandoMas" @click="cargarMas">
              Cargar más ({{ incidentes.length }} de {{ reporte.resumen.incidentes }})
            </v-btn>
          </div>
        </v-card>
      </template>
    </template>
  </AppFrame>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
  import { resolucionTexto, tipoAlerta } from '@/api/alertas'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { type Dispositivo, dispositivosApi } from '@/api/dispositivos'
  import { type IncidenteReporte, type ReporteIncidentes, reportesApi } from '@/api/reportes'
  import AppFrame from '@/components/AppFrame.vue'
  import SegmentedControl from '@/components/SegmentedControl.vue'
  import Swal from '@/lib/swal'
  import { duracion, fechaCorta } from '@/lib/tiempo'

  /*
   * Reporte de incidentes calculado por el servidor (GET /api/reportes).
   * La primera página se pide con desde = ahora − rango y sin hasta; las
   * siguientes reutilizan el desde y el hasta que devolvió la primera, para
   * que todas usen el mismo corte. El CSV lo genera el servidor.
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

  /* Filtro por equipo */
  const equipo = ref<number | null>(null)
  const equipos = ref<Dispositivo[] | null>([])
  const opcionesEquipo = computed(() => (equipos.value ?? []).map(d => ({ title: d.nombre, value: d.id })))

  const reporte = ref<ReporteIncidentes | null>(null)
  const incidentes = ref<IncidenteReporte[]>([])
  const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const error = ref('')
  const cargandoMas = ref(false)
  let ctrl: AbortController | null = null

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  const deviceId = () => equipo.value ?? undefined

  async function cargar () {
    ctrl?.abort()
    ctrl = new AbortController()
    const signal = ctrl.signal
    estado.value = 'cargando'
    try {
      const desde = new Date(Date.now() - rangoMs[rango.value]).toISOString()
      const r = await reportesApi.pagina({ desde, deviceId: deviceId(), limit: 100 }, signal)
      if (signal.aborted) return
      reporte.value = r
      incidentes.value = r.items
      estado.value = 'listo'
    } catch (error_) {
      if (signal.aborted) return
      error.value = textoError(error_)
      estado.value = 'error'
    }
  }

  async function cargarMas () {
    const r = reporte.value
    if (!r || r.nextCursor === null) return
    cargandoMas.value = true
    try {
      const p = await reportesApi.pagina({ desde: r.desde, hasta: r.hasta, deviceId: deviceId(), cursor: r.nextCursor, limit: 100 })
      const vistos = new Set(incidentes.value.map(i => i.id))
      incidentes.value.push(...p.items.filter(i => !vistos.has(i.id)))
      reporte.value = { ...r, nextCursor: p.nextCursor }
    } catch (error_) {
      Swal.fire({ toast: true, icon: 'error', title: textoError(error_) })
    } finally {
      cargandoMas.value = false
    }
  }

  /** El CSV del mismo rango y corte que se ve en pantalla. */
  const urlCsv = computed(() => {
    const r = reporte.value
    return r ? reportesApi.urlCsv({ desde: r.desde, hasta: r.hasta, deviceId: deviceId() }) : null
  })

  watch([rango, equipo], cargar)
  onMounted(async () => {
    cargar()
    try {
      equipos.value = await dispositivosApi.listar()
    } catch {
      equipos.value = null
    }
  })
  onBeforeUnmount(() => ctrl?.abort())

  const fmtMs = (ms: number) => duracion(new Date(0).toISOString(), ms, false)

  const headersEquipo = [
    { title: 'Equipo', key: 'dispositivo' },
    { title: 'Incidentes', key: 'incidentes', align: 'end' },
    { title: 'Tiempo caído', key: 'msTotal', align: 'end' },
    { title: 'Más largo', key: 'msMax', align: 'end' },
    { title: 'Último', key: 'ultimoInicio', align: 'end' },
  ] as const

  const headersIncidente = [
    { title: 'Equipo', key: 'dispositivo', sortable: false },
    { title: 'Inicio', key: 'inicio', sortable: false },
    { title: 'Fin', key: 'fin', sortable: false },
    { title: 'Tiempo en el rango', key: 'msEnRango', sortable: false, align: 'end' },
  ] as const
</script>

<style scoped>
.method {
  margin: -6px 0 18px;
}

.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 14px;
}

.filters__field {
  flex: 0 1 280px;
  min-width: 200px;
}

.more {
  display: flex;
  justify-content: center;
  padding: 14px;
  border-top: 1px solid var(--line);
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
  background: rgba(var(--tint), 0.03);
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

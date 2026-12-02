<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="page-head">
      <div>
        <div class="page-eyebrow eyebrow">
          03 · Operación<template v-if="actualizado !== null && estado !== 'error'"> · {{ resumenActivas }}</template>
          <template v-if="actualizado"> · actualizado {{ hace(new Date(actualizado).toISOString(), ahora) }}</template>
        </div>

        <h1 class="page-title">Alertas</h1>
        <p class="page-sub font-serif">Todo lo que se salió de lo normal.</p>
      </div>

      <v-btn class="btn-ghost" density="comfortable" :loading="actualizando && estado === 'listo'" @click="actualizarAhora">
        <v-icon icon="mdi-refresh" size="16" start />
        Actualizar
      </v-btn>
    </div>

    <!-- Una actualización falló: se conserva lo último bueno y se avisa. -->
    <p v-if="errorRefresco" class="note is-warn refresh-warn">
      <v-icon icon="mdi-sync-alert" size="15" />
      No pudimos actualizar: {{ errorRefresco }} Mostramos los últimos datos recibidos.
    </p>

    <!-- Abiertas ahora: totales reales (todas las páginas de /alertas/activas). También filtra. -->
    <div v-if="actualizado !== null && estado !== 'error'" aria-label="Alertas abiertas ahora" class="tally">
      <button
        v-for="t in tallies"
        :key="t.clave"
        :aria-pressed="tallyActivo(t.severidad)"
        class="tally__item"
        :class="[`is-${t.tono}`, { 'is-on': tallyActivo(t.severidad), 'is-zero': t.n === 0 }]"
        type="button"
        @click="elegirTally(t.severidad)"
      >
        <span class="tally__n font-display tabular">{{ t.n }}</span>
        <span class="tally__l"><i class="dot" :class="`dot--${t.tono}`" />{{ t.label }}</span>
      </button>
    </div>

    <!-- Filtros: viajan al backend, no se aplican sobre una sola página. -->
    <div class="toolbar">
      <SegmentedControl v-model="filtroEstado" :options="opcionesEstado" />

      <v-select
        v-model="filtroSeveridad"
        class="toolbar__field"
        clearable
        density="compact"
        hide-details
        :items="opcionesSeveridad"
        label="Severidad"
      />

      <v-autocomplete
        v-model="filtroEquipo"
        class="toolbar__field toolbar__field--wide"
        clearable
        density="compact"
        :disabled="equipos === null"
        hide-details
        :items="opcionesEquipo"
        :label="equipos === null ? 'Equipo (no se pudo cargar la lista)' : 'Equipo'"
        no-data-text="Sin equipos"
      />
    </div>

    <!-- Error de carga: distinto de "no hay alertas" -->
    <v-card v-if="estado === 'error'" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title">No pudimos cargar las alertas.</div>
      <p class="state__text">{{ error }}</p>
      <v-btn class="btn-ghost" @click="recargar">Reintentar</v-btn>
    </v-card>

    <!-- Sin resultados: buena noticia, no error -->
    <v-card v-else-if="estado === 'listo' && items.length === 0" class="state">
      <template v-if="hayFiltrosExtra">
        <v-icon class="state__icon" icon="mdi-filter-off-outline" size="28" />
        <div class="state__title">Ninguna alerta coincide con el filtro.</div>
        <p class="state__text">Prueba con otra severidad u otro equipo, o mira todas las alertas.</p>
        <v-btn class="btn-ghost" @click="quitarFiltros">Quitar filtros</v-btn>
      </template>

      <template v-else-if="filtroEstado === 'abierta'">
        <v-icon class="state__icon is-ok" icon="mdi-check-circle-outline" size="28" />
        <div class="state__title">Sin alertas abiertas.</div>

        <p class="state__text">
          Si el monitoreo confirma una caída, la alerta aparecerá aquí sola: esta lista se actualiza cada 30 segundos. El estado actual de cada equipo está en Dispositivos.
        </p>

        <div class="d-flex ga-2 flex-wrap">
          <v-btn class="btn-ghost" @click="filtroEstado = 'todas'">Ver historial</v-btn>
          <v-btn class="btn-ghost" to="/dispositivos">Ir a Dispositivos</v-btn>
        </div>
      </template>

      <template v-else-if="filtroEstado === 'resuelta'">
        <v-icon class="state__icon" icon="mdi-history" size="28" />
        <div class="state__title">Todavía no hay alertas resueltas.</div>
        <p class="state__text">Cuando una alerta se cierre (sola o a mano) quedará registrada aquí.</p>
      </template>

      <template v-else>
        <v-icon class="state__icon" icon="mdi-bell-sleep-outline" size="28" />
        <div class="state__title">Todavía no hay alertas registradas.</div>

        <p class="state__text">
          Las alertas se abren solas cuando un equipo monitoreado deja de responder varias veces seguidas, y se resuelven cuando vuelve a responder.
        </p>
      </template>
    </v-card>

    <!-- Lista -->
    <v-card v-else>
      <v-data-table
        class="bg-transparent alert-table"
        :headers="headers"
        hide-default-footer
        :items="items"
        :items-per-page="-1"
        :loading="estado === 'cargando'"
        :row-props="filaProps"
        @click:row="(_: Event, { item }: { item: Alerta }) => abrir(item.id)"
      >
        <template #loading>
          <div class="skeleton">
            <span v-for="i in 5" :key="i" class="skeleton__row" :style="{ '--i': i }" />
          </div>
        </template>

        <template #item.dispositivo="{ item }">
          <div class="who">
            <router-link
              v-if="item.deviceId !== null"
              class="who__name who__name--link"
              :to="`/dispositivos/${item.deviceId}`"
              @click.stop
            >
              {{ item.dispositivo }}
            </router-link>

            <span v-else class="who__name">{{ item.dispositivo }}</span>

            <span class="who__sub">
              {{ tipoAlerta(item.tipo) }}<template v-if="item.deviceId === null"> · equipo eliminado</template>
            </span>
          </div>
        </template>

        <template #item.severidad="{ item }">
          <span class="pill" :class="`pill--${severidadInfo[item.severidad].tono}`">{{ severidadInfo[item.severidad].label }}</span>
        </template>

        <template #item.inicio="{ item }">
          <!-- Si falta espacio, la hora baja a un segundo renglón (nunca se parte la fecha). -->
          <span class="when__main font-mono">
            <span class="nw">{{ fechaCorta(item.inicio).split(', ')[0] }},</span> <span class="nw">{{ fechaCorta(item.inicio).split(', ')[1] }}</span>
          </span>
        </template>

        <template #item.duracion="{ item }">
          <span class="dur font-mono tabular" :class="{ 'is-live': item.estado === 'abierta' }">
            {{ duracion(item.inicio, item.resolvedAt ? Date.parse(item.resolvedAt) : ahora, false) }}
          </span>
        </template>

        <template #item.estado="{ item }">
          <span class="when">
            <span class="pill" :class="item.estado === 'abierta' ? 'pill--crit' : 'pill--mute'">
              {{ item.estado === 'abierta' ? 'Abierta' : 'Resuelta' }}
            </span>

            <span v-if="item.resolvedAt" class="when__sub" :title="fechaCorta(item.resolvedAt)">{{ hace(item.resolvedAt, ahora) }}</span>
          </span>
        </template>

        <template #item.ticket="{ item }">
          <span v-if="tickets[item.id] === undefined" class="tk is-loading">…</span>
          <span v-else-if="tickets[item.id] === null" class="tk is-none">Sin ticket</span>

          <router-link
            v-else
            class="tk"
            :to="`/tickets?ticket=${tickets[item.id]!.id}`"
            @click.stop
          >
            #{{ tickets[item.id]!.id }} · {{ tickets[item.id]!.estado }}
          </router-link>
        </template>

        <template #item.actions="{ item }">
          <div class="row-actions d-flex ga-1 justify-end">
            <v-btn
              aria-label="Ver detalle de la alerta"
              icon="mdi-eye-outline"
              size="x-small"
              variant="text"
              @click.stop="abrir(item.id)"
            />

            <v-btn
              v-if="esAdmin && item.estado === 'abierta'"
              aria-label="Resolver alerta"
              icon="mdi-check-circle-outline"
              :loading="resolviendo === item.id"
              size="x-small"
              variant="text"
              @click.stop="resolver(item)"
            />
          </div>
        </template>
      </v-data-table>

      <div v-if="siguiente !== null && estado === 'listo'" class="more">
        <v-btn class="btn-ghost" :disabled="actualizando" :loading="cargandoMas" @click="cargarMas">Cargar más alertas</v-btn>
      </div>
    </v-card>

    <!-- ───────── Detalle ───────── -->
    <v-dialog v-model="dlg" max-width="520">
      <v-card>
        <template v-if="detalle.estado === 'cargando'">
          <v-card-text>
            <div class="skeleton" style="padding: 0;">
              <span v-for="i in 3" :key="i" class="skeleton__row" :style="{ '--i': i }" />
            </div>
          </v-card-text>
        </template>

        <template v-else-if="detalle.estado === 'no-existe' || detalle.estado === 'error'">
          <v-card-title>{{ detalle.estado === 'no-existe' ? 'Alerta no encontrada' : 'No pudimos abrir la alerta' }}</v-card-title>

          <v-card-text>
            <p class="state__text">
              {{ detalle.estado === 'no-existe' ? `No existe la alerta #${detalle.id}. Puede que se haya eliminado o que el enlace esté mal.` : detalle.error }}
            </p>
          </v-card-text>

          <v-card-actions>
            <v-spacer />
            <v-btn color="secondary" variant="plain" @click="dlg = false">Cerrar</v-btn>
          </v-card-actions>
        </template>

        <template v-else-if="detalle.alerta">
          <v-card-title class="dlg-title">
            <span>Alerta #{{ detalle.alerta.id }}</span>
            <span class="pill" :class="`pill--${severidadInfo[detalle.alerta.severidad].tono}`">{{ severidadInfo[detalle.alerta.severidad].label }}</span>
          </v-card-title>

          <v-card-text>
            <div class="facts">
              <div class="facts__row facts__row--full">
                <dt class="eyebrow">Equipo</dt>

                <dd>
                  <router-link v-if="detalle.alerta.deviceId !== null" class="facts__link" :to="`/dispositivos/${detalle.alerta.deviceId}`">
                    {{ detalle.alerta.dispositivo }} <v-icon icon="mdi-arrow-right" size="13" />
                  </router-link>

                  <template v-else>
                    {{ detalle.alerta.dispositivo }}
                    <span class="facts__hint">El equipo se eliminó del inventario; se conserva el nombre que tenía al abrirse la alerta.</span>
                  </template>
                </dd>
              </div>

              <div class="facts__row facts__row--full">
                <dt class="eyebrow">Tipo</dt>

                <dd>
                  {{ tipoAlerta(detalle.alerta.tipo) }}
                  <span v-if="detalle.alerta.tipo === 'caida_disponibilidad'" class="facts__hint">El equipo dejó de responder al sondeo varias veces seguidas.</span>
                </dd>
              </div>

              <div class="facts__row">
                <dt class="eyebrow">Inicio</dt>
                <dd class="font-mono">{{ fechaCorta(detalle.alerta.inicio) }}</dd>
              </div>

              <div class="facts__row">
                <dt class="eyebrow">{{ detalle.alerta.estado === 'abierta' ? 'Lleva abierta' : 'Duró' }}</dt>

                <dd class="font-mono tabular" :class="{ 'is-live': detalle.alerta.estado === 'abierta' }">
                  {{ duracion(detalle.alerta.inicio, detalle.alerta.resolvedAt ? Date.parse(detalle.alerta.resolvedAt) : ahoraFino) }}
                </dd>
              </div>

              <div class="facts__row">
                <dt class="eyebrow">Estado</dt>

                <dd>
                  <span class="pill" :class="detalle.alerta.estado === 'abierta' ? 'pill--crit' : 'pill--mute'">
                    {{ detalle.alerta.estado === 'abierta' ? 'Abierta' : 'Resuelta' }}
                  </span>
                </dd>
              </div>

              <div class="facts__row">
                <dt class="eyebrow">Resuelta</dt>
                <dd class="font-mono">{{ detalle.alerta.resolvedAt ? fechaCorta(detalle.alerta.resolvedAt) : 'Sigue abierta' }}</dd>
              </div>

              <div class="facts__row facts__row--full">
                <dt class="eyebrow">Ticket</dt>

                <dd>
                  <template v-if="detalle.ticket === undefined">…</template>

                  <router-link v-else-if="detalle.ticket" class="facts__link" :to="`/tickets?ticket=${detalle.ticket.id}`">
                    #{{ detalle.ticket.id }} · {{ detalle.ticket.estado }} · {{ detalle.ticket.asignadoNombre ?? 'sin asignar' }}
                    <v-icon icon="mdi-arrow-right" size="13" />
                  </router-link>

                  <template v-else-if="detalle.ticket === null">Sin ticket vinculado</template>
                  <template v-else>{{ detalle.ticketError }}</template>
                </dd>
              </div>
            </div>
          </v-card-text>

          <v-card-actions>
            <v-btn color="secondary" variant="plain" @click="dlg = false">Cerrar</v-btn>
            <v-spacer />

            <v-btn
              v-if="esAdmin && detalle.alerta.estado === 'abierta'"
              color="primary"
              :loading="resolviendo === detalle.alerta.id"
              @click="resolver(detalle.alerta)"
            >
              Resolver alerta
            </v-btn>
          </v-card-actions>
        </template>
      </v-card>
    </v-dialog>
  </AppFrame>
</template>

<script lang="ts" setup>
  import type { Dispositivo } from '@/api/dispositivos'
  import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { type Alerta, alertasApi, type EstadoAlerta, type FiltrosAlertas, type Severidad, severidadInfo, tipoAlerta } from '@/api/alertas'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { dispositivosApi } from '@/api/dispositivos'
  import { type Ticket, ticketsApi } from '@/api/tickets'
  import AppFrame from '@/components/AppFrame.vue'
  import SegmentedControl from '@/components/SegmentedControl.vue'
  import { refrescarResumenRed } from '@/composables/useResumenRed'
  import { useSesion } from '@/composables/useSesion'
  import Swal from '@/lib/swal'
  import { duracion, fechaCorta, hace } from '@/lib/tiempo'

  /*
   * Alertas reales (docs/API_CONTRACT.md, "Alertas implementadas").
   *
   * - La lista usa GET /api/alertas con cursor ("cargar más") y los filtros
   *   viajan como query al backend.
   * - El resumen de abiertas usa GET /api/alertas/activas recorriendo todas
   *   las páginas, para que los conteos sean totales reales.
   * - Se actualiza cada 30 s sin peticiones superpuestas, con pausa en la
   *   pestaña oculta y alto al cerrar sesión (mismo patrón que useTablero).
   * - Los filtros y la alerta abierta viven en la URL para poder enlazarlos.
   */

  const INTERVALO_MS = 30_000
  const PAGINAS_MAX = 20

  const sesion = useSesion()
  const { esAdmin } = sesion
  const route = useRoute()
  const router = useRouter()

  /* ───── Filtros en la URL ───── */
  type VistaEstado = EstadoAlerta | 'todas'

  const q = (k: string) => (typeof route.query[k] === 'string' ? route.query[k] as string : '')

  function ponerQuery (cambios: Record<string, string | undefined>) {
    const query = { ...route.query }
    for (const [k, v] of Object.entries(cambios)) {
      if (v === undefined || v === '') delete query[k]
      else query[k] = v
    }
    router.replace({ query })
  }

  const filtroEstado = computed<VistaEstado>({
    get: () => (['resuelta', 'todas'].includes(q('estado')) ? q('estado') as VistaEstado : 'abierta'),
    set: v => ponerQuery({ estado: v === 'abierta' ? undefined : v }),
  })
  const filtroSeveridad = computed<Severidad | null>({
    get: () => ((['critica', 'advertencia', 'info'] as string[]).includes(q('severidad')) ? q('severidad') as Severidad : null),
    set: v => ponerQuery({ severidad: v ?? undefined }),
  })
  const filtroEquipo = computed<number | null>({
    get: () => (/^\d+$/.test(q('deviceId')) ? Number(q('deviceId')) : null),
    set: v => ponerQuery({ deviceId: v === null || v === undefined ? undefined : String(v) }),
  })

  const filtrosApi = computed<FiltrosAlertas>(() => ({
    estado: filtroEstado.value === 'todas' ? undefined : filtroEstado.value,
    severidad: filtroSeveridad.value ?? undefined,
    deviceId: filtroEquipo.value ?? undefined,
  }))
  const hayFiltrosExtra = computed(() => filtroSeveridad.value !== null || filtroEquipo.value !== null)

  function quitarFiltros () {
    ponerQuery({ severidad: undefined, deviceId: undefined })
  }

  const opcionesEstado: { label: string, value: VistaEstado }[] = [
    { label: 'Abiertas', value: 'abierta' },
    { label: 'Resueltas', value: 'resuelta' },
    { label: 'Todas', value: 'todas' },
  ]
  const opcionesSeveridad = (Object.keys(severidadInfo) as Severidad[]).map(v => ({ title: severidadInfo[v].label, value: v }))

  /** Equipos para el filtro. null = no se pudo cargar la lista. */
  const equipos = ref<Dispositivo[] | null>([])
  const opcionesEquipo = computed(() => (equipos.value ?? []).map(d => ({ title: d.nombre, value: d.id })))

  async function cargarEquipos () {
    try {
      equipos.value = await dispositivosApi.listar()
    } catch {
      equipos.value = null
    }
  }

  /* ───── Datos ───── */
  const items = ref<Alerta[]>([])
  const siguiente = ref<number | null>(null)
  const activas = ref<Alerta[]>([])
  /** Ticket vinculado por alerta: undefined = cargando, null = sin ticket. */
  const tickets = reactive<Record<number, Ticket | null | undefined>>({})

  const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const error = ref('')
  const errorRefresco = ref<string | null>(null)
  const actualizado = ref<number | null>(null)
  const actualizando = ref(false)
  const cargandoMas = ref(false)

  let ctrl: AbortController | null = null
  let ctrlTickets: AbortController | null = null
  let timer: number | undefined
  let generacion = 0
  let vivo = true

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  /**
   * Recorre páginas en orden (ID descendente). Sin `hastaId` trae solo la
   * primera; con `hastaId` sigue hasta cubrir lo que ya estaba cargado, para
   * refrescar todo lo visible sin perder lo traído con "cargar más".
   */
  async function recorrer (f: FiltrosAlertas, hastaId: number | null, signal: AbortSignal) {
    const out: Alerta[] = []
    let cursor: number | null = null
    for (let i = 0; i < PAGINAS_MAX; i++) {
      const p = await alertasApi.pagina({ ...f, cursor, limit: hastaId === null ? 50 : 100 }, signal)
      out.push(...p.items)
      cursor = p.nextCursor
      const ultimo = p.items.at(-1)?.id
      if (cursor === null || hastaId === null || ultimo === undefined || ultimo <= hastaId) break
    }
    return { items: out, siguiente: cursor }
  }

  /**
   * Una vuelta de actualización. `reiniciar` (cambio de filtros o reintento)
   * cancela lo que esté en curso y empieza de cero; un sondeo normal nunca
   * se superpone con otro ni con "cargar más".
   */
  async function vuelta (reiniciar = false) {
    if (!vivo || sesion.estado.value !== 'autenticado') return
    if (!reiniciar && (actualizando.value || cargandoMas.value)) {
      programar()
      return
    }
    ctrl?.abort()
    const mia = ++generacion
    ctrl = new AbortController()
    const signal = ctrl.signal
    clearTimeout(timer)
    actualizando.value = true
    if (reiniciar) {
      estado.value = 'cargando'
      items.value = []
      siguiente.value = null
      errorRefresco.value = null
    }
    const hastaId = reiniciar || items.value.length === 0 ? null : items.value.at(-1)!.id
    try {
      const [act, lista] = await Promise.all([
        alertasApi.activas(signal),
        recorrer(filtrosApi.value, hastaId, signal),
      ])
      if (mia !== generacion) return
      activas.value = act
      items.value = lista.items
      siguiente.value = lista.siguiente
      estado.value = 'listo'
      errorRefresco.value = null
      actualizado.value = Date.now()
      cargarTickets()
      refrescarDetalle()
      // Si la lista de equipos falló antes (backend caído), se reintenta ahora que responde.
      if (equipos.value === null) cargarEquipos()
    } catch (error_) {
      if (mia !== generacion || signal.aborted) return
      if (estado.value === 'listo') {
        errorRefresco.value = textoError(error_)
      } else {
        error.value = textoError(error_)
        estado.value = 'error'
      }
    } finally {
      if (mia === generacion) {
        actualizando.value = false
        programar()
      }
    }
  }

  function programar () {
    clearTimeout(timer)
    if (!vivo || document.hidden) return
    timer = window.setTimeout(() => vuelta(), INTERVALO_MS)
  }

  function recargar () {
    vuelta(true)
  }

  function actualizarAhora () {
    if (estado.value !== 'listo') {
      recargar()
      return
    }
    if (!actualizando.value) vuelta()
  }

  async function cargarMas () {
    if (siguiente.value === null || actualizando.value) return
    cargandoMas.value = true
    const mia = generacion
    try {
      const p = await alertasApi.pagina({ ...filtrosApi.value, cursor: siguiente.value, limit: 50 })
      if (mia !== generacion) return
      const vistos = new Set(items.value.map(a => a.id))
      items.value.push(...p.items.filter(a => !vistos.has(a.id)))
      siguiente.value = p.nextCursor
      cargarTickets()
    } catch (error_) {
      Swal.fire({ toast: true, icon: 'error', title: textoError(error_) })
    } finally {
      cargandoMas.value = false
    }
  }

  /**
   * Ticket de cada alerta (uno por alerta, según el contrato), de cuatro en
   * cuatro. Solo se piden los que faltan.
   */
  async function cargarTickets () {
    ctrlTickets?.abort()
    ctrlTickets = new AbortController()
    const signal = ctrlTickets.signal
    const cola = items.value.map(a => a.id).filter(id => tickets[id] === undefined)
    const trabajador = async () => {
      while (cola.length > 0 && !signal.aborted) {
        const id = cola.shift()!
        try {
          const p = await ticketsApi.pagina({ alertId: id, limit: 1 }, signal)
          tickets[id] = p.items[0] ?? null
        } catch {
          // Sin dato no se inventa: se queda como "sin ticket" en la lista y el detalle lo reintenta.
          if (!signal.aborted) tickets[id] = null
        }
      }
    }
    await Promise.all([trabajador(), trabajador(), trabajador(), trabajador()])
  }

  function onVisible () {
    if (document.hidden) {
      clearTimeout(timer)
      return
    }
    if (!actualizado.value || Date.now() - actualizado.value >= INTERVALO_MS) vuelta()
    else programar()
  }

  function detener () {
    vivo = false
    clearTimeout(timer)
    ctrl?.abort()
    ctrlTickets?.abort()
    ctrlDetalle?.abort()
  }

  // Cerrar sesión detiene el sondeo.
  watch(() => sesion.estado.value, e => {
    if (e !== 'autenticado') detener()
  })

  // Cambiar un filtro recarga desde la primera página.
  watch(() => JSON.stringify(filtrosApi.value), () => vuelta(true))

  /* ───── Relojes ───── */
  const ahora = ref(Date.now())
  const ahoraFino = ref(Date.now())
  let reloj: number | undefined
  let relojFino: number | undefined

  onMounted(() => {
    vuelta(true)
    cargarEquipos()
    document.addEventListener('visibilitychange', onVisible)
    reloj = window.setInterval(() => (ahora.value = Date.now()), 15_000)
  })
  onBeforeUnmount(() => {
    detener()
    document.removeEventListener('visibilitychange', onVisible)
    clearInterval(reloj)
    clearInterval(relojFino)
  })

  /* ───── Resumen de abiertas ───── */
  const conteo = computed(() => {
    const c: Record<Severidad, number> = { critica: 0, advertencia: 0, info: 0 }
    for (const a of activas.value) c[a.severidad] = (c[a.severidad] ?? 0) + 1
    return c
  })

  const tallies = computed(() => [
    { clave: 'todas', severidad: null, n: activas.value.length, label: 'Abiertas ahora', tono: activas.value.length > 0 ? 'crit' : 'ok' },
    ...(Object.keys(severidadInfo) as Severidad[]).map(s => ({
      clave: s,
      severidad: s,
      n: conteo.value[s],
      label: s === 'critica' ? 'Críticas' : (s === 'advertencia' ? 'Advertencias' : 'Informativas'),
      tono: severidadInfo[s].tono,
    })),
  ] as { clave: string, severidad: Severidad | null, n: number, label: string, tono: string }[])

  const tallyActivo = (s: Severidad | null) => filtroEstado.value === 'abierta' && filtroSeveridad.value === s && filtroEquipo.value === null

  function elegirTally (s: Severidad | null) {
    if (tallyActivo(s) && s !== null) {
      ponerQuery({ severidad: undefined })
      return
    }
    ponerQuery({ estado: undefined, severidad: s ?? undefined, deviceId: undefined })
  }

  const resumenActivas = computed(() => {
    const n = activas.value.length
    if (n === 0) return 'sin alertas abiertas'
    return n === 1 ? '1 abierta' : `${n} abiertas`
  })

  const headers = [
    { title: 'Equipo', key: 'dispositivo', sortable: false, minWidth: '150px' },
    { title: 'Severidad', key: 'severidad', sortable: false },
    { title: 'Inicio', key: 'inicio', sortable: false },
    { title: 'Duración', key: 'duracion', sortable: false },
    { title: 'Estado', key: 'estado', sortable: false },
    { title: 'Ticket', key: 'ticket', sortable: false },
    { title: '', key: 'actions', sortable: false, align: 'end' },
  ] as const

  const filaProps = ({ item }: { item: Alerta }) => ({ class: { 'is-open': item.estado === 'abierta' } })

  /* ───── Detalle (?alerta=ID) ───── */
  const detalle = reactive<{
    id: number | null
    estado: 'cerrado' | 'cargando' | 'listo' | 'no-existe' | 'error'
    alerta: Alerta | null
    ticket: Ticket | null | undefined | false
    error: string
    ticketError: string
  }>({ id: null, estado: 'cerrado', alerta: null, ticket: undefined, error: '', ticketError: '' })
  let ctrlDetalle: AbortController | null = null

  const dlg = computed({
    get: () => detalle.estado !== 'cerrado',
    set: v => {
      if (!v) ponerQuery({ alerta: undefined })
    },
  })

  function abrir (id: number) {
    ponerQuery({ alerta: String(id) })
  }

  async function cargarDetalle (id: number) {
    ctrlDetalle?.abort()
    ctrlDetalle = new AbortController()
    const signal = ctrlDetalle.signal
    detalle.id = id
    detalle.ticket = undefined
    detalle.ticketError = ''
    detalle.error = ''
    // Si ya está en la lista se muestra de inmediato y se confirma con el servidor.
    const local = items.value.find(a => a.id === id) ?? null
    detalle.alerta = local
    detalle.estado = local ? 'listo' : 'cargando'
    try {
      const [a, p] = await Promise.all([
        alertasApi.obtener(id, signal),
        ticketsApi.pagina({ alertId: id, limit: 1 }, signal).catch((error_: unknown) => {
          if (!signal.aborted) detalle.ticketError = textoError(error_)
          return null
        }),
      ])
      if (signal.aborted) return
      detalle.alerta = a
      reemplazar(a)
      detalle.ticket = p === null ? false : (p.items[0] ?? null)
      if (p !== null) tickets[id] = p.items[0] ?? null
      detalle.estado = 'listo'
    } catch (error_) {
      if (signal.aborted) return
      if (error_ instanceof ApiError && error_.tipo === 'no-encontrado') {
        detalle.estado = 'no-existe'
        items.value = items.value.filter(x => x.id !== id)
      } else if (local) {
        // Se queda la versión de la lista; el ticket sale de lo ya conocido o se explica el fallo.
        const conocido = tickets[id]
        detalle.ticket = conocido === undefined ? false : conocido
        detalle.ticketError = textoError(error_)
      } else {
        detalle.error = textoError(error_)
        detalle.estado = 'error'
      }
    }
  }

  /**
   * Tras un sondeo, el detalle abierto toma la versión nueva de su alerta.
   * Si ya no está en la lista (p. ej. se resolvió sola con el filtro
   * "Abiertas"), se consulta directo para no mostrar un estado viejo.
   */
  async function refrescarDetalle () {
    if (detalle.estado !== 'listo' || !detalle.alerta) return
    const id = detalle.alerta.id
    const nueva = items.value.find(a => a.id === id)
    if (nueva) {
      detalle.alerta = nueva
      return
    }
    if (detalle.alerta.estado !== 'abierta') return
    try {
      const a = await alertasApi.obtener(id, ctrlDetalle?.signal)
      if (detalle.alerta?.id === id) detalle.alerta = a
    } catch {
      // Sin respuesta se conserva lo último conocido; el aviso de refresco ya lo explica.
    }
  }

  watch(() => q('alerta'), v => {
    if (/^\d+$/.test(v)) {
      cargarDetalle(Number(v))
      clearInterval(relojFino)
      ahoraFino.value = Date.now()
      relojFino = window.setInterval(() => (ahoraFino.value = Date.now()), 1000)
    } else {
      ctrlDetalle?.abort()
      clearInterval(relojFino)
      detalle.estado = 'cerrado'
      detalle.id = null
    }
  }, { immediate: true })

  /* ───── Resolver (solo admin; el backend también lo exige) ───── */
  const resolviendo = ref<number | null>(null)

  function reemplazar (a: Alerta) {
    const i = items.value.findIndex(x => x.id === a.id)
    if (i === -1) return
    // Con el filtro "Abiertas", una alerta resuelta sale de la lista.
    if (filtroEstado.value === 'abierta' && a.estado !== 'abierta') items.value.splice(i, 1)
    else items.value[i] = a
  }

  async function resolver (a: Alerta) {
    const res = await Swal.fire({
      // titleText: el nombre del equipo viene del inventario y se muestra como texto, nunca como HTML.
      titleText: `¿Resolver la alerta de ${a.dispositivo}?`,
      html: `<p>Se marcará como resuelta ahora.</p>
        <p>Si el equipo sigue sin responder, esta caída no volverá a alertar: el monitoreo abrirá una alerta nueva solo cuando el equipo responda de nuevo y vuelva a fallar.</p>
        <p>El ticket vinculado no se cierra solo.</p>`,
      icon: 'question',
      showCancelButton: true,
      confirmButtonText: 'Sí, resolver',
      cancelButtonText: 'Cancelar',
      confirmButtonColor: '#3DCF8E',
    })
    if (!res.isConfirmed) return
    resolviendo.value = a.id
    try {
      const nueva = await alertasApi.resolver(a.id)
      reemplazar(nueva)
      activas.value = activas.value.filter(x => x.id !== a.id)
      if (detalle.alerta?.id === a.id) detalle.alerta = nueva
      Swal.fire({ toast: true, icon: 'success', title: 'Alerta resuelta' })
      refrescarResumenRed()
    } catch (error_) {
      if (error_ instanceof ApiError && error_.tipo === 'prohibido') {
        Swal.fire({
          title: 'No puedes resolver alertas',
          text: 'Solo un administrador puede resolverlas. Si tu rol cambió hace poco, vuelve a entrar para ver tus permisos actuales.',
          icon: 'error',
          confirmButtonText: 'Entendido',
        })
        sesion.cargar(true)
      } else if (error_ instanceof ApiError && error_.tipo === 'no-encontrado') {
        items.value = items.value.filter(x => x.id !== a.id)
        activas.value = activas.value.filter(x => x.id !== a.id)
        Swal.fire({ title: 'La alerta ya no existe', text: 'Se eliminó mientras la veías.', icon: 'info', confirmButtonText: 'Entendido' })
      } else {
        Swal.fire({ title: 'No se pudo resolver', text: textoError(error_), icon: 'error', confirmButtonText: 'Entendido' })
      }
    } finally {
      resolviendo.value = null
    }
  }
</script>

<style scoped>
.refresh-warn {
  margin: -10px 0 18px;
}

/* ── Resumen de abiertas ── */
.tally {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 14px;
}

.tally__item {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
  padding: 14px 16px;
  border-radius: var(--radius);
  text-align: left;
  background: var(--panel);
  box-shadow: inset 0 0 0 1px var(--line);
  transition: box-shadow 0.25s, transform 0.4s var(--ease-spring), background-color 0.25s;
}

.tally__item:hover {
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

.tally__item:active {
  transform: scale(0.98);
}

.tally__item.is-on {
  background: var(--raised);
  box-shadow: inset 0 0 0 1px var(--fg-3);
}

.tally__n {
  font-size: 26px;
  font-weight: 600;
  letter-spacing: -0.05em;
  line-height: 1;
  color: var(--fg-1);
}

.tally__item.is-crit .tally__n { color: var(--crit); }
.tally__item.is-warn .tally__n { color: var(--warn); }
.tally__item.is-ok .tally__n { color: var(--ok); }
.tally__item.is-zero .tally__n { color: var(--fg-3); }
.tally__item.is-zero.is-ok .tally__n { color: var(--ok); }

.tally__l {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 12px;
  color: var(--fg-3);
}

.tally__l .dot {
  width: 6px;
  height: 6px;
}

/* ── Filtros ── */
.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 14px;
  margin-bottom: 16px;
}

.toolbar__field {
  flex: 0 1 200px;
  min-width: 160px;
}

.toolbar__field--wide {
  flex-basis: 260px;
}

/* ── Celdas ── */
.who {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.who__name {
  font-weight: 600;
  font-size: 14px;
  letter-spacing: -0.015em;
  color: var(--fg-1);
  text-decoration: none;
}

.who__name--link {
  transition: color 0.25s;
}

.who__name--link:hover {
  color: var(--accent);
}

.who__sub {
  font-size: 12px;
  color: var(--fg-4);
}

.when {
  display: inline-flex;
  flex-direction: column;
  gap: 3px;
}

.when__main {
  font-size: 13px;
  color: var(--fg-2);
}

.nw {
  white-space: nowrap;
}

.when__sub {
  font-size: 11px;
  color: var(--fg-4);
  white-space: nowrap;
}

.dur {
  font-size: 12.5px;
  color: var(--fg-3);
  white-space: nowrap;
}

.dur.is-live,
.facts dd.is-live {
  color: var(--crit);
}

.tk {
  font-size: 12.5px;
  color: var(--info);
  text-decoration: none;
  white-space: nowrap;
}

/* Tableta: celdas más juntas para que todo quepa sin partir fechas. */
@media (min-width: 600px) and (max-width: 1100px) {
  .alert-table :deep(th),
  .alert-table :deep(td) {
    padding-inline: 8px !important;
  }
}

.tk:hover {
  text-decoration: underline;
}

.tk.is-loading,
.tk.is-none {
  color: var(--fg-4);
}

.tk.is-none:hover {
  text-decoration: none;
}

/* Las abiertas llevan un filo rojo a la izquierda. */
.alert-table :deep(tr.is-open > td:first-child) {
  box-shadow: inset 2px 0 0 var(--crit);
}

.more {
  display: flex;
  justify-content: center;
  padding: 14px;
  border-top: 1px solid var(--line);
}

.state__icon.is-ok {
  color: var(--ok);
}

/* ── Detalle ── */
.dlg-title {
  display: flex !important;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.facts {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px 20px;
  margin: 0;
}

.facts__row {
  min-width: 0;
}

.facts__row--full {
  grid-column: 1 / -1;
}

.facts dt {
  margin-bottom: 6px;
}

.facts dd {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.45;
  color: var(--fg-1);
}

.facts dd.font-mono {
  font-size: 12.5px;
}

.facts__hint {
  display: block;
  margin-top: 3px;
  font-size: 12px;
  color: var(--fg-3);
}

.facts__link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--info);
  text-decoration: none;
}

.facts__link:hover {
  text-decoration: underline;
}

@media (max-width: 700px) {
  .tally {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .toolbar__field,
  .toolbar__field--wide {
    flex: 1 1 100%;
  }
}

@media (max-width: 599px) {
  .alert-table :deep(tr.is-open) {
    box-shadow: inset 2px 0 0 var(--crit);
  }

  .alert-table :deep(tr.is-open > td:first-child) {
    box-shadow: none;
  }

  .when {
    align-items: flex-end;
  }
}
</style>

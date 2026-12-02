<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="page-head">
      <div>
        <div class="page-eyebrow eyebrow">
          04 · Operación<template v-if="conteos"> · {{ conteos.abiertos }} {{ conteos.abiertos === 1 ? 'abierto' : 'abiertos' }} · {{ conteos.enProgreso }} en progreso</template>
        </div>

        <h1 class="page-title">Tickets</h1>
        <p class="page-sub font-serif">Cada problema, con nombre y dueño.</p>
      </div>

      <div class="d-flex ga-2">
        <v-btn class="btn-ghost" density="comfortable" :loading="actualizando && estado === 'listo'" @click="actualizarAhora">
          <v-icon icon="mdi-refresh" size="16" start />
          Actualizar
        </v-btn>

        <v-btn v-if="esAdmin" color="primary" density="comfortable" @click="abrirAlta">
          <v-icon icon="mdi-plus" size="16" start />
          Nuevo ticket
        </v-btn>
      </div>
    </div>

    <p v-if="errorRefresco" class="note is-warn refresh-warn">
      <v-icon icon="mdi-sync-alert" size="15" />
      No pudimos actualizar: {{ errorRefresco }} Mostramos los últimos datos recibidos.
    </p>

    <!-- Filtros: viajan al backend -->
    <div class="toolbar">
      <SegmentedControl v-model="filtroEstado" :options="opcionesEstado" />

      <v-select
        v-model="filtroPrioridad"
        class="toolbar__field"
        clearable
        density="compact"
        hide-details
        :items="prioridades"
        label="Prioridad"
      />

      <v-select
        v-model="filtroResponsable"
        class="toolbar__field toolbar__field--wide"
        clearable
        density="compact"
        hide-details
        :items="opcionesResponsable"
        label="Responsable"
        no-data-text="Sin usuarios"
      />
    </div>

    <p v-if="filtroAlerta !== null" class="note is-info filter-chip">
      <v-icon icon="mdi-link-variant" size="15" />
      <span>Mostrando el ticket de la alerta #{{ filtroAlerta }}.</span>
      <button class="filter-chip__x" type="button" @click="ponerQuery({ alerta: undefined })">Ver todos</button>
    </p>

    <!-- Error de carga -->
    <v-card v-if="estado === 'error'" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title">No pudimos cargar los tickets.</div>
      <p class="state__text">{{ error }}</p>
      <v-btn class="btn-ghost" @click="recargar">Reintentar</v-btn>
    </v-card>

    <v-row v-else dense>
      <!-- Lista -->
      <v-col cols="12" md="6">
        <div v-if="estado === 'cargando'" class="skeleton" style="padding: 0;">
          <span v-for="i in 4" :key="i" class="skeleton__row" :style="{ '--i': i, height: '112px' }" />
        </div>

        <v-card v-else-if="items.length === 0" class="state">
          <template v-if="hayFiltros">
            <v-icon class="state__icon" icon="mdi-filter-off-outline" size="28" />
            <div class="state__title">Ningún ticket coincide con el filtro.</div>
            <v-btn class="btn-ghost" @click="quitarFiltros">Quitar filtros</v-btn>
          </template>

          <template v-else>
            <v-icon class="state__icon" icon="mdi-ticket-confirmation-outline" size="28" />
            <div class="state__title">Todavía no hay tickets.</div>

            <p class="state__text">
              Se crean solos cuando el monitoreo confirma la caída de un equipo{{ esAdmin ? ', o puedes abrir uno a mano.' : '. Un administrador también puede abrirlos a mano.' }}
            </p>

            <v-btn v-if="esAdmin" color="primary" @click="abrirAlta">Nuevo ticket</v-btn>
          </template>
        </v-card>

        <template v-else>
          <TransitionGroup class="ticket-list" name="list" tag="div">
            <button
              v-for="t in items"
              :key="t.id"
              class="tcard lit"
              :class="{ 'is-on': seleccionadoId === t.id }"
              type="button"
              @click="seleccionar(t.id)"
            >
              <span class="tcard__top">
                <span class="tcard__id font-mono">#{{ t.id }}</span>
                <span class="pill" :class="`pill--${prioridadTono[t.prioridad] ?? 'mute'}`">{{ t.prioridad }}</span>
                <span class="tcard__spacer" />
                <span class="pill" :class="`pill--${estadoTono[t.estado] ?? 'mute'}`">{{ t.estado }}</span>
              </span>

              <span class="tcard__title">{{ t.titulo }}</span>
              <span class="tcard__desc">{{ t.descripcion || 'Sin descripción.' }}</span>

              <span class="tcard__meta">
                <span>{{ t.asignadoNombre ?? 'Sin asignar' }}</span>
                <span>·</span>
                <span>{{ t.alertId !== null ? `Alerta #${t.alertId}` : 'Manual' }}</span>
                <span>·</span>
                <span :title="fechaCorta(t.updatedAt)">{{ hace(t.updatedAt, ahora) }}</span>
              </span>
            </button>
          </TransitionGroup>

          <div v-if="siguiente !== null" class="more">
            <v-btn class="btn-ghost" :disabled="actualizando" :loading="cargandoMas" @click="cargarMas">Cargar más tickets</v-btn>
          </div>
        </template>
      </v-col>

      <!-- Detalle -->
      <v-col ref="detalleRef" cols="12" md="6">
        <div class="detail-sticky">
          <v-card v-if="detalle.estado === 'vacio'" class="state">
            <v-icon class="state__icon" icon="mdi-gesture-tap" size="28" />
            <div class="state__title">Elige un ticket.</div>
            <p class="state__text">Aquí verás su origen, su responsable y todos sus comentarios.</p>
          </v-card>

          <v-card v-else-if="detalle.estado === 'cargando'" class="pa-5">
            <div class="skeleton" style="padding: 0;">
              <span v-for="i in 4" :key="i" class="skeleton__row" :style="{ '--i': i }" />
            </div>
          </v-card>

          <v-card v-else-if="detalle.estado === 'no-existe' || detalle.estado === 'error'" class="state">
            <v-icon class="state__icon is-crit" icon="mdi-ticket-outline" size="28" />
            <div class="state__title">{{ detalle.estado === 'no-existe' ? `No existe el ticket #${detalle.id}.` : 'No pudimos abrir el ticket.' }}</div>
            <p class="state__text">{{ detalle.estado === 'no-existe' ? 'Puede que el enlace esté mal.' : detalle.error }}</p>
            <v-btn class="btn-ghost" @click="ponerQuery({ ticket: undefined })">Cerrar</v-btn>
          </v-card>

          <Transition v-else-if="detalle.ticket" mode="out-in" name="swap">
            <v-card :key="detalle.ticket.id" class="pa-5 detail">
              <div class="detail__top">
                <span class="tcard__id font-mono">#{{ detalle.ticket.id }}</span>
                <span class="pill" :class="`pill--${prioridadTono[detalle.ticket.prioridad] ?? 'mute'}`">{{ detalle.ticket.prioridad }}</span>
                <span class="tcard__spacer" />
                <span class="pill" :class="`pill--${estadoTono[detalle.ticket.estado] ?? 'mute'}`">{{ detalle.ticket.estado }}</span>
              </div>

              <h2 class="detail__title">{{ detalle.ticket.titulo }}</h2>
              <p class="detail__desc">{{ detalle.ticket.descripcion || 'Sin descripción.' }}</p>

              <v-btn
                v-if="esAdmin"
                class="btn-ghost mb-4"
                density="comfortable"
                prepend-icon="mdi-pencil-outline"
                size="small"
                @click="abrirEdicion"
              >
                Editar texto
              </v-btn>

              <dl class="facts">
                <div>
                  <dt class="eyebrow">Origen</dt>

                  <dd>
                    <template v-if="detalle.ticket.alertId !== null">
                      <router-link class="facts__link" :to="`/alertas?estado=todas&alerta=${detalle.ticket.alertId}`">
                        Alerta #{{ detalle.ticket.alertId }} <v-icon icon="mdi-arrow-right" size="13" />
                      </router-link>

                      <span v-if="detalle.alerta" class="facts__hint">
                        {{ detalle.alerta.dispositivo }} · {{ detalle.alerta.estado === 'abierta' ? 'sigue abierta' : 'resuelta' }}
                      </span>
                    </template>

                    <template v-else>Abierto a mano</template>
                  </dd>
                </div>

                <div>
                  <dt class="eyebrow">Creado por</dt>
                  <dd>{{ creadoPor(detalle.ticket) }}</dd>
                </div>

                <div>
                  <dt class="eyebrow">Creado</dt>
                  <dd class="font-mono">{{ fechaCorta(detalle.ticket.createdAt) }}</dd>
                </div>

                <div>
                  <dt class="eyebrow">Última actividad</dt>
                  <dd class="font-mono">{{ fechaCorta(detalle.ticket.updatedAt) }}</dd>
                </div>

                <div v-if="!esAdmin" class="facts__full">
                  <dt class="eyebrow">Responsable</dt>
                  <dd>{{ detalle.ticket.asignadoNombre ?? (detalle.ticket.alertId !== null ? 'Sin asignar (los tickets automáticos esperan a que alguien los tome)' : 'Sin asignar') }}</dd>
                </div>
              </dl>

              <!-- Gestión (solo admin) -->
              <div v-if="esAdmin" class="manage">
                <div class="manage__row">
                  <span class="eyebrow">Estado</span>
                  <SegmentedControl v-model="estadoTicket" :options="opcionesEstadoTicket" />
                </div>

                <div class="manage__grid">
                  <v-select
                    v-model="prioridadTicket"
                    density="compact"
                    :disabled="guardandoCampo"
                    hide-details
                    :items="prioridades"
                    label="Prioridad"
                  />

                  <v-select
                    v-model="responsableTicket"
                    density="compact"
                    :disabled="guardandoCampo || usuarios === null"
                    hide-details
                    :items="opcionesAsignar"
                    :label="usuarios === null ? 'Responsable (no se pudo cargar la lista)' : 'Responsable'"
                  />
                </div>

                <p v-if="detalle.ticket.alertId !== null && detalle.ticket.asignadoA === null" class="note is-warn">
                  <v-icon icon="mdi-account-question-outline" size="15" />
                  Ticket automático sin responsable. Asígnalo para que alguien lo atienda.
                </p>
              </div>

              <!-- Comentarios -->
              <div class="comments">
                <div class="eyebrow comments__head">
                  Comentarios<template v-if="detalle.comentarios"> · {{ detalle.comentarios.length }}</template>
                </div>

                <div v-if="detalle.comentarios === null" class="comments__empty">Cargando…</div>
                <div v-else-if="detalle.comentarios === false" class="comments__empty is-crit">{{ detalle.errorComentarios }}</div>
                <div v-else-if="detalle.comentarios.length === 0" class="comments__empty">Todavía no hay comentarios.</div>

                <ol v-else class="comments__list">
                  <li v-for="c in detalle.comentarios" :key="c.id" class="comment">
                    <div class="comment__head">
                      <span class="comment__who">{{ c.authorName ?? 'Usuario eliminado' }}</span>
                      <span class="comment__when font-mono" :title="fechaCorta(c.createdAt)">{{ hace(c.createdAt, ahora) }}</span>
                    </div>

                    <p class="comment__text">{{ c.texto }}</p>
                  </li>
                </ol>

                <template v-if="esAdmin">
                  <v-textarea
                    v-model="nuevoComentario"
                    auto-grow
                    class="mt-3"
                    counter="3000"
                    density="compact"
                    :disabled="comentando"
                    placeholder="Escribe un comentario…"
                    rows="2"
                  />

                  <div class="d-flex justify-end">
                    <v-btn
                      color="primary"
                      density="comfortable"
                      :disabled="!nuevoComentario.trim() || nuevoComentario.trim().length > 3000"
                      :loading="comentando"
                      @click="comentar"
                    >
                      Comentar
                    </v-btn>
                  </div>
                </template>

                <p v-else class="comments__ro">Solo los administradores pueden comentar.</p>
              </div>
            </v-card>
          </Transition>
        </div>
      </v-col>
    </v-row>

    <!-- ───────── Alta y edición ───────── -->
    <v-dialog v-model="dlg" max-width="520" :persistent="guardando">
      <v-card>
        <v-card-title>{{ editando ? `Editar ticket #${editando.id}` : 'Nuevo ticket' }}</v-card-title>

        <v-card-text>
          <v-form ref="formRef" @submit.prevent="guardar">
            <v-text-field
              v-model="form.titulo"
              class="mb-2"
              counter="200"
              label="Título *"
              :rules="[r.requerido, r.max(200)]"
            />

            <v-textarea
              v-model="form.descripcion"
              auto-grow
              class="mb-2"
              counter="5000"
              label="Descripción"
              rows="3"
              :rules="[r.max(5000)]"
            />

            <v-row v-if="!editando" dense>
              <v-col cols="12" sm="6">
                <v-select v-model="form.prioridad" :items="prioridades" label="Prioridad" />
              </v-col>

              <v-col cols="12" sm="6">
                <v-select
                  v-model="form.asignadoA"
                  :disabled="usuarios === null"
                  :items="opcionesAsignar"
                  label="Responsable"
                />
              </v-col>
            </v-row>
          </v-form>

          <p v-if="errorForm" class="note is-crit">
            <v-icon icon="mdi-alert-circle-outline" size="15" />{{ errorForm }}
          </p>
        </v-card-text>

        <v-card-actions>
          <v-btn color="secondary" :disabled="guardando" variant="plain" @click="dlg = false">Cancelar</v-btn>
          <v-spacer />
          <v-btn color="primary" :loading="guardando" @click="guardar">{{ editando ? 'Guardar cambios' : 'Crear ticket' }}</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </AppFrame>
</template>

<script lang="ts" setup>
  import type { Perfil } from '@/api/auth'
  import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { type Alerta, alertasApi } from '@/api/alertas'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { type CambiosTicket, type Comentario, type EstadoTicket, type FiltrosTickets, type Prioridad, type Ticket, ticketsApi } from '@/api/tickets'
  import { usuariosApi } from '@/api/usuarios'
  import AppFrame from '@/components/AppFrame.vue'
  import SegmentedControl from '@/components/SegmentedControl.vue'
  import { refrescarResumenRed } from '@/composables/useResumenRed'
  import { useSesion } from '@/composables/useSesion'
  import { scrollToElement } from '@/composables/useSmoothScroll'
  import Swal from '@/lib/swal'
  import { fechaCorta, hace } from '@/lib/tiempo'

  /*
   * Tickets reales (docs/API_CONTRACT.md, "Tickets y comentarios").
   * El lector consulta todo; crear, cambiar y comentar es solo de admin
   * (el backend también lo exige). Nada se guarda en el navegador.
   */

  const INTERVALO_MS = 30_000
  const PAGINAS_MAX = 20

  const sesion = useSesion()
  const { esAdmin } = sesion
  const route = useRoute()
  const router = useRouter()

  const prioridades: Prioridad[] = ['Alta', 'Media', 'Baja']
  const estadosTicket: EstadoTicket[] = ['Abierto', 'En progreso', 'Cerrado']
  const prioridadTono: Record<string, string> = { Alta: 'crit', Media: 'warn', Baja: 'mute' }
  const estadoTono: Record<string, string> = { 'Abierto': 'crit', 'En progreso': 'info', 'Cerrado': 'ok' }

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  /* ───── Filtros y selección en la URL ───── */
  const q = (k: string) => (typeof route.query[k] === 'string' ? route.query[k] as string : '')
  const num = (k: string) => (/^\d+$/.test(q(k)) ? Number(q(k)) : null)

  function ponerQuery (cambios: Record<string, string | undefined>) {
    const query = { ...route.query }
    for (const [k, v] of Object.entries(cambios)) {
      if (v === undefined || v === '') delete query[k]
      else query[k] = v
    }
    router.replace({ query })
  }

  type VistaEstado = EstadoTicket | 'todos'
  const filtroEstado = computed<VistaEstado>({
    get: () => ((estadosTicket as string[]).includes(q('estado')) ? q('estado') as EstadoTicket : 'todos'),
    set: v => ponerQuery({ estado: v === 'todos' ? undefined : v }),
  })
  const filtroPrioridad = computed<Prioridad | null>({
    get: () => ((prioridades as string[]).includes(q('prioridad')) ? q('prioridad') as Prioridad : null),
    set: v => ponerQuery({ prioridad: v ?? undefined }),
  })
  const filtroResponsable = computed<number | null>({
    get: () => num('asignadoA'),
    set: v => ponerQuery({ asignadoA: v === null || v === undefined ? undefined : String(v) }),
  })
  const filtroAlerta = computed(() => num('alerta'))
  const seleccionadoId = computed(() => num('ticket'))

  const filtrosApi = computed<FiltrosTickets>(() => ({
    estado: filtroEstado.value === 'todos' ? undefined : filtroEstado.value,
    prioridad: filtroPrioridad.value ?? undefined,
    asignadoA: filtroResponsable.value ?? undefined,
    alertId: filtroAlerta.value ?? undefined,
  }))
  const hayFiltros = computed(() => Object.values(filtrosApi.value).some(v => v !== undefined))

  function quitarFiltros () {
    ponerQuery({ estado: undefined, prioridad: undefined, asignadoA: undefined, alerta: undefined })
  }

  const opcionesEstado: { label: string, value: VistaEstado }[] = [
    { label: 'Todos', value: 'todos' },
    { label: 'Abiertos', value: 'Abierto' },
    { label: 'En progreso', value: 'En progreso' },
    { label: 'Cerrados', value: 'Cerrado' },
  ]
  const opcionesEstadoTicket = estadosTicket.map(e => ({ label: e, value: e }))

  /* ───── Usuarios (solo admin puede listarlos) ───── */
  /** null = no se pudo cargar. */
  const usuarios = ref<Perfil[] | null>([])
  const yo = computed(() => sesion.usuario.value)

  async function cargarUsuarios () {
    if (!esAdmin.value) return
    try {
      const out: Perfil[] = []
      let cursor: number | null = null
      for (let i = 0; i < PAGINAS_MAX; i++) {
        const p: { items: Perfil[], nextCursor: number | null } = await usuariosApi.listar(cursor)
        out.push(...p.items)
        if (p.nextCursor === null) break
        cursor = p.nextCursor
      }
      usuarios.value = out
    } catch {
      usuarios.value = null
    }
  }

  const opcionesResponsable = computed(() => {
    const me = yo.value
    if (!esAdmin.value || !usuarios.value) return me ? [{ title: `${me.nombre} (tú)`, value: me.id }] : []
    return usuarios.value.map(u => ({ title: u.id === me?.id ? `${u.nombre} (tú)` : u.nombre, value: u.id }))
  })
  /**
   * Para asignar: usuarios activos y "Sin asignar". El select no muestra bien
   * un valor null, así que "Sin asignar" usa SIN (0; los IDs empiezan en 1).
   */
  const SIN = 0
  const opcionesAsignar = computed(() => {
    const lista = (usuarios.value ?? []).filter(u => u.activo || u.id === detalle.ticket?.asignadoA)
    return [
      { title: 'Sin asignar', value: SIN },
      ...lista.map(u => ({ title: u.id === yo.value?.id ? `${u.nombre} (tú)` : (u.activo ? u.nombre : `${u.nombre} (inactivo)`), value: u.id })),
    ]
  })

  /* ───── Lista con cursor y sondeo ───── */
  const items = ref<Ticket[]>([])
  const siguiente = ref<number | null>(null)
  const conteos = ref<{ abiertos: number, enProgreso: number } | null>(null)
  const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const error = ref('')
  const errorRefresco = ref<string | null>(null)
  const actualizado = ref<number | null>(null)
  const actualizando = ref(false)
  const cargandoMas = ref(false)

  let ctrl: AbortController | null = null
  let timer: number | undefined
  let generacion = 0
  let vivo = true

  async function recorrer (f: FiltrosTickets, hastaId: number | null, signal: AbortSignal) {
    const out: Ticket[] = []
    let cursor: number | null = null
    for (let i = 0; i < PAGINAS_MAX; i++) {
      const p = await ticketsApi.pagina({ ...f, cursor, limit: hastaId === null ? 50 : 100 }, signal)
      out.push(...p.items)
      cursor = p.nextCursor
      const ultimo = p.items.at(-1)?.id
      if (cursor === null || hastaId === null || ultimo === undefined || ultimo <= hastaId) break
    }
    return { items: out, siguiente: cursor }
  }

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
      const [lista, abiertos, enProgreso] = await Promise.all([
        recorrer(filtrosApi.value, hastaId, signal),
        ticketsApi.todos({ estado: 'Abierto' }, signal),
        ticketsApi.todos({ estado: 'En progreso' }, signal),
      ])
      if (mia !== generacion) return
      items.value = lista.items
      siguiente.value = lista.siguiente
      conteos.value = { abiertos: abiertos.length, enProgreso: enProgreso.length }
      estado.value = 'listo'
      errorRefresco.value = null
      actualizado.value = Date.now()
      if (!reiniciar) refrescarDetalle()
      if (esAdmin.value && usuarios.value === null) cargarUsuarios()
      autoSeleccionar()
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
    if (estado.value === 'listo') {
      if (!actualizando.value) vuelta()
      if (seleccionadoId.value !== null) cargarDetalle(seleccionadoId.value, true)
    } else {
      recargar()
    }
  }

  async function cargarMas () {
    if (siguiente.value === null || actualizando.value) return
    cargandoMas.value = true
    const mia = generacion
    try {
      const p = await ticketsApi.pagina({ ...filtrosApi.value, cursor: siguiente.value, limit: 50 })
      if (mia !== generacion) return
      const vistos = new Set(items.value.map(t => t.id))
      items.value.push(...p.items.filter(t => !vistos.has(t.id)))
      siguiente.value = p.nextCursor
    } catch (error_) {
      Swal.fire({ toast: true, icon: 'error', title: textoError(error_) })
    } finally {
      cargandoMas.value = false
    }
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
    ctrlDetalle?.abort()
  }

  watch(() => sesion.estado.value, e => {
    if (e !== 'autenticado') detener()
  })
  watch(() => JSON.stringify(filtrosApi.value), () => vuelta(true))

  const ahora = ref(Date.now())
  let reloj: number | undefined
  onMounted(() => {
    vuelta(true)
    cargarUsuarios()
    document.addEventListener('visibilitychange', onVisible)
    reloj = window.setInterval(() => (ahora.value = Date.now()), 30_000)
  })
  onBeforeUnmount(() => {
    detener()
    document.removeEventListener('visibilitychange', onVisible)
    clearInterval(reloj)
  })

  /* ───── Detalle (?ticket=ID) ───── */
  const detalle = reactive<{
    id: number | null
    estado: 'vacio' | 'cargando' | 'listo' | 'no-existe' | 'error'
    ticket: Ticket | null
    alerta: Alerta | null
    /** null = cargando, false = error. */
    comentarios: Comentario[] | null | false
    error: string
    errorComentarios: string
  }>({ id: null, estado: 'vacio', ticket: null, alerta: null, comentarios: null, error: '', errorComentarios: '' })
  let ctrlDetalle: AbortController | null = null

  const detalleRef = ref<{ $el: HTMLElement }>()

  function seleccionar (id: number) {
    ponerQuery({ ticket: String(id) })
    if (window.innerWidth >= 960) return
    nextTick(() => {
      const el = detalleRef.value?.$el
      if (el) scrollToElement(el, -72)
    })
  }

  /** En escritorio, sin selección, se abre el primero de la lista. */
  function autoSeleccionar () {
    if (seleccionadoId.value === null && items.value.length > 0 && window.innerWidth >= 960) {
      ponerQuery({ ticket: String(items.value[0]!.id) })
    }
  }

  async function cargarDetalle (id: number, silencioso = false) {
    ctrlDetalle?.abort()
    ctrlDetalle = new AbortController()
    const signal = ctrlDetalle.signal
    const local = items.value.find(t => t.id === id) ?? null
    if (!silencioso || detalle.id !== id) {
      detalle.id = id
      detalle.ticket = local
      detalle.alerta = null
      detalle.comentarios = null
      detalle.error = ''
      detalle.estado = local ? 'listo' : 'cargando'
    }
    try {
      const t = await ticketsApi.obtener(id, signal)
      if (signal.aborted) return
      detalle.ticket = t
      detalle.estado = 'listo'
      reemplazar(t)
      cargarComentarios(id, signal)
      if (t.alertId === null) {
        detalle.alerta = null
      } else {
        alertasApi.obtener(t.alertId, signal)
          .then(a => {
            if (!signal.aborted) detalle.alerta = a
          })
          .catch(() => {
            // Sin datos de la alerta se muestra solo el enlace.
          })
      }
    } catch (error_) {
      if (signal.aborted) return
      if (error_ instanceof ApiError && error_.tipo === 'no-encontrado') {
        detalle.estado = 'no-existe'
        items.value = items.value.filter(x => x.id !== id)
      } else if (local) {
        detalle.comentarios = false
        detalle.errorComentarios = textoError(error_)
      } else {
        detalle.error = textoError(error_)
        detalle.estado = 'error'
      }
    }
  }

  async function cargarComentarios (id: number, signal: AbortSignal) {
    try {
      const c = await ticketsApi.comentarios(id, signal)
      if (!signal.aborted && detalle.id === id) detalle.comentarios = c
    } catch (error_) {
      if (signal.aborted || detalle.id !== id) return
      if (detalle.comentarios === null) {
        detalle.comentarios = false
        detalle.errorComentarios = `No pudimos cargar los comentarios: ${textoError(error_)}`
      }
    }
  }

  /** Tras un sondeo, el detalle abierto se pone al día sin parpadear. */
  function refrescarDetalle () {
    if (detalle.estado === 'listo' && detalle.id !== null) cargarDetalle(detalle.id, true)
  }

  watch(seleccionadoId, id => {
    if (id === null) {
      ctrlDetalle?.abort()
      detalle.id = null
      detalle.estado = 'vacio'
      detalle.ticket = null
    } else {
      cargarDetalle(id)
    }
  }, { immediate: true })

  function reemplazar (t: Ticket) {
    const i = items.value.findIndex(x => x.id === t.id)
    if (i !== -1) items.value[i] = t
  }

  function creadoPor (t: Ticket) {
    if (t.creadoPorNombre) return t.creadoPorNombre
    if (t.alertId !== null) return 'Monitoreo (automático)'
    return 'Usuario que ya no existe'
  }

  /* ───── Cambios del admin (PATCH parcial) ───── */
  const guardandoCampo = ref(false)

  function errorDeEscritura (e: unknown) {
    if (e instanceof ApiError && e.tipo === 'prohibido') return 'Solo un administrador puede hacer cambios. Si tu rol cambió, vuelve a entrar.'
    if (e instanceof ApiError && e.tipo === 'no-encontrado') return 'El ticket ya no existe.'
    return textoError(e)
  }

  async function aplicar (cambios: CambiosTicket, aviso: string) {
    const t = detalle.ticket
    if (!t || guardandoCampo.value) return
    guardandoCampo.value = true
    try {
      const nuevo = await ticketsApi.actualizar(t.id, cambios)
      detalle.ticket = nuevo
      reemplazar(nuevo)
      Swal.fire({ toast: true, icon: 'success', title: aviso })
      // Con un filtro activo, el ticket puede dejar de coincidir: se refresca la lista.
      if (hayFiltros.value) vuelta()
      actualizarConteos()
    } catch (error_) {
      Swal.fire({ title: 'No se pudo guardar', text: errorDeEscritura(error_), icon: 'error', confirmButtonText: 'Entendido' })
      if (error_ instanceof ApiError && error_.tipo === 'prohibido') sesion.cargar(true)
    } finally {
      guardandoCampo.value = false
    }
  }

  async function actualizarConteos () {
    try {
      const [a, p] = await Promise.all([ticketsApi.todos({ estado: 'Abierto' }), ticketsApi.todos({ estado: 'En progreso' })])
      conteos.value = { abiertos: a.length, enProgreso: p.length }
      refrescarResumenRed()
    } catch {
      // El próximo sondeo lo intentará de nuevo.
    }
  }

  const estadoTicket = computed<EstadoTicket>({
    get: () => detalle.ticket?.estado ?? 'Abierto',
    set: v => {
      if (v !== detalle.ticket?.estado) aplicar({ estado: v }, v === 'Cerrado' ? 'Ticket cerrado' : `Ticket ${v.toLowerCase()}`)
    },
  })
  const prioridadTicket = computed<Prioridad>({
    get: () => detalle.ticket?.prioridad ?? 'Media',
    set: v => {
      if (v && v !== detalle.ticket?.prioridad) aplicar({ prioridad: v }, `Prioridad ${v.toLowerCase()}`)
    },
  })
  const responsableTicket = computed<number>({
    get: () => detalle.ticket?.asignadoA ?? SIN,
    // Al limpiar el campo llega null o undefined: equivale a "Sin asignar".
    set: v => cambiarResponsable(v || null),
  })

  function cambiarResponsable (nuevo: number | null) {
    if (nuevo !== (detalle.ticket?.asignadoA ?? null)) aplicar({ asignadoA: nuevo }, nuevo === null ? 'Responsable retirado' : 'Responsable asignado')
  }

  /* ───── Comentar (solo admin) ───── */
  const nuevoComentario = ref('')
  const comentando = ref(false)

  async function comentar () {
    const t = detalle.ticket
    const texto = nuevoComentario.value.trim()
    if (!t || !texto) return
    comentando.value = true
    try {
      const c = await ticketsApi.comentar(t.id, texto)
      if (Array.isArray(detalle.comentarios)) detalle.comentarios.push(c)
      else detalle.comentarios = [c]
      nuevoComentario.value = ''
      Swal.fire({ toast: true, icon: 'success', title: 'Comentario agregado' })
      // El servidor actualiza la fecha del ticket.
      cargarDetalle(t.id, true)
    } catch (error_) {
      Swal.fire({ title: 'No se pudo comentar', text: errorDeEscritura(error_), icon: 'error', confirmButtonText: 'Entendido' })
    } finally {
      comentando.value = false
    }
  }

  /* ───── Alta y edición de texto ───── */
  const dlg = ref(false)
  const guardando = ref(false)
  const errorForm = ref<string | null>(null)
  const editando = ref<Ticket | null>(null)
  const formRef = ref<{ validate: () => Promise<{ valid: boolean }> }>()
  const form = ref({ titulo: '', descripcion: '', prioridad: 'Media' as Prioridad, asignadoA: 0 })

  const r = {
    requerido: (v: string) => !!v?.trim() || 'Requerido.',
    max: (n: number) => (v: string) => (v ?? '').trim().length <= n || `Máximo ${n} caracteres.`,
  }

  function abrirAlta () {
    editando.value = null
    errorForm.value = null
    form.value = { titulo: '', descripcion: '', prioridad: 'Media', asignadoA: SIN }
    dlg.value = true
  }

  function abrirEdicion () {
    if (!detalle.ticket) return
    editando.value = detalle.ticket
    errorForm.value = null
    form.value = { titulo: detalle.ticket.titulo, descripcion: detalle.ticket.descripcion, prioridad: detalle.ticket.prioridad, asignadoA: detalle.ticket.asignadoA ?? SIN }
    dlg.value = true
  }

  async function guardar () {
    errorForm.value = null
    const { valid } = (await formRef.value?.validate()) ?? { valid: false }
    if (!valid) return
    guardando.value = true
    try {
      if (editando.value) {
        const c: CambiosTicket = {}
        if (form.value.titulo.trim() !== editando.value.titulo) c.titulo = form.value.titulo.trim()
        if (form.value.descripcion.trim() !== editando.value.descripcion) c.descripcion = form.value.descripcion.trim()
        if (Object.keys(c).length > 0) {
          const t = await ticketsApi.actualizar(editando.value.id, c)
          reemplazar(t)
          if (detalle.ticket?.id === t.id) detalle.ticket = t
          Swal.fire({ toast: true, icon: 'success', title: 'Cambios guardados' })
        }
      } else {
        const t = await ticketsApi.crear({
          titulo: form.value.titulo.trim(),
          descripcion: form.value.descripcion.trim(),
          prioridad: form.value.prioridad,
          asignadoA: form.value.asignadoA === SIN ? null : form.value.asignadoA,
        })
        Swal.fire({ toast: true, icon: 'success', title: `Ticket #${t.id} creado` })
        // Se muestra con los filtros limpios para que aparezca en la lista.
        await router.replace({ query: { ticket: String(t.id) } })
        if (!hayFiltros.value) vuelta(true)
        actualizarConteos()
      }
      dlg.value = false
    } catch (error_) {
      errorForm.value = errorDeEscritura(error_)
    } finally {
      guardando.value = false
    }
  }
</script>

<style scoped>
.refresh-warn {
  margin: -10px 0 18px;
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 14px;
  margin-bottom: 16px;
}

.toolbar__field {
  flex: 0 1 180px;
  min-width: 150px;
}

.toolbar__field--wide {
  flex-basis: 240px;
}

.filter-chip {
  align-items: center;
  margin: -4px 0 16px;
}

.note.is-info {
  color: var(--info);
  background: var(--info-soft);
}

/* Cuatro opciones de estado: en el teléfono no se parten en dos líneas. */
.toolbar :deep(.seg__opt) {
  white-space: nowrap;
}

@media (max-width: 599px) {
  .toolbar :deep(.seg__opt) {
    padding: 0 11px;
  }
}

.filter-chip__x {
  margin-left: auto;
  font-weight: 600;
  color: var(--fg-1);
}

.filter-chip__x:hover {
  text-decoration: underline;
}

/* ── Lista ── */
.ticket-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.tcard {
  display: flex;
  flex-direction: column;
  gap: 6px;
  width: 100%;
  padding: 16px 18px;
  border-radius: var(--radius);
  text-align: left;
  background: var(--panel);
  box-shadow: inset 0 0 0 1px var(--line);
  transition: box-shadow 0.25s, background-color 0.25s, transform 0.4s var(--ease-spring);
}

.tcard:hover {
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

.tcard:active {
  transform: scale(0.995);
}

.tcard.is-on {
  background: var(--raised);
  box-shadow: inset 0 0 0 1px var(--accent);
}

.tcard__top,
.detail__top {
  display: flex;
  align-items: center;
  gap: 8px;
}

.tcard__spacer {
  flex: 1;
}

.tcard__id {
  font-size: 12px;
  font-weight: 600;
  color: var(--info);
}

.tcard__title {
  margin-top: 4px;
  font-weight: 600;
  font-size: 15px;
  letter-spacing: -0.015em;
  color: var(--fg-1);
}

.tcard__desc {
  overflow: hidden;
  font-size: 13px;
  color: var(--fg-3);
  white-space: nowrap;
  text-overflow: ellipsis;
}

.tcard__meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 4px;
  font: 500 11.5px / 1.4 var(--font-mono);
  color: var(--fg-4);
}

.more {
  display: flex;
  justify-content: center;
  padding: 14px 0 4px;
}

/* ── Detalle ── */
.detail-sticky {
  position: sticky;
  top: 84px;
}

.detail__title {
  margin: 12px 0 6px;
  font: 600 22px / 1.2 var(--font-display);
  letter-spacing: -0.03em;
  color: var(--fg-1);
}

.detail__desc {
  margin: 0 0 14px;
  font-size: 14px;
  line-height: 1.5;
  color: var(--fg-2);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.facts {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px 20px;
  margin: 0 0 18px;
}

.facts__full {
  grid-column: 1 / -1;
}

.facts dt {
  margin-bottom: 5px;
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

.manage {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px 0;
  border-top: 1px solid var(--line);
}

.manage__row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.manage__grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.manage .note {
  margin: 0;
}

.comments {
  padding-top: 16px;
  border-top: 1px solid var(--line);
}

.comments__head {
  margin-bottom: 10px;
}

.comments__empty {
  font-size: 13px;
  color: var(--fg-3);
}

.comments__empty.is-crit {
  color: var(--crit);
}

.comments__list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.comment {
  padding: 10px 12px;
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.025);
  box-shadow: inset 0 0 0 1px var(--line);
}

.comment__head {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 4px;
}

.comment__who {
  font-weight: 600;
  font-size: 13px;
  color: var(--fg-1);
}

.comment__when {
  font-size: 11px;
  color: var(--fg-4);
}

.comment__text {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.5;
  color: var(--fg-2);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.comments__ro {
  margin: 12px 0 0;
  font-size: 12.5px;
  color: var(--fg-4);
}

@media (max-width: 959px) {
  .detail-sticky {
    position: static;
  }
}

@media (max-width: 700px) {
  .toolbar__field,
  .toolbar__field--wide {
    flex: 1 1 100%;
  }

  .manage__grid,
  .facts {
    grid-template-columns: 1fr;
  }
}
</style>

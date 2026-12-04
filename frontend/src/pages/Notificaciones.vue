<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="page-head">
      <div>
        <div class="page-eyebrow eyebrow">
          06 · Sistema · actividad reciente<template v-if="actualizado"> · actualizado {{ hace(new Date(actualizado).toISOString(), ahora) }}</template>
        </div>

        <h1 class="page-title">Notificaciones</h1>
        <p class="page-sub font-serif">Lo que pasó en la red, en orden.</p>
      </div>

      <v-btn class="btn-ghost" density="comfortable" :loading="actualizando && estado === 'listo'" @click="cargar">
        <v-icon icon="mdi-refresh" size="16" start />
        Actualizar
      </v-btn>
    </div>

    <p class="note is-muted intro">
      <v-icon icon="mdi-information-outline" size="15" />
      Aquí aparece la actividad real de alertas y tickets. Todavía no hay bandeja personal ni marcas de leído: el servidor aún no las ofrece.
    </p>

    <p v-if="errorRefresco" class="note is-warn">
      <v-icon icon="mdi-sync-alert" size="15" />
      No pudimos actualizar: {{ errorRefresco }} Mostramos lo último recibido.
    </p>

    <div class="toolbar">
      <SegmentedControl v-model="filtro" :options="opciones" />
    </div>

    <div v-if="estado === 'cargando'" class="skeleton" style="padding: 0; max-width: 760px;">
      <span v-for="i in 5" :key="i" class="skeleton__row" :style="{ '--i': i, height: '62px' }" />
    </div>

    <v-card v-else-if="estado === 'error'" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title">No pudimos cargar la actividad.</div>
      <p class="state__text">{{ error }}</p>
      <v-btn class="btn-ghost" @click="cargar">Reintentar</v-btn>
    </v-card>

    <v-card v-else-if="visibles.length === 0" class="state">
      <v-icon class="state__icon" icon="mdi-bell-sleep-outline" size="28" />
      <div class="state__title">Sin actividad todavía.</div>

      <p class="state__text">
        Cuando el monitoreo abra o resuelva una alerta, o alguien cree o mueva un ticket, lo verás aquí.
      </p>
    </v-card>

    <div v-else class="feed">
      <section v-for="g in grupos" :key="g.dia" class="feed__day">
        <div class="eyebrow feed__label">{{ g.dia }}</div>

        <v-card>
          <router-link
            v-for="e in g.eventos"
            :key="e.clave"
            class="ev"
            :class="`is-${e.tono}`"
            :to="e.to"
          >
            <span class="ev__icon"><v-icon :icon="e.icono" size="18" /></span>

            <span class="ev__body">
              <span class="ev__title">{{ e.titulo }}</span>
              <span class="ev__text">{{ e.texto }}</span>
            </span>

            <span class="ev__when font-mono" :title="fechaCorta(e.t)">{{ hora(e.t).slice(0, 5) }}</span>
          </router-link>
        </v-card>
      </section>

      <p class="feed__foot">Se muestran las 50 alertas y los 50 tickets más recientes.</p>
    </div>
  </AppFrame>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
  import { type Alerta, alertasApi, tipoAlerta } from '@/api/alertas'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { type Ticket, ticketsApi } from '@/api/tickets'
  import AppFrame from '@/components/AppFrame.vue'
  import SegmentedControl from '@/components/SegmentedControl.vue'
  import { useSesion } from '@/composables/useSesion'
  import { fechaCorta, hace, hora } from '@/lib/tiempo'

  /*
   * Actividad reciente derivada de alertas y tickets reales. El contrato
   * prevé /api/notificaciones (bandeja propia con leído/no leído), pero no
   * está implementado; cuando exista, esta pantalla debe migrar a él.
   */

  const INTERVALO_MS = 30_000

  interface Evento {
    clave: string
    t: string
    tipo: 'alerta' | 'ticket'
    tono: 'crit' | 'ok' | 'info' | 'warn'
    icono: string
    titulo: string
    texto: string
    to: string
  }

  const sesion = useSesion()
  const alertas = shallowRef<Alerta[]>([])
  const tickets = shallowRef<Ticket[]>([])
  const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const error = ref('')
  const errorRefresco = ref<string | null>(null)
  const actualizado = ref<number | null>(null)
  const actualizando = ref(false)

  const filtro = ref<'todo' | 'alerta' | 'ticket'>('todo')
  const opciones: { label: string, value: 'todo' | 'alerta' | 'ticket' }[] = [
    { label: 'Todo', value: 'todo' },
    { label: 'Alertas', value: 'alerta' },
    { label: 'Tickets', value: 'ticket' },
  ]

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  let ctrl: AbortController | null = null
  let timer: number | undefined
  let vivo = true

  async function cargar () {
    if (actualizando.value || !vivo || sesion.estado.value !== 'autenticado') return
    actualizando.value = true
    ctrl = new AbortController()
    const signal = ctrl.signal
    clearTimeout(timer)
    try {
      const [a, t] = await Promise.all([
        alertasApi.pagina({ limit: 50 }, signal),
        ticketsApi.pagina({ limit: 50 }, signal),
      ])
      alertas.value = a.items
      tickets.value = t.items
      estado.value = 'listo'
      errorRefresco.value = null
      actualizado.value = Date.now()
    } catch (error_) {
      if (signal.aborted) return
      if (estado.value === 'listo') {
        errorRefresco.value = textoError(error_)
      } else {
        error.value = textoError(error_)
        estado.value = 'error'
      }
    } finally {
      actualizando.value = false
      programar()
    }
  }

  function programar () {
    clearTimeout(timer)
    if (!vivo || document.hidden) return
    timer = window.setTimeout(cargar, INTERVALO_MS)
  }

  function onVisible () {
    if (document.hidden) {
      clearTimeout(timer)
      return
    }
    if (!actualizado.value || Date.now() - actualizado.value >= INTERVALO_MS) cargar()
    else programar()
  }

  const ahora = ref(Date.now())
  let reloj: number | undefined
  onMounted(() => {
    cargar()
    document.addEventListener('visibilitychange', onVisible)
    reloj = window.setInterval(() => (ahora.value = Date.now()), 30_000)
  })
  onBeforeUnmount(() => {
    vivo = false
    ctrl?.abort()
    clearTimeout(timer)
    clearInterval(reloj)
    document.removeEventListener('visibilitychange', onVisible)
  })

  /* ───── Eventos ───── */
  const eventos = computed<Evento[]>(() => {
    const ev: Evento[] = []
    for (const a of alertas.value) {
      const to = `/alertas?estado=todas&alerta=${a.id}`
      ev.push({
        clave: `a${a.id}`,
        t: a.inicio,
        tipo: 'alerta',
        tono: a.severidad === 'critica' ? 'crit' : 'warn',
        icono: 'mdi-alert-octagon-outline',
        titulo: `${a.dispositivo}: ${tipoAlerta(a.tipo).toLowerCase()}`,
        texto: `Se abrió la alerta #${a.id}.`,
        to,
      })
      if (a.resolvedAt) {
        ev.push({
          clave: `r${a.id}`,
          t: a.resolvedAt,
          tipo: 'alerta',
          tono: 'ok',
          icono: 'mdi-check-circle-outline',
          titulo: `${a.dispositivo}: alerta resuelta`,
          texto: a.resolucion === 'automatica' ? `La alerta #${a.id} se resolvió sola: el equipo volvió a responder.` : (a.resolucion === 'manual' ? `La alerta #${a.id} la resolvió un administrador.` : `La alerta #${a.id} quedó resuelta.`),
          to,
        })
      }
    }
    for (const t of tickets.value) {
      const to = `/tickets?ticket=${t.id}`
      ev.push({
        clave: `t${t.id}`,
        t: t.createdAt,
        tipo: 'ticket',
        tono: 'info',
        icono: 'mdi-ticket-confirmation-outline',
        titulo: `Ticket #${t.id}: ${t.titulo}`,
        texto: t.alertId === null ? `Abierto por ${t.creadoPorNombre ?? 'un usuario'}.` : 'Abierto automáticamente por el monitoreo.',
        to,
      })
      // Solo se conoce el último cambio (updatedAt), no el historial completo.
      if (Date.parse(t.updatedAt) - Date.parse(t.createdAt) > 1000) {
        ev.push({
          clave: `u${t.id}`,
          t: t.updatedAt,
          tipo: 'ticket',
          tono: t.estado === 'Cerrado' ? 'ok' : 'info',
          icono: t.estado === 'Cerrado' ? 'mdi-ticket-confirmation' : 'mdi-ticket-outline',
          titulo: `Ticket #${t.id}: ${t.titulo}`,
          texto: `Última actividad · ahora está ${t.estado.toLowerCase()}${t.asignadoNombre ? `, con ${t.asignadoNombre}` : ', sin responsable'}.`,
          to,
        })
      }
    }
    // eslint-disable-next-line unicorn/no-array-sort -- arreglo propio y nuevo
    return ev.sort((x, y) => Date.parse(y.t) - Date.parse(x.t))
  })

  const visibles = computed(() => (filtro.value === 'todo' ? eventos.value : eventos.value.filter(e => e.tipo === filtro.value)))

  const fmtDia = new Intl.DateTimeFormat('es-MX', { weekday: 'long', day: 'numeric', month: 'long' })
  function etiquetaDia (iso: string) {
    const d = new Date(iso)
    const hoy = new Date(ahora.value)
    const ayer = new Date(ahora.value - 86_400_000)
    if (d.toDateString() === hoy.toDateString()) return 'Hoy'
    if (d.toDateString() === ayer.toDateString()) return 'Ayer'
    return fmtDia.format(d)
  }

  const grupos = computed(() => {
    const out: { dia: string, eventos: Evento[] }[] = []
    for (const e of visibles.value) {
      const dia = etiquetaDia(e.t)
      const ultimo = out.at(-1)
      if (ultimo && ultimo.dia === dia) ultimo.eventos.push(e)
      else out.push({ dia, eventos: [e] })
    }
    return out
  })
</script>

<style scoped>
.intro {
  max-width: 760px;
  margin: -6px 0 16px;
}

.note.is-muted {
  color: var(--fg-3);
  background: rgba(var(--tint), 0.03);
}

.toolbar {
  margin-bottom: 16px;
}

.feed {
  display: flex;
  flex-direction: column;
  gap: 18px;
  max-width: 760px;
}

.feed__label {
  margin-bottom: 8px;
  text-transform: uppercase;
}

.ev {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 14px 18px;
  text-decoration: none;
  border-bottom: 1px solid var(--line);
  transition: background-color 0.2s;
}

.ev:last-child {
  border-bottom: 0;
}

.ev:hover {
  background: rgba(var(--tint), 0.03);
}

.ev__icon {
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  flex: none;
  border-radius: var(--radius);
  color: var(--fg-3);
  background: rgba(var(--tint), 0.04);
}

.is-crit .ev__icon { color: var(--crit); background: var(--crit-soft); }
.is-warn .ev__icon { color: var(--warn); background: var(--warn-soft); }
.is-ok .ev__icon { color: var(--ok); background: var(--ok-soft); }
.is-info .ev__icon { color: var(--info); background: var(--info-soft); }

.ev__body {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.ev__title {
  overflow: hidden;
  font-weight: 600;
  font-size: 13.5px;
  color: var(--fg-1);
  white-space: nowrap;
  text-overflow: ellipsis;
}

.ev__text {
  font-size: 12.5px;
  color: var(--fg-3);
}

.ev__when {
  flex: none;
  font-size: 11.5px;
  color: var(--fg-4);
}

.feed__foot {
  margin: 0;
  font-size: 12px;
  color: var(--fg-4);
}
</style>

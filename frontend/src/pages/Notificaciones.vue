<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="page-head">
      <div>
        <div class="page-eyebrow eyebrow">
          06 · Sistema<template v-if="estado === 'listo'"> · {{ noLeidas === 0 ? 'todo leído' : `${noLeidas} sin leer` }}</template>
        </div>

        <h1 class="page-title">Notificaciones</h1>
        <p class="page-sub font-serif">Lo que la red quiso decirte.</p>
      </div>

      <div class="d-flex ga-2 flex-wrap">
        <v-btn class="btn-ghost" density="comfortable" :loading="actualizando && estado === 'listo'" @click="actualizarAhora">
          <v-icon icon="mdi-refresh" size="16" start />
          Actualizar
        </v-btn>

        <v-btn
          v-if="noLeidas > 0"
          color="primary"
          density="comfortable"
          :loading="leyendoTodas"
          @click="leerTodas"
        >
          <v-icon icon="mdi-check-all" size="16" start />
          Marcar todas como leídas
        </v-btn>
      </div>
    </div>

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
      <div class="state__title">No pudimos cargar tus notificaciones.</div>
      <p class="state__text">{{ error }}</p>
      <v-btn class="btn-ghost" @click="recargar">Reintentar</v-btn>
    </v-card>

    <v-card v-else-if="items.length === 0" class="state">
      <v-icon class="state__icon is-ok" icon="mdi-bell-check-outline" size="28" />
      <div class="state__title">{{ filtro === 'sin-leer' ? 'Todo leído.' : 'Sin notificaciones todavía.' }}</div>

      <p class="state__text">
        Te avisamos aquí cuando el monitoreo abre o resuelve una alerta, y cuando te asignan un ticket.
      </p>
    </v-card>

    <div v-else class="feed">
      <section v-for="g in grupos" :key="g.dia" class="feed__day">
        <div class="eyebrow feed__label">{{ g.dia }}</div>

        <v-card>
          <button
            v-for="n in g.items"
            :key="n.id"
            class="ev"
            :class="[`is-${tonoNotificacion(n)}`, { 'is-unread': !n.leida }]"
            type="button"
            @click="abrir(n)"
          >
            <span class="ev__icon"><v-icon :icon="n.tipo ? tipoNotificacionInfo[n.tipo].icono : 'mdi-bell-outline'" size="18" /></span>

            <span class="ev__body">
              <span class="ev__title">{{ n.titulo }}</span>
              <span class="ev__text">{{ n.mensaje }}</span>

              <span v-if="n.whatsapp" class="ev__wa" :class="`is-${n.whatsapp}`">
                <v-icon icon="mdi-whatsapp" size="13" />{{ whatsappTexto[n.whatsapp] }}
              </span>
            </span>

            <span class="ev__side">
              <span class="ev__when font-mono" :title="fechaCorta(n.createdAt)">{{ hora(n.createdAt).slice(0, 5) }}</span>
              <span v-if="!n.leida" aria-label="Sin leer" class="ev__dot" />
            </span>
          </button>
        </v-card>
      </section>

      <div v-if="siguiente !== null" class="more">
        <v-btn class="btn-ghost" :disabled="actualizando" :loading="cargandoMas" @click="cargarMas">Cargar más</v-btn>
      </div>
    </div>
  </AppFrame>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
  import { useRouter } from 'vue-router'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { destinoNotificacion, type Notificacion, notificacionesApi, tipoNotificacionInfo, tonoNotificacion, whatsappTexto } from '@/api/notificaciones'
  import AppFrame from '@/components/AppFrame.vue'
  import SegmentedControl from '@/components/SegmentedControl.vue'
  import { refrescarResumenRed } from '@/composables/useResumenRed'
  import { useSesion } from '@/composables/useSesion'
  import Swal from '@/lib/swal'
  import { fechaCorta, hora } from '@/lib/tiempo'

  /*
   * Bandeja propia (GET /api/notificaciones). Al abrir una notificación se
   * marca como leída y se va a su alerta o ticket. Se actualiza cada 30 s sin
   * peticiones superpuestas y con pausa en la pestaña oculta.
   */

  const INTERVALO_MS = 30_000
  const PAGINAS_MAX = 20

  const sesion = useSesion()
  const router = useRouter()

  type Filtro = 'todas' | 'sin-leer'
  const filtro = ref<Filtro>('todas')
  const opciones: { label: string, value: Filtro }[] = [
    { label: 'Todas', value: 'todas' },
    { label: 'Sin leer', value: 'sin-leer' },
  ]

  const items = ref<Notificacion[]>([])
  const siguiente = ref<number | null>(null)
  const noLeidas = ref(0)
  const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const error = ref('')
  const errorRefresco = ref<string | null>(null)
  const actualizando = ref(false)
  const cargandoMas = ref(false)
  const actualizado = ref<number | null>(null)

  let ctrl: AbortController | null = null
  let timer: number | undefined
  let generacion = 0
  let vivo = true

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  const leidaParam = () => (filtro.value === 'sin-leer' ? false : undefined)

  /** Primera página, o todas las necesarias para cubrir lo ya cargado. */
  async function recorrer (hastaId: number | null, signal: AbortSignal) {
    const out: Notificacion[] = []
    let cursor: number | null = null
    let total = 0
    for (let i = 0; i < PAGINAS_MAX; i++) {
      const p = await notificacionesApi.pagina({ leida: leidaParam(), cursor, limit: hastaId === null ? 50 : 100 }, signal)
      out.push(...p.items)
      total = p.noLeidas
      cursor = p.nextCursor
      const ultimo = p.items.at(-1)?.id
      if (cursor === null || hastaId === null || ultimo === undefined || ultimo <= hastaId) break
    }
    return { items: out, siguiente: cursor, noLeidas: total }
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
    }
    const hastaId = reiniciar || items.value.length === 0 ? null : items.value.at(-1)!.id
    try {
      const r = await recorrer(hastaId, signal)
      if (mia !== generacion) return
      items.value = r.items
      siguiente.value = r.siguiente
      noLeidas.value = r.noLeidas
      estado.value = 'listo'
      errorRefresco.value = null
      actualizado.value = Date.now()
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
    } else {
      recargar()
    }
  }

  async function cargarMas () {
    if (siguiente.value === null || actualizando.value) return
    cargandoMas.value = true
    const mia = generacion
    try {
      const p = await notificacionesApi.pagina({ leida: leidaParam(), cursor: siguiente.value, limit: 50 })
      if (mia !== generacion) return
      const vistos = new Set(items.value.map(n => n.id))
      items.value.push(...p.items.filter(n => !vistos.has(n.id)))
      siguiente.value = p.nextCursor
      noLeidas.value = p.noLeidas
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

  watch(filtro, () => vuelta(true))
  watch(() => sesion.estado.value, e => {
    if (e !== 'autenticado') {
      vivo = false
      clearTimeout(timer)
      ctrl?.abort()
    }
  })

  onMounted(() => {
    vuelta(true)
    document.addEventListener('visibilitychange', onVisible)
  })
  onBeforeUnmount(() => {
    vivo = false
    ctrl?.abort()
    clearTimeout(timer)
    document.removeEventListener('visibilitychange', onVisible)
  })

  /* ───── Leer ───── */
  async function abrir (n: Notificacion) {
    if (!n.leida) {
      try {
        const nueva = await notificacionesApi.marcarLeida(n.id)
        const i = items.value.findIndex(x => x.id === n.id)
        if (filtro.value === 'sin-leer') items.value.splice(i, 1)
        else if (i !== -1) items.value[i] = nueva
        noLeidas.value = Math.max(0, noLeidas.value - 1)
        refrescarResumenRed()
      } catch (error_) {
        // Si ya no existe (404) o falla, se avisa pero igual se intenta ir al recurso.
        Swal.fire({ toast: true, icon: 'error', title: textoError(error_) })
      }
    }
    const destino = destinoNotificacion(n)
    if (destino) router.push(destino)
  }

  const leyendoTodas = ref(false)
  async function leerTodas () {
    leyendoTodas.value = true
    try {
      await notificacionesApi.leerTodas()
      Swal.fire({ toast: true, icon: 'success', title: 'Todo marcado como leído' })
      refrescarResumenRed()
      vuelta(true)
    } catch (error_) {
      Swal.fire({ title: 'No se pudo marcar', text: textoError(error_), icon: 'error', confirmButtonText: 'Entendido' })
    } finally {
      leyendoTodas.value = false
    }
  }

  /* ───── Agrupación por día ───── */
  const fmtDia = new Intl.DateTimeFormat('es-MX', { weekday: 'long', day: 'numeric', month: 'long' })
  function etiquetaDia (iso: string) {
    const d = new Date(iso)
    const hoy = new Date()
    const ayer = new Date(Date.now() - 86_400_000)
    if (d.toDateString() === hoy.toDateString()) return 'Hoy'
    if (d.toDateString() === ayer.toDateString()) return 'Ayer'
    return fmtDia.format(d)
  }

  const grupos = computed(() => {
    const out: { dia: string, items: Notificacion[] }[] = []
    for (const n of items.value) {
      const dia = etiquetaDia(n.createdAt)
      const ultimo = out.at(-1)
      if (ultimo && ultimo.dia === dia) ultimo.items.push(n)
      else out.push({ dia, items: [n] })
    }
    return out
  })
</script>

<style scoped>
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
  width: 100%;
  padding: 14px 18px;
  text-align: left;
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
.is-low .ev__icon { color: var(--low); background: var(--low-soft); }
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
  font-weight: 500;
  font-size: 13.5px;
  color: var(--fg-2);
  white-space: nowrap;
  text-overflow: ellipsis;
}

.is-unread .ev__title {
  font-weight: 650;
  color: var(--fg-1);
}

.ev__text {
  font-size: 12.5px;
  color: var(--fg-3);
}

.ev__wa {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-top: 2px;
  font-size: 11.5px;
  color: var(--fg-3);
}

.ev__wa.is-enviado { color: var(--ok); }
.ev__wa.is-fallido { color: var(--crit); }

.ev__side {
  display: flex;
  flex: none;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
}

.ev__when {
  font-size: 11.5px;
  color: var(--fg-4);
}

.ev__dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--accent);
}

.more {
  display: flex;
  justify-content: center;
}

.state__icon.is-ok {
  color: var(--ok);
}
</style>

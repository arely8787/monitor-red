<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="page-head">
      <div>
        <div class="page-eyebrow eyebrow">
          02 · Operación<template v-if="carga === 'listo'"> · {{ dispositivos.length }} equipos · {{ conteo.online }} en línea</template>
        </div>

        <h1 class="page-title">Dispositivos</h1>
        <p class="page-sub font-serif">Cada equipo, su propio pulso.</p>
      </div>

      <div class="d-flex ga-2">
        <v-btn class="btn-ghost" density="comfortable" to="/dashboard#topologia">
          <v-icon icon="mdi-sitemap-outline" size="16" start />
          Ver topología
        </v-btn>

        <v-btn class="btn-ghost" density="comfortable" @click="dlgEnlaces = true">
          <v-icon icon="mdi-transit-connection-variant" size="16" start />
          Enlaces
        </v-btn>

        <v-btn v-if="esAdmin" color="primary" density="comfortable" @click="abrirAlta">
          <v-icon icon="mdi-plus" size="16" start />
          Agregar dispositivo
        </v-btn>
      </div>
    </div>

    <!-- Resumen por estado: también filtra -->
    <div v-if="carga === 'listo' && dispositivos.length > 0" class="tally">
      <button
        v-for="e in estados"
        :key="e"
        class="tally__item"
        :class="[`is-${estadoInfo[e].tono}`, { 'is-on': filtroEstado === e }]"
        type="button"
        @click="filtroEstado = filtroEstado === e ? null : e"
      >
        <span class="tally__n font-display tabular">{{ conteo[e] }}</span>
        <span class="tally__l"><i class="dot" :class="`dot--${estadoInfo[e].tono}`" />{{ estadoInfo[e].label }}</span>
      </button>
    </div>

    <!-- Filtros -->
    <v-card class="pa-4 mb-4">
      <v-row align="center" dense>
        <v-col cols="12" md="5">
          <v-text-field
            v-model="busqueda"
            clearable
            density="compact"
            hide-details
            placeholder="Buscar por nombre, dirección o ubicación…"
            prepend-inner-icon="mdi-magnify"
          />
        </v-col>

        <v-col cols="12" md="3" sm="6">
          <v-select
            v-model="filtroTipo"
            clearable
            density="compact"
            hide-details
            :items="opcionesTipo"
            label="Tipo"
          />
        </v-col>

        <v-col cols="12" md="4" sm="6">
          <v-select
            v-model="filtroMetodo"
            clearable
            density="compact"
            hide-details
            :items="opcionesMetodo"
            label="Método"
          />
        </v-col>
      </v-row>
    </v-card>

    <!-- Error de carga: distinto de "no hay equipos" -->
    <v-card v-if="carga === 'error'" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title">No pudimos cargar los dispositivos.</div>
      <p class="state__text">{{ errorCarga }}</p>
      <v-btn class="btn-ghost" @click="cargar">Reintentar</v-btn>
    </v-card>

    <!-- Inventario vacío -->
    <v-card v-else-if="carga === 'listo' && dispositivos.length === 0" class="state">
      <v-icon class="state__icon" icon="mdi-router-network" size="28" />
      <div class="state__title">Todavía no hay equipos en el inventario.</div>

      <p class="state__text">
        {{ esAdmin ? 'Agrega el primero con su dirección y método de sondeo. Su disponibilidad aparecerá cuando el monitoreo lo incluya.' : 'Cuando un administrador agregue equipos, aparecerán aquí.' }}
      </p>

      <v-btn v-if="esAdmin" color="primary" @click="abrirAlta">Agregar dispositivo</v-btn>
    </v-card>

    <!-- Tabla -->
    <v-card v-else>
      <v-data-table
        class="bg-transparent"
        :headers="headers"
        :items="filtrados"
        :items-per-page="25"
        :loading="carga === 'cargando'"
      >
        <template #loading>
          <div class="skeleton">
            <span v-for="i in 5" :key="i" class="skeleton__row" :style="{ '--i': i }" />
          </div>
        </template>

        <template #item.nombre="{ item }">
          <router-link class="device-link" :to="`/dispositivos/${item.id}`">
            <span class="device-link__name">{{ item.nombre }}</span>
            <span class="device-link__loc">{{ item.ubicacion || 'Sin ubicación' }}</span>
          </router-link>
        </template>

        <template #item.ip="{ value }">
          <span class="font-mono text-body-2" style="color: var(--fg-2);">{{ value }}</span>
        </template>

        <template #item.tipo="{ value }">
          <span style="color: var(--fg-2);">{{ tipoLabel[value as TipoDispositivo] }}</span>
        </template>

        <template #item.metodo="{ item }">
          <span class="pill pill--plain" :class="item.metodo === 'snmp' ? 'pill--mute' : 'pill--info'">
            {{ metodoLabel[item.metodo] }}
          </span>
        </template>

        <template #item.estado="{ value }">
          <span class="pill" :class="`pill--${estadoInfo[value as EstadoDispositivo].tono}`">{{ estadoInfo[value as EstadoDispositivo].label }}</span>
        </template>

        <template #item.observado="{ item }">
          <span v-if="observaciones[item.id] === undefined" class="obs is-loading">…</span>
          <span v-else-if="observaciones[item.id] === null" class="obs">Sin muestras</span>

          <span v-else class="obs" :title="fechaCorta(observaciones[item.id]!.sampledAt)">
            {{ hace(observaciones[item.id]!.sampledAt, ahora) }}
          </span>
        </template>

        <template #item.actions="{ item }">
          <div class="row-actions d-flex ga-1 justify-end">
            <v-btn
              aria-label="Ver dispositivo"
              icon="mdi-eye-outline"
              size="x-small"
              :to="`/dispositivos/${item.id}`"
              variant="text"
            />

            <v-btn
              v-if="esAdmin"
              aria-label="Editar dispositivo"
              icon="mdi-pencil-outline"
              size="x-small"
              variant="text"
              @click="abrirEdicion(item)"
            />

            <v-btn
              v-if="esAdmin"
              aria-label="Eliminar dispositivo"
              class="is-danger"
              icon="mdi-delete-outline"
              size="x-small"
              variant="text"
              @click="eliminar(item)"
            />
          </div>
        </template>

        <template #no-data>
          <div v-if="carga === 'listo'" class="empty-filter">
            <span class="font-serif">Ningún equipo coincide con el filtro.</span>
          </div>
        </template>
      </v-data-table>
    </v-card>

    <DeviceForm v-model="dlg" :dispositivo="editando" @saved="guardado" />
    <EnlacesDialog v-model="dlgEnlaces" :dispositivos="dispositivos" />
  </AppFrame>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import {
    type Dispositivo,
    dispositivosApi,
    type EstadoDispositivo,
    estadoInfo,
    type MetodoDispositivo,
    metodoLabel,
    type Muestra,
    type TipoDispositivo,
    tipoLabel,
  } from '@/api/dispositivos'
  import AppFrame from '@/components/AppFrame.vue'
  import DeviceForm from '@/components/devices/DeviceForm.vue'
  import EnlacesDialog from '@/components/devices/EnlacesDialog.vue'
  import { useSesion } from '@/composables/useSesion'
  import Swal from '@/lib/swal'
  import { fechaCorta, hace } from '@/lib/tiempo'

  // El lector consulta; solo el administrador modifica (el backend también lo exige).
  const { esAdmin } = useSesion()

  /* ───── Carga ───── */
  const dispositivos = ref<Dispositivo[]>([])
  const carga = ref<'cargando' | 'listo' | 'error'>('cargando')
  const errorCarga = ref('')
  /** Última muestra por equipo: undefined = cargando, null = sin muestras. */
  const observaciones = reactive<Record<number, Muestra | null | undefined>>({})
  let ctrl: AbortController | null = null

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  async function cargar () {
    ctrl?.abort()
    ctrl = new AbortController()
    carga.value = 'cargando'
    try {
      dispositivos.value = await dispositivosApi.listar(ctrl.signal)
      carga.value = 'listo'
      cargarObservaciones(ctrl.signal)
    } catch (error) {
      if (ctrl.signal.aborted) return
      errorCarga.value = textoError(error)
      carga.value = 'error'
    }
  }

  /**
   * La hora real de observación (sampledAt) vive en las muestras, no en el
   * CRUD. Se pide la última de cada equipo, de cuatro en cuatro para no
   * saturar el servidor.
   */
  async function cargarObservaciones (signal: AbortSignal) {
    const cola = dispositivos.value.map(d => d.id)
    const trabajador = async () => {
      while (cola.length > 0 && !signal.aborted) {
        const id = cola.shift()!
        try {
          observaciones[id] = await dispositivosApi.ultimaMuestra(id, signal)
        } catch {
          if (!signal.aborted) observaciones[id] = null
        }
      }
    }
    await Promise.all([trabajador(), trabajador(), trabajador(), trabajador()])
  }

  // Reloj para que "hace 3 min" avance solo.
  const ahora = ref(Date.now())
  let reloj: number | undefined
  onMounted(() => {
    cargar()
    reloj = window.setInterval(() => (ahora.value = Date.now()), 30_000)
  })
  onBeforeUnmount(() => {
    ctrl?.abort()
    clearInterval(reloj)
  })

  /* ───── Filtros ───── */
  const busqueda = ref('')
  const filtroTipo = ref<TipoDispositivo | null>(null)
  const filtroMetodo = ref<MetodoDispositivo | null>(null)
  const filtroEstado = ref<EstadoDispositivo | null>(null)
  const estados: EstadoDispositivo[] = ['online', 'warning', 'offline', 'desconocido']

  const opcionesTipo = (Object.keys(tipoLabel) as TipoDispositivo[]).map(v => ({ title: tipoLabel[v], value: v }))
  const opcionesMetodo = (Object.keys(metodoLabel) as MetodoDispositivo[]).map(v => ({ title: metodoLabel[v], value: v }))

  const norm = (s: string) => s.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()
  const filtrados = computed(() => {
    const q = norm(busqueda.value?.trim() ?? '')
    return dispositivos.value.filter(d =>
      (!q || [d.nombre, d.ip, d.ubicacion, d.fabricante, d.modelo].some(x => norm(x ?? '').includes(q)))
      && (!filtroTipo.value || d.tipo === filtroTipo.value)
      && (!filtroMetodo.value || d.metodo === filtroMetodo.value)
      && (!filtroEstado.value || d.estado === filtroEstado.value),
    )
  })

  const conteo = computed(() => {
    const c: Record<EstadoDispositivo, number> = { online: 0, warning: 0, offline: 0, desconocido: 0 }
    for (const d of dispositivos.value) c[d.estado] = (c[d.estado] ?? 0) + 1
    return c
  })

  const headers = [
    { title: 'Nombre', key: 'nombre' },
    { title: 'Dirección', key: 'ip' },
    { title: 'Tipo', key: 'tipo' },
    { title: 'Método', key: 'metodo' },
    { title: 'Estado', key: 'estado' },
    { title: 'Última observación', key: 'observado', sortable: false },
    { title: '', key: 'actions', sortable: false, align: 'end' },
  ] as const

  /* ───── Alta, edición y baja ───── */
  const dlg = ref(false)
  const dlgEnlaces = ref(false)
  const editando = ref<Dispositivo | null>(null)

  function abrirAlta () {
    editando.value = null
    dlg.value = true
  }

  function abrirEdicion (d: Dispositivo) {
    editando.value = d
    dlg.value = true
  }

  function guardado (d: Dispositivo) {
    const i = dispositivos.value.findIndex(x => x.id === d.id)
    if (i === -1) {
      dispositivos.value.unshift(d)
      observaciones[d.id] = null
    } else {
      dispositivos.value[i] = d
    }
    Swal.fire({ toast: true, icon: 'success', title: i === -1 ? `${d.nombre} agregado` : 'Cambios guardados' })
  }

  async function eliminar (d: Dispositivo) {
    const res = await Swal.fire({
      title: `¿Eliminar ${d.nombre}?`,
      text: `Se borra del inventario junto con todo su historial de disponibilidad (${d.ip}). No se puede deshacer.`,
      icon: 'warning',
      showCancelButton: true,
      confirmButtonText: 'Sí, eliminar',
      cancelButtonText: 'Cancelar',
      confirmButtonColor: '#FF5D73',
    })
    if (!res.isConfirmed) return
    try {
      await dispositivosApi.eliminar(d.id)
      dispositivos.value = dispositivos.value.filter(x => x.id !== d.id)
      Swal.fire({ toast: true, icon: 'success', title: `${d.nombre} eliminado` })
    } catch (error) {
      Swal.fire({ title: 'No se pudo eliminar', text: textoError(error), icon: 'error', confirmButtonText: 'Entendido' })
    }
  }
</script>

<style scoped>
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

.device-link {
  display: flex;
  flex-direction: column;
  gap: 2px;
  text-decoration: none;
}

.device-link__name {
  font-weight: 600;
  font-size: 14px;
  letter-spacing: -0.015em;
  color: var(--fg-1);
  transition: color 0.25s;
}

.device-link__loc {
  font-size: 12px;
  color: var(--fg-4);
}

.device-link:hover .device-link__name {
  color: var(--accent);
}

.obs {
  font-size: 12.5px;
  color: var(--fg-3);
}

.obs.is-loading {
  color: var(--fg-4);
}

.empty-filter {
  padding: 28px 0;
  text-align: center;
}

.empty-filter .font-serif {
  font-size: 20px;
  color: var(--fg-2);
}

@media (max-width: 700px) {
  .tally {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>

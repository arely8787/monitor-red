<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="d-flex align-center justify-space-between mb-5">
      <div>
        <h1 class="text-h5 font-weight-bold text-white mb-1">Alertas</h1>
        <div class="text-caption font-mono" style="color: #475569;">
          Gestión e historial de eventos e incidencias del sistema
        </div>
      </div>
    </div>

    <!-- Filtros y Buscador -->
    <v-card class="pa-4 mb-4" color="#0d1520" style="border-color: #1a2b42 !important;">
      <v-row dense align="center">
        <v-col cols="12" md="4">
          <v-text-field
            v-model="search"
            clearable
            density="compact"
            hide-details
            placeholder="Buscar por dispositivo..."
            prepend-inner-icon="mdi-magnify"
            variant="outlined"
          ></v-text-field>
        </v-col>

        <v-col cols="12" md="4" sm="6">
          <v-select
            v-model="severidadFiltro"
            clearable
            density="compact"
            hide-details
            :items="[
              { title: 'Todas las severidades', value: null },
              { title: 'Crítica', value: 'critica' },
              { title: 'Advertencia', value: 'advertencia' },
              { title: 'Info', value: 'info' }
            ]"
            label="Severidad"
            variant="outlined"
          ></v-select>
        </v-col>

        <v-col cols="12" md="4" sm="6">
          <v-select
            v-model="estadoFiltro"
            clearable
            density="compact"
            hide-details
            :items="[
              { title: 'Todos los estados', value: null },
              { title: 'Activa', value: 'abierta' },
              { title: 'Resuelta', value: 'resuelta' }
            ]"
            label="Estado"
            variant="outlined"
          ></v-select>
        </v-col>
      </v-row>
    </v-card>

    <!-- Tabla de Alertas -->
    <v-card color="#0d1520" style="border-color: #1a2b42 !important;">
      <v-data-table
        class="bg-transparent cursor-pointer"
        :headers="headers"
        :items="filteredAlertas"
        :search="search"
        @click:row="verDetalle"
      >
        <template v-slot:item.dispositivo="{ value }">
          <span class="font-mono text-subtitle-2 font-weight-bold text-white">{{ value }}</span>
        </template>

        <template v-slot:item.tipo="{ value }">
          <span class="text-caption font-mono" style="color: #cbd5e1;">{{ value }}</span>
        </template>

        <template v-slot:item.severidad="{ value }">
          <span
            class="text-caption font-mono px-2 py-1 rounded-xs"
            :style="{
              backgroundColor: value === 'critica' ? 'rgba(239, 68, 68, 0.15)' : value === 'advertencia' ? 'rgba(245, 158, 11, 0.15)' : 'rgba(14, 165, 233, 0.15)',
              color: value === 'critica' ? '#ef4444' : value === 'advertencia' ? '#f59e0b' : '#0ea5e9'
            }"
          >
            {{ value === 'critica' ? 'Crítica' : value === 'advertencia' ? 'Advertencia' : 'Info' }}
          </span>
        </template>

        <template v-slot:item.inicio="{ value }">
          <span class="font-mono text-caption" style="color: #475569;">{{ value }}</span>
        </template>

        <template v-slot:item.estado="{ value }">
          <span
            class="text-caption font-mono px-2 py-1 rounded-xs"
            :style="{
              backgroundColor: value === 'abierta' ? 'rgba(239,68,68,0.1)' : 'rgba(255,255,255,0.03)',
              color: value === 'abierta' ? '#ef4444' : '#475569'
            }"
          >
            {{ value === 'abierta' ? 'Activa' : 'Resuelta' }}
          </span>
        </template>

        <template v-slot:no-data>
          <div class="pa-4 text-center text-caption font-mono" style="color: #475569;">
            No se encontraron alertas en el registro.
          </div>
        </template>
      </v-data-table>
    </v-card>

    <!-- Diálogo Detalle de Alerta -->
    <v-dialog v-model="dialog" max-width="500">
      <v-card v-if="selectedAlerta" color="#0d1520" style="border-color: #1a2b42 !important;">
        <v-card-title class="pa-4 font-mono text-subtitle-1 border-b text-white d-flex align-center justify-space-between" style="border-color: #1a2b42 !important;">
          <span>Detalle de Alerta #{{ selectedAlerta.id }}</span>
          <span
            class="text-caption font-mono px-2 py-1 rounded-xs"
            :style="{
              backgroundColor: selectedAlerta.severidad === 'critica' ? 'rgba(239, 68, 68, 0.15)' : selectedAlerta.severidad === 'advertencia' ? 'rgba(245, 158, 11, 0.15)' : 'rgba(14, 165, 233, 0.15)',
              color: selectedAlerta.severidad === 'critica' ? '#ef4444' : selectedAlerta.severidad === 'advertencia' ? '#f59e0b' : '#0ea5e9'
            }"
          >
            {{ selectedAlerta.severidad === 'critica' ? 'Crítica' : selectedAlerta.severidad === 'advertencia' ? 'Advertencia' : 'Info' }}
          </span>
        </v-card-title>

        <v-card-text class="pa-4">
          <div class="mb-3">
            <div class="text-caption font-mono" style="color: #475569;">DISPOSITIVO AFECTADO</div>
            <div class="text-body-1 font-mono font-weight-bold text-white">{{ selectedAlerta.dispositivo }}</div>
          </div>

          <div class="mb-3">
            <div class="text-caption font-mono" style="color: #475569;">TIPO Y DESCRIPCIÓN</div>
            <div class="text-body-2 text-white mb-1">{{ selectedAlerta.tipo }}</div>
            <div class="text-caption" style="color: #cbd5e1;">{{ selectedAlerta.descripcion }}</div>
          </div>

          <v-row dense class="mb-2">
            <v-col cols="6">
              <div class="text-caption font-mono" style="color: #475569;">INICIO</div>
              <div class="text-caption font-mono text-white">{{ selectedAlerta.inicio }}</div>
            </v-col>
            <v-col cols="6">
              <div class="text-caption font-mono" style="color: #475569;">ESTADO ACTUAL</div>
              <div
                class="text-caption font-mono font-weight-bold"
                :style="{ color: selectedAlerta.estado === 'abierta' ? '#ef4444' : '#22c55e' }"
              >
                {{ selectedAlerta.estado === 'abierta' ? 'Activa' : 'Resuelta' }}
              </div>
            </v-col>
          </v-row>
        </v-card-text>

        <v-divider style="border-color: #1a2b42 !important;"></v-divider>

        <v-card-actions class="pa-3 ga-2">
          <v-btn
            class="font-mono text-caption"
            color="#1a2b42"
            style="color: #0ea5e9;"
            variant="flat"
            @click="generarReporte"
          >
            Generar reporte
          </v-btn>

          <v-spacer></v-spacer>

          <v-btn
            v-if="selectedAlerta.estado === 'abierta'"
            class="font-mono text-caption"
            color="#22c55e"
            variant="flat"
            @click="marcarResuelta"
          >
            Marcar como resuelta
          </v-btn>

          <v-btn class="font-mono text-caption" color="#cbd5e1" variant="plain" @click="dialog = false">Cerrar</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </AppFrame>
</template>

<script lang="ts" setup>
import AppFrame from '@/components/AppFrame.vue'
import { ref, shallowRef, computed, onMounted } from 'vue'
import { alertas as initialAlertas, type Alerta } from '@/data/mock'
import Swal from 'sweetalert2'

const listaAlertas = ref<Alerta[]>([])

const search = ref('')
const severidadFiltro = ref<string | null>(null)
const estadoFiltro = ref<string | null>(null)

const dialog = shallowRef(false)
const selectedAlerta = ref<Alerta | null>(null)

const headers = [
  { title: 'DISPOSITIVO', key: 'dispositivo', align: 'start' },
  { title: 'TIPO DE EVENTO', key: 'tipo' },
  { title: 'SEVERIDAD', key: 'severidad' },
  { title: 'FECHA Y HORA INICIO', key: 'inicio' },
  { title: 'ESTADO', key: 'estado', align: 'end' },
] as const

onMounted(() => {
  listaAlertas.value = [...initialAlertas] as Alerta[]
})

const filteredAlertas = computed(() => {
  return listaAlertas.value.filter(a => {
    const matchSev = !severidadFiltro.value || a.severidad === severidadFiltro.value
    const matchEst = !estadoFiltro.value || a.estado === estadoFiltro.value
    return matchSev && matchEst
  })
})

const verDetalle = (_event: Event, { item }: { item: Alerta }) => {
  selectedAlerta.value = item
  dialog.value = true
}

const marcarResuelta = () => {
  if (!selectedAlerta.value) return

  Swal.fire({
    title: '¿Resolver alerta?',
    text: `La alerta en "${selectedAlerta.value.dispositivo}" se marcará como resuelta.`,
    icon: 'question',
    showCancelButton: true,
    confirmButtonText: 'Sí, resolver',
    cancelButtonText: 'Cancelar',
    background: '#0d1520',
    color: '#cbd5e1',
    confirmButtonColor: '#22c55e'
  }).then((result) => {
    if (!result.isConfirmed) return

    const idx = listaAlertas.value.findIndex(a => a.id === selectedAlerta.value!.id)
    if (idx !== -1) {
      listaAlertas.value[idx].estado = 'resuelta'
    }

    dialog.value = false

    Swal.fire({
      toast: true,
      position: 'top-end',
      icon: 'success',
      title: 'Alerta marcada como resuelta',
      showConfirmButton: false,
      timer: 2000,
      background: '#0d1520',
      color: '#cbd5e1'
    })
  })
}

const generarReporte = () => {
  if (!selectedAlerta.value) return

  Swal.fire({
    title: '¿Generar reporte?',
    text: `Se exportará la ficha técnica del incidente #${selectedAlerta.value.id}`,
    icon: 'info',
    showCancelButton: true,
    confirmButtonText: 'Generar',
    cancelButtonText: 'Cancelar',
    background: '#0d1520',
    color: '#cbd5e1',
    confirmButtonColor: '#0ea5e9'
  }).then((result) => {
    if (!result.isConfirmed) return

    Swal.fire({
      toast: true,
      position: 'top-end',
      icon: 'success',
      title: 'Reporte generado en segundo plano',
      showConfirmButton: false,
      timer: 2000,
      background: '#0d1520',
      color: '#cbd5e1'
    })
  })
}
</script>
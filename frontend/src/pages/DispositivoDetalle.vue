<template>
  <!-- Encabezado -->
  <div class="d-flex align-center ga-3 mb-5">
    <v-btn
      class="font-mono text-caption"
      color="#1a2b42"
      icon="mdi-arrow-left"
      rounded="xs"
      style="color: #0ea5e9;"
      to="/dispositivos"
      variant="flat"
    ></v-btn>

    <div v-if="dispositivo">
      <h1 class="text-h5 font-weight-bold text-white mb-1">{{ dispositivo.nombre }}</h1>
      <div class="d-flex align-center ga-3">
        <span class="text-caption font-mono" style="color: #475569;">{{ dispositivo.ip }}</span>
        <div class="d-flex align-center ga-2">
          <span
            class="rounded-circle"
            :style="{
              width: '8px',
              height: '8px',
              backgroundColor: colorEstado
            }"
          ></span>
          <span class="text-caption font-weight-medium font-mono" :style="{ color: colorEstado }">
            {{ etiquetaEstado }}
          </span>
        </div>
      </div>
    </div>

    <div v-else-if="!cargando">
      <h1 class="text-h5 font-weight-bold text-white mb-1">Dispositivo</h1>
      <div class="text-caption font-mono" style="color: #475569;">#{{ id }}</div>
    </div>
  </div>

  <v-alert
    v-if="error"
    class="mb-4 font-mono text-caption"
    color="#0d1520"
    style="border-color: #1a2b42 !important;"
    variant="flat"
  >
    <div class="d-flex align-center justify-space-between ga-3">
      <span style="color: #ef4444;">{{ error }}</span>
      <v-btn
        v-if="!noEncontrado"
        class="font-mono text-caption"
        color="#1a2b42"
        style="color: #0ea5e9;"
        variant="flat"
        @click="cargar"
      >
        Reintentar
      </v-btn>
    </div>
  </v-alert>

  <v-row v-if="cargando" dense>
    <v-col v-for="n in 4" :key="n" cols="12" md="3" sm="6">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <v-skeleton-loader color="#1a2b42" type="heading, paragraph"></v-skeleton-loader>
      </v-card>
    </v-col>
    <v-col cols="12">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <v-skeleton-loader color="#1a2b42" type="table"></v-skeleton-loader>
      </v-card>
    </v-col>
  </v-row>

  <template v-else-if="dispositivo">
    <!-- Métricas -->
    <v-row class="mb-4" dense>
      <v-col cols="12" md="3" sm="6">
        <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
          <div class="text-caption font-mono font-weight-bold mb-2" style="color: #0ea5e9; letter-spacing: 0.1em;">
            CPU
          </div>
          <div class="text-h4 font-mono font-weight-bold mb-1" style="color: #0ea5e9; font-size: 32px !important;">
            {{ dispositivo.estado === 'offline' ? 'N/A' : `${dispositivo.cpu}%` }}
          </div>
          <v-progress-linear
            v-if="dispositivo.estado !== 'offline'"
            bg-color="#1a2b42"
            color="#0ea5e9"
            height="6"
            :model-value="dispositivo.cpu"
            rounded
          ></v-progress-linear>
        </v-card>
      </v-col>

      <v-col cols="12" md="3" sm="6">
        <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
          <div class="text-caption font-mono font-weight-bold mb-2" style="color: #22c55e; letter-spacing: 0.1em;">
            MEMORIA
          </div>
          <div class="text-h4 font-mono font-weight-bold mb-1" style="color: #22c55e; font-size: 32px !important;">
            {{ dispositivo.estado === 'offline' ? 'N/A' : `${dispositivo.memoria}%` }}
          </div>
          <v-progress-linear
            v-if="dispositivo.estado !== 'offline'"
            bg-color="#1a2b42"
            color="#22c55e"
            height="6"
            :model-value="dispositivo.memoria"
            rounded
          ></v-progress-linear>
        </v-card>
      </v-col>

      <v-col cols="12" md="3" sm="6">
        <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
          <div class="text-caption font-mono font-weight-bold mb-2" style="color: #f59e0b; letter-spacing: 0.1em;">
            UPTIME
          </div>
          <div class="text-h4 font-mono font-weight-bold mb-1" style="color: #f59e0b; font-size: 32px !important;">
            {{ formatearUptime(dispositivo.uptime) }}
          </div>
          <div class="text-caption" style="color: #475569;">tiempo en línea</div>
        </v-card>
      </v-col>

      <v-col cols="12" md="3" sm="6">
        <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
          <div class="text-caption font-mono font-weight-bold mb-2" style="color: #cbd5e1; letter-spacing: 0.1em;">
            MÉTODO
          </div>
          <div class="text-h4 font-mono font-weight-bold mb-1" style="color: #cbd5e1; font-size: 32px !important;">
            {{ METODO_ETIQUETAS[dispositivo.metodo] }}
          </div>
          <div class="text-caption" style="color: #475569;">último ping {{ tiempoRelativo(dispositivo.ultimoPing) }}</div>
        </v-card>
      </v-col>
    </v-row>

    <!-- Ficha técnica -->
    <v-card color="#0d1520" style="border-color: #1a2b42 !important;">
      <div class="pa-4 border-b" style="border-color: #1a2b42 !important;">
        <span class="text-body-2 font-weight-semibold text-white">Ficha del equipo</span>
      </div>

      <v-row class="pa-4" dense>
        <v-col v-for="campo in ficha" :key="campo.label" cols="12" md="6" lg="4">
          <div class="text-caption font-mono" style="color: #475569;">{{ campo.label }}</div>
          <div class="text-body-2 font-mono text-white text-truncate">{{ campo.valor }}</div>
        </v-col>
      </v-row>
    </v-card>
  </template>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ApiError } from '@/api/client'
import { dispositivosApi } from '@/api/dispositivos'
import { METODO_ETIQUETAS, type Dispositivo } from '@/data/mock'
import { formatearUptime, tiempoRelativo } from '@/utils/tiempo'

const route = useRoute()

const id = computed(() => Number(route.params.id))
const dispositivo = ref<Dispositivo | null>(null)
const cargando = ref(true)
const error = ref('')
const noEncontrado = ref(false)

const estados: Record<Dispositivo['estado'], { etiqueta: string; color: string }> = {
  desconocido: { etiqueta: 'Desconocido', color: '#94a3b8' },
  online: { etiqueta: 'En línea', color: '#22c55e' },
  warning: { etiqueta: 'Advertencia', color: '#f59e0b' },
  offline: { etiqueta: 'Caído', color: '#ef4444' }
}

const etiquetaEstado = computed(() =>
  dispositivo.value ? estados[dispositivo.value.estado].etiqueta : ''
)

const colorEstado = computed(() =>
  dispositivo.value ? estados[dispositivo.value.estado].color : '#475569'
)

const ficha = computed(() => {
  if (!dispositivo.value) return []

  const d = dispositivo.value

  return [
    { label: 'IDENTIFICADOR', valor: `#${d.id}` },
    { label: 'NOMBRE', valor: d.nombre },
    { label: 'DIRECCIÓN IP', valor: d.ip },
    { label: 'TIPO', valor: d.tipo },
    { label: 'UBICACIÓN', valor: d.ubicacion || '—' },
    { label: 'ESTADO', valor: etiquetaEstado.value },
    { label: 'FABRICANTE', valor: d.fabricante || '—' },
    { label: 'MODELO', valor: d.modelo || '—' },
    { label: 'MÉTODO DE MONITOREO', valor: METODO_ETIQUETAS[d.metodo] },
    { label: 'CPU', valor: d.estado === 'offline' ? 'N/A' : `${d.cpu}%` },
    { label: 'MEMORIA', valor: d.estado === 'offline' ? 'N/A' : `${d.memoria}%` },
    { label: 'UPTIME', valor: formatearUptime(d.uptime) },
    { label: 'ÚLTIMO PING', valor: tiempoRelativo(d.ultimoPing) },
  ]
})

const cargar = async () => {
  cargando.value = true
  error.value = ''
  noEncontrado.value = false

  try {
    dispositivo.value = await dispositivosApi.obtener(id.value)
  } catch (e) {
    dispositivo.value = null
    noEncontrado.value = e instanceof ApiError && e.status === 404
    error.value = e instanceof ApiError
      ? e.message
      : 'Ocurrió un error inesperado al cargar el dispositivo.'
  } finally {
    cargando.value = false
  }
}

watch(id, cargar, { immediate: true })
</script>

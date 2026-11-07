<template>
  <!-- Encabezado -->
  <div class="d-flex align-center justify-space-between mb-5">
    <div>
      <h1 class="text-h5 font-weight-bold text-white mb-1">Dashboard</h1>
      <div class="text-caption font-mono" style="color: #475569;">
        {{ fechaHoraActual }} — actualizado hace {{ segundosActualizado }} s
      </div>
    </div>

    <div class="d-flex align-center ga-2">
      <v-btn
        class="font-mono text-caption"
        color="#1a2b42"
        density="compact"
        height="28"
        icon="mdi-refresh"
        rounded="xs"
        style="color: #0ea5e9;"
        :loading="cargando"
        variant="flat"
        @click="cargar"
      ></v-btn>

      <div class="d-flex ga-1 bg-surface pa-1 border rounded-xs" style="background-color: #0d1520; border-color: #1a2b42 !important;">
        <v-btn
          v-for="p in ['dia', 'semana', 'mes']"
          :key="p"
          class="text-capitalize font-mono text-caption px-3"
          :color="periodo === p ? '#0ea5e9' : 'transparent'"
          density="compact"
          elevation="0"
          height="28"
          rounded="xs"
          :style="{ color: periodo === p ? '#ffffff' : '#475569' }"
          variant="flat"
          @click="periodo = p as any"
        >
          {{ p === 'dia' ? 'Día' : p === 'semana' ? 'Semana' : 'Mes' }}
        </v-btn>
      </div>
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

  <!-- Tarjetas Resumen -->
  <v-row class="mb-4" dense>
    <v-col cols="12" md="3" sm="6">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <div class="text-caption font-mono font-weight-bold mb-2" style="color: #0ea5e9; letter-spacing: 0.1em;">
          TOTAL DISPOSITIVOS
        </div>
        <div class="text-h4 font-mono font-weight-bold mb-1" style="color: #0ea5e9; font-size: 32px !important;">
          {{ totalDispositivos }}
        </div>
        <div class="text-caption" style="color: #475569;">routers, switches, servidores</div>
      </v-card>
    </v-col>

    <v-col cols="12" md="3" sm="6">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <div class="text-caption font-mono font-weight-bold mb-2" style="color: #22c55e; letter-spacing: 0.1em;">
          EN LÍNEA
        </div>
        <div class="text-h4 font-mono font-weight-bold mb-1" style="color: #22c55e; font-size: 32px !important;">
          {{ enLinea }}
        </div>
        <div class="text-caption" style="color: #475569;">{{ porcentajeDisponibilidad }}% de disponibilidad</div>
      </v-card>
    </v-col>

    <v-col cols="12" md="3" sm="6">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <div class="text-caption font-mono font-weight-bold mb-2" style="color: #ef4444; letter-spacing: 0.1em;">
          CAÍDOS
        </div>
        <div class="text-h4 font-mono font-weight-bold mb-1" style="color: #ef4444; font-size: 32px !important;">
          {{ caidos }}
        </div>
        <div class="text-caption" style="color: #475569;">requieren atención inmediata</div>
      </v-card>
    </v-col>

    <v-col cols="12" md="3" sm="6">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <div class="text-caption font-mono font-weight-bold mb-2" style="color: #f59e0b; letter-spacing: 0.1em;">
          ALERTAS ACTIVAS
        </div>
        <div class="text-h4 font-mono font-weight-bold mb-1" style="color: #f59e0b; font-size: 32px !important;">
          {{ alertasActivas }}
        </div>
        <div class="text-caption" style="color: #475569;">{{ alertasAdvertencia }} con advertencia</div>
      </v-card>
    </v-col>
  </v-row>

  <!-- Gráficas Lado a Lado -->
  <v-row class="mb-4" dense>
    <v-col cols="12" md="6">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <div class="d-flex align-center justify-space-between mb-1">
          <span class="text-body-2 font-weight-semibold text-white">Disponibilidad general</span>
          <span class="text-body-1 font-mono font-weight-bold" style="color: #22c55e;">92.4%</span>
        </div>
        <div class="text-caption font-mono mb-3" style="color: #475569;">Últimas 24 horas</div>
        <v-chart class="chart" :option="disponibilidadOption" style="height: 180px; width: 100%;" />
      </v-card>
    </v-col>

    <v-col cols="12" md="6">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <div class="d-flex align-center justify-space-between mb-1">
          <span class="text-body-2 font-weight-semibold text-white">CPU promedio (red)</span>
          <span class="text-body-1 font-mono font-weight-bold" style="color: #0ea5e9;">47.2%</span>
        </div>
        <div class="text-caption font-mono mb-3" style="color: #475569;">Últimas 24 horas</div>
        <v-chart class="chart" :option="cpuOption" style="height: 180px; width: 100%;" />
      </v-card>
    </v-col>
  </v-row>

  <!-- Tablas / Listas Rápidas -->
  <v-row dense>
    <!-- Estado de dispositivos -->
    <v-col cols="12" md="6">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <div class="d-flex align-center justify-space-between mb-4">
          <span class="text-body-2 font-weight-semibold text-white">Estado de dispositivos</span>
          <router-link class="text-caption font-mono text-decoration-none" style="color: #0ea5e9;" to="/dispositivos">
            Ver todos →
          </router-link>
        </div>

        <v-progress-linear v-if="cargando" class="mb-2" color="#0ea5e9" height="2" indeterminate></v-progress-linear>

        <v-skeleton-loader v-if="cargando" color="#1a2b42" type="list-item-three-line@5"></v-skeleton-loader>

        <div v-else-if="error" class="pa-4 text-center text-caption font-mono" style="color: #475569;">
          No se pudo cargar el estado de los dispositivos.
        </div>

        <div v-else v-for="d in dispositivos" :key="d.id" class="d-flex align-center justify-space-between py-2 border-b" style="border-color: #1a2b42 !important;">
          <div class="d-flex align-center ga-3">
            <span
              class="rounded-circle"
              :style="{
                width: '8px',
                height: '8px',
                backgroundColor: d.estado === 'online' ? '#22c55e' : d.estado === 'warning' ? '#f59e0b' : '#ef4444'
              }"
            ></span>
            <div>
              <div class="text-body-2 font-mono text-white">{{ d.nombre }}</div>
              <div class="text-caption font-mono" style="color: #475569;">{{ d.ip }}</div>
            </div>
          </div>

          <div class="text-end font-mono">
            <div v-if="d.estado !== 'offline'" class="text-caption" style="color: #475569;">CPU {{ d.cpu }}%</div>
            <div
              class="text-caption font-weight-medium"
              :style="{
                color: d.estado === 'online' ? '#22c55e' : d.estado === 'warning' ? '#f59e0b' : '#ef4444'
              }"
            >
              {{ d.estado === 'online' ? 'En línea' : d.estado === 'warning' ? 'Advertencia' : 'Caído' }}
            </div>
          </div>
        </div>
      </v-card>
    </v-col>

    <!-- Alertas recientes -->
    <v-col cols="12" md="6">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <div class="d-flex align-center justify-space-between mb-4">
          <span class="text-body-2 font-weight-semibold text-white">Alertas recientes</span>
          <router-link class="text-caption font-mono text-decoration-none" style="color: #0ea5e9;" to="/alertas">
            Ver todas →
          </router-link>
        </div>

        <div v-for="a in alertas" :key="a.id" class="d-flex align-center justify-space-between py-2 border-b" style="border-color: #1a2b42 !important;">
          <div class="d-flex align-center ga-3">
            <span
              class="rounded-circle"
              :style="{
                width: '8px',
                height: '8px',
                backgroundColor: a.severidad === 'critica' ? '#ef4444' : a.severidad === 'advertencia' ? '#f59e0b' : '#0ea5e9'
              }"
            ></span>
            <div>
              <div class="d-flex align-center ga-2">
                <span class="text-body-2 font-mono text-white">{{ a.dispositivo }}</span>
                <span
                  class="text-caption px-1 rounded-xs font-mono"
                  :style="{
                    fontSize: '11px',
                    backgroundColor: a.severidad === 'critica' ? 'rgba(239,68,68,0.15)' : 'rgba(245,158,11,0.15)',
                    color: a.severidad === 'critica' ? '#ef4444' : '#f59e0b'
                  }"
                >
                  {{ a.tipo }}
                </span>
              </div>
              <div class="text-caption font-mono" style="color: #475569;">{{ a.inicio }}</div>
            </div>
          </div>

          <div>
            <span
              class="text-caption font-mono px-2 py-1 rounded-xs"
              :style="{
                backgroundColor: a.estado === 'abierta' ? 'rgba(239,68,68,0.1)' : 'rgba(255,255,255,0.03)',
                color: a.estado === 'abierta' ? '#ef4444' : '#475569'
              }"
            >
              {{ a.estado === 'abierta' ? 'Activa' : 'Resuelta' }}
            </span>
          </div>
        </div>
      </v-card>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { alertas, type Dispositivo } from '@/data/mock'
import { ApiError } from '@/api/client'
import { dispositivosApi } from '@/api/dispositivos'
import { formatearFechaHora } from '@/utils/tiempo'

import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import VChart from 'vue-echarts'

use([CanvasRenderer, LineChart, GridComponent, TooltipComponent])

const periodo = ref<'dia' | 'semana' | 'mes'>('dia')
const dispositivos = ref<Dispositivo[]>([])
const cargando = ref(true)
const error = ref('')

const ahora = ref(new Date())
const segundosActualizado = ref(0)

const timerReloj = setInterval(() => {
  ahora.value = new Date()
}, 60_000)

const timerActualizado = setInterval(() => {
  segundosActualizado.value++
}, 1000)

onUnmounted(() => {
  clearInterval(timerReloj)
  clearInterval(timerActualizado)
})

const fechaHoraActual = computed(() => formatearFechaHora(ahora.value))

const cargar = async () => {
  cargando.value = true
  error.value = ''

  try {
    dispositivos.value = await dispositivosApi.listar()
    ahora.value = new Date()
    segundosActualizado.value = 0
  } catch (e) {
    dispositivos.value = []
    error.value = e instanceof ApiError
      ? e.message
      : 'Ocurrió un error inesperado al cargar los dispositivos.'
  } finally {
    cargando.value = false
  }
}

onMounted(cargar)

// Métricas
const totalDispositivos = computed(() => dispositivos.value.length)
const enLinea = computed(() => dispositivos.value.filter(d => d.estado === 'online').length)
const caidos = computed(() => dispositivos.value.filter(d => d.estado === 'offline').length)
const alertasActivas = computed(() => alertas.filter(a => a.estado === 'abierta').length)
const alertasAdvertencia = computed(() => alertas.filter(a => a.estado === 'abierta' && a.severidad === 'advertencia').length)
const porcentajeDisponibilidad = computed(() => totalDispositivos.value ? Math.round((enLinea.value / totalDispositivos.value) * 100) : 0)

// Datos para ECharts según filtro
const horas = ['00:00', '06:00', '12:00', '18:00', '24:00']

const datasetDisponibilidad = {
  dia: [68, 92, 75, 88, 92.4],
  semana: [85, 88, 90, 89, 92.4],
  mes: [90, 91, 89, 93, 92.4],
}

const datasetCpu = {
  dia: [15, 62, 38, 55, 47.2],
  semana: [40, 50, 42, 60, 47.2],
  mes: [35, 45, 52, 48, 47.2],
}

const getChartOption = (colorHex: string, dataValues: number[]) => ({
  grid: { top: 10, right: 10, bottom: 20, left: 30 },
  tooltip: {
    trigger: 'axis',
    backgroundColor: '#0d1520',
    borderColor: '#1a2b42',
    textStyle: { color: '#cbd5e1', fontFamily: 'JetBrains Mono' },
  },
  xAxis: {
    type: 'category',
    data: horas,
    axisLine: { show: false },
    axisTick: { show: false },
    axisLabel: { color: '#475569', fontFamily: 'JetBrains Mono', fontSize: 10 },
  },
  yAxis: {
    type: 'value',
    min: 0,
    max: 100,
    interval: 25,
    splitLine: { lineStyle: { color: '#1a2b42', type: 'dashed' } },
    axisLabel: { color: '#475569', fontFamily: 'JetBrains Mono', fontSize: 10 },
  },
  series: [
    {
      data: dataValues,
      type: 'line',
      smooth: true,
      showSymbol: false,
      lineStyle: { color: colorHex, width: 2 },
      areaStyle: {
        color: {
          type: 'linear',
          x: 0,
          y: 0,
          x2: 0,
          y2: 1,
          colorStops: [
            { offset: 0, color: colorHex + '40' },
            { offset: 1, color: colorHex + '00' },
          ],
        },
      },
    },
  ],
})

const disponibilidadOption = computed(() => getChartOption('#22c55e', datasetDisponibilidad[periodo.value]))
const cpuOption = computed(() => getChartOption('#0ea5e9', datasetCpu[periodo.value]))
</script>
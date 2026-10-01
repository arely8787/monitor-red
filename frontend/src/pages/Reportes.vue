<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="mb-5">
      <h1 class="text-h5 font-weight-bold text-white mb-1">Reportes</h1>
      <div class="text-caption font-mono" style="color: #475569;">
        {{ reportes.length }} reportes generados
      </div>
    </div>

    <v-row dense>
      <!-- Columna Izquierda: Buscador y Lista -->
      <v-col cols="12" md="6">
        <v-text-field
          v-model="search"
          clearable
          density="compact"
          hide-details
          placeholder="Filtrar por dispositivo..."
          variant="outlined"
          class="mb-3"
        ></v-text-field>

        <v-card color="#0d1520" style="border-color: #1a2b42 !important;">
          <div class="d-flex flex-column">
            <div
              v-for="rep in filteredReportes"
              :key="rep.id"
              class="pa-4 border-b cursor-pointer d-flex align-center justify-space-between"
              :style="{
                borderColor: '#1a2b42 !important',
                backgroundColor: selectedReporte?.id === rep.id ? 'rgba(14, 165, 233, 0.05)' : 'transparent'
              }"
              @click="selectedReporte = rep"
            >
              <div>
                <div class="d-flex align-center ga-2 mb-1">
                  <span class="text-subtitle-2 font-weight-bold text-white">{{ rep.dispositivo }}</span>
                  <span
                    class="text-caption font-mono px-2 py-0 rounded-xs"
                    style="background-color: rgba(14, 165, 233, 0.15); color: #0ea5e9;"
                  >
                    {{ rep.tipo }}
                  </span>
                </div>
                <div class="text-caption font-mono" style="color: #475569;">
                  Duración: <span style="color: #cbd5e1;">{{ rep.duracion }}</span>
                </div>
                <div class="text-caption font-mono" style="color: #475569;">
                  {{ rep.fecha }}
                </div>
              </div>

              <div class="d-flex ga-1">
                <v-btn size="x-small" variant="outlined" style="border-color: #1a2b42; color: #cbd5e1;" @click.stop="exportar('PDF', rep)">PDF</v-btn>
                <v-btn size="x-small" variant="outlined" style="border-color: #1a2b42; color: #cbd5e1;" @click.stop="exportar('XLSX', rep)">XLSX</v-btn>
              </div>
            </div>
          </div>
        </v-card>
      </v-col>

      <!-- Columna Derecha: Vista Previa y Exportación -->
      <v-col cols="12" md="6">
        <v-card v-if="selectedReporte" class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
          <h2 class="text-h6 font-weight-bold text-white mb-1">Reporte de incidente</h2>
          <div class="text-caption font-mono mb-4" style="color: #475569;">
            Generado: {{ selectedReporte.fecha }} · Por: {{ selectedReporte.generadoPor }}
          </div>

          <v-row dense class="mb-4">
            <v-col cols="6">
              <div class="text-caption font-mono" style="color: #475569;">Dispositivo:</div>
              <div class="text-body-2 font-mono text-white">{{ selectedReporte.dispositivo }}</div>
            </v-col>
            <v-col cols="6">
              <div class="text-caption font-mono" style="color: #475569;">Tipo de evento:</div>
              <div class="text-body-2 font-mono text-white">{{ selectedReporte.tipo }}</div>
            </v-col>
            <v-col cols="6" class="mt-2">
              <div class="text-caption font-mono" style="color: #475569;">Duración:</div>
              <div class="text-body-2 font-mono text-white">{{ selectedReporte.duracion }}</div>
            </v-col>
            <v-col cols="6" class="mt-2">
              <div class="text-caption font-mono" style="color: #475569;">Generado por:</div>
              <div class="text-body-2 font-mono text-white">{{ selectedReporte.generadoPor }}</div>
            </v-col>
          </v-row>

          <div class="mb-4">
            <div class="text-caption font-mono text-uppercase mb-1" style="color: #475569;">IMPACTO ESTIMADO</div>
            <v-card class="pa-3" color="#090e17" style="border: 1px solid #1a2b42 !important;">
              <div class="text-body-2 text-white">{{ selectedReporte.impacto }}</div>
            </v-card>
          </div>

          <div class="mb-4">
            <div class="text-caption font-mono text-uppercase mb-1" style="color: #475569;">COMENTARIOS</div>
            <v-textarea
              v-model="comentariosReporte"
              density="compact"
              hide-details
              placeholder="Agregar comentarios al reporte..."
              rows="3"
              variant="outlined"
            ></v-textarea>
          </div>

          <div class="d-flex ga-3">
            <v-btn
              class="flex-grow-1 text-capitalize font-mono text-caption"
              color="#ef4444"
              density="comfortable"
              rounded="xs"
              variant="outlined"
              @click="exportar('PDF', selectedReporte)"
            >
              Exportar PDF
            </v-btn>

            <v-btn
              class="flex-grow-1 text-capitalize font-mono text-caption"
              color="#22c55e"
              density="comfortable"
              rounded="xs"
              variant="outlined"
              @click="exportar('Excel', selectedReporte)"
            >
              Exportar Excel
            </v-btn>
          </div>
        </v-card>
      </v-col>
    </v-row>
  </AppFrame>
</template>

<script lang="ts" setup>
import AppFrame from '@/components/AppFrame.vue'
import { ref, computed, onMounted } from 'vue'
import Swal from 'sweetalert2'

interface Reporte {
  id: number
  dispositivo: string
  tipo: string
  duracion: string
  fecha: string
  generadoPor: string
  impacto: string
}

const search = ref('')
const comentariosReporte = ref('')
const reportes = ref<Reporte[]>([])
const selectedReporte = ref<Reporte | null>(null)

onMounted(() => {
  reportes.value = [
    {
      id: 1,
      dispositivo: 'Dist-Switch-01',
      tipo: 'Caída',
      duracion: '29 min',
      fecha: '28/09/2026 22:44',
      generadoPor: 'Sistema',
      impacto: 'Pérdida de conectividad en piso 2. ~40 usuarios afectados.'
    },
    {
      id: 2,
      dispositivo: 'Core-Router-01',
      tipo: 'CPU alta',
      duracion: '18 min',
      fecha: '27/09/2026 14:18',
      generadoPor: 'Sistema',
      impacto: 'Degradación temporal en enrutamiento secundario BGP.'
    }
  ]
  selectedReporte.value = reportes.value[0]
})

const filteredReportes = computed(() => {
  if (!search.value) return reportes.value
  return reportes.value.filter(r => r.dispositivo.toLowerCase().includes(search.value.toLowerCase()))
})

const exportar = (formato: string, reporte: Reporte) => {
  Swal.fire({
    title: `¿Exportar en ${formato}?`,
    text: `Generando archivo de reporte para ${reporte.dispositivo}`,
    icon: 'question',
    showCancelButton: true,
    confirmButtonText: 'Exportar',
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
      title: `Reporte descargado correctamente (${formato})`,
      showConfirmButton: false,
      timer: 2000,
      background: '#0d1520',
      color: '#cbd5e1'
    })
  })
}
</script>
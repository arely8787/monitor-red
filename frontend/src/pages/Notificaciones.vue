<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="d-flex align-center justify-space-between mb-5">
      <div>
        <h1 class="text-h5 font-weight-bold text-white mb-1">Notificaciones</h1>
        <div class="text-caption font-mono" style="color: #475569;">
          {{ unreadCount }} sin leer
        </div>
      </div>

      <v-btn
        class="text-capitalize font-mono text-caption"
        color="#0ea5e9"
        density="comfortable"
        variant="text"
        @click="marcarTodasLeidas"
      >
        Marcar todas como leídas
      </v-btn>
    </div>

    <!-- Pestañas -->
    <div class="d-flex ga-4 mb-4 border-b" style="border-color: #1a2b42 !important;">
      <v-btn
        v-for="tab in ['Bandeja', 'Configurar canales']"
        :key="tab"
        class="text-capitalize font-mono text-body-2 px-0"
        density="comfortable"
        variant="text"
        :style="{
          color: activeTab === tab ? '#0ea5e9' : '#94a3b8',
          borderBottom: activeTab === tab ? '2px solid #0ea5e9' : 'none',
          borderRadius: 0
        }"
        @click="activeTab = tab"
      >
        {{ tab }}
      </v-btn>
    </div>

    <!-- Contenido Bandeja -->
    <div v-if="activeTab === 'Bandeja'">
      <v-card color="#0d1520" style="border-color: #1a2b42 !important; max-width: 700px;">
        <div class="d-flex flex-column">
          <div
            v-for="notif in notificaciones"
            :key="notif.id"
            class="pa-4 border-b d-flex align-start ga-3 cursor-pointer"
            :style="{ borderColor: '#1a2b42 !important' }"
            @click="marcarLeida(notif)"
          >
            <v-icon
              :icon="notif.icon"
              size="20"
              class="mt-1"
              :color="notif.color"
            ></v-icon>

            <div class="flex-grow-1">
              <div class="d-flex align-center justify-space-between mb-1">
                <div class="d-flex align-center ga-2">
                  <span class="text-subtitle-2 font-weight-bold text-white">{{ notif.titulo }}</span>
                  <span
                    v-if="!notif.leida"
                    class="rounded-circle"
                    style="width: 6px; height: 6px; background-color: #ef4444;"
                  ></span>
                </div>
                <span class="text-caption font-mono" style="color: #475569;">{{ notif.hora }}</span>
              </div>
              <div class="text-caption" style="color: #94a3b8;">{{ notif.mensaje }}</div>
            </div>
          </div>
        </div>
      </v-card>
    </div>

    <!-- Contenido Canales -->
    <div v-else-if="activeTab === 'Configurar canales'">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important; max-width: 600px;">
        <div class="text-caption font-mono mb-4" style="color: #475569;">
          Ajustes de canales de alerta (Correo, Slack, Webhook)
        </div>

        <v-switch label="Notificaciones por Correo" color="info" hide-details class="mb-2"></v-switch>
        <v-switch label="Integración con Slack / Webhooks" color="info" hide-details></v-switch>
      </v-card>
    </div>
  </AppFrame>
</template>

<script lang="ts" setup>
import AppFrame from '@/components/AppFrame.vue'
import { ref, computed, onMounted } from 'vue'
import Swal from 'sweetalert2'

interface Notificacion {
  id: number
  titulo: string
  mensaje: string
  hora: string
  leida: boolean
  icon: string
  color: string
}

const activeTab = ref('Bandeja')
const notificaciones = ref<Notificacion[]>([])

onMounted(() => {
  notificaciones.value = [
    {
      id: 1,
      titulo: 'Alerta crítica: Access-Switch-01',
      mensaje: 'El dispositivo no responde a ping. Se generó ticket TKT-001.',
      hora: '09:14',
      leida: false,
      icon: 'mdi-alert-outline',
      color: '#ef4444'
    },
    {
      id: 2,
      titulo: 'Alerta crítica: Backup-Server',
      mensaje: 'CPU al 91%. Se generó ticket TKT-002.',
      hora: '11:05',
      leida: false,
      icon: 'mdi-alert-outline',
      color: '#ef4444'
    },
    {
      id: 3,
      titulo: 'Alerta: Core-Router-02',
      mensaje: 'CPU al 83%. Por encima del umbral configurado.',
      hora: '10:32',
      leida: false,
      icon: 'mdi-alert-outline',
      color: '#ef4444'
    },
    {
      id: 4,
      titulo: 'Ticket TKT-002 asignado',
      mensaje: 'Se te asignó el ticket de Backup-Server.',
      hora: '11:08',
      leida: true,
      icon: 'mdi-checkbox-blank-outline',
      color: '#0ea5e9'
    },
    {
      id: 5,
      titulo: 'Alerta resuelta: Dist-Switch-01',
      mensaje: 'El equipo volvió en línea. Duración: 29 min.',
      hora: 'Ayer',
      leida: true,
      icon: 'mdi-check-circle-outline',
      color: '#22c55e'
    }
  ]
})

const unreadCount = computed(() => notificaciones.value.filter(n => !n.leida).length)

const marcarLeida = (notif: Notificacion) => {
  notif.leida = true
}

const marcarTodasLeidas = () => {
  notificaciones.value.forEach(n => n.leida = true)
  Swal.fire({
    toast: true,
    position: 'top-end',
    icon: 'success',
    title: 'Todas las notificaciones leídas',
    showConfirmButton: false,
    timer: 2000,
    background: '#0d1520',
    color: '#cbd5e1'
  })
}
</script>
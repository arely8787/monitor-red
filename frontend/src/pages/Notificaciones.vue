<template>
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
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue'
import Swal from 'sweetalert2'
import { notificaciones, type Notificacion } from '@/data/mock'

const activeTab = ref('Bandeja')

const unreadCount = computed(() => notificaciones.filter(n => !n.leida).length)

const marcarLeida = (notif: Notificacion) => {
  notif.leida = true
}

const marcarTodasLeidas = () => {
  notificaciones.forEach(n => n.leida = true)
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

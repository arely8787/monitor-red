<template>
  <v-app id="inspire" style="background-color: #060b14;">
    <!-- Navigation Drawer -->
    <v-navigation-drawer
      v-model="drawer"
      class="border-e"
      color="#0d1520"
      :permanent="!isMobile"
      style="border-color: #1a2b42 !important;"
      width="224"
    >
      <template v-slot:prepend>
        <div class="d-flex align-center pa-4 ga-3">
          <div
            class="bg-primary text-white font-mono font-weight-bold d-flex align-center justify-center rounded-xs"
            style="width: 32px; height: 32px; background-color: #0ea5e9 !important;"
          >
            MR
          </div>
          <div>
            <div class="text-subtitle-2 font-weight-bold text-white line-height-1">Monitor de Red</div>
            <div class="text-caption font-mono" style="color: #475569;">v1.0 · Fase 1</div>
          </div>
        </div>
      </template>

      <v-divider style="border-color: #1a2b42 !important; opacity: 1;"></v-divider>

      <v-list class="pa-2" density="compact" nav>
        <v-list-item
          v-for="item in menu"
          :key="item.to"
          active-class="nav-item-active"
          class="mb-1 rounded-xs nav-item"
          :to="item.to"
        >
          <template v-slot:prepend>
            <v-icon :icon="item.icono" size="18" style="margin-right: 12px;"></v-icon>
          </template>

          <v-list-item-title class="text-body-2">{{ item.titulo }}</v-list-item-title>

          <template v-if="item.badge" v-slot:append>
            <div
              class="d-flex align-center justify-center text-caption font-weight-bold rounded-circle text-white"
              style="width: 18px; height: 18px; background-color: #ef4444; font-size: 10px;"
            >
              {{ item.badge }}
            </div>
          </template>
        </v-list-item>
      </v-list>

      <template v-slot:append>
        <v-divider style="border-color: #1a2b42 !important; opacity: 1;"></v-divider>
        <div class="pa-3 d-flex align-center ga-3">
          <v-avatar color="#0ea5e9" size="32">
            <span class="text-caption font-weight-bold text-white">AS</span>
          </v-avatar>
          <div>
            <div class="text-caption font-weight-bold text-white line-height-1">Admin Sistema</div>
            <div class="text-caption" style="color: #475569; font-size: 11px;">Administrador</div>
          </div>
        </div>
      </template>
    </v-navigation-drawer>

    <!-- App Bar solo para pantallas pequeñas -->
    <v-app-bar v-if="isMobile" border color="#0d1520" flat height="48" style="border-color: #1a2b42 !important;">
      <v-app-bar-nav-icon density="compact" @click="drawer = !drawer"></v-app-bar-nav-icon>
      <v-app-bar-title class="text-body-2 font-weight-medium">Monitor de Red</v-app-bar-title>
    </v-app-bar>

    <v-main style="background-color: #060b14;">
      <v-container class="pa-6" fluid style="max-width: 1600px;">
        <slot></slot>
      </v-container>
    </v-main>
  </v-app>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue'
import { useDisplay } from 'vuetify'
import { alertas } from '@/data/mock'

const { smAndDown } = useDisplay()
const isMobile = computed(() => smAndDown.value)
const drawer = ref(true)

const alertasActivasCount = computed(() => alertas.filter(a => a.estado === 'abierta').length)

const menu = computed(() => [
  { titulo: 'Dashboard', icono: 'mdi-view-dashboard-outline', to: '/dashboard' },
  { titulo: 'Dispositivos', icono: 'mdi-router-network', to: '/dispositivos' },
  { titulo: 'Alertas', icono: 'mdi-alert-outline', to: '/alertas', badge: alertasActivasCount.value },
  { titulo: 'Tickets', icono: 'mdi-ticket-outline', to: '/tickets' },
  { titulo: 'Reportes', icono: 'mdi-file-chart-outline', to: '/reportes' },
  { titulo: 'Notificaciones', icono: 'mdi-bell-outline', to: '/notificaciones', badge: 3 },
  { titulo: 'Administración', icono: 'mdi-cog-outline', to: '/administracion' },
])
</script>

<style scoped>
.nav-item {
  color: #94a3b8 !important;
  border-left: 2px solid transparent !important;
  min-height: 36px !important;
}

.nav-item:hover {
  color: #cbd5e1 !important;
  background-color: rgba(255, 255, 255, 0.03) !important;
}

.nav-item-active {
  color: #0ea5e9 !important;
  background-color: rgba(14, 165, 233, 0.1) !important;
  border-left: 2px solid #0ea5e9 !important;
}

.line-height-1 {
  line-height: 1.2;
}
</style>
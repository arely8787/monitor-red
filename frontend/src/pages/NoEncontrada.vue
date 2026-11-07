<template>
  <v-sheet border class="pa-10 text-center" rounded>
    <v-icon class="mb-4 text-medium-emphasis" icon="mdi-map-marker-question-outline" size="48"></v-icon>
    <div class="text-h6 mb-1">Página no encontrada</div>
    <div class="text-medium-emphasis mb-6">La ruta que buscas no existe o fue movida.</div>

    <v-btn
      class="text-capitalize font-mono text-caption"
      color="#0ea5e9"
      density="comfortable"
      rounded="xs"
      style="color: #ffffff;"
      to="/dashboard"
      variant="flat"
    >
      <v-icon icon="mdi-view-dashboard-outline" start size="16"></v-icon>
      Ir al Dashboard
    </v-btn>
  </v-sheet>
</template>

<script lang="ts" setup>
</script>

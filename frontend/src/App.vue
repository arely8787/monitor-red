<template>
  <!-- Las rutas públicas (login) se muestran sin el marco de la app. -->
  <v-app v-if="route.meta.publica" class="public">
    <router-view />
  </v-app>

  <AppShell v-else-if="sesion.estado.value === 'autenticado'" />
</template>

<script lang="ts" setup>
  import { watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import AppShell from '@/components/AppShell.vue'
  import { useSesion } from '@/composables/useSesion'

  const route = useRoute()
  const router = useRouter()
  const sesion = useSesion()

  // Si la sesión se pierde a media navegación (vence, se revoca, cambia el
  // rol), se regresa al login y después se vuelve a donde estaba.
  watch(() => sesion.estado.value, estado => {
    if (estado === 'anonimo' && !route.meta.publica) {
      router.replace({ path: '/login', query: { redirect: route.fullPath } })
    }
  })
</script>

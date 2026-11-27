<template>
  <AppFrame>
    <div class="soon">
      <PulseMark :size="56" />
      <h1 class="soon__title">Aquí todavía no hay pulso.</h1>
      <p class="soon__sub font-serif">Esta pantalla llega en la siguiente fase.</p>
      <v-btn class="mt-6" color="primary" to="/dashboard">Volver al dashboard</v-btn>
    </div>
  </AppFrame>
</template>

<script lang="ts" setup>
import AppFrame from '@/components/AppFrame.vue'
import PulseMark from '@/components/PulseMark.vue'
</script>

<style scoped>
.soon {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: calc(100svh - 200px);
  text-align: center;
}

.soon__title {
  font-family: var(--font-display);
  font-size: clamp(28px, 3.4vw, 42px);
  font-weight: 650;
  letter-spacing: -0.045em;
  color: var(--fg-1);
  margin: 28px 0 6px;
}

.soon__sub {
  font-size: 24px;
  color: var(--fg-3);
}
</style>

<template>
  <!--
    La marca es un latido: una línea plana que da un pico y vuelve a la calma.
    Se dibuja trazo por trazo al cargar; no aparece con un fundido.
  -->
  <svg
    aria-hidden="true"
    class="pulse-mark"
    :class="{ 'is-alert': alert }"
    fill="none"
    :height="size"
    viewBox="0 0 32 32"
    :width="size"
  >
    <rect class="pulse-mark__bg" height="32" rx="4" width="32" />
    <path
      class="pulse-mark__line"
      d="M5 17.5h5.2l2.3-6.5 3.6 12 3-9.2 1.7 3.7H27"
      pathLength="1"
      stroke-linecap="round"
      stroke-linejoin="round"
      stroke-width="2.1"
    />
  </svg>
</template>

<script lang="ts" setup>
withDefaults(defineProps<{ size?: number, alert?: boolean }>(), { size: 32, alert: false })
</script>

<style scoped>
.pulse-mark__bg {
  fill: rgba(255, 77, 46, 0.1);
  stroke: rgba(255, 77, 46, 0.28);
  stroke-width: 1;
}

.pulse-mark__line {
  stroke: var(--accent);
  stroke-dasharray: 1;
  stroke-dashoffset: 1;
  animation: draw 1.4s var(--ease-out) 0.15s forwards;
}

.is-alert .pulse-mark__line {
  stroke: #FFE3DC;
}

@keyframes draw {
  to {
    stroke-dashoffset: 0;
  }
}
</style>

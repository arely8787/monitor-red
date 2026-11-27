<template>
  <!-- Pestañas con un solo subrayado que viaja entre opciones, no uno por pestaña. -->
  <div ref="root" class="tabs" role="tablist">
    <button
      v-for="(t, i) in tabs"
      :key="t"
      :aria-selected="model === t"
      class="tabs__tab"
      :class="{ 'is-on': model === t }"
      :data-t="t"
      role="tab"
      type="button"
      @click="model = t"
    >
      <span class="tabs__index font-mono">{{ String(i + 1).padStart(2, '0') }}</span>
      {{ t }}
    </button>
    <span class="tabs__ink" :style="ink" />
  </div>
</template>

<script lang="ts" setup>
import { nextTick, onMounted, ref, watch } from 'vue'

defineProps<{ tabs: string[] }>()
const model = defineModel<string>({ required: true })
const root = ref<HTMLElement>()
const ink = ref<Record<string, string>>({ opacity: '0' })

function place () {
  const el = root.value?.querySelector<HTMLElement>(`[data-t="${CSS.escape(model.value)}"]`)
  if (!el) return
  ink.value = { transform: `translateX(${el.offsetLeft}px)`, width: `${el.offsetWidth}px`, opacity: '1' }
}

watch(model, () => nextTick(place))
onMounted(() => {
  place()
  document.fonts?.ready.then(place)
})
</script>

<style scoped>
.tabs {
  position: relative;
  display: flex;
  gap: 28px;
  margin-bottom: 24px;
  border-bottom: 1px solid var(--line);
}

.tabs__tab {
  display: inline-flex;
  align-items: baseline;
  gap: 8px;
  padding: 0 0 12px;
  font-size: 14px;
  font-weight: 550;
  letter-spacing: -0.01em;
  color: var(--fg-3);
  transition: color 0.3s var(--ease-out);
}

.tabs__tab:hover {
  color: var(--fg-2);
}

.tabs__tab.is-on {
  color: var(--fg-1);
}

.tabs__index {
  font-size: 10px;
  color: var(--fg-4);
  transition: color 0.3s;
}

.tabs__tab.is-on .tabs__index {
  color: var(--accent);
}

@media (max-width: 959px) {
  .tabs {
    gap: 22px;
  }

  .tabs__tab {
    min-height: 42px;
    padding-top: 10px;
  }
}

.tabs__ink {
  position: absolute;
  left: 0;
  bottom: -1px;
  height: 1px;
  background: var(--fg-1);
  transition:
    transform 0.6s cubic-bezier(0.32, 1.06, 0.5, 1),
    width 0.6s cubic-bezier(0.32, 1.06, 0.5, 1);
}
</style>

<template>
  <div ref="root" class="seg" role="tablist">
    <span class="seg__thumb" :style="thumb" />
    <button
      v-for="o in options"
      :key="o.value"
      :aria-selected="model === o.value"
      class="seg__opt"
      :class="{ 'is-on': model === o.value }"
      :data-v="o.value"
      role="tab"
      type="button"
      @click="model = o.value"
    >
      {{ o.label }}
    </button>
  </div>
</template>

<script lang="ts" setup generic="T extends string">
import { nextTick, onMounted, ref, watch } from 'vue'

defineProps<{ options: { label: string, value: T }[] }>()
const model = defineModel<T>({ required: true })
const root = ref<HTMLElement>()
const thumb = ref<Record<string, string>>({ opacity: '0' })

function place () {
  const el = root.value?.querySelector<HTMLElement>(`[data-v="${model.value}"]`)
  if (!el) return
  thumb.value = { transform: `translateX(${el.offsetLeft - 3}px)`, width: `${el.offsetWidth}px`, opacity: '1' }
}

watch(model, () => nextTick(place))
onMounted(() => {
  place()
  document.fonts?.ready.then(place)
})
</script>

<style scoped>
.seg__thumb {
  position: absolute;
  top: 3px;
  bottom: 3px;
  left: 3px;
  border-radius: var(--radius-inner);
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.1), rgba(255, 255, 255, 0.05));
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.08),
    0 0 0 1px var(--line-strong),
    0 4px 12px -4px rgba(0, 0, 0, 0.6);
  transition:
    transform 0.5s cubic-bezier(0.32, 1.12, 0.5, 1),
    width 0.5s cubic-bezier(0.32, 1.12, 0.5, 1);
}

.seg__opt {
  position: relative;
  z-index: 1;
  height: 28px;
  padding: 0 14px;
  border-radius: var(--radius);
  font-size: 12.5px;
  font-weight: 550;
  color: var(--fg-3);
  transition: color 0.3s;
}

.seg__opt:hover {
  color: var(--fg-2);
}

.seg__opt.is-on {
  color: var(--fg-1);
}

@media (max-width: 959px) {
  .seg__opt {
    height: 38px;
    padding: 0 18px;
    font-size: 13.5px;
  }
}
</style>

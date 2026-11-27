<template>
  <!--
    Bajo vigilancia: los equipos que no están del todo bien, siempre a la
    mano sin importar en qué pantalla estés. Cada uno con su CPU en vivo,
    dibujada como la esfera de un reloj. Se pliega y se despliega.
  -->
  <section class="watch" :class="{ 'is-rail': rail, 'is-open': abierto }">
    <button
      :aria-expanded="abierto"
      :tabindex="rail ? -1 : 0"
      class="watch__head"
      type="button"
      @click="abierto = !abierto"
    >
      <span class="eyebrow fade">Bajo vigilancia</span>
      <span class="watch__count font-mono fade">{{ lista.length }}</span>
      <v-icon class="watch__chev fade" icon="mdi-chevron-down" size="16" />
      <span class="watch__rule" />
    </button>

    <div class="watch__wrap">
      <TransitionGroup class="watch__list" name="watch" tag="div">
        <router-link
          v-for="(d, i) in lista"
          :key="d.id"
          class="watch__item"
          :class="`is-${tono[d.estado]}`"
          :style="{ '--i': i }"
          :title="rail ? `${d.nombre} · ${d.estado === 'offline' ? 'caído' : `${d.cpu} % CPU`}` : undefined"
          to="/dispositivos"
        >
          <svg class="dial" viewBox="0 0 28 28">
            <circle class="dial__track" cx="14" cy="14" r="11" />
            <circle
              v-if="d.estado !== 'offline'"
              class="dial__value"
              cx="14"
              cy="14"
              pathLength="100"
              r="11"
              :stroke-dasharray="`${d.cpu} 100`"
            />
            <!-- Caído: una cruz en lugar de aguja -->
            <g v-else class="dial__down">
              <path d="M10.5 10.5l7 7M17.5 10.5l-7 7" />
            </g>
          </svg>

          <span class="watch__text fade">
            <span class="watch__name">{{ d.nombre }}</span>
            <span class="watch__sub">{{ d.estado === 'offline' ? `sin respuesta · ${d.ultimoPing}` : d.ubicacion }}</span>
          </span>

          <span class="watch__val font-mono tabular fade">
            <template v-if="d.estado === 'offline'">—</template>
            <template v-else><RollingNumber :value="d.cpu" />%</template>
          </span>
        </router-link>
      </TransitionGroup>
    </div>
  </section>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue'
import RollingNumber from '@/components/RollingNumber.vue'
import { useLiveNetwork } from '@/composables/useLiveNetwork'

defineProps<{ rail: boolean }>()

const { devices } = useLiveNetwork()
const abierto = ref(true)
const tono = { online: 'ok', warning: 'warn', offline: 'crit' } as const

/* Primero lo caído, luego lo más cargado. */
const lista = computed(() => devices
  .filter(d => d.estado !== 'online')
  .sort((a, b) => (a.estado === 'offline' ? -1 : b.estado === 'offline' ? 1 : b.cpu - a.cpu)))
</script>

<style scoped>
.watch {
  margin: 6px 0 12px;
}

.watch__head {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 10px 10px 8px;
  color: var(--fg-4);
}

.watch__head .eyebrow {
  font-size: 10px;
  color: var(--fg-4);
  transition: color 0.25s;
}

.watch__head:hover .eyebrow {
  color: var(--fg-2);
}

.watch__count {
  font-size: 10px;
  padding: 2px 5px;
  border-radius: 3px;
  color: var(--warn);
  background: var(--warn-soft);
}

.watch__chev {
  margin-left: auto;
  color: var(--fg-4);
  transform: rotate(-90deg);
  transition: transform 0.45s var(--ease-spring), color 0.2s;
}

.is-open .watch__chev {
  transform: none;
}

/* Plegado con grid: anima la altura real sin medirla. */
.watch__wrap {
  display: grid;
  grid-template-rows: 0fr;
  transition: grid-template-rows 0.55s cubic-bezier(0.32, 1.06, 0.5, 1);
}

.is-open .watch__wrap,
.is-rail .watch__wrap {
  grid-template-rows: 1fr;
}

.watch__list {
  min-height: 0;
  overflow: hidden;
}

.watch__item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 42px;
  padding: 0 10px;
  border-radius: var(--radius);
  text-decoration: none;
  color: inherit;
  opacity: 0;
  transform: translateY(-4px);
  transition:
    background-color 0.2s,
    opacity 0.4s var(--ease-out),
    transform 0.5s var(--ease-out);
  transition-delay: 0s, calc(var(--i) * 50ms), calc(var(--i) * 50ms);
}

.is-open .watch__item,
.is-rail .watch__item {
  opacity: 1;
  transform: none;
}

.watch__item:hover {
  background: rgba(255, 255, 255, 0.035);
}

.dial {
  width: 26px;
  height: 26px;
  flex: none;
}

.dial__track {
  fill: none;
  stroke: rgba(243, 239, 230, 0.08);
  stroke-width: 2.5;
}

.dial__value {
  fill: none;
  stroke-width: 2.5;
  stroke-linecap: round;
  stroke: var(--ok);
  transform: rotate(-90deg);
  transform-origin: 14px 14px;
  transition: stroke-dasharray 1.1s var(--ease-out), stroke 0.4s;
}

.is-warn .dial__value { stroke: var(--warn); }
.is-crit .dial__track { stroke: rgba(255, 93, 115, 0.35); }

.dial__down path {
  fill: none;
  stroke: var(--crit);
  stroke-width: 1.8;
  stroke-linecap: round;
}

.watch__text {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  line-height: 1.2;
}

.watch__name {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--fg-2);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  transition: color 0.2s;
}

.watch__item:hover .watch__name {
  color: var(--fg-1);
}

.watch__sub {
  font-size: 11px;
  color: var(--fg-4);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.is-crit .watch__sub {
  color: rgba(255, 93, 115, 0.75);
}

.watch__val {
  font-size: 11.5px;
  color: var(--fg-2);
}

.is-warn .watch__val { color: var(--warn); }

/* Riel: las esferas ya están centradas en los 76 px; solo se va el texto. */
.fade {
  transition: opacity 0.32s var(--ease-out) 0.14s, transform 0.5s var(--ease-native) 0.1s;
}

.is-rail .fade {
  opacity: 0;
  transform: translateX(-6px);
  pointer-events: none;
  transition: opacity 0.14s ease 0s, transform 0.3s var(--ease-out) 0s;
}

.watch__head {
  position: relative;
}

.watch__rule {
  position: absolute;
  left: 15px;
  top: 50%;
  width: 18px;
  height: 1px;
  background: var(--line-strong);
  opacity: 0;
  transition: opacity 0.3s;
}

.is-rail .watch__rule {
  opacity: 1;
}

.watch__chev.fade {
  transition: opacity 0.32s var(--ease-out) 0.14s, transform 0.45s var(--ease-spring), color 0.2s;
}

.is-rail .watch__chev.fade {
  transform: rotate(-90deg);
}

.watch-move {
  transition: transform 0.6s cubic-bezier(0.32, 1.06, 0.5, 1);
}
</style>

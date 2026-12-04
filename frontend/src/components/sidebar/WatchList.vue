<template>
  <!--
    Bajo vigilancia: los equipos que no están del todo bien (caídos, con
    resultado indeterminado o con una alerta abierta), siempre a la mano sin
    importar en qué pantalla estés. Datos reales del resumen compartido; la
    CPU y memoria se ven en la ficha de cada equipo RESTCONF. Se pliega y se despliega.
    Si todo está bien, la sección no aparece.
  -->
  <section v-if="lista.length > 0" class="watch" :class="{ 'is-rail': rail, 'is-open': abierto }">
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
          v-for="(w, i) in lista"
          :key="w.dispositivo.id"
          class="watch__item"
          :class="`is-${w.tono}`"
          :style="{ '--i': i }"
          :title="rail ? `${w.dispositivo.nombre} · ${w.texto}` : undefined"
          :to="`/dispositivos/${w.dispositivo.id}`"
        >
          <svg class="dial" viewBox="0 0 28 28">
            <circle class="dial__track" cx="14" cy="14" r="11" />
            <!-- Caído: una cruz. Indeterminado: un signo de interrogación. Con alerta: aro completo. -->
            <g v-if="w.dispositivo.estado === 'offline'" class="dial__down">
              <path d="M10.5 10.5l7 7M17.5 10.5l-7 7" />
            </g>

            <g v-else-if="w.dispositivo.estado === 'warning'" class="dial__unk">
              <path d="M11.4 11.2a2.7 2.7 0 1 1 3.9 2.4c-.8.4-1.3 1-1.3 1.9v.6" />
              <circle cx="14" cy="18.6" r="0.9" />
            </g>

            <circle
              v-else
              class="dial__value"
              cx="14"
              cy="14"
              pathLength="100"
              r="11"
              stroke-dasharray="100 100"
            />
          </svg>

          <span class="watch__text fade">
            <span class="watch__name">{{ w.dispositivo.nombre }}</span>
            <span class="watch__sub">{{ w.texto }}</span>
          </span>

          <span class="watch__val font-mono tabular fade">{{ w.dato }}</span>
        </router-link>
      </TransitionGroup>
    </div>
  </section>
</template>

<script lang="ts" setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useResumenRed } from '@/composables/useResumenRed'
import { duracion } from '@/lib/tiempo'

defineProps<{ rail: boolean }>()

const resumen = useResumenRed()
const abierto = ref(true)

// Reloj para la duración de las alertas.
const ahora = ref(Date.now())
let reloj: number | undefined
onMounted(() => (reloj = window.setInterval(() => (ahora.value = Date.now()), 30_000)))
onBeforeUnmount(() => clearInterval(reloj))

/* Primero lo caído, luego lo que tiene alerta, luego lo indeterminado. */
const lista = computed(() => resumen.bajoVigilancia.value.map(({ dispositivo: d, alerta }) => {
  const desde = alerta ? duracion(alerta.inicio, ahora.value, false) : ''
  if (d.estado === 'offline') {
    return { dispositivo: d, tono: 'crit', texto: alerta ? 'sin respuesta · alerta abierta' : 'sin respuesta', dato: desde || '—' }
  }
  if (d.estado === 'warning') {
    return { dispositivo: d, tono: 'warn', texto: 'resultado indeterminado', dato: desde || '?' }
  }
  return { dispositivo: d, tono: 'crit', texto: 'alerta abierta', dato: desde }
}))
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
  background: rgba(var(--tint), 0.035);
}

.dial {
  width: 26px;
  height: 26px;
  flex: none;
}

.dial__track {
  fill: none;
  stroke: rgba(var(--tint-fg), 0.08);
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

.is-crit .dial__value { stroke: var(--crit); }

.dial__unk path {
  fill: none;
  stroke: var(--warn);
  stroke-width: 1.6;
  stroke-linecap: round;
}

.dial__unk circle {
  fill: var(--warn);
}

.is-crit .watch__val { color: var(--crit); }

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

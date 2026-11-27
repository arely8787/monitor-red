<template>
  <!--
    Bitácora en vivo: lo que el sondeo va encontrando, renglón por renglón.
    Al señalarla se pausa (para poder leer) y el equipo de cada renglón se
    ilumina en el mapa. Al soltarla, sigue donde se quedó.
  -->
  <section
    class="log lit"
    @mouseenter="pausa = true"
    @mouseleave="pausa = false; emit('hover', null)"
  >
    <header class="log__head">
      <div>
        <div class="eyebrow">05 · Bitácora en vivo</div>
        <div class="log__sub">Lo que el sondeo va encontrando.</div>
      </div>
      <Transition mode="out-in" name="state">
        <span :key="String(pausa)" class="log__state" :class="{ 'is-paused': pausa }">
          <i />{{ pausa ? 'En pausa' : 'Escuchando' }}
        </span>
      </Transition>
    </header>

    <TransitionGroup class="log__list" name="log" tag="ol">
      <li
        v-for="e in eventos"
        :key="e.id"
        class="log__row"
        :class="`is-${e.tipo}`"
        @mouseenter="emit('hover', e.dispositivo)"
      >
        <span class="log__time font-mono tabular">{{ hora(e.t) }}</span>
        <span class="log__mark" />
        <span class="log__text">
          <b>{{ e.dispositivo }}</b> {{ e.texto }}
        </span>
        <span v-if="e.dato" class="log__dato font-mono tabular">{{ e.dato }}</span>
      </li>
    </TransitionGroup>

    <footer class="log__foot">
      <span class="font-mono tabular">{{ total }}</span> eventos en esta sesión
    </footer>
  </section>
</template>

<script lang="ts" setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { crearBitacora, type Evento } from '@/data/history'
import type { Dispositivo } from '@/data/mock'

const props = defineProps<{ devices: Dispositivo[] }>()
const emit = defineEmits<{ hover: [dispositivo: string | null] }>()

const MAX = 7
const gen = crearBitacora(11)
const eventos = ref<Evento[]>([])
const pausa = ref(false)
const total = ref(0)

// Arranca con unos renglones ya escritos, escalonados en el tiempo.
const semilla: Evento[] = []
for (let i = 0; i < MAX - 1; i++) {
  const e = gen(props.devices)
  e.t = new Date(Date.now() - (MAX - i) * 3100)
  semilla.unshift(e)
}
eventos.value = semilla
total.value = semilla.length

const hora = (d: Date) => d.toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false })

let timer: number | undefined
function programar () {
  // Ritmo irregular: una red real no habla con metrónomo.
  timer = window.setTimeout(() => {
    if (!pausa.value && !document.hidden) {
      eventos.value = [gen(props.devices), ...eventos.value].slice(0, MAX)
      total.value++
    }
    programar()
  }, 1800 + Math.random() * 2600)
}

onMounted(programar)
onBeforeUnmount(() => clearTimeout(timer))
</script>

<style scoped>
.log {
  position: relative;
  display: flex;
  flex-direction: column;
  padding: 22px 24px 16px;
  border-radius: var(--radius);
  border: 1px solid var(--line);
  background: var(--panel);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.035);
  overflow: hidden;
}

.log__head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 14px;
}

.log__sub {
  font-family: var(--font-serif);
  font-style: italic;
  font-size: 19px;
  color: var(--fg-3);
  margin-top: 8px;
}

.log__state {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font: 500 10.5px / 1 var(--font-mono);
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--fg-3);
}

.log__state i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--ok);
  animation: listen 2s var(--ease-out) infinite;
}

.log__state.is-paused i {
  background: var(--fg-3);
  animation: none;
}

@keyframes listen {
  0% { box-shadow: 0 0 0 0 rgba(61, 207, 142, 0.6); }
  70%, 100% { box-shadow: 0 0 0 6px rgba(61, 207, 142, 0); }
}

.state-enter-active,
.state-leave-active {
  transition: opacity 0.2s, filter 0.2s, transform 0.3s var(--ease-out);
}

.state-enter-from,
.state-leave-to {
  opacity: 0;
  filter: blur(3px);
  transform: translateY(3px);
}

/* ── Renglones ── */
.log__list {
  position: relative;
  list-style: none;
  margin: 0;
  padding: 0;
  flex: 1;
  /* Los renglones viejos se desvanecen hacia abajo: el ojo va a lo nuevo. */
  mask-image: linear-gradient(180deg, #000 70%, transparent);
}

.log__row {
  display: grid;
  grid-template-columns: auto auto 1fr auto;
  align-items: center;
  gap: 12px;
  height: 40px;
  padding: 0 8px;
  margin: 0 -8px;
  border-radius: var(--radius);
  font-size: 13px;
  color: var(--fg-3);
  transition: background-color 0.2s;
}

.log__row:hover {
  background: rgba(255, 255, 255, 0.03);
}

.log__time {
  font-size: 11px;
  color: var(--fg-4);
}

.log__mark {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--fg-4);
}

.is-ok .log__mark { background: var(--ok); }
.is-info .log__mark { background: var(--info); }
.is-warn .log__mark { background: var(--warn); }
.is-crit .log__mark { background: var(--crit); }

.log__text {
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.log__text b {
  font-weight: 600;
  color: var(--fg-1);
  margin-right: 2px;
}

.log__dato {
  font-size: 11.5px;
  color: var(--fg-2);
}

.is-warn .log__dato { color: var(--warn); }
.is-crit .log__dato { color: var(--crit); }

/* Lo nuevo entra desde arriba y empuja; lo viejo se va sin hacer ruido. */
.log-enter-active {
  transition:
    opacity 0.5s var(--ease-out),
    transform 0.6s cubic-bezier(0.32, 1.06, 0.5, 1),
    filter 0.5s var(--ease-out),
    background-color 1.6s var(--ease-out);
}

.log-enter-from {
  opacity: 0;
  transform: translateY(-14px);
  filter: blur(5px);
  background: rgba(158, 182, 255, 0.08);
}

.log-leave-active {
  position: absolute;
  left: 8px;
  right: 8px;
  transition: opacity 0.3s ease;
}

.log-leave-to {
  opacity: 0;
}

.log-move {
  transition: transform 0.6s cubic-bezier(0.32, 1.06, 0.5, 1);
}

.log__foot {
  margin-top: 10px;
  padding-top: 12px;
  border-top: 1px solid var(--line);
  font-size: 11.5px;
  color: var(--fg-4);
}

.log__foot .font-mono {
  color: var(--fg-2);
}
</style>

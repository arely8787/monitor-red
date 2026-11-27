<template>
  <!--
    Actividad reciente, toda real: cambios en el resultado del sondeo (no
    cada muestra), alertas abiertas o resueltas y tickets creados. Señalar
    un renglón ilumina su equipo en el mapa.
  -->
  <section class="log lit" @mouseleave="emit('hover', null)">
    <header class="log__head">
      <div>
        <div class="eyebrow">05 · Actividad reciente</div>
        <div class="log__sub">Lo que cambió en la red.</div>
      </div>

      <span class="log__state" :class="{ 'is-paused': !ultimaMuestra }">
        <i />{{ ultimaMuestra ? `Sondeo ${hace(ultimaMuestra, ahora)}` : 'Sin sondeo activo' }}
      </span>
    </header>

    <TransitionGroup v-if="eventos.length > 0" class="log__list" name="log" tag="ol">
      <li
        v-for="e in eventos"
        :key="e.clave"
        class="log__row"
        :class="`is-${e.tipo}`"
        @mouseenter="emit('hover', e.deviceId !== null ? e.dispositivo : null)"
      >
        <span class="log__time font-mono tabular" :title="fechaCorta(e.t)">{{ horaCorta(e.t) }}</span>
        <span class="log__mark" />

        <span class="log__text">
          <b>{{ e.dispositivo }}</b> {{ e.texto }}
        </span>

        <span v-if="e.dato" class="log__dato font-mono">{{ e.dato }}</span>
      </li>
    </TransitionGroup>

    <div v-else class="log__empty">
      <span class="font-serif">Sin actividad en las últimas 24 horas.</span>
      <span class="text-muted">Aparecerá aquí cuando el sondeo registre cambios o se abran alertas.</span>
    </div>

    <footer class="log__foot">
      Actualizado <span class="font-mono tabular">{{ actualizado ? hace(new Date(actualizado).toISOString(), ahora) : '—' }}</span>
      · cada {{ Math.round(intervalo / 1000) }} s
    </footer>
  </section>
</template>

<script lang="ts" setup>
  import type { EventoActividad } from '@/composables/useTablero'
  import { onBeforeUnmount, onMounted, ref } from 'vue'
  import { fechaCorta, hace } from '@/lib/tiempo'

  defineProps<{
    eventos: EventoActividad[]
    ultimaMuestra: string | null
    actualizado: number | null
    intervalo: number
  }>()
  const emit = defineEmits<{ hover: [dispositivo: string | null] }>()

  function horaCorta (iso: string) {
    const d = new Date(iso)
    const hoy = new Date().toDateString() === d.toDateString()
    return hoy
      ? d.toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit', hour12: false })
      : d.toLocaleDateString('es-MX', { day: 'numeric', month: 'short' })
  }

  const ahora = ref(Date.now())
  let timer: number | undefined
  onMounted(() => (timer = window.setInterval(() => (ahora.value = Date.now()), 5000)))
  onBeforeUnmount(() => clearInterval(timer))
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

.log__empty {
  display: flex;
  flex: 1;
  flex-direction: column;
  justify-content: center;
  gap: 6px;
  padding: 20px 0;
  font-size: 12.5px;
}

.log__empty .font-serif {
  font-size: 20px;
  color: var(--fg-2);
}
</style>

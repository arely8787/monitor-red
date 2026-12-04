<template>
  <!--
    Incidente en curso: la alerta abierta más grave (y más antigua), con el
    tiempo real que lleva abierta y su ticket vinculado. Las flechas (o ← →)
    recorren las demás alertas abiertas.
  -->
  <section
    class="inc lit"
    :class="`inc--${tono}`"
    tabindex="0"
    @keydown.left.prevent="mover(-1)"
    @keydown.right.prevent="mover(1)"
    @mouseenter="emit('hover', actual?.dispositivo ?? null)"
    @mouseleave="emit('hover', null)"
  >
    <span class="inc__edge" />

    <header class="inc__top">
      <div class="eyebrow">04 · Incidente en curso</div>

      <div v-if="alertas.length > 1" class="inc__nav">
        <span class="inc__count font-mono tabular">{{ String(indice + 1).padStart(2, '0') }} / {{ String(alertas.length).padStart(2, '0') }}</span>

        <button aria-label="Incidente anterior" class="inc__arrow" type="button" @click="mover(-1)">
          <v-icon icon="mdi-chevron-left" size="18" />
        </button>

        <button aria-label="Incidente siguiente" class="inc__arrow" type="button" @click="mover(1)">
          <v-icon icon="mdi-chevron-right" size="18" />
        </button>
      </div>
    </header>

    <div v-if="!actual" class="inc__calm">
      <span class="font-serif">Sin incidentes abiertos.</span>
      <span class="text-muted">No hay alertas abiertas en este momento.</span>
    </div>

    <Transition v-else mode="out-in" :name="dir > 0 ? 'inc-next' : 'inc-prev'">
      <div :key="actual.id" class="inc__body">
        <div class="inc__title-row">
          <span class="pill" :class="`pill--${tono}`">{{ severidadInfo[actual.severidad].label }} · {{ tipoAlerta(actual.tipo) }}</span>
        </div>

        <h3 class="inc__device font-display">{{ actual.dispositivo }}</h3>
        <p class="inc__desc font-serif">Abierta {{ hace(actual.inicio, ahora) }}.</p>

        <!-- Cronógrafo: tiempo real desde que se abrió la alerta -->
        <div :aria-label="`Lleva ${h} horas ${m} minutos ${s} segundos`" class="chrono">
          <div class="chrono__seg">
            <span class="chrono__num font-display"><RollingNumber :min-digits="2" :value="h" /></span>
            <span class="chrono__lbl">horas</span>
          </div>

          <span class="chrono__colon">:</span>

          <div class="chrono__seg">
            <span class="chrono__num font-display"><RollingNumber :min-digits="2" :value="m" /></span>
            <span class="chrono__lbl">min</span>
          </div>

          <span class="chrono__colon">:</span>

          <div class="chrono__seg">
            <span class="chrono__num chrono__num--s font-display"><RollingNumber :duration="450" :min-digits="2" :value="s" /></span>
            <span class="chrono__lbl">seg</span>
          </div>
        </div>

        <dl class="inc__facts">
          <div>
            <dt class="eyebrow">Equipo</dt>
            <dd class="font-mono">{{ equipo ? `${equipo.ip}${equipo.ubicacion ? ` · ${equipo.ubicacion}` : ''}` : (actual.deviceId === null ? 'Equipo eliminado' : '—') }}</dd>
          </div>

          <div>
            <dt class="eyebrow">Inicio</dt>
            <dd class="font-mono">{{ fechaCorta(actual.inicio) }}</dd>
          </div>

          <div>
            <dt class="eyebrow">Ticket</dt>

            <dd>
              <template v-if="ticket === undefined">…</template>

              <router-link v-else-if="ticket" class="tk" :to="`/tickets?ticket=${ticket.id}`">
                #{{ ticket.id }} · {{ ticket.estado }}{{ ticket.asignadoNombre ? ` · ${ticket.asignadoNombre}` : ' · sin asignar' }}
              </router-link>

              <template v-else>Sin ticket vinculado</template>
            </dd>
          </div>
        </dl>

        <div class="inc__actions">
          <v-btn v-if="actual.deviceId !== null" class="btn-ghost" prepend-icon="mdi-crosshairs-gps" @click="emit('locate', actual.dispositivo)">
            Ver en el mapa
          </v-btn>

          <router-link class="link-arrow" to="/alertas">
            Gestionar alerta <v-icon icon="mdi-arrow-right" size="14" />
          </router-link>
        </div>
      </div>
    </Transition>
  </section>
</template>

<script lang="ts" setup>
  import type { Dispositivo } from '@/api/dispositivos'
  import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
  import { type Alerta, severidadInfo, tipoAlerta } from '@/api/alertas'
  import { type Ticket, ticketsApi } from '@/api/tickets'
  import RollingNumber from '@/components/RollingNumber.vue'
  import { fechaCorta, hace } from '@/lib/tiempo'

  const props = defineProps<{ alertas: Alerta[], dispositivos: Dispositivo[] }>()
  const emit = defineEmits<{ locate: [dispositivo: string], hover: [dispositivo: string | null] }>()

  const indice = ref(0)
  const dir = ref(1)
  const actual = computed(() => props.alertas[Math.min(indice.value, props.alertas.length - 1)] ?? null)
  const equipo = computed(() => props.dispositivos.find(d => d.id === actual.value?.deviceId) ?? null)
  const tono = computed(() => (actual.value ? severidadInfo[actual.value.severidad].tono : 'info'))

  function mover (d: number) {
    const n = props.alertas.length
    if (n < 2) return
    dir.value = d
    indice.value = (indice.value + d + n) % n
  }

  // Si la lista cambia (se resolvió una alerta), el índice se mantiene en rango.
  watch(() => props.alertas.length, n => {
    if (indice.value >= n) indice.value = Math.max(0, n - 1)
  })

  /* Ticket vinculado: la alerta trae su ticketId; se pide solo ese ticket para mostrar estado y responsable. */
  const ticket = ref<Ticket | null | undefined>(undefined)
  watch(() => actual.value?.id, async id => {
    ticket.value = undefined
    const ticketId = actual.value?.ticketId ?? null
    if (!id || ticketId === null) {
      ticket.value = null
      return
    }
    try {
      const t = await ticketsApi.obtener(ticketId)
      if (actual.value?.id === id) ticket.value = t
    } catch {
      if (actual.value?.id === id) ticket.value = null
    }
  }, { immediate: true })

  /* Reloj real */
  const ahora = ref(Date.now())
  let timer: number | undefined
  onMounted(() => (timer = window.setInterval(() => (ahora.value = Date.now()), 1000)))
  onBeforeUnmount(() => clearInterval(timer))

  const transcurrido = computed(() => (actual.value ? Math.max(0, Math.floor((ahora.value - Date.parse(actual.value.inicio)) / 1000)) : 0))
  const h = computed(() => Math.floor(transcurrido.value / 3600))
  const m = computed(() => Math.floor((transcurrido.value % 3600) / 60))
  const s = computed(() => transcurrido.value % 60)
</script>

<style scoped>
.inc {
  position: relative;
  display: flex;
  flex-direction: column;
  padding: 22px 24px 20px 28px;
  border-radius: var(--radius);
  border: 1px solid var(--line);
  background:
    radial-gradient(120% 80% at 0% 0%, var(--inc-glow, transparent), transparent 55%),
    var(--panel);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.035);
  outline: none;
  overflow: hidden;
}

.inc--crit { --inc-glow: rgba(255, 93, 115, 0.07); --inc-tone: var(--crit); }
.inc--warn { --inc-glow: rgba(230, 162, 60, 0.06); --inc-tone: var(--warn); }
.inc--info { --inc-glow: rgba(158, 182, 255, 0.05); --inc-tone: var(--info); }

.inc:focus-visible {
  border-color: var(--line-strong);
}

.inc__edge {
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
  background: var(--inc-tone);
  transition: background-color 0.5s;
}

.inc__top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.inc__nav {
  display: flex;
  align-items: center;
  gap: 4px;
}

.inc__count {
  font-size: 11px;
  color: var(--fg-3);
  margin-right: 8px;
}

.inc__arrow {
  width: 28px;
  height: 28px;
  display: grid;
  place-items: center;
  border-radius: var(--radius);
  color: var(--fg-3);
  box-shadow: inset 0 0 0 1px var(--line);
  transition: color 0.2s, background-color 0.2s, transform 0.4s var(--ease-spring);
}

.inc__arrow:hover {
  color: var(--fg-1);
  background: rgba(var(--tint), 0.04);
}

.inc__arrow:active {
  transform: scale(0.92);
}

.inc__device {
  font-size: clamp(28px, 2.8vw, 38px);
  font-weight: 600;
  letter-spacing: -0.05em;
  line-height: 1;
  color: var(--fg-1);
  margin: 14px 0 6px;
}

.inc__desc {
  font-size: 19px;
  color: var(--fg-3);
  margin: 0 0 20px;
}

/* ── Cronógrafo ── */
.chrono {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding: 16px 0 18px;
  border-top: 1px solid var(--line);
  border-bottom: 1px solid var(--line);
}

.chrono__seg {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
}

.chrono__num {
  font-size: clamp(40px, 4vw, 56px);
  font-weight: 500;
  letter-spacing: -0.05em;
  line-height: 1;
  color: var(--fg-1);
  font-feature-settings: 'tnum';
}

.chrono__num--s {
  color: var(--inc-tone);
}

.chrono__colon {
  font: 300 clamp(36px, 3.6vw, 50px) / 1 var(--font-display);
  color: var(--fg-4);
  margin-top: -2px;
}

.chrono__lbl {
  font: 500 10px / 1 var(--font-mono);
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--fg-4);
}

/* ── SLA ── */
.sla {
  margin: 18px 0 18px;
}

.sla__row {
  display: flex;
  justify-content: space-between;
  font-size: 12.5px;
  margin-bottom: 10px;
}

.sla__state {
  font-family: var(--font-mono);
  font-size: 12px;
}

.sla__state.is-ok { color: var(--ok); }
.sla__state.is-warn { color: var(--warn); }
.sla__state.is-crit { color: var(--crit); }

.sla__rule {
  position: relative;
  height: 14px;
}

.sla__rule::before {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 1px;
  background: var(--line-strong);
}

.sla__tick {
  position: absolute;
  bottom: 0;
  width: 1px;
  height: 5px;
  background: var(--fg-4);
}

.sla__tick.is-major {
  height: 9px;
  background: var(--fg-3);
}

.sla__fill {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 3px;
  transform-origin: left;
  transition: transform 1.2s var(--ease-out), background-color 0.4s;
}

.sla__fill.is-ok { background: var(--ok); }
.sla__fill.is-warn { background: var(--warn); }
.sla__fill.is-crit { background: var(--crit); }

.sla__needle {
  position: absolute;
  bottom: 0;
  width: 1px;
  height: 14px;
  margin-left: -0.5px;
  background: var(--fg-1);
  transition: left 1.2s var(--ease-out);
}

/* ── Datos ── */
.inc__facts {
  display: grid;
  grid-template-columns: 1.4fr 1fr 0.8fr;
  gap: 16px;
  margin: 0 0 20px;
}

.inc__facts dt {
  margin-bottom: 6px;
}

.inc__facts dd {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.45;
  color: var(--fg-2);
}

.inc__facts dd.font-mono {
  font-size: 11.5px;
}

.inc__actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: auto;
}

.inc__calm {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 40px 0;
  font-size: 13px;
}

.inc__calm .font-serif {
  font-size: 30px;
  color: var(--fg-1);
}

/* ── Cambio de incidente: entra por el lado hacia el que avanzas ── */
.inc-next-enter-active,
.inc-prev-enter-active {
  transition:
    opacity 0.4s var(--ease-out),
    transform 0.6s cubic-bezier(0.32, 1.06, 0.5, 1),
    filter 0.4s var(--ease-out);
}

.inc-next-leave-active,
.inc-prev-leave-active {
  transition: opacity 0.16s ease, transform 0.2s ease, filter 0.16s ease;
}

.inc-next-enter-from { opacity: 0; transform: translateX(24px); filter: blur(6px); }
.inc-next-leave-to { opacity: 0; transform: translateX(-12px); filter: blur(3px); }
.inc-prev-enter-from { opacity: 0; transform: translateX(-24px); filter: blur(6px); }
.inc-prev-leave-to { opacity: 0; transform: translateX(12px); filter: blur(3px); }

@media (max-width: 959px) {
  .inc__arrow {
    width: 40px;
    height: 40px;
  }
}

@media (max-width: 700px) {
  .inc {
    padding: 20px 18px 18px 22px;
  }

  .inc__actions {
    flex-direction: column;
    align-items: stretch;
    gap: 8px;
  }

  .inc__actions .link-arrow {
    justify-content: center;
  }

  .inc__facts {
    grid-template-columns: 1fr 1fr;
  }

  .inc__facts > div:first-child {
    grid-column: 1 / -1;
  }
}

.tk {
  color: var(--info);
  text-decoration: none;
}

.tk:hover {
  text-decoration: underline;
}
</style>

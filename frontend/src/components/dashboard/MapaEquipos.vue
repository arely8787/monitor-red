<template>
  <!--
    Mapa de equipos. Mientras el servidor no publique la topología
    (/api/topologia), no se dibujan enlaces: se muestran los equipos reales
    agrupados por capa, con su estado y sus últimas muestras de sondeo.
  -->
  <div class="mapa" @keydown.esc="fijado = null">
    <div v-for="capa in capas" :key="capa.tipo" class="capa">
      <div class="capa__head">
        <span class="capa__shape" :class="`is-${capa.tipo}`" />
        <span class="eyebrow">{{ capa.label }}</span>
        <span class="capa__n font-mono">{{ capa.equipos.length }}</span>
      </div>

      <div v-if="capa.equipos.length > 0" class="capa__row">
        <button
          v-for="d in capa.equipos"
          :key="d.id"
          :ref="el => registrar(d.id, el as HTMLElement | null)"
          class="eq"
          :class="[`is-${estadoInfo[d.estado].tono}`, { 'is-focus': foco === d.id, 'is-dim': foco !== null && foco !== d.id }]"
          type="button"
          @blur="hover = null"
          @click="fijado = fijado === d.id ? null : d.id"
          @focus="hover = d.id"
          @mouseenter="hover = d.id; emit('hover', d.nombre)"
          @mouseleave="hover = null; emit('hover', null)"
        >
          <span class="eq__ring">
            <span class="eq__core" :class="`is-${capa.tipo}`" />
            <i v-if="d.estado === 'offline'" class="eq__beacon" />
          </span>

          <span class="eq__text">
            <span class="eq__name">{{ d.nombre }}</span>
            <span class="eq__ip font-mono">{{ d.ip }}</span>
          </span>
          <!-- Últimas muestras: la historia corta del equipo -->
          <span :aria-label="`Últimas ${(recientes[d.id] ?? []).length} muestras`" class="eq__trace">
            <i v-for="m in recientes[d.id] ?? []" :key="m.id" :class="`is-${tono(m)}`" />
            <span v-if="(recientes[d.id] ?? []).length === 0" class="eq__none">sin muestras</span>
          </span>
        </button>
      </div>

      <p v-else class="capa__empty">Sin equipos de este tipo.</p>
    </div>

    <!-- Ficha -->
    <Transition name="card">
      <div v-if="actual" :key="actual.id" class="card" :class="{ 'is-pinned': fijado === actual.id }">
        <div class="card__head">
          <span class="pill" :class="`pill--${estadoInfo[actual.estado].tono}`">{{ estadoInfo[actual.estado].label }}</span>
          <span class="eyebrow">{{ tipoLabel[actual.tipo] }} · {{ metodoLabel[actual.metodo] }}</span>
        </div>

        <div class="card__name font-display">{{ actual.nombre }}</div>
        <div class="card__ip font-mono">{{ actual.ip }}<template v-if="actual.ubicacion"> · {{ actual.ubicacion }}</template></div>

        <dl class="card__facts">
          <div>
            <dt>Última muestra</dt>
            <dd>{{ ultima(actual.id) ? `${textoMuestra(ultima(actual.id)!)} · ${hace(ultima(actual.id)!.sampledAt, ahora)}` : 'Sin muestras' }}</dd>
          </div>

          <div v-if="ultima(actual.id)?.diagnosticCode && ultima(actual.id)?.available !== true">
            <dt>Diagnóstico</dt>
            <dd class="font-mono">{{ ultima(actual.id)!.diagnosticCode }}</dd>
          </div>

          <div>
            <dt>Disponibilidad 24 h</dt>
            <dd>{{ pct24(actual.id) }}</dd>
          </div>
        </dl>

        <router-link class="link-arrow" :to="`/dispositivos/${actual.id}`">
          Ver ficha completa <v-icon icon="mdi-arrow-right" size="14" />
        </router-link>
      </div>
    </Transition>

    <p class="mapa__note">
      <v-icon icon="mdi-information-outline" size="14" />
      Los enlaces entre equipos aparecerán cuando el servidor publique la topología.
    </p>
  </div>
</template>

<script lang="ts" setup>
  import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
  import {
    type Dispositivo,
    estadoInfo,
    metodoLabel,
    type Muestra,
    type TipoDispositivo,
    tipoLabel,
  } from '@/api/dispositivos'
  import { scrollToElement } from '@/composables/useSmoothScroll'
  import { hace } from '@/lib/tiempo'

  const props = defineProps<{
    dispositivos: Dispositivo[]
    muestras: Record<number, Muestra[]>
    /** Iluminar un equipo por nombre (listas, actividad). */
    highlight?: string | null
    /** Fijar la ficha de un equipo por nombre ("Ver en el mapa"). */
    focus?: string | null
  }>()
  const emit = defineEmits<{ hover: [nombre: string | null] }>()

  const capas = computed(() => (['router', 'switch', 'servidor'] as TipoDispositivo[]).map(tipo => ({
    tipo,
    label: { router: 'Routers', switch: 'Switches', servidor: 'Servidores' }[tipo],
    equipos: props.dispositivos.filter(d => d.tipo === tipo),
  })))

  /** Últimas 24 muestras por equipo, de la más antigua a la más reciente. */
  const recientes = computed(() => {
    const r: Record<number, Muestra[]> = {}
    for (const d of props.dispositivos) r[d.id] = (props.muestras[d.id] ?? []).slice(-24)
    return r
  })

  const ultima = (id: number) => props.muestras[id]?.at(-1) ?? null
  const tono = (m: Muestra) => (m.available === true ? 'ok' : (m.available === false ? 'crit' : 'mute'))
  const textoMuestra = (m: Muestra) => (m.available === true ? 'Respondió' : (m.available === false ? 'Sin respuesta' : 'Indeterminado'))

  function pct24 (id: number) {
    const med = (props.muestras[id] ?? []).filter(m => m.available !== null)
    if (med.length === 0) return 'Sin mediciones'
    return `${((med.filter(m => m.available).length / med.length) * 100).toFixed(1)} % de ${med.length}`
  }

  /* ───── Foco ───── */
  const hover = ref<number | null>(null)
  const fijado = ref<number | null>(null)
  const porNombre = (n?: string | null) => props.dispositivos.find(d => d.nombre === n)?.id ?? null
  const foco = computed(() => hover.value ?? fijado.value ?? porNombre(props.highlight))
  const actual = computed(() => props.dispositivos.find(d => d.id === foco.value) ?? null)

  const nodos = new Map<number, HTMLElement>()
  function registrar (id: number, el: HTMLElement | null) {
    if (el) nodos.set(id, el)
    else nodos.delete(id)
  }

  watch(() => props.focus, n => {
    const id = porNombre(n)
    if (id === null) return
    fijado.value = id
    nextTick(() => {
      const el = nodos.get(id)
      if (el) scrollToElement(el, -160)
    })
  })

  const ahora = ref(Date.now())
  let reloj: number | undefined
  onMounted(() => (reloj = window.setInterval(() => (ahora.value = Date.now()), 30_000)))
  onBeforeUnmount(() => clearInterval(reloj))
</script>

<style scoped>
.mapa {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding: 6px 0 2px;
  background-image: radial-gradient(rgba(var(--tint-fg), 0.08) 0.9px, transparent 1px);
  background-size: 24px 24px;
}

.capa__head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
}

.capa__shape {
  width: 9px;
  height: 9px;
  background: var(--fg-3);
}

.capa__shape.is-router { border-radius: 50%; }
.capa__shape.is-switch { border-radius: 2px; transform: rotate(45deg) scale(0.85); }
.capa__shape.is-servidor { width: 7px; height: 10px; border-radius: 2px; }

.capa__n {
  font-size: 10.5px;
  color: var(--fg-4);
}

.capa__row {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
  gap: 10px;
}

.capa__empty {
  margin: 0;
  font-size: 12.5px;
  color: var(--fg-4);
}

/* ───── Equipo ───── */
.eq {
  display: grid;
  grid-template-columns: auto 1fr;
  grid-template-rows: auto auto;
  align-items: center;
  column-gap: 12px;
  row-gap: 10px;
  padding: 12px 14px;
  border-radius: var(--radius);
  text-align: left;
  background: rgba(var(--panel-rgb), 0.92);
  box-shadow: inset 0 0 0 1px var(--line);
  transition:
    box-shadow 0.25s,
    opacity 0.35s var(--ease-out),
    transform 0.4s var(--ease-spring);
}

.eq:hover,
.eq.is-focus {
  box-shadow: inset 0 0 0 1px rgba(158, 182, 255, 0.55);
}

.eq.is-crit.is-focus {
  box-shadow: inset 0 0 0 1px rgba(255, 93, 115, 0.7);
}

.eq:active {
  transform: scale(0.985);
}

.eq.is-dim {
  opacity: 0.45;
}

.eq__ring {
  position: relative;
  width: 34px;
  height: 34px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  background: var(--panel);
  box-shadow: inset 0 0 0 1px rgba(var(--tint-fg), 0.18);
}

.is-ok .eq__ring { box-shadow: inset 0 0 0 2px rgba(61, 207, 142, 0.6); }
.is-warn .eq__ring { box-shadow: inset 0 0 0 2px rgba(230, 162, 60, 0.6); }
.is-crit .eq__ring { box-shadow: inset 0 0 0 2px rgba(255, 93, 115, 0.7); }

.eq__core {
  width: 12px;
  height: 12px;
  background: var(--fg-3);
}

.eq__core.is-router { border-radius: 50%; }
.eq__core.is-switch { border-radius: 2px; transform: rotate(45deg) scale(0.85); }
.eq__core.is-servidor { width: 10px; height: 14px; border-radius: 2px; }

.is-ok .eq__core { background: var(--ok); }
.is-warn .eq__core { background: var(--warn); }
.is-crit .eq__core { background: var(--crit); }

.eq__beacon {
  position: absolute;
  inset: 0;
  border-radius: 50%;
  border: 1.5px solid var(--crit);
  animation: beacon 2.4s var(--ease-out) infinite;
}

@keyframes beacon {
  from { transform: scale(1); opacity: 0.7; }
  to { transform: scale(1.7); opacity: 0; }
}

.eq__text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.eq__name {
  font-size: 13.5px;
  font-weight: 600;
  letter-spacing: -0.015em;
  color: var(--fg-1);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.is-crit .eq__name {
  color: var(--crit-fg);
}

.eq__ip {
  font-size: 11px;
  color: var(--fg-4);
}

.eq__trace {
  grid-column: 1 / -1;
  display: flex;
  gap: 2px;
  height: 12px;
}

.eq__trace i {
  flex: 1 1 0;
  max-width: 10px;
  border-radius: 1px;
  background: rgba(var(--tint-fg), 0.14);
}

.eq__trace i.is-ok { background: rgba(61, 207, 142, 0.65); }
.eq__trace i.is-crit { background: var(--crit); }

.eq__none {
  font-size: 11px;
  color: var(--fg-4);
}

/* ───── Ficha ───── */
.card {
  position: relative;
  padding: 14px 16px 12px;
  border-radius: var(--radius);
  background: rgba(var(--glass), 0.94);
  border: 1px solid var(--line-strong);
  box-shadow: 0 22px 44px -18px rgba(var(--shade), calc(0.9 * var(--shade-k)));
}

.card-enter-active {
  transition: opacity 0.3s var(--ease-out), transform 0.45s var(--ease-out), filter 0.3s;
}

.card-leave-active {
  transition: opacity 0.15s, filter 0.15s;
}

.card-enter-from {
  opacity: 0;
  transform: translateY(6px);
  filter: blur(5px);
}

.card-leave-to {
  opacity: 0;
  filter: blur(3px);
}

.card__head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card__name {
  margin-top: 10px;
  font-size: 19px;
  font-weight: 600;
  letter-spacing: -0.035em;
  color: var(--fg-1);
}

.card__ip {
  margin: 2px 0 10px;
  font-size: 11.5px;
  color: var(--fg-3);
}

.card__facts {
  margin: 0 0 10px;
  border-top: 1px solid var(--line);
}

.card__facts div {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 6px 0;
  font-size: 12.5px;
  border-bottom: 1px solid var(--line);
}

.card__facts dt {
  color: var(--fg-3);
}

.card__facts dd {
  margin: 0;
  color: var(--fg-1);
  text-align: right;
}

.mapa__note {
  display: flex;
  align-items: center;
  gap: 7px;
  margin: 0;
  font-size: 11.5px;
  color: var(--fg-4);
}
</style>

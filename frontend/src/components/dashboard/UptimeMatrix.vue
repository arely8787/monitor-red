<template>
  <!--
    Disponibilidad por hora, últimas 24 horas: un cuadro por equipo y por
    hora, calculado con las muestras reales. Gris = sin medición en esa hora
    (no se pinta como caída). El hover lee el cuadro e ilumina el equipo.
  -->
  <section class="mx lit" @mouseleave="clear">
    <header class="mx__head">
      <div>
        <div class="eyebrow">07 · Disponibilidad, 24 horas</div>
        <div class="mx__sub">Un cuadro por hora y por equipo.</div>
        <div class="mx__mobile-note">Últimas 12 horas · toca un cuadro</div>
      </div>

      <div class="mx__scale">
        <span class="text-faint">Sin medición</span>
        <i class="mx__swatch t-none" />
        <span class="text-faint">Peor</span>
        <i v-for="t in escala" :key="t" class="mx__swatch" :class="`t-${t}`" />
        <span class="text-faint">Mejor</span>
      </div>
    </header>

    <p v-if="filas.length === 0" class="note">
      <v-icon icon="mdi-information-outline" size="15" />
      No hay equipos en el inventario.
    </p>

    <div v-else class="mx__grid" :style="{ '--cols': 24 }">
      <template v-for="(fila, r) in filas" :key="fila.dispositivo.id">
        <div
          class="mx__name"
          :class="{ 'is-on': hoverRow === r, 'is-dim': hoverRow !== null && hoverRow !== r }"
          @mouseenter="enterRow(r)"
        >
          <span class="dot" :class="`dot--${tonoEstado[fila.dispositivo.estado]}`" />
          {{ fila.dispositivo.nombre }}
        </div>

        <div class="mx__cells" :class="{ 'is-dim': hoverRow !== null && hoverRow !== r }">
          <button
            v-for="(h, c) in fila.horas"
            :key="c"
            :aria-label="`${fila.dispositivo.nombre}, ${rango(h.inicio)}: ${h.pct === null ? 'sin medición' : `${h.pct.toFixed(1)} por ciento`}`"
            class="mx__cell"
            :class="[`t-${nivel(h.pct)}`, { 'is-col': hoverCol === c, 'is-hit': hoverRow === r && hoverCol === c, 'is-today': c === 23 }]"
            :style="{ '--d': `${(r + c) * 14}ms` }"
            type="button"
            @focus="enterCell(r, c, $event)"
            @mouseenter="enterCell(r, c, $event)"
          />
        </div>

        <div class="mx__avg font-mono tabular" :class="{ 'is-on': hoverRow === r }">
          <template v-if="fila.promedio === null">—</template>
          <template v-else>{{ fila.promedio.toFixed(1) }}<span>%</span></template>
        </div>
      </template>

      <!-- Eje de horas -->
      <div />

      <div class="mx__axis font-mono">
        <span
          v-for="(h, c) in filas[0]!.horas"
          :key="c"
          :class="{ 'is-on': hoverCol === c, 'is-mark': c % 6 === 0 || c === 23 }"
        >{{ c === 23 ? 'ahora' : horaDe(h.inicio) }}</span>
      </div>

      <div />
    </div>

    <Transition name="tip">
      <div v-if="tip" class="mx__tip" :style="{ left: `${tip.x}px`, top: `${tip.y}px` }">
        <div class="eyebrow">{{ tip.rango }}</div>
        <div class="mx__tip-name">{{ tip.nombre }}</div>

        <div class="mx__tip-row">
          <span v-if="tip.pct === null" class="mx__tip-pct is-none">Sin medición</span>
          <span v-else class="font-display tabular mx__tip-pct">{{ tip.pct.toFixed(1) }}<small>%</small></span>
          <span class="text-muted">{{ tip.detalle }}</span>
        </div>
      </div>
    </Transition>
  </section>
</template>

<script lang="ts" setup>
  import type { Dispositivo } from '@/api/dispositivos'
  import { ref } from 'vue'

  interface Hora { inicio: string, pct: number | null, medidas: number, indeterminadas: number }
  interface Fila { dispositivo: Dispositivo, horas: Hora[], promedio: number | null }

  const props = defineProps<{ filas: Fila[] }>()
  const emit = defineEmits<{ hover: [dispositivo: string | null] }>()

  const escala = [0, 1, 2, 3, 4]
  const tonoEstado = { online: 'ok', warning: 'warn', offline: 'crit', desconocido: 'info' } as const

  /** 4 = hora perfecta; 0 = hora muy mala; 'none' = sin medición. */
  function nivel (u: number | null) {
    if (u === null) return 'none'
    if (u >= 99.99) return 4
    if (u >= 99.5) return 3
    if (u >= 98) return 2
    if (u >= 90) return 1
    return 0
  }

  const horaDe = (iso: string) => new Date(iso).toLocaleTimeString('es-MX', { hour: '2-digit', hour12: false })
  function rango (iso: string) {
    const a = new Date(iso)
    const b = new Date(a.getTime() + 3600 * 1000)
    const f = (d: Date) => d.toLocaleTimeString('es-MX', { hour: '2-digit', minute: '2-digit', hour12: false })
    return `${f(a)}–${f(b)}`
  }

  const hoverRow = ref<number | null>(null)
  const hoverCol = ref<number | null>(null)
  const tip = ref<{ x: number, y: number, rango: string, nombre: string, pct: number | null, detalle: string } | null>(null)

  function enterRow (r: number) {
    hoverRow.value = r
    hoverCol.value = null
    tip.value = null
    emit('hover', props.filas[r]!.dispositivo.nombre)
  }

  function enterCell (r: number, c: number, e: Event) {
    hoverRow.value = r
    hoverCol.value = c
    const fila = props.filas[r]!
    const h = fila.horas[c]!
    const cell = e.currentTarget as HTMLElement
    const host = cell.closest('.mx') as HTMLElement
    const cr = cell.getBoundingClientRect()
    const hr = host.getBoundingClientRect()
    const partes = [`${h.medidas} medidas`]
    if (h.indeterminadas) partes.push(`${h.indeterminadas} indeterminadas`)
    tip.value = {
      x: Math.min(hr.width - 190, Math.max(10, cr.left - hr.left + cr.width / 2 - 90)),
      y: cr.top - hr.top - 12,
      rango: c === 23 ? `${rango(h.inicio)} · en curso` : rango(h.inicio),
      nombre: fila.dispositivo.nombre,
      pct: h.pct,
      detalle: h.medidas || h.indeterminadas ? partes.join(' · ') : 'sin muestras',
    }
    emit('hover', fila.dispositivo.nombre)
  }

  function clear () {
    hoverRow.value = null
    hoverCol.value = null
    tip.value = null
    emit('hover', null)
  }
</script>

<style scoped>
.mx {
  position: relative;
  padding: 22px 24px 18px;
  border-radius: var(--radius);
  border: 1px solid var(--line);
  background: var(--panel);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.035);
  margin-bottom: 16px;
}

.mx__head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 22px;
}

.mx__sub {
  font-family: var(--font-serif);
  font-style: italic;
  font-size: 19px;
  color: var(--fg-3);
  margin-top: 8px;
}

.mx__mobile-note {
  display: none;
  margin-top: 6px;
  font: 500 10px / 1 var(--font-mono);
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--fg-4);
}

@media (max-width: 800px) {
  .mx__mobile-note {
    display: block;
  }
}

.mx__scale {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
}

.mx__scale span {
  margin: 0 4px;
}

.mx__swatch {
  width: 11px;
  height: 11px;
  border-radius: 2px;
}

/* ── Rejilla ── */
.mx__grid {
  display: grid;
  grid-template-columns: max-content 1fr max-content;
  align-items: center;
  gap: 6px 16px;
}

.mx__name {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 12.5px;
  font-weight: 550;
  letter-spacing: -0.01em;
  color: var(--fg-2);
  cursor: default;
  transition: color 0.25s, opacity 0.3s;
}

.mx__name .dot {
  width: 6px;
  height: 6px;
}

.mx__name.is-on {
  color: var(--fg-1);
}

.mx__name.is-dim,
.mx__cells.is-dim {
  opacity: 0.45;
}

.mx__cells {
  display: grid;
  grid-template-columns: repeat(var(--cols), 1fr);
  gap: 3px;
  transition: opacity 0.3s;
}

.mx__cell {
  aspect-ratio: 1;
  min-height: 10px;
  max-height: 22px;
  border-radius: 2px;
  outline-offset: 1px;
  animation: cell-in 0.6s var(--ease-out) both;
  animation-delay: var(--d);
  transition: transform 0.35s var(--ease-spring), box-shadow 0.2s, filter 0.2s;
}

@keyframes cell-in {
  from {
    opacity: 0;
    transform: scale(0.3);
  }
}

/* Escala: de rojo (día malo) a verde pleno (día perfecto). Lo perfecto es
   lo común, así que va sereno; lo malo es lo que tiene que saltar. */
.t-4 { background: rgba(61, 207, 142, 0.42); }
.t-3 { background: rgba(61, 207, 142, 0.22); }
.t-2 { background: rgba(230, 162, 60, 0.55); }
.t-1 { background: rgba(255, 93, 115, 0.55); }
.t-0 { background: var(--crit); }
.t-none { background: rgba(var(--tint-fg), 0.06); }

.mx__tip-pct.is-none {
  font-size: 14px;
  color: var(--fg-3);
}

.mx__cell.is-col {
  filter: brightness(1.35);
}

.mx__cell.is-hit {
  transform: scale(1.35);
  box-shadow: 0 0 0 1.5px var(--fg-1);
  z-index: 1;
}

.mx__cell.is-today {
  box-shadow: inset 0 0 0 1px rgba(var(--tint-fg), 0.25);
}

.mx__avg {
  font-size: 12px;
  color: var(--fg-3);
  text-align: right;
  transition: color 0.25s;
}

.mx__avg span {
  color: var(--fg-4);
  margin-left: 1px;
}

.mx__avg.is-on {
  color: var(--fg-1);
}

.mx__axis {
  display: grid;
  grid-template-columns: repeat(24, 1fr);
  gap: 3px;
  margin-top: 6px;
  font-size: 9.5px;
  color: transparent;
  text-align: center;
}

.mx__axis span {
  transition: color 0.2s;
}

.mx__axis span.is-mark {
  color: var(--fg-4);
}

.mx__axis span.is-on {
  color: var(--fg-1);
}

/* ── Ficha ── */
.mx__tip {
  position: absolute;
  z-index: 3;
  width: 180px;
  padding: 10px 12px;
  border-radius: var(--radius);
  background: rgba(var(--glass), 0.95);
  backdrop-filter: blur(14px);
  border: 1px solid var(--line-strong);
  box-shadow: 0 18px 36px -14px rgba(var(--shade), calc(0.9 * var(--shade-k)));
  transform: translateY(-100%);
  pointer-events: none;
  transition: left 0.22s var(--ease-out), top 0.22s var(--ease-out);
}

.mx__tip-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--fg-1);
  margin: 6px 0 4px;
}

.mx__tip-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  font-size: 11.5px;
}

.mx__tip-pct {
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.04em;
  color: var(--fg-1);
}

.mx__tip-pct small {
  font-size: 0.55em;
  color: var(--fg-3);
}

.tip-enter-active,
.tip-leave-active {
  transition: opacity 0.2s var(--ease-out), filter 0.2s;
}

.tip-enter-from,
.tip-leave-to {
  opacity: 0;
  filter: blur(3px);
}

@media (max-width: 800px) {
  .mx__grid {
    grid-template-columns: 1fr;
    gap: 4px;
  }

  .mx__avg {
    display: none;
  }

  .mx__name {
    margin-top: 8px;
  }

  .mx__axis {
    display: none;
  }

  .mx__grid > div:empty {
    display: none;
  }

  .mx__scale {
    display: none;
  }

  /* En el teléfono: las últimas dos semanas, con cuadros que se pueden tocar. */
  .mx__cells {
    grid-template-columns: repeat(12, 1fr);
    gap: 4px;
  }

  .mx__cell:nth-child(-n + 12) {
    display: none;
  }

  .mx__cell {
    min-height: 0;
    max-height: none;
  }
}
</style>

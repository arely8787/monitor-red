<template>
  <!--
    Vistazo de sección. Al detenerte sobre una opción del menú, se abre a su
    lado lo que te espera ahí: el estado, no solo el nombre. Pasar de una
    opción a otra con el vistazo abierto lo cambia al instante (como un menú
    de sistema); al salir, se cierra por el mismo camino.
  -->
  <Teleport to="body">
    <Transition name="peek">
      <div
        v-if="item"
        class="peek"
        :class="{ 'is-rail': rail }"
        role="tooltip"
        :style="{ top: `${top}px`, left: `${left}px` }"
        @mouseenter="emit('keep')"
        @mouseleave="emit('leave')"
      >
        <span class="peek__notch" :style="{ top: `calc(50% + ${notch}px)` }" />

        <Transition mode="out-in" name="peek-swap">
          <div :key="item.to" class="peek__body">
            <header class="peek__head">
              <span class="eyebrow">{{ indice }} · {{ item.grupo === 'operacion' ? 'Operación' : 'Sistema' }}</span>
              <span class="peek__keys"><kbd>G</kbd><kbd>{{ letra }}</kbd></span>
            </header>
            <div class="peek__title font-display">{{ item.titulo }}</div>
            <p class="peek__tag font-serif">{{ info.tag }}</p>

            <!-- Contenido por sección -->
            <div v-if="sinDatos && ['/dashboard', '/dispositivos', '/alertas', '/tickets'].includes(item.to)" class="peek__block">
              <div class="peek__empty font-serif">{{ resumen.estado.value === 'error' ? 'Sin conexión con el servidor.' : 'Cargando…' }}</div>
            </div>

            <div v-else-if="item.to === '/dashboard'" class="peek__block">
              <div v-if="devices.length > 0" class="peek__cells">
                <i v-for="d in ordenados" :key="d.id" :class="`c-${tono[d.estado]}`" />
              </div>
              <div class="peek__row">
                <span>Equipos en línea</span><b class="font-mono">{{ enLinea }} / {{ devices.length }}</b>
              </div>
              <div class="peek__row">
                <span>Alertas abiertas</span><b class="font-mono tabular">{{ resumen.alertasActivas.value.length }}</b>
              </div>
            </div>

            <div v-else-if="item.to === '/dispositivos'" class="peek__block">
              <template v-for="t in porTipo" :key="t.tipo">
                <div v-if="t.equipos.length > 0" class="peek__row">
                  <span>{{ t.label }}</span>

                  <span class="peek__mini">
                    <i v-for="d in t.equipos" :key="d.id" class="dot" :class="`dot--${tono[d.estado]}`" />
                  </span>
                </div>
              </template>

              <div v-if="devices.length === 0" class="peek__empty font-serif">Sin equipos todavía.</div>
              <div class="peek__row peek__row--total">
                <span>En línea</span><b class="font-mono">{{ enLinea }} / {{ devices.length }}</b>
              </div>
            </div>

            <div v-else-if="item.to === '/alertas'" class="peek__block">
              <div v-for="a in abiertas" :key="a.id" class="peek__alert">
                <span class="peek__sev" :class="`is-${a.severidad}`" />
                <div>
                  <div class="peek__alert-name">{{ a.dispositivo }}</div>
                  <div class="peek__alert-desc">{{ describirAlerta(a) }} · {{ hace(a.inicio) }}</div>
                </div>
              </div>
              <div v-if="!abiertas.length" class="peek__empty font-serif">Nada abierto.</div>
            </div>

            <div v-else class="peek__block">
              <div v-for="f in info.facts" :key="f[0]" class="peek__row">
                <span>{{ f[0] }}</span><b class="font-mono">{{ f[1] }}</b>
              </div>
            </div>

            <footer class="peek__foot">
              <span>{{ activo ? 'Estás aquí' : 'Clic para abrir' }}</span>
              <v-icon :icon="activo ? 'mdi-map-marker-outline' : 'mdi-arrow-right'" size="14" />
            </footer>
          </div>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { describirAlerta } from '@/api/alertas'
import { useResumenRed } from '@/composables/useResumenRed'
import { letraDe } from '@/composables/useShortcuts'
import { type NavItem, navItems } from '@/data/nav'
import { hace } from '@/lib/tiempo'

const props = defineProps<{ item: NavItem | null, top: number, left: number, notch: number, rail: boolean, activo: boolean }>()
const emit = defineEmits<{ keep: [], leave: [] }>()

/* Todo sale del resumen compartido de la red: nada inventado. */
const resumen = useResumenRed()
const devices = computed(() => resumen.dispositivos.value)
const sinDatos = computed(() => resumen.actualizado.value === null)

const tono = { online: 'ok', warning: 'warn', offline: 'crit', desconocido: 'mute' } as const
const orden = { offline: 0, warning: 1, desconocido: 2, online: 3 } as const

const indice = computed(() => String(navItems.findIndex(n => n.to === props.item?.to) + 1).padStart(2, '0'))
const letra = computed(() => (props.item ? letraDe[props.item.to] : ''))

// eslint-disable-next-line unicorn/no-array-sort -- copia nueva del arreglo
const ordenados = computed(() => [...devices.value].sort((a, b) => orden[b.estado] - orden[a.estado]))
const enLinea = computed(() => devices.value.filter(d => d.estado === 'online').length)
const porTipo = computed(() => [
  { tipo: 'router', label: 'Routers', equipos: devices.value.filter(d => d.tipo === 'router') },
  { tipo: 'switch', label: 'Switches', equipos: devices.value.filter(d => d.tipo === 'switch') },
  { tipo: 'servidor', label: 'Servidores', equipos: devices.value.filter(d => d.tipo === 'servidor') },
])

// Ya vienen ordenadas por gravedad y antigüedad.
const abiertas = computed(() => resumen.alertasActivas.value.slice(0, 3))

/* Lo que cada sección promete, dicho en una línea, más datos reales si los hay. */
const textos = computed<Record<string, { tag: string, facts: [string, string][] }>>(() => {
  const t = resumen.tickets.value
  return {
    '/dashboard': { tag: 'La red entera, de un vistazo.', facts: [] },
    '/dispositivos': { tag: 'Cada equipo, su propio pulso.', facts: [] },
    '/alertas': { tag: 'Todo lo que se salió de lo normal.', facts: [] },
    '/tickets': { tag: 'Cada problema, con nombre y dueño.', facts: t ? [['Abiertos', String(t.abiertos)], ['En progreso', String(t.enProgreso)]] : [] },
    '/reportes': { tag: 'La disponibilidad medida, para llevar.', facts: [] },
    '/notificaciones': { tag: 'Lo que la red quiso decirte.', facts: [['Sin leer', String(resumen.noLeidas.value)]] },
    '/historial-whatsapp': { tag: 'Lo que la red avisó por WhatsApp.', facts: [] },
    '/administracion': { tag: 'Quién entra y qué puede tocar.', facts: [] },
  }
})

const info = computed(() => textos.value[props.item?.to ?? ''] ?? { tag: '', facts: [] })
</script>

<style scoped>
.peek {
  position: fixed;
  z-index: 2400;
  width: 268px;
  padding: 16px 16px 12px;
  border-radius: var(--radius);
  background: rgba(var(--glass), 0.96);
  backdrop-filter: blur(20px) saturate(1.4);
  border: 1px solid var(--line-strong);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.05),
    0 30px 60px -20px rgba(var(--shade), calc(0.9 * var(--shade-k)));
  transform: translateY(-50%);
  transition:
    top 0.42s cubic-bezier(0.32, 1.06, 0.5, 1),
    left 0.42s cubic-bezier(0.32, 1.06, 0.5, 1);
}

.peek__notch {
  position: absolute;
  left: -5px;
  width: 9px;
  height: 9px;
  margin-top: -4.5px;
  background: rgb(28, 31, 40);
  border-left: 1px solid var(--line-strong);
  border-bottom: 1px solid var(--line-strong);
  transform: rotate(45deg);
  transition: top 0.42s cubic-bezier(0.32, 1.06, 0.5, 1);
}

.peek__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.peek__keys {
  display: flex;
  gap: 3px;
}

kbd {
  min-width: 18px;
  text-align: center;
  font: 500 10px / 1 var(--font-mono);
  color: var(--fg-2);
  padding: 3px 5px;
  border-radius: 3px;
  background: rgba(var(--tint), 0.05);
  box-shadow: inset 0 0 0 1px var(--line-strong), 0 1px 0 rgba(var(--shade), calc(0.5 * var(--shade-k)));
}

.peek__title {
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.045em;
  color: var(--fg-1);
  margin: 10px 0 2px;
}

.peek__tag {
  font-size: 16px;
  color: var(--fg-3);
  margin: 0 0 12px;
}

.peek__block {
  padding: 12px 0 4px;
  border-top: 1px solid var(--line);
}

.peek__cells {
  display: grid;
  grid-template-columns: repeat(8, 1fr);
  gap: 3px;
  height: 18px;
  margin-bottom: 12px;
}

.peek__cells i {
  border-radius: 2px;
  background: var(--ok);
  opacity: 0.85;
  animation: peek-cell 0.5s var(--ease-out) both;
}

.peek__cells .c-warn { background: var(--warn); }
.peek__cells .c-mute { background: var(--fg-4); }
.peek__cells .c-crit { background: repeating-linear-gradient(-45deg, var(--crit) 0 3px, rgba(255, 93, 115, 0.55) 3px 6px); }

@keyframes peek-cell {
  from {
    transform: scaleY(0.2);
    opacity: 0;
  }
}

.peek__row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 26px;
  font-size: 12.5px;
  color: var(--fg-3);
}

.peek__row b {
  font-weight: 500;
  font-size: 12px;
  color: var(--fg-1);
}

.peek__row--total {
  margin-top: 4px;
  padding-top: 6px;
  border-top: 1px dashed var(--line);
}

.peek__mini {
  display: flex;
  gap: 4px;
}

.peek__mini .dot {
  width: 7px;
  height: 7px;
}

.peek__alert {
  display: flex;
  gap: 10px;
  padding: 6px 0;
}

.peek__sev {
  width: 3px;
  border-radius: 2px;
  background: var(--fg-4);
}

.peek__sev.is-critico { background: var(--crit); }
.peek__sev.is-medio { background: var(--warn); }
.peek__sev.is-bajo { background: var(--low); }

.peek__alert-name {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--fg-1);
}

.peek__alert-desc {
  font-size: 11.5px;
  color: var(--fg-3);
}

.peek__empty {
  font-size: 18px;
  color: var(--fg-2);
}

.peek__foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--line);
  font-size: 11.5px;
  color: var(--fg-4);
}

/* Entrada: se asoma desde la barra; salida: regresa por el mismo camino. */
.peek-enter-active {
  transition:
    opacity 0.3s var(--ease-out),
    transform 0.5s cubic-bezier(0.32, 1.06, 0.5, 1),
    filter 0.3s var(--ease-out);
}

.peek-leave-active {
  transition:
    opacity 0.18s ease,
    transform 0.22s ease,
    filter 0.18s ease;
}

.peek-enter-from,
.peek-leave-to {
  opacity: 0;
  transform: translate(-10px, -50%) scale(0.98);
  filter: blur(5px);
}

/* Cambio de sección con el vistazo abierto: solo el contenido se funde. */
.peek-swap-enter-active {
  transition: opacity 0.22s var(--ease-out), transform 0.3s var(--ease-out), filter 0.22s;
}

.peek-swap-leave-active {
  transition: opacity 0.1s ease;
}

.peek-swap-enter-from {
  opacity: 0;
  transform: translateY(4px);
  filter: blur(3px);
}

.peek-swap-leave-to {
  opacity: 0;
}
</style>

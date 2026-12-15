<template>
  <v-dialog
    v-model="open"
    content-class="cmdk-wrap"
    max-width="580"
    scrim="var(--scrim-solid)"
    transition="cmdk"
  >
    <div class="cmdk" @keydown="onKey">
      <div class="cmdk__search">
        <v-icon icon="mdi-magnify" size="20" />
        <input
          ref="inputRef"
          v-model="query"
          aria-label="Buscar"
          autocomplete="off"
          placeholder="Busca un equipo, una IP o una pantalla…"
          spellcheck="false"
        >
        <kbd>esc</kbd>
      </div>

      <div ref="listRef" class="cmdk__list">
        <template v-for="group in groups" :key="group.label">
          <div v-if="group.items.length" class="cmdk__group eyebrow">{{ group.label }}</div>
          <button
            v-for="item in group.items"
            :key="item.key"
            class="cmdk__item"
            :class="{ 'is-active': flat[active]?.key === item.key }"
            :data-key="item.key"
            type="button"
            @click="go(item)"
            @mousemove="active = flat.findIndex(f => f.key === item.key)"
          >
            <span v-if="item.dot" class="dot" :class="`dot--${item.dot}`" />
            <v-icon v-else :icon="item.icon" size="17" />
            <span class="cmdk__label">{{ item.label }}</span>
            <span v-if="item.meta" class="cmdk__meta font-mono">{{ item.meta }}</span>
            <v-icon class="cmdk__enter" icon="mdi-keyboard-return" size="14" />
          </button>
        </template>

        <div v-if="!flat.length" class="cmdk__empty">
          <span class="font-serif">Nada por aquí.</span>

          <span class="text-muted">
            {{ resumen.dispositivos.value.length > 0 ? 'Prueba con el nombre o la IP de un equipo, o con un número de ticket.' : 'Todavía no hay equipos en el inventario.' }}
          </span>
        </div>
      </div>
    </div>
  </v-dialog>
</template>

<script lang="ts" setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { describirAlerta } from '@/api/alertas'
import { useResumenRed } from '@/composables/useResumenRed'
import { useSesion } from '@/composables/useSesion'
import { navPara } from '@/data/nav'

interface Item { key: string, label: string, to: string, icon?: string, dot?: string, meta?: string }

const open = defineModel<boolean>({ default: false })
const { esAdmin } = useSesion()
const router = useRouter()
const query = ref('')
const active = ref(0)
const inputRef = ref<HTMLInputElement>()
const listRef = ref<HTMLElement>()

/*
 * Equipos y alertas salen del resumen compartido de la red (se actualiza
 * cada 30 s), así que buscar no dispara peticiones nuevas por tecla.
 */
const resumen = useResumenRed()

const estadoDot = { online: 'ok', warning: 'warn', offline: 'crit', desconocido: 'mute' } as const

const norm = (s: string) => s.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase()

const groups = computed(() => {
  const crudo = query.value.trim()
  const q = norm(crudo)
  const match = (...fields: (string | null | undefined)[]) => !q || fields.some(f => norm(f ?? '').includes(q))

  const pantallas: Item[] = navPara(esAdmin.value)
    .filter(n => match(n.titulo))
    .map(n => ({ key: n.to, label: n.titulo, to: n.to, icon: n.icono }))

  const equipos: Item[] = resumen.dispositivos.value
    .filter(d => match(d.nombre, d.ip, d.tipo, d.ubicacion, d.fabricante, d.modelo))
    .slice(0, 8)
    .map(d => ({ key: `d${d.id}`, label: d.nombre, to: `/dispositivos/${d.id}`, dot: estadoDot[d.estado], meta: d.ip }))

  const alertas: Item[] = resumen.alertasActivas.value
    .filter(a => match(a.dispositivo, describirAlerta(a), `#${a.id}`))
    .slice(0, 5)
    .map(a => ({ key: `a${a.id}`, label: `${a.dispositivo} · ${describirAlerta(a)}`, to: `/alertas?alerta=${a.id}`, dot: 'crit', meta: `#${a.id}` }))

  // "#12" o "12": salto directo a ese ticket o alerta (la pantalla confirma si existe).
  const numero = /^#?(\d{1,9})$/.exec(crudo)?.[1]
  const saltos: Item[] = numero
    ? [
        { key: `t${numero}`, label: `Ticket #${numero}`, to: `/tickets?ticket=${numero}`, icon: 'mdi-ticket-confirmation-outline' },
        { key: `x${numero}`, label: `Alerta #${numero}`, to: `/alertas?estado=todas&alerta=${numero}`, icon: 'mdi-alert-octagon-outline' },
      ]
    : []

  return [
    { label: 'Ir a', items: pantallas },
    { label: 'Abrir', items: saltos },
    { label: 'Alertas abiertas', items: alertas },
    { label: 'Equipos', items: equipos },
  ]
})

const flat = computed(() => groups.value.flatMap(g => g.items))

watch(query, () => (active.value = 0))

watch(open, async v => {
  if (!v) return
  query.value = ''
  active.value = 0
  await nextTick()
  inputRef.value?.focus()
})

function go (item: Item) {
  open.value = false
  router.push(item.to)
}

function onKey (e: KeyboardEvent) {
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    const n = flat.value.length
    if (!n) return
    active.value = (active.value + (e.key === 'ArrowDown' ? 1 : -1) + n) % n
    nextTick(() => {
      const key = flat.value[active.value]?.key
      listRef.value?.querySelector(`[data-key="${key}"]`)?.scrollIntoView({ block: 'nearest' })
    })
  } else if (e.key === 'Enter') {
    const item = flat.value[active.value]
    if (item) go(item)
  }
}

function onGlobalKey (e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    open.value = !open.value
  }
}

onMounted(() => window.addEventListener('keydown', onGlobalKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onGlobalKey))
</script>

<style>
.cmdk-wrap {
  align-self: flex-start;
  margin-top: 14svh !important;
}

.cmdk-enter-active,
.cmdk-leave-active {
  transition:
    opacity 0.28s var(--ease-out),
    transform 0.42s var(--ease-out),
    filter 0.28s var(--ease-out);
}

.cmdk-enter-from,
.cmdk-leave-to {
  opacity: 0;
  transform: translateY(-8px) scale(0.98);
  filter: blur(6px);
}
</style>

<style scoped>
.cmdk {
  border-radius: var(--radius);
  overflow: hidden;
  background: rgba(var(--glass), 0.9);
  backdrop-filter: blur(24px) saturate(1.5);
  border: 1px solid var(--line-strong);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.06),
    0 50px 100px -20px rgba(var(--shade), calc(0.9 * var(--shade-k)));
}

.cmdk__search {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 18px;
  height: 58px;
  border-bottom: 1px solid var(--line);
  color: var(--fg-3);
}

.cmdk__search input {
  flex: 1;
  min-width: 0;
  background: none;
  border: 0;
  outline: none;
  color: var(--fg-1);
  font: 450 16px/1 var(--font-body);
  letter-spacing: -0.015em;
}

.cmdk__search input::placeholder {
  color: var(--fg-4);
}

kbd {
  font: 500 10.5px/1 var(--font-mono);
  color: var(--fg-3);
  padding: 4px 6px;
  border-radius: var(--radius);
  background: rgba(var(--tint), 0.05);
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

.cmdk__list {
  max-height: min(420px, 56svh);
  overflow-y: auto;
  padding: 6px;
}

.cmdk__group {
  padding: 12px 12px 6px;
}

.cmdk__item {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  height: 42px;
  padding: 0 12px;
  border-radius: var(--radius);
  color: var(--fg-2);
  text-align: left;
  font-size: 14px;
  transition: background-color 0.18s;
}

.cmdk__item .v-icon {
  color: var(--fg-3);
}

.cmdk__item .dot {
  margin: 0 5px;
}

.cmdk__item.is-active {
  background: rgba(255, 77, 46, 0.1);
  color: var(--fg-1);
}

.cmdk__item.is-active .v-icon {
  color: var(--accent);
}

.cmdk__label {
  flex: 1;
}

.cmdk__meta {
  font-size: 12px;
  color: var(--fg-3);
}

.cmdk__enter {
  opacity: 0;
  transform: translateX(-4px);
  transition: opacity 0.2s, transform 0.3s var(--ease-out);
}

.is-active .cmdk__enter {
  opacity: 1;
  transform: none;
}

.cmdk__empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 36px 0 32px;
  font-size: 13px;
}

.cmdk__empty .font-serif {
  font-size: 24px;
  color: var(--fg-1);
}
</style>

<template>
  <!-- Lista de atajos. Se abre con "?" o desde el menú de usuario. -->
  <v-dialog v-model="shortcutsOpen" max-width="560">
    <v-card class="keys">
      <header class="keys__head">
        <div class="eyebrow">Teclado</div>
        <h2 class="keys__title font-display">Atajos</h2>
        <p class="keys__sub font-serif">Para moverte sin soltar el teclado.</p>
      </header>

      <section v-for="g in grupos" :key="g.nombre" class="keys__group">
        <div class="eyebrow keys__label">{{ g.nombre }}</div>

        <div
          v-for="(a, i) in g.items"
          :key="a.accion"
          class="keys__row"
          :style="{ '--i': i }"
        >
          <span>{{ a.accion }}</span>

          <span class="keys__combo">
            <template v-for="(t, j) in a.teclas" :key="t">
              <kbd>{{ t === 'Ctrl' ? modKey : t }}</kbd>
              <span v-if="j < a.teclas.length - 1 && a.teclas[0] === 'G'" class="keys__then">luego</span>
            </template>
          </span>
        </div>
      </section>

      <footer class="keys__foot">
        <span class="text-faint">Pulsa</span> <kbd>?</kbd> <span class="text-faint">en cualquier pantalla para volver aquí.</span>
      </footer>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
  import { computed } from 'vue'
  import { atajos } from '@/composables/useShortcuts'
  import { useSidebar } from '@/composables/useSidebar'

  const { shortcutsOpen } = useSidebar()
  const modKey = typeof navigator !== 'undefined' && /mac/i.test(navigator.platform) ? '⌘' : 'Ctrl'

  const grupos = computed(() => [
    { nombre: 'Ir a', items: atajos.value.filter(a => a.grupo === 'Navegación') },
    { nombre: 'Interfaz', items: atajos.value.filter(a => a.grupo === 'Interfaz') },
  ])
</script>

<style scoped>
.keys {
  padding: 28px 28px 22px !important;
}

.keys__title {
  font-size: 34px;
  font-weight: 600;
  letter-spacing: -0.05em;
  color: var(--fg-1);
  margin: 10px 0 2px;
}

.keys__sub {
  font-size: 19px;
  color: var(--fg-3);
  margin: 0 0 18px;
}

.keys__group {
  padding-top: 14px;
  border-top: 1px solid var(--line);
  margin-bottom: 14px;
}

.keys__label {
  margin-bottom: 8px;
}

.keys__row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 34px;
  font-size: 13.5px;
  color: var(--fg-2);
  animation: rise 0.5s var(--ease-out) both;
  animation-delay: calc(120ms + var(--i) * 30ms);
}

.keys__combo {
  display: flex;
  align-items: center;
  gap: 6px;
}

.keys__then {
  font-size: 10.5px;
  color: var(--fg-4);
}

kbd {
  min-width: 22px;
  text-align: center;
  font: 500 11px / 1 var(--font-mono);
  color: var(--fg-1);
  padding: 5px 7px;
  border-radius: 3px;
  background: rgba(var(--tint), 0.05);
  box-shadow: inset 0 0 0 1px var(--line-strong), 0 2px 0 rgba(var(--shade), calc(0.55 * var(--shade-k)));
}

.keys__foot {
  display: flex;
  align-items: center;
  gap: 6px;
  padding-top: 14px;
  border-top: 1px solid var(--line);
  font-size: 12px;
}
</style>

<template>
  <!--
    Cifra tipo odómetro: cada dígito es una columna 0–9 que rueda hasta su
    valor. Al aparecer rueda desde cero; al cambiar, solo se mueven los
    dígitos que cambiaron. El texto real queda para lectores de pantalla.
  -->
  <span class="roll" :aria-label="text" :style="{ '--roll-dur': `${duration}ms` }">
    <span
      v-for="(ch, i) in chars"
      :key="`${chars.length - i}`"
      aria-hidden="true"
      class="roll__slot"
      :class="{ 'is-digit': isDigit(ch) }"
      :style="{ '--i': chars.length - i }"
    >
      <span
        v-if="isDigit(ch)"
        class="roll__col"
        :style="{ transform: `translateY(${-(ready ? Number(ch) : 0) * 10}%)` }"
      >
        <span v-for="n in 10" :key="n">{{ n - 1 }}</span>
      </span>
      <template v-else>{{ ch }}</template>
    </span>
  </span>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue'

const props = withDefaults(
  defineProps<{ value: number, decimals?: number, minDigits?: number, duration?: number }>(),
  // duration (ms): para cifras que cambian cada segundo conviene un giro
  // corto, así los dígitos alcanzan a reposar entre un cambio y otro.
  { decimals: 0, minDigits: 1, duration: 1100 },
)

const text = computed(() => {
  const [ent, dec] = Math.abs(props.value).toFixed(props.decimals).split('.')
  const signo = props.value < 0 ? '-' : ''
  return signo + ent!.padStart(props.minDigits, '0') + (dec ? `.${dec}` : '')
})
const chars = computed(() => [...text.value])
const isDigit = (c: string) => c >= '0' && c <= '9'

// Un frame en cero antes del valor real: así la cifra "se forma" al aparecer.
const ready = ref(false)
onMounted(() => requestAnimationFrame(() => requestAnimationFrame(() => (ready.value = true))))
</script>

<style scoped>
.roll {
  display: inline-flex;
  /* Todos los caracteres (dígitos, punto, signo) se alinean por su línea base. */
  align-items: baseline;
  font-variant-numeric: tabular-nums;
  line-height: 1;
}

.roll__slot {
  display: inline-block;
  position: relative;
}

/*
 * Ventana de cada dígito: más alta que el glifo (1.2em) para que el vecino
 * nunca se asome, y recortada con una máscara que funde arriba y abajo,
 * como un rodillo real. La máscara no cambia la línea base, así que la cifra
 * queda alineada con el "%" o las unidades de al lado.
 */
.roll__slot.is-digit {
  height: 1.2em;
  margin: -0.1em 0;
  -webkit-mask-image: linear-gradient(180deg, transparent 0, #000 12%, #000 88%, transparent 100%);
  mask-image: linear-gradient(180deg, transparent 0, #000 12%, #000 88%, transparent 100%);
}

.roll__col {
  display: flex;
  flex-direction: column;
  transition: transform var(--roll-dur, 1.1s) cubic-bezier(0.22, 1, 0.36, 1);
  /* Los dígitos de la izquierda llegan apenas después: se lee como un rodillo. */
  transition-delay: calc(var(--i) * 28ms);
}

.roll__col > span {
  height: 1.2em;
  line-height: 1.2em;
}

@media (prefers-reduced-motion: reduce) {
  .roll__col {
    transition: none;
  }
}
</style>

<template>
  <!--
    Entrada de marca, una vez por sesión. La línea del monitor cruza la
    pantalla y da un latido; el nombre se asienta; el telón sube y la app
    termina de formarse debajo. Clic o Esc la saltan.
  -->
  <Transition name="intro">
    <div
      v-if="visible"
      aria-hidden="true"
      class="intro"
      @click="finish"
    >
      <svg class="intro__trace" fill="none" preserveAspectRatio="none" viewBox="0 0 1200 200">
        <path
          class="intro__line"
          d="M0 120 H470 L500 120 L522 60 L556 168 L584 92 L600 120 H1200"
          pathLength="1"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
      </svg>

      <div class="intro__word">
        <span class="intro__name">
          <span v-for="(w, i) in ['Monitor', 'de', 'Red']" :key="w" class="intro__w" :style="{ '--i': i }">{{ w }}</span>
        </span>
        <span class="intro__tag font-serif">la red, en vivo.</span>
      </div>
    </div>
  </Transition>
</template>

<script lang="ts" setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'

const KEY = 'mr-intro-visto'
const DURATION = 2100

const visible = ref(false)
let timer: number | undefined

function finish () {
  if (!visible.value) return
  visible.value = false
  clearTimeout(timer)
  // La página empieza a formarse justo cuando el telón empieza a subir.
  document.documentElement.classList.remove('is-intro')
}

function onKey (e: KeyboardEvent) {
  if (e.key === 'Escape') finish()
}

onMounted(() => {
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (reduce || sessionStorage.getItem(KEY)) {
    document.documentElement.classList.remove('is-intro')
    return
  }
  sessionStorage.setItem(KEY, '1')
  visible.value = true
  timer = window.setTimeout(finish, DURATION)
  window.addEventListener('keydown', onKey)
})

onBeforeUnmount(() => {
  clearTimeout(timer)
  window.removeEventListener('keydown', onKey)
})
</script>

<style scoped>
.intro {
  position: fixed;
  inset: 0;
  z-index: 10000;
  display: grid;
  place-items: center;
  background: var(--bg);
  cursor: pointer;
}

.intro__trace {
  position: absolute;
  left: 0;
  top: 50%;
  width: 100%;
  height: 200px;
  transform: translateY(-92%);
  overflow: visible;
}

.intro__line {
  stroke: var(--accent);
  stroke-width: 1.5;
  stroke-dasharray: 1;
  stroke-dashoffset: 1;
  animation: trace 1.5s cubic-bezier(0.65, 0, 0.35, 1) 0.1s forwards;
}

@keyframes trace {
  to {
    stroke-dashoffset: 0;
  }
}

.intro__word {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  margin-top: 150px;
}

.intro__name {
  display: flex;
  gap: 0.28em;
  font-family: var(--font-display);
  font-size: clamp(34px, 4.6vw, 60px);
  font-weight: 600;
  letter-spacing: -0.045em;
  color: var(--fg-1);
  overflow: hidden;
  padding-bottom: 0.08em;
}

.intro__w {
  display: inline-block;
  animation: word 1s cubic-bezier(0.22, 1, 0.36, 1) both;
  animation-delay: calc(0.55s + var(--i) * 0.09s);
}

@keyframes word {
  from {
    transform: translateY(105%);
  }
}

.intro__tag {
  font-size: clamp(18px, 2vw, 24px);
  color: var(--fg-3);
  animation: tag 0.9s var(--ease-out) 1s both;
}

@keyframes tag {
  from {
    opacity: 0;
    filter: blur(6px);
    transform: translateY(6px);
  }
}

/* El telón sube y deja ver la app que ya se está formando. */
.intro-leave-active {
  transition: clip-path 0.9s cubic-bezier(0.76, 0, 0.24, 1);
}

.intro-leave-active > * {
  transition: transform 0.9s cubic-bezier(0.76, 0, 0.24, 1), opacity 0.5s;
}

.intro {
  clip-path: inset(0 0 0 0);
}

.intro-leave-to {
  clip-path: inset(0 0 100% 0);
}

.intro-leave-to > * {
  transform: translateY(-40px);
  opacity: 0;
}
</style>

<template>
  <!--
    La tarjeta de usuario abre hacia arriba un menú con lo personal:
    perfil, preferencias de movimiento, atajos y salir.
  -->
  <v-menu
    v-model="open"
    :close-on-content-click="false"
    content-class="me-menu-wrap"
    location="top start"
    :offset="[10, 0]"
    transition="me-menu"
  >
    <template #activator="{ props: act }">
      <button class="me" :class="{ 'is-rail': rail, 'is-open': open }" type="button" v-bind="act">
        <span class="me__avatar">
          {{ sesion.iniciales.value }}
          <i class="me__presence" />
        </span>

        <span class="me__text fade">
          <span class="me__name">{{ sesion.usuario.value?.nombre }}</span>
          <span class="me__role">{{ sesion.rolLabel.value }}</span>
        </span>

        <v-icon class="me__chev fade" icon="mdi-unfold-more-horizontal" size="16" />
      </button>
    </template>

    <div class="me-menu">
      <header class="me-menu__head">
        <span class="me__avatar me__avatar--lg">{{ sesion.iniciales.value }}</span>

        <div>
          <div class="me-menu__name">{{ sesion.usuario.value?.nombre }}</div>
          <div class="me-menu__mail font-mono">{{ sesion.usuario.value?.email }}</div>
        </div>
      </header>

      <div class="me-menu__shift">
        <span class="eyebrow">{{ sesion.rolLabel.value }} · en esta sesión</span>
        <span class="me-menu__shift-val font-mono tabular">{{ turno }}</span>
      </div>

      <p v-if="sesion.avisoRoles.value" class="me-menu__roles">{{ sesion.avisoRoles.value }}</p>

      <nav class="me-menu__list">
        <router-link class="me-menu__item" to="/perfil" @click="open = false">
          <v-icon icon="mdi-account-circle-outline" size="17" />
          <span>Mi perfil</span>
        </router-link>

        <button class="me-menu__item" type="button" @click="atajos">
          <v-icon icon="mdi-keyboard-outline" size="17" />
          <span>Atajos de teclado</span>
          <kbd>?</kbd>
        </button>

        <button class="me-menu__item" type="button" @click="toggle(); open = false">
          <v-icon :icon="collapsed ? 'mdi-dock-left' : 'mdi-page-layout-sidebar-left'" size="17" />
          <span>{{ collapsed ? 'Expandir barra' : 'Colapsar barra' }}</span>
          <kbd>[</kbd>
        </button>

        <label class="me-menu__item me-menu__item--switch">
          <v-icon icon="mdi-white-balance-sunny" size="17" />
          <span>Tema claro</span>

          <span class="toggle" :class="{ 'is-on': esClaro }">
            <input :checked="esClaro" class="sr-only" type="checkbox" @change="alternarTema">
            <i />
          </span>
        </label>

        <label class="me-menu__item me-menu__item--switch">
          <v-icon icon="mdi-motion-outline" size="17" />
          <span>Reducir movimiento</span>

          <span class="toggle" :class="{ 'is-on': reduceMotion }">
            <input v-model="reduceMotion" class="sr-only" type="checkbox">
            <i />
          </span>
        </label>
      </nav>

      <button class="me-menu__item me-menu__item--out" :disabled="saliendo" type="button" @click="salir">
        <v-icon icon="mdi-logout-variant" size="17" />
        <span>{{ saliendo ? 'Cerrando sesión…' : 'Cerrar sesión' }}</span>
      </button>
    </div>
  </v-menu>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
  import { useRouter } from 'vue-router'
  import { useSesion } from '@/composables/useSesion'
  import { useSidebar } from '@/composables/useSidebar'
  import { useTema } from '@/composables/useTema'
  import Swal from '@/lib/swal'

  defineProps<{ rail: boolean }>()

  const { collapsed, reduceMotion, shortcutsOpen, toggle } = useSidebar()
  const { esClaro, alternar: alternarTema } = useTema()
  const open = ref(false)

  const sesion = useSesion()
  const router = useRouter()
  const saliendo = ref(false)

  /* Tiempo desde que se abrió la app en esta pestaña. */
  const inicio = Date.now()
  const ahora = ref(Date.now())
  let timer: number | undefined
  onMounted(() => (timer = window.setInterval(() => (ahora.value = Date.now()), 1000)))
  onBeforeUnmount(() => clearInterval(timer))

  const turno = computed(() => {
    const s = Math.floor((ahora.value - inicio) / 1000)
    const h = Math.floor(s / 3600)
    const m = Math.floor((s % 3600) / 60)
    return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`
  })

  function atajos () {
    open.value = false
    shortcutsOpen.value = true
  }

  async function salir () {
    saliendo.value = true
    try {
      await sesion.salir()
    } catch {
      // Si el servidor no contestó, la sesión local ya se descartó; se avisa.
      Swal.fire({ toast: true, icon: 'warning', title: 'Saliste en este navegador, pero el servidor no confirmó el cierre.' })
    } finally {
      saliendo.value = false
      open.value = false
      router.replace('/login')
    }
  }
</script>

<style>
.me-menu-wrap {
  border: 0 !important;
  background: transparent !important;
  box-shadow: none !important;
}

.me-menu-enter-active {
  transition:
    opacity 0.28s var(--ease-out),
    transform 0.5s cubic-bezier(0.32, 1.06, 0.5, 1),
    filter 0.28s var(--ease-out);
}

.me-menu-leave-active {
  transition: opacity 0.16s ease, transform 0.2s ease, filter 0.16s ease;
}

.me-menu-enter-from,
.me-menu-leave-to {
  opacity: 0;
  transform: translateY(8px) scale(0.98);
  filter: blur(5px);
}
</style>

<style scoped>
/* ── Activador ── */
.me {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 8px;
  border-radius: var(--radius);
  text-align: left;
  transition: background-color 0.25s;
}

.me:hover,
.me.is-open {
  background: rgba(var(--tint), 0.04);
}

/* Riel: el avatar ya cae en el centro de los 76 px; se van el nombre y la
   flecha, y el fondo del hover se cierra a 48 px. */
.me {
  clip-path: inset(0 0 0 0 round 4px);
  transition:
    background-color 0.25s,
    clip-path var(--dur-native) var(--ease-native);
}

.me.is-rail {
  clip-path: inset(0 calc(100% - 48px) 0 0 round 4px);
}

.fade {
  white-space: nowrap;
  transition: opacity 0.32s var(--ease-out) 0.14s, transform 0.5s var(--ease-native) 0.1s;
}

.me.is-rail .fade {
  opacity: 0;
  transform: translateX(-6px);
  transition: opacity 0.14s ease 0s, transform 0.3s var(--ease-out) 0s;
}

.me__avatar {
  position: relative;
  width: 32px;
  height: 32px;
  flex: none;
  border-radius: var(--radius);
  display: grid;
  place-items: center;
  font: 650 11.5px / 1 var(--font-display);
  color: var(--fg-1);
  background: var(--avatar-bg);
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

.me__avatar--lg {
  width: 40px;
  height: 40px;
  font-size: 13px;
}

.me__presence {
  position: absolute;
  right: -2px;
  bottom: -2px;
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: var(--ok);
  box-shadow: 0 0 0 2px var(--bg-2);
}

.me__text {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.me__name {
  font-size: 13px;
  font-weight: 600;
  color: var(--fg-1);
  line-height: 1.25;
}

.me__role {
  font-size: 11.5px;
  color: var(--fg-3);
}

.me__chev {
  color: var(--fg-4);
  transition: color 0.2s;
}

.me:hover .me__chev {
  color: var(--fg-2);
}

/* ── Menú ── */
.me-menu {
  width: 260px;
  padding: 6px;
  border-radius: var(--radius);
  background: rgba(var(--glass), 0.97);
  backdrop-filter: blur(20px) saturate(1.4);
  border: 1px solid var(--line-strong);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.05),
    0 30px 60px -20px rgba(var(--shade), calc(0.9 * var(--shade-k)));
}

.me-menu__head {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 10px 12px;
}

.me-menu__name {
  font-family: var(--font-display);
  font-size: 15px;
  font-weight: 600;
  letter-spacing: -0.02em;
  color: var(--fg-1);
}

.me-menu__mail {
  font-size: 11px;
  color: var(--fg-3);
}

.me-menu__roles {
  margin: 8px 12px;
  font-size: 13px;
  line-height: 1.45;
  color: var(--fg-2);
}

.me-menu__shift {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 0 4px 6px;
  padding: 9px 8px;
  border-radius: 3px;
  background: rgba(var(--tint), 0.03);
  box-shadow: inset 0 0 0 1px var(--line);
}

.me-menu__shift-val {
  font-size: 12px;
  color: var(--fg-1);
}

.me-menu__list {
  padding: 4px 0;
  border-top: 1px solid var(--line);
  border-bottom: 1px solid var(--line);
}

.me-menu__item {
  display: flex;
  align-items: center;
  gap: 11px;
  width: 100%;
  height: 36px;
  padding: 0 10px;
  border-radius: 3px;
  font-size: 13px;
  color: var(--fg-2);
  text-decoration: none;
  cursor: pointer;
  transition: background-color 0.18s, color 0.18s;
}

.me-menu__item:hover {
  background: rgba(var(--tint), 0.05);
  color: var(--fg-1);
}

.me-menu__item .v-icon {
  color: var(--fg-3);
}

.me-menu__item span:not(.toggle) {
  flex: 1;
  text-align: left;
}

.me-menu__item--out {
  margin-top: 4px;
}

.me-menu__item--out:hover {
  color: var(--crit);
  background: var(--crit-soft);
}

.me-menu__item--out:hover .v-icon {
  color: var(--crit);
}

kbd {
  min-width: 18px;
  text-align: center;
  font: 500 10px / 1 var(--font-mono);
  color: var(--fg-3);
  padding: 3px 5px;
  border-radius: 3px;
  background: rgba(var(--tint), 0.04);
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

/* Interruptor propio: el pulgar viaja con resorte. */
.toggle {
  position: relative;
  width: 30px;
  height: 18px;
  flex: none;
  border-radius: var(--radius);
  background: rgba(var(--tint), 0.08);
  box-shadow: inset 0 0 0 1px var(--line-strong);
  transition: background-color 0.3s;
}

.toggle i {
  position: absolute;
  top: 3px;
  left: 3px;
  width: 12px;
  height: 12px;
  border-radius: 2px;
  background: var(--fg-2);
  transition: transform 0.45s cubic-bezier(0.34, 1.3, 0.64, 1), background-color 0.3s;
}

.toggle.is-on {
  background: var(--accent);
  box-shadow: none;
}

.toggle.is-on i {
  transform: translateX(12px);
  background: var(--on-accent);
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
}
</style>

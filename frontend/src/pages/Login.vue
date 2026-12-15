<template>
  <!--
    Acceso. Una sola pieza, sin datos inventados: la única "vida" en pantalla
    es el estado real del servidor (GET /readyz).
  -->
  <main class="login">
    <svg
      aria-hidden="true"
      class="login__trace"
      fill="none"
      preserveAspectRatio="none"
      viewBox="0 0 1200 200"
    >
      <path
        class="login__line"
        d="M0 120 H470 L500 120 L522 60 L556 168 L584 92 L600 120 H1200"
        pathLength="1"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>

    <section class="login__card">
      <header class="login__brand">
        <PulseMark :size="40" />

        <div>
          <div class="login__name">Monitor de Red</div>
          <div class="login__tag font-serif">la red, en vivo.</div>
        </div>
      </header>

      <div class="eyebrow">Acceso</div>
      <h1 class="login__title">{{ seleccion ? 'Elige tu rol' : 'Entra a tu red.' }}</h1>

      <Transition name="msg">
        <p v-if="aviso" class="login__notice" :class="`is-${aviso.tono}`" role="status">
          <v-icon :icon="aviso.icono" size="16" />
          <span>{{ aviso.texto }}</span>
        </p>
      </Transition>

      <div v-if="seleccion" :aria-busy="enviando" class="login__form">
        <button
          v-for="rol in seleccion.roles"
          :key="rol"
          ref="opciones"
          class="login__rol"
          :disabled="enviando"
          type="button"
          @click="elegir(rol)"
        >
          <span>
            <strong>{{ detalles[rol].nombre }}</strong>
            {{ detalles[rol].descripcion }}
          </span>

          <v-icon icon="mdi-chevron-right" size="20" />
        </button>

        <v-btn :disabled="enviando" prepend-icon="mdi-arrow-left" variant="text" @click="volver()">
          Usar otra cuenta
        </v-btn>
      </div>

      <form v-else class="login__form" novalidate @submit.prevent="enviar">
        <label class="field">
          <span class="field__label">Correo</span>

          <input
            ref="emailRef"
            v-model="email"
            autocomplete="username"
            :class="{ 'is-bad': tocado && !emailValido }"
            :disabled="enviando"
            inputmode="email"
            name="email"
            placeholder="tu@empresa.mx"
            required
            type="email"
          >
        </label>

        <label class="field">
          <span class="field__label">Contraseña</span>

          <span class="field__wrap">
            <input
              v-model="password"
              autocomplete="current-password"
              :class="{ 'is-bad': tocado && !password }"
              :disabled="enviando"
              name="password"
              required
              :type="ver ? 'text' : 'password'"
            >

            <button
              :aria-label="ver ? 'Ocultar contraseña' : 'Mostrar contraseña'"
              class="field__eye"
              type="button"
              @click="ver = !ver"
            >
              <v-icon :icon="ver ? 'mdi-eye-off-outline' : 'mdi-eye-outline'" size="18" />
            </button>
          </span>
        </label>

        <v-btn
          block
          class="login__submit"
          color="primary"
          :disabled="enviando"
          :loading="enviando"
          size="large"
          type="submit"
        >
          Entrar
        </v-btn>
      </form>

      <footer class="login__foot">
        <span class="srv" :class="`is-${servidor}`">
          <i />{{ servidorTexto }}
        </span>

        <span class="text-faint">La sesión dura hasta que salgas o venza.</span>
      </footer>
    </section>
  </main>
</template>

<script lang="ts" setup>
  import type { Rol, SeleccionRol } from '@/api/auth'
  import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { ApiError, backendListo, mensajePorTipo, type TipoError } from '@/api/client'
  import PulseMark from '@/components/PulseMark.vue'
  import { useSesion } from '@/composables/useSesion'

  const route = useRoute()
  const router = useRouter()
  const sesion = useSesion()

  const detalles = {
    admin: { nombre: 'Administrador', descripcion: 'Todo, incluidos usuarios y configuración.' },
    operador: { nombre: 'Operador', descripcion: 'Atiende alertas y tickets.' },
    lector: { nombre: 'Lector', descripcion: 'Consulta y gestiona sus propios avisos.' },
  }
  const seleccion = ref<SeleccionRol | null>(null)
  const opciones = ref<HTMLButtonElement[]>([])
  const vencimiento = 'La selección venció o ya no es válida. Vuelve a iniciar sesión.'
  let plazo: number | undefined

  const email = ref('')
  const password = ref('')
  const ver = ref(false)
  const tocado = ref(false)
  const enviando = ref(false)
  const error = ref<string | null>(null)
  const emailRef = ref<HTMLInputElement>()

  const emailValido = computed(() => /^[^\s@]+@[^\s@][^\s.@]*\.[^\s@]+$/.test(email.value.trim()))

  /* Estado real del servidor */
  const servidor = ref<'comprobando' | 'listo' | 'caido'>('comprobando')
  const servidorTexto = computed(() => ({
    comprobando: 'Comprobando servidor…',
    listo: 'Servidor disponible',
    caido: 'Servidor no disponible',
  })[servidor.value])

  async function comprobar () {
    servidor.value = (await backendListo()) ? 'listo' : 'caido'
    // Si llegamos aquí porque el servidor estaba caído, quizá la sesión sigue
    // vigente: al volver el servidor se revisa y se regresa sin pedir datos.
    if (servidor.value === 'listo' && sesion.estado.value === 'sin-servidor' && await sesion.cargar(true) === 'autenticado') router.replace(destino())
  }

  const aviso = computed(() => {
    if (error.value) return { tono: 'crit', icono: 'mdi-alert-circle-outline', texto: error.value }
    if (sesion.motivoSalida.value) return { tono: 'warn', icono: 'mdi-clock-alert-outline', texto: sesion.motivoSalida.value }
    if (servidor.value === 'caido') return { tono: 'warn', icono: 'mdi-server-off', texto: 'No pudimos contactar al servidor. Puedes intentar de todos modos.' }
    return null
  })

  /** Solo se regresa a rutas internas de la app. */
  function destino () {
    const r = route.query.redirect
    return typeof r === 'string' && r.startsWith('/') && !r.startsWith('//') && r !== '/login' ? r : '/dashboard'
  }

  function volver (mensaje?: string) {
    clearTimeout(plazo)
    seleccion.value = null
    error.value = mensaje ?? null
    if (!mensaje) email.value = ''
    nextTick(() => emailRef.value?.focus())
  }

  async function elegir (rol: Rol) {
    if (!seleccion.value || enviando.value) return
    enviando.value = true
    clearTimeout(plazo)
    try {
      await sesion.elegirRol(seleccion.value.tokenSeleccion, rol)
      seleccion.value = null
      await router.replace(destino())
    } catch (error_: unknown) {
      if (error_ instanceof ApiError && error_.tipo === 'sin-sesion') {
        volver(vencimiento)
      } else if (error_ instanceof ApiError && error_.tipo === 'prohibido') {
        volver('Ese rol ya no está disponible. Vuelve a iniciar sesión.')
      } else {
        volver('No se pudo confirmar el rol. Vuelve a iniciar sesión.')
      }
    } finally {
      enviando.value = false
    }
  }

  async function enviar () {
    if (enviando.value || seleccion.value) return
    tocado.value = true
    error.value = null
    if (!emailValido.value || !password.value) {
      error.value = 'Escribe tu correo y tu contraseña.'
      return
    }
    enviando.value = true
    try {
      const solicitud = sesion.entrar(email.value, password.value)
      password.value = ''
      ver.value = false
      tocado.value = false
      seleccion.value = await solicitud
      if (seleccion.value) {
        plazo = window.setTimeout(() => volver(vencimiento), 120_000)
        nextTick(() => opciones.value[0]?.focus())
        return
      }
      await router.replace(destino())
    } catch (error_: unknown) {
      if (error_ instanceof ApiError) {
        error.value = mensajesLogin[error_.tipo] ?? mensajePorTipo[error_.tipo]
        if (error_.tipo === 'red' || error_.tipo === 'no-disponible') {
          comprobar()
        }
      } else {
        error.value = mensajePorTipo.desconocido
      }
    } finally {
      enviando.value = false
    }
  }

  /** Mensajes propios del login; el resto usa los genéricos del cliente. */
  const mensajesLogin: Partial<Record<TipoError, string>> = {
    'sin-sesion': 'Correo o contraseña incorrectos, o la cuenta está inactiva.',
    'limite': 'Demasiados intentos. Espera un minuto antes de volver a probar.',
    'prohibido': 'El servidor rechazó el origen de la petición. Revisa CORS_ALLOW_ORIGINS.',
    'red': 'No pudimos contactar al servidor. Intenta en un momento.',
    'no-disponible': 'No pudimos contactar al servidor. Intenta en un momento.',
  }

  let timer: number | undefined
  onMounted(() => {
    comprobar()
    // Mientras el servidor esté caído, se vuelve a comprobar cada 10 s.
    timer = window.setInterval(() => {
      if (servidor.value !== 'listo') comprobar()
    }, 10_000)
    nextTick(() => emailRef.value?.focus())
  })
  onBeforeUnmount(() => {
    clearInterval(timer)
    clearTimeout(plazo)
    seleccion.value = null
  })
</script>

<style scoped>
.login {
  position: relative;
  display: grid;
  place-items: center;
  min-height: 100svh;
  padding: 24px max(16px, env(safe-area-inset-left, 0px)) calc(24px + env(safe-area-inset-bottom, 0px));
  overflow: hidden;
  background:
    radial-gradient(900px 500px at 50% -10%, rgba(255, 77, 46, 0.06), transparent 70%),
    var(--bg);
}

.login__trace {
  position: absolute;
  left: 0;
  top: 50%;
  width: 100%;
  height: 200px;
  transform: translateY(-50%);
  opacity: 0.35;
  pointer-events: none;
}

.login__line {
  stroke: var(--accent);
  stroke-width: 1.25;
  stroke-dasharray: 1;
  stroke-dashoffset: 1;
  animation: trace 1.6s cubic-bezier(0.65, 0, 0.35, 1) 0.1s forwards;
}

@keyframes trace {
  to { stroke-dashoffset: 0; }
}

.login__card {
  position: relative;
  width: min(420px, 100%);
  padding: 32px 30px 22px;
  border-radius: var(--radius);
  border: 1px solid var(--line-strong);
  background:
    radial-gradient(120% 60% at 50% 0%, rgba(255, 77, 46, 0.05), transparent 60%),
    var(--raised);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.05),
    0 40px 80px -30px rgba(var(--shade), calc(0.9 * var(--shade-k)));
  animation: rise 0.8s var(--ease-out) 0.2s both;
}

.login__brand {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 30px;
}

.login__name {
  font-family: var(--font-display);
  font-weight: 650;
  font-size: 16px;
  letter-spacing: -0.03em;
  color: var(--fg-1);
}

.login__tag {
  font-size: 15px;
  color: var(--fg-3);
}

.login__title {
  font-family: var(--font-display);
  font-size: clamp(32px, 8vw, 40px);
  font-weight: 600;
  letter-spacing: -0.05em;
  line-height: 1;
  color: var(--fg-1);
  margin: 12px 0 20px;
}

.login__notice {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  margin: 0 0 16px;
  padding: 10px 12px;
  border-radius: var(--radius);
  font-size: 13px;
  line-height: 1.4;
}

.login__notice.is-crit {
  color: var(--note-crit-fg);
  background: var(--crit-soft);
  box-shadow: inset 0 0 0 1px rgba(255, 93, 115, 0.25);
}

.login__notice.is-warn {
  color: var(--note-warn-fg);
  background: var(--warn-soft);
  box-shadow: inset 0 0 0 1px rgba(230, 162, 60, 0.25);
}

.login__notice .v-icon {
  margin-top: 1px;
}

.msg-enter-active,
.msg-leave-active {
  transition: opacity 0.25s, transform 0.35s var(--ease-out), filter 0.25s;
}

.msg-enter-from,
.msg-leave-to {
  opacity: 0;
  transform: translateY(-4px);
  filter: blur(3px);
}

.login__form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.login__rol {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 14px;
  text-align: left;
  font-size: 14px;
  color: var(--fg-2);
  background: var(--bg-2);
  border: 1px solid var(--line-strong);
  border-radius: var(--radius);
}

.login__rol strong {
  display: block;
  color: var(--fg-1);
  font-size: 16px;
}

.login__rol:hover,
.login__rol:focus-visible {
  border-color: var(--accent);
}

.login__rol:disabled {
  opacity: 0.65;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.field__label {
  font: 500 10.5px / 1 var(--font-mono);
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--fg-3);
}

.field__wrap {
  position: relative;
  display: block;
}

.field input {
  width: 100%;
  height: 46px;
  padding: 0 14px;
  border-radius: var(--radius);
  border: 0;
  outline: none;
  font: 450 16px var(--font-body);
  color: var(--fg-1);
  background: var(--bg-2);
  box-shadow: inset 0 0 0 1px var(--line-strong);
  transition: box-shadow 0.25s var(--ease-out), background-color 0.25s;
}

.field__wrap input {
  padding-right: 46px;
}

.field input::placeholder {
  color: var(--fg-4);
}

.field input:focus {
  background: var(--field-focus);
  box-shadow:
    inset 0 0 0 1px rgba(255, 77, 46, 0.6),
    0 0 0 4px rgba(255, 77, 46, 0.1);
}

.field input.is-bad {
  box-shadow: inset 0 0 0 1px rgba(255, 93, 115, 0.6);
}

.field__eye {
  position: absolute;
  top: 3px;
  right: 3px;
  width: 40px;
  height: 40px;
  display: grid;
  place-items: center;
  border-radius: 3px;
  color: var(--fg-3);
  transition: color 0.2s, background-color 0.2s;
}

.field__eye:hover {
  color: var(--fg-1);
  background: rgba(var(--tint), 0.04);
}

.login__submit {
  margin-top: 8px;
  height: 48px !important;
}

.login__foot {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 22px;
  padding-top: 16px;
  border-top: 1px solid var(--line);
  font-size: 12px;
}

.srv {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--fg-2);
}

.srv i {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--fg-4);
}

.srv.is-listo i { background: var(--ok); box-shadow: 0 0 0 3px rgba(61, 207, 142, 0.15); }
.srv.is-caido { color: var(--warn); }
.srv.is-caido i { background: var(--warn); }

@media (max-width: 480px) {
  .login__card {
    padding: 26px 20px 18px;
  }
}
</style>

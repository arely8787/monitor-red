<template>
  <AppFrame>
    <div class="page-head">
      <div>
        <div class="page-eyebrow eyebrow">Cuenta</div>
        <h1 class="page-title">Mi perfil</h1>
        <p class="page-sub font-serif">Quién eres para la red.</p>
      </div>
    </div>

    <v-card v-if="yo" class="pa-6 profile">
      <div class="profile__head">
        <span class="profile__avatar font-display">{{ sesion.iniciales.value }}</span>

        <div class="profile__who">
          <div class="profile__name">{{ yo.nombre }}</div>
          <div class="profile__mail font-mono">{{ yo.email }}</div>
        </div>
      </div>

      <dl class="facts">
        <div>
          <dt class="eyebrow">Rol activo</dt>

          <dd>
            <span class="pill pill--plain" :class="yo.rol === 'admin' ? 'pill--info' : 'pill--mute'">{{ sesion.rolLabel.value }}</span>
          </dd>
        </div>

        <div>
          <dt class="eyebrow">Cuenta</dt>
          <dd><span class="pill" :class="yo.activo ? 'pill--ok' : 'pill--mute'">{{ yo.activo ? 'Activa' : 'Inactiva' }}</span></dd>
        </div>

        <div v-if="yo.createdAt">
          <dt class="eyebrow">Miembro desde</dt>
          <dd class="font-mono">{{ fechaLarga(yo.createdAt) }}</dd>
        </div>

        <div class="facts__full">
          <dt class="eyebrow">Qué puedes hacer</dt>

          <dd>{{ permisos[yo.rol] }}</dd>
          <dd v-if="sesion.avisoRoles.value" class="mt-2">{{ sesion.avisoRoles.value }}</dd>
        </div>
      </dl>

      <section class="wa">
        <div class="eyebrow">WhatsApp</div>

        <v-form ref="formRef" @submit.prevent="guardarWhatsApp">
          <v-text-field
            v-model="telefono"
            autocomplete="tel"
            :hint="AYUDA_TELEFONO"
            inputmode="tel"
            label="Número de WhatsApp"
            persistent-hint
            prepend-inner-icon="mdi-whatsapp"
            :rules="[reglaTelefono]"
            type="tel"
          />

          <v-switch
            v-model="avisos"
            color="success"
            :disabled="!telefonoValido"
            hide-details
            label="Recibir alertas por WhatsApp"
          />

          <p class="note is-muted">
            <v-icon icon="mdi-information-outline" size="15" />
            {{ avisos
              ? 'Recibirás alertas del sistema por WhatsApp en este número.'
              : (telefonoValido ? 'No recibirás alertas por WhatsApp. Puedes activarlas cuando quieras.' : 'Registra tu número para poder recibir alertas por WhatsApp.') }}
          </p>

          <p v-if="errorWhatsApp" class="note is-crit">
            <v-icon icon="mdi-alert-circle-outline" size="15" />{{ errorWhatsApp }}
          </p>

          <div class="wa__actions">
            <span aria-live="polite" class="wa__status" :class="{ 'is-pending': hayCambios }">
              {{ hayCambios ? 'Tienes cambios sin guardar' : 'Sin cambios por guardar' }}
            </span>

            <v-btn
              class="btn-guardar"
              color="primary"
              :disabled="!hayCambios"
              :loading="guardandoWhatsApp"
              type="submit"
            >Guardar</v-btn>
          </div>
        </v-form>

        <div class="wa__test">
          <div>
            <div class="wa__test-title">Mensaje de prueba</div>
            <p class="wa__test-hint">{{ yo.telefonoWhatsapp ? `Se envía a tu número guardado: ${telefonoLegible(yo.telefonoWhatsapp)}.` : 'Primero guarda tu número de WhatsApp.' }}</p>
          </div>

          <v-btn
            class="btn-ghost"
            :disabled="!yo.telefonoWhatsapp || hayCambios"
            :loading="probando"
            prepend-icon="mdi-send-outline"
            @click="enviarPrueba"
          >
            Enviar mensaje de prueba
          </v-btn>
        </div>

        <p v-if="prueba" aria-live="polite" class="note" :class="prueba.tono">
          <v-icon :icon="prueba.icono" size="15" />

          <span>
            {{ prueba.texto }}
            <router-link v-if="prueba.id" class="wa__link" :to="`/historial-whatsapp?ver=${prueba.id}`">Ver en el historial</router-link>
          </span>
        </p>
      </section>

      <p class="note is-muted">
        <v-icon icon="mdi-information-outline" size="15" />
        {{ yo.rol === 'admin'
          ? 'Tu nombre, correo y contraseña se cambian desde Administración › Usuarios.'
          : 'Para cambiar tu nombre, correo o contraseña, pídeselo a un administrador.' }}
      </p>

      <div class="profile__actions">
        <v-btn v-if="yo.rol === 'admin'" class="btn-ghost" prepend-icon="mdi-account-cog-outline" to="/administracion">Ir a Administración</v-btn>
        <v-spacer />
        <v-btn class="btn-ghost" :loading="saliendo" prepend-icon="mdi-logout-variant" @click="salir">Cerrar sesión</v-btn>
      </div>
    </v-card>
  </AppFrame>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
  import { useRouter } from 'vue-router'
  import { authApi, type CambiosPerfil } from '@/api/auth'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { type DetalleWhatsapp, historialWhatsappApi } from '@/api/historialWhatsapp'
  import AppFrame from '@/components/AppFrame.vue'
  import { useSesion } from '@/composables/useSesion'
  import Swal from '@/lib/swal'
  import { AYUDA_TELEFONO, normalizarTelefono, reglaTelefono, telefonoLegible } from '@/lib/telefono'

  /* Datos reales de /api/auth/me (los guarda useSesion). */
  const permisos = {
    admin: 'Administrar equipos, usuarios y configuración, resolver alertas y gestionar tickets.',
    operador: 'Probar la conectividad de equipos, resolver alertas, gestionar tickets y atender todos los avisos.',
    lector: 'Consultar equipos, alertas, tickets y reportes y gestionar tus propios avisos.',
  }
  const sesion = useSesion()
  const router = useRouter()
  const yo = computed(() => sesion.usuario.value)
  const saliendo = ref(false)

  /** "3 de diciembre de 2026" en hora local. */
  const fechaLarga = (iso: string) => new Date(iso).toLocaleDateString('es-MX', { day: 'numeric', month: 'long', year: 'numeric' })

  // Al entrar se confirma con el servidor por si cambió algo desde otra sesión.
  onMounted(() => sesion.cargar(true))

  /* ───── WhatsApp (PATCH /api/auth/me) ───── */
  const formRef = ref<{ validate: () => Promise<{ valid: boolean }> }>()
  const telefono = ref('')
  const avisos = ref(false)
  const guardandoWhatsApp = ref(false)
  const errorWhatsApp = ref<string | null>(null)

  // Copia del servidor al formulario cuando llega o cambia el perfil.
  watch(() => [yo.value?.telefonoWhatsapp, yo.value?.whatsappActivo] as const, ([t, activo]) => {
    telefono.value = telefonoLegible(t)
    avisos.value = !!activo
  }, { immediate: true })

  const telefonoNormalizado = computed(() => {
    const t = normalizarTelefono(telefono.value)
    return t.ok ? t.valor : null
  })
  const telefonoValido = computed(() => telefonoNormalizado.value !== null)
  // Sin número válido no se pueden activar avisos.
  watch(telefonoValido, valido => {
    if (!valido) avisos.value = false
  })

  const cambiosWhatsApp = computed<CambiosPerfil>(() => {
    const c: CambiosPerfil = {}
    if (telefonoNormalizado.value && telefonoNormalizado.value !== yo.value?.telefonoWhatsapp) {
      c.telefonoWhatsapp = telefonoNormalizado.value
    }
    if (avisos.value !== yo.value?.whatsappActivo) {
      c.whatsappActivo = avisos.value
    }
    return c
  })
  const hayCambios = computed(() => Object.keys(cambiosWhatsApp.value).length > 0)

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  async function guardarWhatsApp () {
    errorWhatsApp.value = null
    const { valid } = (await formRef.value?.validate()) ?? { valid: false }
    if (!valid || !hayCambios.value) return
    guardandoWhatsApp.value = true
    const cambios = cambiosWhatsApp.value
    try {
      sesion.actualizar(await authApi.actualizarPerfil(cambios))
      const titulo = cambios.telefonoWhatsapp === undefined
        ? (cambios.whatsappActivo ? 'Alertas por WhatsApp activadas' : 'Alertas por WhatsApp desactivadas')
        : 'Número de WhatsApp guardado'
      Swal.fire({ toast: true, icon: 'success', title: titulo })
    } catch (error) {
      errorWhatsApp.value = textoError(error)
    } finally {
      guardandoWhatsApp.value = false
    }
  }

  /* ───── Mensaje de prueba ─────
     El servidor lo deja en la cola y lo envía en segundos: aquí se consulta
     hasta saber cómo le fue. */
  const probando = ref(false)
  const prueba = ref<{ texto: string, tono: string, icono: string, id?: number } | null>(null)
  const ctrlPrueba = new AbortController()
  onBeforeUnmount(() => ctrlPrueba.abort())

  function resultadoPrueba (d: DetalleWhatsapp) {
    if (d.estadoEnvio === 'enviado') return { texto: 'Mensaje enviado. Revisa tu WhatsApp.', tono: 'is-ok', icono: 'mdi-check-circle-outline', id: d.id }
    if (d.estadoEnvio === 'fallido') return { texto: `No se envió. ${d.ultimoError ?? ''}`, tono: 'is-crit', icono: 'mdi-alert-circle-outline', id: d.id }
    if (d.ultimoError) return { texto: `El primer intento falló; se reintentará solo. ${d.ultimoError}`, tono: 'is-warn', icono: 'mdi-alert-outline', id: d.id }
    return null
  }

  async function enviarPrueba () {
    probando.value = true
    prueba.value = null
    try {
      let d = await historialWhatsappApi.prueba()
      const limite = Date.now() + 20_000
      while (!resultadoPrueba(d) && Date.now() < limite) {
        await new Promise(resolve => setTimeout(resolve, 1500))
        if (ctrlPrueba.signal.aborted) return
        d = await historialWhatsappApi.obtener(d.id, ctrlPrueba.signal)
      }
      prueba.value = resultadoPrueba(d) ?? { texto: 'El mensaje sigue en la cola.', tono: 'is-warn', icono: 'mdi-clock-outline', id: d.id }
    } catch (error) {
      if (ctrlPrueba.signal.aborted) return
      const texto = textoError(error)
      prueba.value = { texto: `${texto.charAt(0).toUpperCase()}${texto.slice(1)}.`.replace(/\.\.$/, '.'), tono: 'is-crit', icono: 'mdi-alert-circle-outline' }
    } finally {
      probando.value = false
    }
  }

  async function salir () {
    saliendo.value = true
    try {
      await sesion.salir()
    } finally {
      saliendo.value = false
      router.replace('/login')
    }
  }
</script>

<style scoped>
.profile {
  max-width: 620px;
}

.profile__head {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 22px;
}

.profile__avatar {
  display: grid;
  place-items: center;
  width: 56px;
  height: 56px;
  flex: none;
  border-radius: var(--radius);
  font-size: 18px;
  font-weight: 650;
  color: var(--fg-1);
  background: var(--avatar-bg);
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

.profile__who {
  min-width: 0;
}

.profile__name {
  font: 600 22px / 1.2 var(--font-display);
  letter-spacing: -0.03em;
  color: var(--fg-1);
}

.profile__mail {
  overflow: hidden;
  font-size: 13px;
  color: var(--fg-3);
  text-overflow: ellipsis;
}

.facts {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px 20px;
  margin: 0 0 18px;
}

.facts__full {
  grid-column: 1 / -1;
}

.facts dt {
  margin-bottom: 6px;
}

.facts dd {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.5;
  color: var(--fg-2);
}

.wa {
  margin: 4px 0 18px;
  padding-top: 18px;
  border-top: 1px solid var(--line);
}

.wa .eyebrow {
  margin-bottom: 12px;
}

.wa__actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 12px;
}

.wa__status {
  font-size: 12px;
  color: var(--fg-3);
}

.wa__status.is-pending {
  color: var(--fg-2);
}

.wa .note {
  margin-top: 12px;
}

.wa__test {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px 16px;
  margin-top: 18px;
  padding-top: 16px;
  border-top: 1px dashed var(--line);
}

.wa__test-title {
  font-weight: 600;
  font-size: 13.5px;
  color: var(--fg-1);
}

.wa__test-hint {
  margin: 3px 0 0;
  font-size: 12.5px;
  color: var(--fg-3);
}

.wa__link {
  color: inherit;
  font-weight: 600;
}

.note.is-muted {
  color: var(--fg-3);
  background: rgba(var(--tint), 0.03);
}

.profile__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 20px;
}
</style>

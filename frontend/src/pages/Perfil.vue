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
          <dt class="eyebrow">Rol</dt>

          <dd>
            <span class="pill pill--plain" :class="yo.rol === 'admin' ? 'pill--info' : 'pill--mute'">{{ yo.rol === 'admin' ? 'Administrador' : 'Lector' }}</span>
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

          <dd>
            {{ yo.rol === 'admin'
              ? 'Ver todo y hacer cambios: equipos, alertas, tickets y usuarios.'
              : 'Ver equipos, alertas, tickets y reportes. Los cambios los hace un administrador.' }}
          </dd>
        </div>
      </dl>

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
  import { computed, onMounted, ref } from 'vue'
  import { useRouter } from 'vue-router'
  import AppFrame from '@/components/AppFrame.vue'
  import { useSesion } from '@/composables/useSesion'

  /* Datos reales de /api/auth/me (los guarda useSesion). */
  const sesion = useSesion()
  const router = useRouter()
  const yo = computed(() => sesion.usuario.value)
  const saliendo = ref(false)

  /** "3 de diciembre de 2026" en hora local. */
  const fechaLarga = (iso: string) => new Date(iso).toLocaleDateString('es-MX', { day: 'numeric', month: 'long', year: 'numeric' })

  // Al entrar se confirma con el servidor por si cambió algo desde otra sesión.
  onMounted(() => sesion.cargar(true))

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

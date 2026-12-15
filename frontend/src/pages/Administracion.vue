<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="page-head">
      <div>
        <div class="page-eyebrow eyebrow">
          08 · Sistema<template v-if="estadoCarga === 'listo'"> · {{ resumen }}</template>
        </div>

        <h1 class="page-title">Administración</h1>
        <p class="page-sub font-serif">Quién entra y qué puede tocar.</p>
      </div>

      <v-btn v-if="activeTab === 'Usuarios'" color="primary" density="comfortable" @click="abrirAlta">
        <v-icon icon="mdi-plus" size="16" start />
        Agregar usuario
      </v-btn>
    </div>

    <!-- Pestañas -->
    <TabBar v-model="activeTab" :tabs="['Usuarios', 'Bitácora', 'Configuración']" />

    <!-- ───────── Usuarios ───────── -->
    <div v-if="activeTab === 'Usuarios'">
      <div class="toolbar">
        <v-text-field
          v-model="busqueda"
          class="toolbar__search"
          clearable
          density="compact"
          hide-details
          placeholder="Buscar por nombre o correo…"
          prepend-inner-icon="mdi-magnify"
        />

        <SegmentedControl v-model="filtroRol" :options="opcionesRol" />
        <SegmentedControl v-model="filtroEstado" :options="opcionesEstado" />
      </div>

      <!-- Error: distinto de "no hay usuarios" -->
      <v-card v-if="estadoCarga === 'error'" class="state">
        <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
        <div class="state__title font-display">No pudimos cargar los usuarios.</div>
        <p class="state__text">{{ errorCarga }}</p>
        <v-btn class="btn-ghost" @click="cargar(true)">Reintentar</v-btn>
      </v-card>

      <v-card v-else>
        <v-data-table
          class="bg-transparent"
          :headers="headers"
          :items="filtrados"
          :items-per-page="25"
          :loading="estadoCarga === 'cargando'"
        >
          <template #loading>
            <div class="skeleton">
              <span v-for="i in 4" :key="i" class="skeleton__row" :style="{ '--i': i }" />
            </div>
          </template>

          <template #item.nombre="{ item }">
            <div class="who">
              <span class="who__avatar" :class="{ 'is-off': !item.activo }">{{ iniciales(item.nombre) }}</span>

              <span class="who__text">
                <span class="who__name">
                  {{ item.nombre }}
                  <span v-if="item.id === yo?.id" class="who__me">Tú</span>
                </span>

                <span class="who__mail font-mono">{{ item.email }}</span>
                <span v-if="item.createdAt" class="who__since">Miembro desde {{ new Date(item.createdAt).toLocaleDateString('es-MX', { day: 'numeric', month: 'short', year: 'numeric' }) }}</span>
              </span>
            </div>
          </template>

          <template #item.roles="{ item }">
            <div class="d-flex flex-wrap ga-1 py-2">
              <span
                v-for="rol in item.roles"
                :key="rol"
                class="pill pill--plain"
                :class="rol === 'admin' ? 'pill--info' : 'pill--mute'"
              >
                {{ detallesRol[rol].nombre }}
              </span>
            </div>
          </template>

          <template #item.activo="{ value }">
            <span class="pill" :class="value ? 'pill--ok' : 'pill--mute'">{{ value ? 'Activo' : 'Inactivo' }}</span>
          </template>

          <template #item.telefonoWhatsapp="{ item }">
            <span v-if="item.telefonoWhatsapp" class="wa">
              <span class="wa__num font-mono">{{ enmascararTelefono(item.telefonoWhatsapp) }}</span>
              <span class="wa__state" :class="{ 'is-on': item.whatsappActivo }">{{ item.whatsappActivo ? 'Recibe alertas' : 'Avisos apagados' }}</span>
            </span>

            <span v-else class="wa__none">Sin número</span>
          </template>

          <template #item.actions="{ item }">
            <div class="row-actions d-flex ga-1 justify-end">
              <v-btn
                aria-label="Editar usuario"
                icon="mdi-pencil-outline"
                size="x-small"
                variant="text"
                @click="abrirEdicion(item)"
              />

              <v-btn
                aria-label="Cambiar contraseña"
                icon="mdi-form-textbox-password"
                size="x-small"
                variant="text"
                @click="abrirPassword(item)"
              />

              <v-btn
                :aria-label="item.activo ? 'Desactivar usuario' : 'Activar usuario'"
                :class="{ 'is-danger': item.activo }"
                :icon="item.activo ? 'mdi-account-off-outline' : 'mdi-account-check-outline'"
                size="x-small"
                variant="text"
                @click="alternarActivo(item)"
              />
            </div>
          </template>

          <template #no-data>
            <div v-if="estadoCarga === 'listo'" class="empty">
              <span class="font-serif">{{ usuarios.length > 0 ? 'Nadie coincide con el filtro.' : 'Todavía no hay usuarios.' }}</span>
            </div>
          </template>
        </v-data-table>

        <div v-if="siguiente !== null" class="more">
          <v-btn class="btn-ghost" :loading="cargandoMas" @click="cargarMas">Cargar más usuarios</v-btn>
        </div>
      </v-card>
    </div>

    <!-- ───────── Bitácora (GET /api/auditoria) ───────── -->
    <BitacoraAuditoria v-else-if="activeTab === 'Bitácora'" :usuarios="usuarios" />

    <!-- ───────── Configuración (GET/PATCH /api/configuracion y /api/configuracion/whatsapp) ───────── -->
    <template v-else>
      <ConfiguracionMonitoreo />
      <ConfiguracionWhatsapp />
    </template>

    <!-- ───────── Alta / edición ───────── -->
    <v-dialog v-model="dlgUsuario" max-width="480" :persistent="guardando">
      <v-card>
        <v-card-title>{{ editando ? 'Editar usuario' : 'Agregar usuario' }}</v-card-title>

        <v-card-text>
          <v-form ref="formRef" @submit.prevent="guardar">
            <v-row dense>
              <v-col cols="12">
                <v-text-field v-model="form.nombre" autocomplete="off" label="Nombre *" :rules="[r.requerido]" />
              </v-col>

              <v-col cols="12">
                <v-text-field
                  v-model="form.email"
                  autocomplete="off"
                  label="Correo *"
                  :rules="[r.requerido, r.email]"
                  type="email"
                />
              </v-col>

              <v-col cols="12">
                <fieldset class="roles">
                  <legend>Roles *</legend>

                  <label v-for="(detalle, rol) in detallesRol" :key="rol">
                    <input v-model="form.roles" type="checkbox" :value="rol">

                    <span>
                      <strong>{{ detalle.nombre }}</strong>
                      {{ detalle.descripcion }}
                    </span>
                  </label>

                  <p v-if="form.roles.length === 0" class="note is-crit" role="alert">Selecciona al menos un rol.</p>
                </fieldset>
              </v-col>

              <v-col v-if="editando" class="d-flex align-center" cols="12">
                <v-switch v-model="form.activo" color="success" hide-details :label="form.activo ? 'Cuenta activa' : 'Cuenta inactiva'" />
              </v-col>

              <v-col cols="12">
                <v-text-field
                  v-model="form.telefono"
                  autocomplete="off"
                  :hint="AYUDA_TELEFONO"
                  inputmode="tel"
                  label="Número de WhatsApp *"
                  persistent-hint
                  prepend-inner-icon="mdi-whatsapp"
                  :rules="[reglaTelefono]"
                  type="tel"
                />
              </v-col>

              <v-col v-if="!editando" cols="12">
                <v-text-field
                  v-model="form.password"
                  autocomplete="new-password"
                  :label="`Contraseña * (mínimo ${PASSWORD_MIN} caracteres)`"
                  :rules="[r.password]"
                  type="password"
                />
              </v-col>
            </v-row>
          </v-form>

          <p class="note is-muted">
            <v-icon icon="mdi-whatsapp" size="15" />
            {{ avisoWhatsApp }}
          </p>

          <p v-if="avisoSesionPropia" class="note is-warn">
            <v-icon icon="mdi-information-outline" size="15" />
            Si cambias tu correo, tus roles o el estado de tu cuenta, tendrás que volver a iniciar sesión.
          </p>

          <p v-if="errorForm" class="note is-crit">
            <v-icon icon="mdi-alert-circle-outline" size="15" />{{ errorForm }}
          </p>
        </v-card-text>

        <v-card-actions>
          <v-btn color="secondary" :disabled="guardando" variant="plain" @click="dlgUsuario = false">Cancelar</v-btn>
          <v-spacer />
          <v-btn color="primary" :disabled="form.roles.length === 0" :loading="guardando" @click="guardar">{{ editando ? 'Guardar cambios' : 'Crear usuario' }}</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>

    <!-- ───────── Contraseña ───────── -->
    <v-dialog v-model="dlgPassword" max-width="440" :persistent="guardando">
      <v-card>
        <v-card-title>Cambiar contraseña</v-card-title>

        <v-card-text>
          <p class="dlg-who">{{ objetivo?.nombre }} · <span class="font-mono">{{ objetivo?.email }}</span></p>

          <v-form ref="formPassRef" @submit.prevent="guardarPassword">
            <v-text-field
              v-model="pass1"
              autocomplete="new-password"
              class="mb-2"
              label="Nueva contraseña *"
              :rules="[r.password]"
              type="password"
            />

            <v-text-field
              v-model="pass2"
              autocomplete="new-password"
              label="Repítela *"
              :rules="[v => v === pass1 || 'No coinciden.']"
              type="password"
            />
          </v-form>

          <p class="note is-warn">
            <v-icon icon="mdi-information-outline" size="15" />
            {{ objetivo?.id === yo?.id ? 'Se cerrarán todas tus sesiones, incluida esta.' : 'Se cerrarán todas las sesiones abiertas de esta cuenta.' }}
          </p>

          <p v-if="errorForm" class="note is-crit">
            <v-icon icon="mdi-alert-circle-outline" size="15" />{{ errorForm }}
          </p>
        </v-card-text>

        <v-card-actions>
          <v-btn color="secondary" :disabled="guardando" variant="plain" @click="dlgPassword = false">Cancelar</v-btn>
          <v-spacer />
          <v-btn color="primary" :loading="guardando" @click="guardarPassword">Cambiar contraseña</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </AppFrame>
</template>

<script lang="ts" setup>
  import type { Rol } from '@/api/auth'
  import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
  import { useRouter } from 'vue-router'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { type CambiosUsuario, PASSWORD_MIN, type Usuario, usuariosApi, validarPassword } from '@/api/usuarios'
  import BitacoraAuditoria from '@/components/admin/BitacoraAuditoria.vue'
  import ConfiguracionMonitoreo from '@/components/admin/ConfiguracionMonitoreo.vue'
  import ConfiguracionWhatsapp from '@/components/admin/ConfiguracionWhatsapp.vue'
  import AppFrame from '@/components/AppFrame.vue'
  import SegmentedControl from '@/components/SegmentedControl.vue'
  import TabBar from '@/components/TabBar.vue'
  import { useSesion } from '@/composables/useSesion'
  import { detallesRol } from '@/data/roles'
  import Swal from '@/lib/swal'
  import { AYUDA_TELEFONO, enmascararTelefono, normalizarTelefono, reglaTelefono, telefonoLegible } from '@/lib/telefono'

  const sesion = useSesion()
  const router = useRouter()
  const yo = computed(() => sesion.usuario.value)

  const activeTab = ref('Usuarios')

  /* ───── Carga con cursor ───── */
  const usuarios = ref<Usuario[]>([])
  const siguiente = ref<number | null>(null)
  const estadoCarga = ref<'cargando' | 'listo' | 'error'>('cargando')
  const errorCarga = ref('')
  const cargandoMas = ref(false)
  let ctrl: AbortController | null = null

  const textoError = (e: unknown) => (e instanceof ApiError ? (e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message) : mensajePorTipo.desconocido)

  async function cargar (reintento = false) {
    ctrl?.abort()
    ctrl = new AbortController()
    if (reintento || usuarios.value.length === 0) estadoCarga.value = 'cargando'
    try {
      const p = await usuariosApi.listar(null, ctrl.signal)
      usuarios.value = p.items
      siguiente.value = p.nextCursor
      estadoCarga.value = 'listo'
    } catch (error) {
      if (ctrl.signal.aborted) return
      errorCarga.value = textoError(error)
      estadoCarga.value = 'error'
    }
  }

  async function cargarMas () {
    if (siguiente.value === null) return
    cargandoMas.value = true
    try {
      const p = await usuariosApi.listar(siguiente.value)
      // Evita duplicados si alguien se creó entre páginas.
      const vistos = new Set(usuarios.value.map(u => u.id))
      usuarios.value.push(...p.items.filter(u => !vistos.has(u.id)))
      siguiente.value = p.nextCursor
    } catch (error) {
      Swal.fire({ toast: true, icon: 'error', title: textoError(error) })
    } finally {
      cargandoMas.value = false
    }
  }

  onMounted(() => cargar())
  onBeforeUnmount(() => ctrl?.abort())

  /* ───── Filtros (sobre lo cargado) ───── */
  const busqueda = ref('')
  const filtroRol = ref<'todos' | Rol>('todos')
  const filtroEstado = ref<'todos' | 'activos' | 'inactivos'>('todos')
  const opcionesRol: { label: string, value: 'todos' | Rol }[] = [
    { label: 'Todos', value: 'todos' },
    { label: 'Admin', value: 'admin' },
    { label: 'Operador', value: 'operador' },
    { label: 'Lector', value: 'lector' },
  ]
  const opcionesEstado: { label: string, value: 'todos' | 'activos' | 'inactivos' }[] = [
    { label: 'Todos', value: 'todos' },
    { label: 'Activos', value: 'activos' },
    { label: 'Inactivos', value: 'inactivos' },
  ]

  const norm = (s: string) => s.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()
  const filtrados = computed(() => {
    const q = norm(busqueda.value?.trim() ?? '')
    return usuarios.value.filter(u =>
      (!q || norm(u.nombre).includes(q) || norm(u.email).includes(q))
      && (filtroRol.value === 'todos' || u.roles.includes(filtroRol.value))
      && (filtroEstado.value === 'todos' || (filtroEstado.value === 'activos') === u.activo),
    )
  })

  const resumen = computed(() => {
    const activos = usuarios.value.filter(u => u.activo).length
    const mas = siguiente.value === null ? '' : '+'
    return `${usuarios.value.length}${mas} usuarios · ${activos} activos`
  })

  const headers = [
    { title: 'Usuario', key: 'nombre' },
    { title: 'Roles', key: 'roles', sortable: false },
    { title: 'Estado', key: 'activo' },
    { title: 'WhatsApp', key: 'telefonoWhatsapp', sortable: false },
    { title: '', key: 'actions', sortable: false, align: 'end' },
  ] as const

  function iniciales (n: string) {
    const p = n.trim().split(/\s+/)
    return ((p[0]?.[0] ?? '') + (p.length > 1 ? p.at(-1)![0] : (p[0]?.[1] ?? ''))).toUpperCase()
  }

  /* ───── Reglas de formulario (espejo de las del backend) ───── */
  const r = {
    requerido: (v: string) => !!v?.trim() || 'Requerido.',
    email: (v: string) => /^[^\s@]+@[^\s@][^\s.@]*\.[^\s@]+$/.test(v?.trim() ?? '') || 'Correo no válido.',
    password: (v: string) => validarPassword(v ?? '') ?? true,
  }

  /* ───── Alta y edición ───── */
  const dlgUsuario = shallowRef(false)
  const dlgPassword = shallowRef(false)
  const guardando = ref(false)
  const errorForm = ref<string | null>(null)
  const formRef = ref<{ validate: () => Promise<{ valid: boolean }> }>()
  const formPassRef = ref<{ validate: () => Promise<{ valid: boolean }> }>()
  const editando = ref<Usuario | null>(null)
  const form = ref({ nombre: '', email: '', roles: ['lector'] as Rol[], activo: true, password: '', telefono: '' })

  function abrirAlta () {
    editando.value = null
    errorForm.value = null
    form.value = { nombre: '', email: '', roles: ['lector'], activo: true, password: '', telefono: '' }
    dlgUsuario.value = true
  }

  function abrirEdicion (u: Usuario) {
    editando.value = u
    errorForm.value = null
    form.value = { nombre: u.nombre, email: u.email, roles: [...u.roles], activo: u.activo, password: '', telefono: telefonoLegible(u.telefonoWhatsapp) }
    dlgUsuario.value = true
  }

  /** Teléfono del formulario en E.164, o null si aún no es válido. */
  const telefonoForm = computed(() => {
    const t = normalizarTelefono(form.value.telefono)
    return t.ok ? t.valor : null
  })

  /** Consentimiento: qué pasará con el número que se captura. */
  const avisoWhatsApp = computed(() => {
    const u = editando.value
    if (!u || u.whatsappActivo) {
      return 'Recibirá alertas del sistema por WhatsApp en este número. Puede apagarlas desde su perfil.'
    }
    return 'Sus avisos por WhatsApp están apagados; los activa desde su perfil.'
  })

  /** Lo que cambió respecto al perfil original (PATCH parcial). */
  const cambios = computed<CambiosUsuario>(() => {
    const u = editando.value
    if (!u) return {}
    const c: CambiosUsuario = {}
    if (form.value.nombre.trim() !== u.nombre) c.nombre = form.value.nombre.trim()
    if (form.value.email.trim().toLowerCase() !== u.email) c.email = form.value.email.trim()
    const roles = form.value.roles
    if (roles.length !== u.roles.length || roles.some(rol => !u.roles.includes(rol))) c.roles = roles
    if (form.value.activo !== u.activo) c.activo = form.value.activo
    if (telefonoForm.value && telefonoForm.value !== u.telefonoWhatsapp) c.telefonoWhatsapp = telefonoForm.value
    return c
  })

  const avisoSesionPropia = computed(() => {
    const c = cambios.value
    return editando.value?.id === yo.value?.id && (c.email !== undefined || c.roles !== undefined || c.activo !== undefined)
  })

  function reemplazar (p: Usuario) {
    const i = usuarios.value.findIndex(u => u.id === p.id)
    if (i === -1) usuarios.value.unshift(p)
    else usuarios.value[i] = p
  }

  /** Errores del backend en palabras del formulario. */
  function errorDeGuardado (e: unknown) {
    if (e instanceof ApiError && e.tipo === 'conflicto') {
      if (e.message === 'debe quedar al menos un administrador activo') {
        return 'Esta es la última cuenta activa con el rol de administrador. Asigna ese rol a otra cuenta activa antes de quitarlo o desactivar esta cuenta.'
      }
      return e.message || 'Ese correo ya está registrado.'
    }
    return textoError(e)
  }

  /** Tras cambiar mi propia cuenta, el servidor cerró mis sesiones. */
  async function revisarMiSesion () {
    const estado = await sesion.cargar(true)
    if (estado !== 'autenticado') router.replace('/login')
  }

  async function guardar () {
    errorForm.value = null
    const { valid } = (await formRef.value?.validate()) ?? { valid: false }
    if (!valid || form.value.roles.length === 0) return
    guardando.value = true
    try {
      if (editando.value) {
        const c = cambios.value
        if (Object.keys(c).length === 0) {
          dlgUsuario.value = false
          return
        }
        const propio = editando.value.id === yo.value?.id
        const p = await usuariosApi.actualizar(editando.value.id, c)
        reemplazar(p)
        dlgUsuario.value = false
        Swal.fire({ toast: true, icon: 'success', title: 'Cambios guardados' })
        if (propio) await revisarMiSesion()
      } else {
        const p = await usuariosApi.crear({
          nombre: form.value.nombre.trim(),
          email: form.value.email.trim(),
          roles: form.value.roles,
          password: form.value.password,
          telefonoWhatsapp: telefonoForm.value!,
        })
        usuarios.value.unshift(p)
        form.value.password = ''
        dlgUsuario.value = false
        Swal.fire({ toast: true, icon: 'success', title: `${p.nombre} ya puede entrar` })
      }
    } catch (error) {
      errorForm.value = errorDeGuardado(error)
    } finally {
      guardando.value = false
    }
  }

  async function alternarActivo (u: Usuario) {
    const activar = !u.activo
    const propio = u.id === yo.value?.id
    const res = await Swal.fire({
      title: activar ? `¿Activar a ${u.nombre}?` : `¿Desactivar a ${u.nombre}?`,
      text: activar
        ? 'Podrá volver a entrar con su contraseña actual.'
        : (propio ? 'Es tu propia cuenta: se cerrará tu sesión y no podrás volver a entrar.' : 'Se cerrarán sus sesiones y no podrá entrar hasta que la actives.'),
      icon: activar ? 'question' : 'warning',
      showCancelButton: true,
      confirmButtonText: activar ? 'Sí, activar' : 'Sí, desactivar',
      cancelButtonText: 'Cancelar',
      confirmButtonColor: activar ? '#3DCF8E' : '#FF5D73',
    })
    if (!res.isConfirmed) return
    try {
      reemplazar(await usuariosApi.actualizar(u.id, { activo: activar }))
      Swal.fire({ toast: true, icon: 'success', title: activar ? 'Cuenta activada' : 'Cuenta desactivada' })
      if (propio) await revisarMiSesion()
    } catch (error) {
      Swal.fire({ title: 'No se pudo cambiar', text: errorDeGuardado(error), icon: 'error', confirmButtonText: 'Entendido' })
    }
  }

  /* ───── Contraseña ───── */
  const objetivo = ref<Usuario | null>(null)
  const pass1 = ref('')
  const pass2 = ref('')

  function abrirPassword (u: Usuario) {
    objetivo.value = u
    pass1.value = ''
    pass2.value = ''
    errorForm.value = null
    dlgPassword.value = true
  }

  async function guardarPassword () {
    errorForm.value = null
    const { valid } = (await formPassRef.value?.validate()) ?? { valid: false }
    if (!valid || !objetivo.value) return
    guardando.value = true
    const propio = objetivo.value.id === yo.value?.id
    try {
      await usuariosApi.cambiarPassword(objetivo.value.id, pass1.value)
      pass1.value = ''
      pass2.value = ''
      dlgPassword.value = false
      Swal.fire({ toast: true, icon: 'success', title: 'Contraseña actualizada' })
      if (propio) await revisarMiSesion()
    } catch (error) {
      errorForm.value = errorDeGuardado(error)
    } finally {
      guardando.value = false
    }
  }
</script>

<style scoped>
.wa {
  display: inline-flex;
  flex-direction: column;
  gap: 2px;
}

.wa__num {
  font-size: 12.5px;
  color: var(--fg-2);
}

.wa__state {
  font-size: 11.5px;
  color: var(--fg-3);
}

.wa__state.is-on {
  color: var(--ok);
}

.wa__none {
  font-size: 12.5px;
  color: var(--fg-3);
}

.roles {
  border: 1px solid var(--line-strong);
  border-radius: var(--radius);
  padding: 4px 14px 10px;
}

.roles legend {
  padding: 0 4px;
  font-size: 14px;
}

.roles label {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 7px 0;
  cursor: pointer;
  font-size: 13px;
  color: var(--fg-2);
}

.roles strong {
  display: block;
  font-size: 14px;
  color: var(--fg-1);
}

.roles input {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  accent-color: var(--accent);
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 14px;
  margin-bottom: 16px;
}

.toolbar__search {
  flex: 1 1 260px;
  max-width: 360px;
}

.who {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.who__avatar {
  width: 32px;
  height: 32px;
  flex: none;
  display: grid;
  place-items: center;
  border-radius: var(--radius);
  font: 650 11px / 1 var(--font-display);
  color: var(--fg-1);
  background: var(--avatar-bg);
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

.who__avatar.is-off {
  opacity: 0.45;
}

.who__text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.who__name {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  font-size: 14px;
  letter-spacing: -0.015em;
  color: var(--fg-1);
}

.who__me {
  padding: 1px 6px;
  border-radius: 3px;
  font: 500 10px / 1.5 var(--font-mono);
  color: var(--accent);
  background: var(--accent-soft);
}

.who__mail {
  font-size: 11.5px;
  color: var(--fg-3);
  overflow: hidden;
  text-overflow: ellipsis;
}

.who__since {
  font-size: 11px;
  color: var(--fg-4);
}

.more {
  display: flex;
  justify-content: center;
  padding: 14px;
  border-top: 1px solid var(--line);
}

.empty {
  padding: 28px 0;
  text-align: center;
}

.empty .font-serif {
  font-size: 20px;
  color: var(--fg-2);
}

/* Carga: renglones que respiran en vez de un spinner */
.skeleton {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 16px 22px;
}

.skeleton__row {
  height: 38px;
  border-radius: var(--radius);
  background: linear-gradient(90deg, rgba(var(--tint), 0.03), rgba(var(--tint), 0.07), rgba(var(--tint), 0.03));
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite;
  animation-delay: calc(var(--i) * 90ms);
}

@keyframes shimmer {
  from { background-position: 100% 0; }
  to { background-position: -100% 0; }
}

/* Estados explícitos: error o sección pendiente */
.state {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
  padding: 28px !important;
}

.state__icon {
  color: var(--fg-3);
}

.state__icon.is-crit {
  color: var(--crit);
}

.state__title {
  font-size: 20px;
  font-weight: 600;
  letter-spacing: -0.03em;
  color: var(--fg-1);
}

.state__text {
  max-width: 560px;
  margin: 0;
  font-size: 13.5px;
  line-height: 1.5;
  color: var(--fg-3);
}

.dlg-who {
  margin: 0 0 14px;
  font-size: 13px;
  color: var(--fg-2);
}

.note {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin: 12px 0 0;
  padding: 9px 11px;
  border-radius: var(--radius);
  font-size: 12.5px;
  line-height: 1.4;
}

.note .v-icon {
  margin-top: 1px;
}

.note.is-warn {
  color: var(--note-warn-fg);
  background: var(--warn-soft);
}

.note.is-crit {
  color: var(--note-crit-fg);
  background: var(--crit-soft);
}
</style>

<template>
  <!-- Bitácora de acciones de administración (GET /api/auditoria, solo admin). -->
  <div>
    <div class="toolbar">
      <v-select
        v-model="recurso"
        class="toolbar__field"
        clearable
        density="compact"
        hide-details
        :items="opcionesRecurso"
        label="Todos los recursos"
      />

      <v-select
        v-model="usuarioId"
        class="toolbar__field"
        clearable
        density="compact"
        hide-details
        :items="opcionesUsuario"
        label="Todos los usuarios"
      />
    </div>

    <v-card v-if="estado === 'error'" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title font-display">No pudimos cargar la bitácora.</div>
      <p class="state__text">{{ error }}</p>
      <v-btn class="btn-ghost" @click="cargar">Reintentar</v-btn>
    </v-card>

    <div v-else-if="estado === 'cargando'" class="skeleton" style="padding: 0;">
      <span v-for="i in 4" :key="i" class="skeleton__row" :style="{ '--i': i, height: '58px' }" />
    </div>

    <v-card v-else-if="items.length === 0" class="state">
      <v-icon class="state__icon" icon="mdi-text-box-search-outline" size="28" />
      <div class="state__title font-display">{{ recurso || usuarioId ? 'Nada coincide con el filtro.' : 'La bitácora está vacía.' }}</div>
      <p class="state__text">Aquí queda cada cambio que hace un administrador: usuarios, equipos, alertas, tickets, enlaces y configuración. También la limpieza automática del historial de WhatsApp.</p>
    </v-card>

    <v-card v-else>
      <ol class="log">
        <li v-for="e in items" :key="e.id" class="log__row">
          <div class="log__top">
            <span class="log__what">{{ accionTexto(e.accion) }}</span>

            <router-link v-if="enlace(e)" class="log__res" :to="enlace(e)!">{{ objeto(e) }}</router-link>
            <span v-else class="log__res is-plain">{{ objeto(e) }}</span>

            <span class="log__when font-mono" :title="fechaCorta(e.createdAt)">{{ hace(e.createdAt) }}</span>
          </div>

          <div class="log__who">{{ e.usuarioNombre ?? 'Usuario desconocido' }}</div>

          <ul v-if="lineas(e).length > 0" class="log__detail">
            <li v-for="(l, i) in lineas(e)" :key="i">{{ l }}</li>
          </ul>
        </li>
      </ol>

      <div v-if="siguiente !== null" class="more">
        <v-btn class="btn-ghost" :loading="cargandoMas" @click="cargarMas">Cargar más</v-btn>
      </div>
    </v-card>

    <p class="note">
      <v-icon icon="mdi-lock-outline" size="15" />
      La bitácora solo se agrega: no se edita ni se borra, y nunca guarda contraseñas ni credenciales.
    </p>
  </div>
</template>

<script lang="ts" setup>
  import type { Usuario } from '@/api/usuarios'
  import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
  import { accionTexto, auditoriaApi, type EntradaAuditoria, type RecursoAuditoria, recursoLabel } from '@/api/auditoria'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import Swal from '@/lib/swal'
  import { fechaCorta, hace } from '@/lib/tiempo'

  const props = defineProps<{ usuarios: Usuario[] }>()

  const recurso = ref<RecursoAuditoria | null>(null)
  const usuarioId = ref<number | null>(null)
  const opcionesRecurso = (Object.keys(recursoLabel) as RecursoAuditoria[]).map(v => ({ title: recursoLabel[v], value: v }))
  const opcionesUsuario = computed(() => props.usuarios.map(u => ({ title: u.nombre, value: u.id })))

  const items = ref<EntradaAuditoria[]>([])
  const siguiente = ref<number | null>(null)
  const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const error = ref('')
  const cargandoMas = ref(false)
  let ctrl: AbortController | null = null

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  const filtros = () => ({ recurso: recurso.value ?? undefined, usuarioId: usuarioId.value ?? undefined })

  async function cargar () {
    ctrl?.abort()
    ctrl = new AbortController()
    const signal = ctrl.signal
    estado.value = 'cargando'
    try {
      const p = await auditoriaApi.pagina({ ...filtros(), limit: 50 }, signal)
      if (signal.aborted) return
      items.value = p.items
      siguiente.value = p.nextCursor
      estado.value = 'listo'
    } catch (error_) {
      if (signal.aborted) return
      error.value = textoError(error_)
      estado.value = 'error'
    }
  }

  async function cargarMas () {
    if (siguiente.value === null) return
    cargandoMas.value = true
    try {
      const p = await auditoriaApi.pagina({ ...filtros(), cursor: siguiente.value, limit: 50 })
      const vistos = new Set(items.value.map(x => x.id))
      items.value.push(...p.items.filter(x => !vistos.has(x.id)))
      siguiente.value = p.nextCursor
    } catch (error_) {
      Swal.fire({ toast: true, icon: 'error', title: textoError(error_) })
    } finally {
      cargandoMas.value = false
    }
  }

  watch([recurso, usuarioId], cargar)
  onMounted(cargar)
  onBeforeUnmount(() => ctrl?.abort())

  /* ───── Presentación ───── */
  function txt (v: unknown) {
    if ([null, undefined, ''].includes(v as null | undefined | string)) return '—'
    return typeof v === 'object' ? JSON.stringify(v) : String(v)
  }
  const d = (e: EntradaAuditoria, k: string) => e.detalle?.[k]

  /** "Dispositivo «R1» (#4)", "Ticket #12", "Configuración". */
  function objeto (e: EntradaAuditoria) {
    const nombre = d(e, 'nombre') ?? d(e, 'email') ?? d(e, 'titulo') ?? d(e, 'dispositivo')
    const id = !e.recursoId || e.recurso === 'configuracion' ? '' : ` #${e.recursoId}`
    return `${recursoLabel[e.recurso] ?? e.recurso}${nombre ? ` «${txt(nombre)}»` : ''}${id}`
  }

  /** Enlace al recurso si todavía tiene pantalla propia. */
  function enlace (e: EntradaAuditoria) {
    if (e.recursoId === null || e.accion.endsWith('.eliminar')) return null
    if (e.recurso === 'dispositivo') return `/dispositivos/${e.recursoId}`
    if (e.recurso === 'alerta') return `/alertas?estado=todas&alerta=${e.recursoId}`
    if (e.recurso === 'ticket') return `/tickets?ticket=${e.recursoId}`
    if (e.recurso === 'notificacion_whatsapp' && e.recursoId) return `/historial-whatsapp?ver=${e.recursoId}`
    return null
  }

  /** Detalle legible: cambios "campo: antes → después" y datos clave. */
  function lineas (e: EntradaAuditoria) {
    const out: string[] = []
    const cambios = d(e, 'cambios')
    if (cambios && typeof cambios === 'object') {
      for (const [campo, v] of Object.entries(cambios as Record<string, { antes?: unknown, despues?: unknown }>)) {
        out.push(`${campo}: ${txt(v?.antes)} → ${txt(v?.despues)}`)
      }
    }
    const cred = d(e, 'credencialesCambiadas')
    if (Array.isArray(cred) && cred.length > 0) out.push(`Credenciales cambiadas: ${cred.join(', ')}`)
    if (e.accion.endsWith('.crear') || e.accion.endsWith('.eliminar')) {
      for (const k of ['ip', 'tipo', 'metodo', 'rol', 'prioridad', 'descripcion']) {
        const v = d(e, k)
        if (v !== undefined && v !== '') out.push(`${k}: ${txt(v)}`)
      }
    }
    if (e.accion === 'notificacion_whatsapp.limpiar') {
      out.push(`Registros eliminados: ${txt(d(e, 'eliminados'))} (con más de ${txt(d(e, 'retencionDias'))} días)`)
    }
    return out
  }
</script>

<style scoped>
.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 14px;
  margin-bottom: 16px;
}

.toolbar__field {
  flex: 0 1 240px;
  min-width: 180px;
}

.log {
  margin: 0;
  padding: 0;
  list-style: none;
}

.log__row {
  padding: 14px 18px;
  border-bottom: 1px solid var(--line);
}

.log__row:last-child {
  border-bottom: 0;
}

.log__top {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px 10px;
}

.log__what {
  font-weight: 600;
  font-size: 13.5px;
  color: var(--fg-1);
}

.log__res {
  font-size: 13px;
  color: var(--info);
  text-decoration: none;
}

.log__res:hover {
  text-decoration: underline;
}

.log__res.is-plain {
  color: var(--fg-2);
}

.log__res.is-plain:hover {
  text-decoration: none;
}

.log__when {
  margin-left: auto;
  font-size: 11.5px;
  color: var(--fg-4);
}

.log__who {
  margin-top: 3px;
  font-size: 12.5px;
  color: var(--fg-3);
}

.log__detail {
  margin: 6px 0 0;
  padding-left: 16px;
  font: 500 12px / 1.5 var(--font-mono);
  color: var(--fg-3);
  overflow-wrap: anywhere;
}

.more {
  display: flex;
  justify-content: center;
  padding: 14px;
  border-top: 1px solid var(--line);
}
</style>

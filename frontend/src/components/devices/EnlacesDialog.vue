<template>
  <!--
    Enlaces de la topología (POST /api/enlaces, DELETE /api/enlaces/:id).
    Los captura un admin; no se descubren solos. Un extremo es un equipo del
    inventario con su interfaz, o un equipo externo con un nombre libre. No hay
    edición: para cambiar un enlace se borra y se vuelve a crear.
  -->
  <v-dialog v-model="open" max-width="640" :persistent="guardando" scrollable>
    <v-card>
      <v-card-title>Enlaces entre equipos</v-card-title>

      <v-card-text>
        <!-- Lista -->
        <div v-if="carga === 'cargando'" class="skeleton" style="padding: 0;">
          <span v-for="i in 3" :key="i" class="skeleton__row" :style="{ '--i': i }" />
        </div>

        <p v-else-if="carga === 'error'" class="note is-crit">
          <v-icon icon="mdi-alert-circle-outline" size="15" />{{ errorCarga }}
          <button class="retry" type="button" @click="cargar">Reintentar</button>
        </p>

        <p v-else-if="enlaces.length === 0" class="empty">Todavía no hay enlaces capturados.</p>

        <ul v-else class="lista">
          <li v-for="e in enlaces" :key="e.id" class="fila">
            <span class="pill" :class="`pill--${estadoEnlaceInfo[e.estado].tono}`">{{ estadoEnlaceInfo[e.estado].label }}</span>

            <span class="fila__txt">
              <span class="fila__ends">{{ textoExtremo(e.extremos[0], nombres) }} ↔ {{ textoExtremo(e.extremos[1], nombres) }}</span>
              <span v-if="e.descripcion" class="fila__desc">{{ e.descripcion }}</span>
            </span>

            <v-btn
              v-if="esAdmin"
              aria-label="Eliminar enlace"
              class="is-danger"
              icon="mdi-delete-outline"
              :loading="borrando === e.id"
              size="x-small"
              variant="text"
              @click="eliminar(e)"
            />
          </li>
        </ul>

        <p class="note">
          <v-icon icon="mdi-information-outline" size="15" />
          El estado sale de las interfaces que mide el router (solo equipos RESTCONF). Sin medición reciente queda «Sin medir»; los equipos externos no cuentan.
        </p>

        <!-- Alta (solo admin) -->
        <template v-if="esAdmin">
          <div class="sec eyebrow">Nuevo enlace</div>

          <v-form ref="formRef" @submit.prevent="guardar">
            <div class="ext">
              <div class="ext__label">Extremo A · equipo del inventario</div>

              <v-row dense>
                <v-col cols="12" sm="6">
                  <v-select v-model="a.deviceId" :items="opcionesEquipo" label="Equipo *" :rules="[r.equipo]" />
                </v-col>

                <v-col cols="12" sm="6">
                  <v-combobox
                    v-model="a.interfaz"
                    :hint="pista(a.deviceId)"
                    :items="interfacesDe(a.deviceId)"
                    label="Interfaz *"
                    persistent-hint
                    :rules="[r.texto]"
                  />
                </v-col>
              </v-row>
            </div>

            <div class="ext">
              <div class="ext__label">
                Extremo B
                <SegmentedControl v-model="bTipo" class="ext__seg" :options="opcionesB" />
              </div>

              <v-row v-if="bTipo === 'equipo'" dense>
                <v-col cols="12" sm="6">
                  <v-select v-model="b.deviceId" :items="opcionesEquipo" label="Equipo *" :rules="[r.equipo]" />
                </v-col>

                <v-col cols="12" sm="6">
                  <v-combobox
                    v-model="b.interfaz"
                    :hint="pista(b.deviceId)"
                    :items="interfacesDe(b.deviceId)"
                    label="Interfaz *"
                    persistent-hint
                    :rules="[r.texto]"
                  />
                </v-col>
              </v-row>

              <v-text-field
                v-else
                v-model="b.nombre"
                hint="Un equipo fuera del inventario, por ejemplo «Host Linux (virbr0)»."
                label="Nombre del equipo externo *"
                persistent-hint
                :rules="[r.texto]"
              />
            </div>

            <v-text-field
              v-model="descripcion"
              class="mt-2"
              counter="255"
              label="Descripción"
              :rules="[r.desc]"
            />
          </v-form>

          <p v-if="errorForm" class="note is-crit">
            <v-icon icon="mdi-alert-circle-outline" size="15" />{{ errorForm }}
          </p>
        </template>

        <p v-else class="note">
          <v-icon icon="mdi-lock-outline" size="15" />Solo un administrador puede capturar o borrar enlaces.
        </p>
      </v-card-text>

      <v-card-actions>
        <v-btn color="secondary" :disabled="guardando" variant="plain" @click="open = false">Cerrar</v-btn>
        <v-spacer />
        <v-btn v-if="esAdmin" color="primary" :loading="guardando" @click="guardar">Agregar enlace</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
  import { computed, reactive, ref, watch } from 'vue'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { type Dispositivo, dispositivosApi } from '@/api/dispositivos'
  import { type Enlace, estadoEnlaceInfo, type ExtremoNuevo, textoExtremo, topologiaApi } from '@/api/topologia'
  import SegmentedControl from '@/components/SegmentedControl.vue'
  import { useSesion } from '@/composables/useSesion'
  import Swal from '@/lib/swal'

  const props = defineProps<{ dispositivos: Dispositivo[] }>()
  const emit = defineEmits<{ cambio: [] }>()
  const open = defineModel<boolean>({ default: false })
  const { esAdmin } = useSesion()

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  const nombres = computed(() => new Map(props.dispositivos.map(d => [d.id, d.nombre])))
  const opcionesEquipo = computed(() => props.dispositivos.map(d => ({ title: `${d.nombre} · ${d.ip}`, value: d.id })))

  /* ───── Lista ───── */
  const enlaces = ref<Enlace[]>([])
  const carga = ref<'cargando' | 'listo' | 'error'>('cargando')
  const errorCarga = ref('')

  async function cargar () {
    carga.value = 'cargando'
    try {
      enlaces.value = (await topologiaApi.obtener()).enlaces
      carga.value = 'listo'
    } catch (error) {
      errorCarga.value = textoError(error)
      carga.value = 'error'
    }
  }

  /* ───── Interfaces medidas (sugerencias con el nombre exacto) ───── */
  const medidas = reactive<Record<number, string[] | null | undefined>>({})

  async function cargarInterfaces (id: number | null) {
    if (id === null || medidas[id] !== undefined) return
    medidas[id] = null
    try {
      const m = await dispositivosApi.ultimaMuestra(id)
      medidas[id] = m?.interfaces?.map(i => i.nombre) ?? []
    } catch {
      medidas[id] = []
    }
  }

  const interfacesDe = (id: number | null) => (id === null ? [] : (medidas[id] ?? []))

  function pista (id: number | null) {
    if (id === null) return 'Elige primero el equipo.'
    const d = props.dispositivos.find(x => x.id === id)
    if (d && d.metodo !== 'restconf') return 'Este equipo no mide interfaces: el enlace quedará «Sin medir».'
    if (medidas[id] === null) return 'Buscando sus interfaces…'
    return (medidas[id]?.length ?? 0) > 0 ? 'Escríbela tal como la mide el equipo (distingue mayúsculas).' : 'Aún no hay interfaces medidas: escríbela tal como la nombra el equipo.'
  }

  /* ───── Alta ───── */
  const a = reactive({ deviceId: null as number | null, interfaz: '' as string | null })
  const b = reactive({ deviceId: null as number | null, interfaz: '' as string | null, nombre: '' })
  const bTipo = ref<'equipo' | 'externo'>('equipo')
  const opcionesB: { label: string, value: 'equipo' | 'externo' }[] = [
    { label: 'Equipo', value: 'equipo' },
    { label: 'Externo', value: 'externo' },
  ]
  const descripcion = ref('')
  const guardando = ref(false)
  const errorForm = ref<string | null>(null)
  const formRef = ref<{ validate: () => Promise<{ valid: boolean }>, resetValidation: () => void }>()

  const r = {
    equipo: (v: number | null) => v !== null || 'Elige un equipo.',
    texto: (v: string | null) => {
      const t = (v ?? '').trim()
      if (!t) return 'Requerido.'
      return t.length <= 64 || 'Máximo 64 caracteres.'
    },
    desc: (v: string) => (v ?? '').trim().length <= 255 || 'Máximo 255 caracteres.',
  }

  watch(() => a.deviceId, id => cargarInterfaces(id))
  watch(() => b.deviceId, id => cargarInterfaces(id))

  function limpiar () {
    a.deviceId = null
    a.interfaz = ''
    b.deviceId = null
    b.interfaz = ''
    b.nombre = ''
    bTipo.value = 'equipo'
    descripcion.value = ''
    errorForm.value = null
    formRef.value?.resetValidation()
  }

  watch(open, v => {
    if (!v) return
    limpiar()
    cargar()
  })

  async function guardar () {
    errorForm.value = null
    const { valid } = (await formRef.value?.validate()) ?? { valid: false }
    if (!valid || a.deviceId === null) return
    const extA: ExtremoNuevo = { deviceId: a.deviceId, interfaz: (a.interfaz ?? '').trim() }
    let extB: ExtremoNuevo
    if (bTipo.value === 'externo') {
      extB = { nombre: b.nombre.trim() }
    } else {
      if (b.deviceId === null) return
      extB = { deviceId: b.deviceId, interfaz: (b.interfaz ?? '').trim() }
      if (b.deviceId === a.deviceId && extB.interfaz === extA.interfaz) {
        errorForm.value = 'Los dos extremos son el mismo equipo con la misma interfaz.'
        return
      }
    }
    guardando.value = true
    try {
      const nuevo = await topologiaApi.crear([extA, extB], descripcion.value.trim())
      enlaces.value.push(nuevo)
      Swal.fire({ toast: true, icon: 'success', title: 'Enlace agregado' })
      limpiar()
      emit('cambio')
    } catch (error) {
      // 409: la interfaz ya pertenece a otro enlace; 400: el servidor explica qué falta.
      errorForm.value = textoError(error)
    } finally {
      guardando.value = false
    }
  }

  /* ───── Borrar ───── */
  const borrando = ref<number | null>(null)

  async function eliminar (e: Enlace) {
    const res = await Swal.fire({
      titleText: '¿Borrar este enlace?',
      text: `${textoExtremo(e.extremos[0], nombres.value)} ↔ ${textoExtremo(e.extremos[1], nombres.value)}. Para cambiarlo hay que volver a capturarlo.`,
      icon: 'warning',
      showCancelButton: true,
      confirmButtonText: 'Sí, borrar',
      cancelButtonText: 'Cancelar',
      confirmButtonColor: '#FF5D73',
    })
    if (!res.isConfirmed) return
    borrando.value = e.id
    try {
      await topologiaApi.eliminar(e.id)
      enlaces.value = enlaces.value.filter(x => x.id !== e.id)
      Swal.fire({ toast: true, icon: 'success', title: 'Enlace borrado' })
      emit('cambio')
    } catch (error) {
      if (error instanceof ApiError && error.tipo === 'no-encontrado') {
        enlaces.value = enlaces.value.filter(x => x.id !== e.id)
      } else {
        Swal.fire({ title: 'No se pudo borrar', text: textoError(error), icon: 'error', confirmButtonText: 'Entendido' })
      }
    } finally {
      borrando.value = null
    }
  }
</script>

<style scoped>
.lista {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0 0 6px;
  padding: 0;
  list-style: none;
}

.fila {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-radius: var(--radius);
  background: rgba(var(--tint), 0.03);
  box-shadow: inset 0 0 0 1px var(--line);
}

.fila__txt {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.fila__ends {
  font-size: 13.5px;
  color: var(--fg-1);
  overflow-wrap: anywhere;
}

.fila__desc {
  font-size: 12px;
  color: var(--fg-3);
}

.empty {
  margin: 0 0 6px;
  font-size: 13.5px;
  color: var(--fg-3);
}

.retry {
  margin-left: auto;
  font-weight: 600;
  text-decoration: underline;
}

.sec {
  margin: 20px 0 10px;
}

.ext {
  margin-bottom: 14px;
}

.ext__label {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--fg-2);
}
</style>

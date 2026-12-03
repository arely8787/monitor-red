<template>
  <!--
    Alta y edición de dispositivos. El PUT del contrato es completo: se
    envían todos los campos editables. La contraseña RESTCONF nunca se
    muestra; dejarla vacía conserva la guardada.
  -->
  <v-dialog v-model="open" max-width="560" :persistent="guardando" scrollable>
    <v-card>
      <v-card-title>{{ editando ? `Editar ${editando.nombre}` : 'Agregar dispositivo' }}</v-card-title>

      <v-card-text>
        <v-form ref="formRef" @submit.prevent="guardar">
          <div class="sec eyebrow">Identidad</div>

          <v-row dense>
            <v-col cols="12">
              <v-text-field v-model="f.nombre" autocomplete="off" label="Nombre *" :rules="[r.requerido]" />
            </v-col>

            <v-col cols="12" sm="7">
              <v-text-field
                v-model="f.ip"
                autocomplete="off"
                hint="IPv4, IPv6 o nombre de host"
                label="Dirección *"
                :rules="[r.requerido, r.host]"
              />
            </v-col>

            <v-col cols="12" sm="5">
              <v-select v-model="f.tipo" :items="opcionesTipo" label="Tipo" />
            </v-col>

            <v-col cols="12">
              <v-text-field v-model="f.ubicacion" autocomplete="off" label="Ubicación" />
            </v-col>

            <v-col cols="12" sm="6">
              <v-text-field v-model="f.fabricante" autocomplete="off" label="Fabricante" />
            </v-col>

            <v-col cols="12" sm="6">
              <v-text-field v-model="f.modelo" autocomplete="off" label="Modelo" />
            </v-col>

            <v-col cols="12">
              <v-textarea v-model="f.descripcion" auto-grow label="Descripción" rows="2" />

              <p v-if="editando" class="note is-warn">
                <v-icon icon="mdi-information-outline" size="15" />
                El servidor no devuelve la descripción guardada. Lo que escribas aquí la reemplaza; si lo dejas vacío, se borra.
              </p>
            </v-col>
          </v-row>

          <div class="sec eyebrow">Monitoreo</div>

          <v-row dense>
            <v-col cols="12">
              <v-select v-model="f.metodo" :items="opcionesMetodo" label="Método de sondeo" />

              <p v-if="f.metodo === 'snmp'" class="note is-warn">
                <v-icon icon="mdi-information-outline" size="15" />
                SNMP todavía no tiene sonda: el equipo quedará en inventario, pero sin medición de disponibilidad.
              </p>
            </v-col>
          </v-row>

          <template v-if="f.metodo === 'restconf'">
            <div class="sec eyebrow">RESTCONF</div>

            <v-row dense>
              <v-col cols="12" sm="4">
                <v-text-field v-model.number="f.port" label="Puerto" :rules="[r.puerto]" type="number" />
              </v-col>

              <v-col cols="12" sm="8">
                <v-text-field
                  v-model="f.username"
                  autocomplete="off"
                  :label="editando?.restconf && !esAdmin ? 'Usuario (oculto)' : 'Usuario'"
                  :rules="[r.usuario]"
                />
              </v-col>

              <v-col cols="12">
                <v-text-field
                  v-model="f.password"
                  autocomplete="new-password"
                  :label="credencialesGuardadas ? 'Contraseña (déjala vacía para conservarla)' : 'Contraseña'"
                  type="password"
                />
              </v-col>
            </v-row>

            <p v-if="reingresar" class="note is-warn">
              <v-icon icon="mdi-key-alert-outline" size="15" />
              Cambiaste la dirección, el puerto o el usuario: escribe de nuevo la contraseña para usarla con el nuevo destino.
            </p>

            <p class="note">
              <v-icon icon="mdi-shield-check-outline" size="15" />
              La conexión verifica siempre el certificado TLS. El equipo necesita un certificado de una CA confiable para el servidor.
            </p>
          </template>
        </v-form>

        <p v-if="error" class="note is-crit">
          <v-icon icon="mdi-alert-circle-outline" size="15" />{{ error }}
        </p>
      </v-card-text>

      <v-card-actions>
        <v-btn color="secondary" :disabled="guardando" variant="plain" @click="open = false">Cancelar</v-btn>
        <v-spacer />
        <v-btn color="primary" :loading="guardando" @click="guardar">{{ editando ? 'Guardar cambios' : 'Agregar' }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import {
    type Dispositivo,
    type DispositivoEntrada,
    dispositivosApi,
    limpio,
    type MetodoDispositivo,
    metodoLabel,
    type TipoDispositivo,
    tipoLabel,
  } from '@/api/dispositivos'
  import { useSesion } from '@/composables/useSesion'

  const props = defineProps<{ dispositivo: Dispositivo | null }>()
  const emit = defineEmits<{ saved: [d: Dispositivo] }>()
  const open = defineModel<boolean>({ default: false })

  const { esAdmin } = useSesion()
  const editando = computed(() => props.dispositivo)

  const opcionesTipo = (Object.keys(tipoLabel) as TipoDispositivo[]).map(v => ({ title: tipoLabel[v], value: v }))
  const opcionesMetodo = (Object.keys(metodoLabel) as MetodoDispositivo[]).map(v => ({ title: metodoLabel[v], value: v }))

  function vacio () {
    return {
      nombre: '',
      ip: '',
      tipo: 'router' as TipoDispositivo,
      ubicacion: '',
      fabricante: '',
      modelo: '',
      descripcion: '',
      metodo: 'ping' as MetodoDispositivo,
      port: 443,
      username: '',
      password: '',
    }
  }
  const f = ref(vacio())
  const error = ref<string | null>(null)
  const guardando = ref(false)
  const formRef = ref<{ validate: () => Promise<{ valid: boolean }> }>()

  // Al abrir, se llena con el equipo (o vacío para alta).
  watch(open, v => {
    if (!v) return
    error.value = null
    const d = props.dispositivo
    f.value = d
      ? {
        nombre: d.nombre,
        ip: d.ip,
        tipo: d.tipo,
        ubicacion: d.ubicacion,
        fabricante: limpio(d.fabricante),
        modelo: limpio(d.modelo),
        descripcion: '',
        metodo: d.metodo,
        port: d.restconf?.port ?? 443,
        username: d.restconf?.username ?? '',
        password: '',
      }
      : vacio()
  })

  const credencialesGuardadas = computed(() => !!editando.value?.restconf?.credentialsConfigured)

  /** El contrato exige reingresar la contraseña si cambia el destino. */
  const reingresar = computed(() => {
    const d = editando.value
    if (!d?.restconf || !credencialesGuardadas.value || f.value.password) return false
    return d.ip !== f.value.ip.trim() || d.restconf.port !== f.value.port || (d.restconf.username ?? '') !== f.value.username.trim()
  })

  /* Reglas espejo del backend; el servidor decide al final. */
  const r = {
    requerido: (v: string) => !!v?.trim() || 'Requerido.',
    host: (v: string) => /^[\w.:-]+$/.test(v?.trim() ?? '') || 'Usa una IP o un nombre de host sin espacios.',
    puerto: (v: number) => (Number.isInteger(v) && v >= 1 && v <= 65_535) || 'Entre 1 y 65535.',
    // eslint-disable-next-line no-control-regex
    usuario: (v: string) => (!/[:\u0000-\u001F]/.test(v ?? '') && new TextEncoder().encode(v ?? '').length <= 255) || 'Sin dos puntos ni caracteres de control (máx. 255 bytes).',
  }

  function cuerpo (): DispositivoEntrada {
    const v = f.value
    const base: DispositivoEntrada = {
      nombre: v.nombre.trim(),
      ip: v.ip.trim(),
      tipo: v.tipo,
      ubicacion: v.ubicacion.trim(),
      metodo: v.metodo,
      descripcion: v.descripcion.trim(),
      fabricante: v.fabricante.trim(),
      modelo: v.modelo.trim(),
    }
    if (v.metodo === 'restconf') {
      base.restconf = { port: v.port, username: v.username.trim() }
      // Vacía u omitida conserva la credencial guardada.
      if (v.password) base.restconf.password = v.password
    }
    return base
  }

  function mensaje (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    if (e.tipo === 'conflicto') return 'Ya hay un equipo con esa dirección o nombre de host.'
    if (e.tipo === 'no-disponible') return 'El servidor no puede guardar contraseñas RESTCONF: falta configurar su clave de cifrado.'
    if (e.tipo === 'red') return mensajePorTipo.red
    return e.message
  }

  async function guardar () {
    error.value = null
    const { valid } = (await formRef.value?.validate()) ?? { valid: false }
    if (!valid) return
    guardando.value = true
    try {
      const d = editando.value
        ? await dispositivosApi.actualizar(editando.value.id, cuerpo())
        : await dispositivosApi.crear(cuerpo())
      f.value.password = ''
      emit('saved', d)
      open.value = false
    } catch (error_) {
      error.value = mensaje(error_)
    } finally {
      guardando.value = false
    }
  }
</script>

<style scoped>
.sec {
  margin: 14px 0 10px;
  padding-top: 12px;
  border-top: 1px solid var(--line);
}

.sec:first-child {
  margin-top: 0;
  padding-top: 0;
  border-top: 0;
}

.note {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin: 6px 0 4px;
  padding: 8px 10px;
  border-radius: var(--radius);
  font-size: 12.5px;
  line-height: 1.4;
  color: var(--fg-3);
  background: rgba(var(--tint), 0.03);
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

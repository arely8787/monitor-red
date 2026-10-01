<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="d-flex align-center justify-space-between mb-5">
      <div>
        <h1 class="text-h5 font-weight-bold text-white mb-1">Dispositivos</h1>
        <div class="text-caption font-mono" style="color: #475569;">
          Inventario y monitoreo en tiempo real de nodos de red
        </div>
      </div>

      <div class="d-flex ga-2">
        <v-btn
          class="text-capitalize font-mono text-caption"
          color="#1a2b42"
          density="comfortable"
          rounded="xs"
          style="color: #0ea5e9;"
          to="/dispositivos/topologia"
          variant="flat"
        >
          <v-icon icon="mdi-sitemap-outline" start size="16"></v-icon>
          Ver topología
        </v-btn>

        <v-btn
          class="text-capitalize font-mono text-caption"
          color="#0ea5e9"
          density="comfortable"
          rounded="xs"
          style="color: #ffffff;"
          variant="flat"
          @click="add"
        >
          <v-icon icon="mdi-plus" start size="16"></v-icon>
          Agregar dispositivo
        </v-btn>
      </div>
    </div>

    <!-- Filtros y Buscador -->
    <v-card class="pa-4 mb-4" color="#0d1520" style="border-color: #1a2b42 !important;">
      <v-row dense align="center">
        <v-col cols="12" md="4">
          <v-text-field
            v-model="search"
            clearable
            density="compact"
            hide-details
            placeholder="Buscar por nombre o IP..."
            prepend-inner-icon="mdi-magnify"
            variant="outlined"
          ></v-text-field>
        </v-col>

        <v-col cols="12" md="4" sm="6">
          <v-select
            v-model="tipoFiltro"
            clearable
            density="compact"
            hide-details
            :items="[
              { title: 'Todos los tipos', value: null },
              { title: 'Routers', value: 'router' },
              { title: 'Switches', value: 'switch' },
              { title: 'Servidores', value: 'servidor' }
            ]"
            label="Tipo de dispositivo"
            variant="outlined"
          ></v-select>
        </v-col>

        <v-col cols="12" md="4" sm="6">
          <v-select
            v-model="estadoFiltro"
            clearable
            density="compact"
            hide-details
            :items="[
              { title: 'Todos los estados', value: null },
              { title: 'En línea', value: 'online' },
              { title: 'Advertencia', value: 'warning' },
              { title: 'Caído', value: 'offline' }
            ]"
            label="Estado"
            variant="outlined"
          ></v-select>
        </v-col>
      </v-row>
    </v-card>

    <!-- Tabla de Dispositivos -->
    <v-card color="#0d1520" style="border-color: #1a2b42 !important;">
      <v-data-table
        class="bg-transparent"
        :headers="headers"
        :items="filteredDispositivos"
        :search="search"
      >
        <template v-slot:item.nombre="{ item }">
          <router-link
            class="font-mono text-subtitle-2 text-decoration-none font-weight-bold"
            style="color: #0ea5e9;"
            :to="`/dispositivos/${item.id}`"
          >
            {{ item.nombre }}
          </router-link>
        </template>

        <template v-slot:item.ip="{ value }">
          <span class="font-mono text-body-2" style="color: #94a3b8;">{{ value }}</span>
        </template>

        <template v-slot:item.tipo="{ value }">
          <span class="text-capitalize text-caption font-mono" style="color: #cbd5e1;">{{ value }}</span>
        </template>

        <template v-slot:item.estado="{ value }">
          <div class="d-flex align-center ga-2">
            <span
              class="rounded-circle"
              :style="{
                width: '8px',
                height: '8px',
                backgroundColor: value === 'online' ? '#22c55e' : value === 'warning' ? '#f59e0b' : '#ef4444'
              }"
            ></span>
            <span
              class="text-caption font-weight-medium font-mono"
              :style="{
                color: value === 'online' ? '#22c55e' : value === 'warning' ? '#f59e0b' : '#ef4444'
              }"
            >
              {{ value === 'online' ? 'En línea' : value === 'warning' ? 'Advertencia' : 'Caído' }}
            </span>
          </div>
        </template>

        <template v-slot:item.cpu="{ item }">
          <span v-if="item.estado !== 'offline'" class="font-mono text-body-2" style="color: #cbd5e1;">{{ item.cpu }}%</span>
          <span v-else class="font-mono text-caption" style="color: #475569;">N/A</span>
        </template>

        <template v-slot:item.ultimoPing="{ value }">
          <span class="font-mono text-caption" style="color: #475569;">{{ value }}</span>
        </template>

        <template v-slot:item.actions="{ item }">
          <div class="d-flex ga-1 justify-end">
            <v-btn
              icon="mdi-eye-outline"
              size="x-small"
              style="color: #0ea5e9;"
              :to="`/dispositivos/${item.id}`"
              variant="text"
            ></v-btn>
            <v-btn
              icon="mdi-pencil-outline"
              size="x-small"
              style="color: #cbd5e1;"
              variant="text"
              @click="edit(item.id)"
            ></v-btn>
            <v-btn
              icon="mdi-delete-outline"
              size="x-small"
              style="color: #ef4444;"
              variant="text"
              @click="remove(item.id)"
            ></v-btn>
          </div>
        </template>

        <template v-slot:no-data>
          <div class="pa-4 text-center text-caption font-mono" style="color: #475569;">
            No se encontraron dispositivos en la lista.
          </div>
        </template>
      </v-data-table>
    </v-card>

    <!-- Diálogo Formulario Alta / Edición -->
    <v-dialog v-model="dialog" max-width="500">
      <v-card color="#0d1520" style="border-color: #1a2b42 !important;">
        <v-card-title class="pa-4 font-mono text-subtitle-1 border-b text-white" style="border-color: #1a2b42 !important;">
          {{ isEditing ? 'Editar Dispositivo' : 'Agregar Dispositivo' }}
        </v-card-title>

        <v-card-text class="pa-4">
          <v-form ref="formRef" v-model="formValid" @submit.prevent>
            <v-row dense>
              <v-col cols="12">
                <v-text-field
                  v-model="formModel.nombre"
                  label="Nombre del equipo *"
                  :rules="[v => !!v || 'El nombre es obligatorio']"
                  variant="outlined"
                ></v-text-field>
              </v-col>

              <v-col cols="12" md="6">
                <v-text-field
                  v-model="formModel.ip"
                  label="Dirección IP *"
                  :rules="[
                    v => !!v || 'La IP es obligatoria',
                    v => ipRegex.test(v) || 'Formato de IP inválido',
                    v => !ipDuplicada(v) || 'Esta IP ya está registrada'
                  ]"
                  variant="outlined"
                ></v-text-field>
              </v-col>

              <v-col cols="12" md="6">
                <v-select
                  v-model="formModel.tipo"
                  :items="[
                    { title: 'Router', value: 'router' },
                    { title: 'Switch', value: 'switch' },
                    { title: 'Servidor', value: 'servidor' }
                  ]"
                  label="Tipo de equipo"
                  variant="outlined"
                ></v-select>
              </v-col>

              <v-col cols="12">
                <v-text-field
                  v-model="formModel.ubicacion"
                  label="Ubicación física"
                  variant="outlined"
                ></v-text-field>
              </v-col>

              <v-col cols="12">
                <v-textarea
                  v-model="formModel.descripcion"
                  label="Descripción"
                  rows="2"
                  variant="outlined"
                ></v-textarea>
              </v-col>

              <v-col cols="12">
                <v-text-field
                  v-model="formModel.comunidadSnmp"
                  label="Comunidad SNMP (opcional)"
                  placeholder="ej. public"
                  variant="outlined"
                ></v-text-field>
              </v-col>
            </v-row>
          </v-form>
        </v-card-text>

        <v-divider style="border-color: #1a2b42 !important;"></v-divider>

        <v-card-actions class="pa-3">
          <v-btn class="font-mono text-caption" color="#cbd5e1" variant="plain" @click="dialog = false">Cancelar</v-btn>
          <v-spacer></v-spacer>
          <v-btn class="font-mono text-caption px-4" color="#0ea5e9" variant="flat" @click="save">Guardar</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </AppFrame>
</template>

<script lang="ts" setup>
import AppFrame from '@/components/AppFrame.vue'
import { ref, shallowRef, computed, toRef, onMounted } from 'vue'
import { dispositivos as initialDispositivos, type Dispositivo } from '@/data/mock'
import Swal from 'sweetalert2'

const listaDispositivos = ref<Dispositivo[]>([])

const search = ref('')
const tipoFiltro = ref<string | null>(null)
const estadoFiltro = ref<string | null>(null)

const dialog = shallowRef(false)
const formRef = ref()
const formValid = ref(false)

const createNewRecord = (): Partial<Dispositivo> & { descripcion?: string; comunidadSnmp?: string } => ({
  id: undefined,
  nombre: '',
  ip: '',
  tipo: 'router',
  ubicacion: '',
  descripcion: '',
  comunidadSnmp: '',
  estado: 'online',
  cpu: 0,
  ultimoPing: 'hace un momento'
})

const formModel = ref(createNewRecord())
const isEditing = toRef(() => !!formModel.value.id)

const ipRegex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/

const ipDuplicada = (ip: string) => {
  return listaDispositivos.value.some(d => d.ip === ip && d.id !== formModel.value.id)
}

const headers = [
  { title: 'NOMBRE', key: 'nombre', align: 'start' },
  { title: 'IP', key: 'ip' },
  { title: 'TIPO', key: 'tipo' },
  { title: 'ESTADO', key: 'estado' },
  { title: 'CPU', key: 'cpu', align: 'end' },
  { title: 'ÚLTIMO PING', key: 'ultimoPing' },
  { title: 'ACCIONES', key: 'actions', align: 'end', sortable: false },
] as const

onMounted(() => {
  listaDispositivos.value = [...initialDispositivos] as Dispositivo[]
})

const filteredDispositivos = computed(() => {
  return listaDispositivos.value.filter(d => {
    const matchTipo = !tipoFiltro.value || d.tipo === tipoFiltro.value
    const matchEstado = !estadoFiltro.value || d.estado === estadoFiltro.value
    return matchTipo && matchEstado
  })
})

const add = () => {
  formModel.value = createNewRecord()
  dialog.value = true
}

const edit = (id: number) => {
  const found = listaDispositivos.value.find(d => d.id === id)
  if (!found) return

  Swal.fire({
    title: '¿Editar dispositivo?',
    text: `Vas a modificar "${found.nombre}"`,
    icon: 'question',
    showCancelButton: true,
    confirmButtonText: 'Sí, editar',
    cancelButtonText: 'Cancelar',
    background: '#0d1520',
    color: '#cbd5e1',
    confirmButtonColor: '#0ea5e9'
  }).then((result) => {
    if (!result.isConfirmed) return

    formModel.value = { ...found }
    dialog.value = true
  })
}

const remove = (id: number) => {
  const index = listaDispositivos.value.findIndex(d => d.id === id)
  if (index === -1) return
  const found = listaDispositivos.value[index]

  Swal.fire({
    title: '¿Eliminar dispositivo?',
    text: `Esta acción eliminará a "${found.nombre}" (${found.ip})`,
    icon: 'warning',
    showCancelButton: true,
    confirmButtonText: 'Sí, eliminar',
    cancelButtonText: 'Cancelar',
    background: '#0d1520',
    color: '#cbd5e1',
    confirmButtonColor: '#ef4444'
  }).then((result) => {
    if (!result.isConfirmed) return

    listaDispositivos.value.splice(index, 1)

    Swal.fire({
      toast: true,
      position: 'top-end',
      icon: 'success',
      title: 'Dispositivo eliminado correctamente',
      showConfirmButton: false,
      timer: 2000,
      background: '#0d1520',
      color: '#cbd5e1'
    })
  })
}

const save = async () => {
  if (formRef.value) {
    const { valid } = await formRef.value.validate()
    if (!valid) return
  }

  Swal.fire({
    title: isEditing.value ? '¿Guardar cambios?' : '¿Agregar dispositivo?',
    text: `Se registrarán los datos de "${formModel.value.nombre}"`,
    icon: 'question',
    showCancelButton: true,
    confirmButtonText: 'Sí, guardar',
    cancelButtonText: 'Cancelar',
    background: '#0d1520',
    color: '#cbd5e1',
    confirmButtonColor: '#0ea5e9'
  }).then((result) => {
    if (!result.isConfirmed) return

    if (isEditing.value) {
      const idx = listaDispositivos.value.findIndex(d => d.id === formModel.value.id)
      if (idx !== -1) {
        listaDispositivos.value[idx] = { ...listaDispositivos.value[idx], ...formModel.value } as Dispositivo
      }
    } else {
      const nextId = listaDispositivos.value.length ? Math.max(...listaDispositivos.value.map(d => d.id)) + 1 : 1
      listaDispositivos.value.push({ ...formModel.value, id: nextId } as Dispositivo)
    }

    dialog.value = false

    Swal.fire({
      toast: true,
      position: 'top-end',
      icon: 'success',
      title: isEditing.value ? 'Dispositivo actualizado' : 'Dispositivo registrado',
      showConfirmButton: false,
      timer: 2000,
      background: '#0d1520',
      color: '#cbd5e1'
    })
  })
}
</script>
<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="mb-5">
      <h1 class="text-h5 font-weight-bold text-white mb-1">Administración</h1>
      <div class="text-caption font-mono" style="color: #475569;">
        Usuarios, roles, bitácora y configuración del sistema
      </div>
    </div>

    <!-- Pestañas -->
    <div class="d-flex ga-4 mb-4 border-b" style="border-color: #1a2b42 !important;">
      <v-btn
        v-for="tab in ['Usuarios', 'Bitácora', 'Configuración']"
        :key="tab"
        class="text-capitalize font-mono text-body-2 px-0"
        density="comfortable"
        variant="text"
        :style="{
          color: activeTab === tab ? '#0ea5e9' : '#94a3b8',
          borderBottom: activeTab === tab ? '2px solid #0ea5e9' : 'none',
          borderRadius: 0
        }"
        @click="activeTab = tab"
      >
        {{ tab }}
      </v-btn>
    </div>

    <!-- Pestaña: Usuarios -->
    <div v-if="activeTab === 'Usuarios'">
      <div class="d-flex align-center ga-3 mb-4">
        <v-text-field
          v-model="searchUsuario"
          clearable
          density="compact"
          hide-details
          placeholder="Buscar usuario..."
          style="max-width: 300px;"
          variant="outlined"
        ></v-text-field>

        <v-btn
          class="text-capitalize font-mono text-caption"
          color="#0ea5e9"
          density="comfortable"
          rounded="xs"
          style="color: #ffffff;"
          variant="flat"
          @click="dialogUsuario = true"
        >
          <v-icon icon="mdi-plus" start size="16"></v-icon>
          Agregar usuario
        </v-btn>
      </div>

      <v-card color="#0d1520" style="border-color: #1a2b42 !important;">
        <v-data-table
          class="bg-transparent"
          :headers="headersUsuarios"
          :items="filteredUsuarios"
        >
          <template v-slot:item.nombre="{ item }">
            <div class="d-flex align-center ga-2">
              <span
                class="rounded-circle d-flex align-center justify-center font-mono text-caption font-weight-bold"
                style="width: 28px; height: 28px; background-color: #0ea5e9; color: #ffffff;"
              >
                {{ item.avatar }}
              </span>
              <span class="font-weight-bold text-white">{{ item.nombre }}</span>
            </div>
          </template>

          <template v-slot:item.correo="{ value }">
            <span class="font-mono text-caption" style="color: #94a3b8;">{{ value }}</span>
          </template>

          <template v-slot:item.rol="{ value }">
            <span
              class="text-caption font-mono px-2 py-0 rounded-xs"
              style="background-color: rgba(14, 165, 233, 0.15); color: #0ea5e9;"
            >
              {{ value }}
            </span>
          </template>

          <template v-slot:item.estado="{ value }">
            <div class="d-flex align-center ga-2">
              <span
                class="rounded-circle"
                :style="{
                  width: '6px',
                  height: '6px',
                  backgroundColor: value === 'Activo' ? '#22c55e' : '#475569'
                }"
              ></span>
              <span
                class="text-caption font-mono"
                :style="{ color: value === 'Activo' ? '#22c55e' : '#475569' }"
              >
                {{ value }}
              </span>
            </div>
          </template>

          <template v-slot:item.desde="{ value }">
            <span class="font-mono text-caption" style="color: #475569;">{{ value }}</span>
          </template>

          <template v-slot:item.actions="{ item }">
            <v-select
              v-model="item.rol"
              density="compact"
              hide-details
              :items="['Administrador', 'Operador', 'Consulta']"
              prefix="Editar "
              style="max-width: 140px;"
              variant="plain"
              class="font-mono text-caption"
            ></v-select>
          </template>
        </v-data-table>
      </v-card>
    </div>

    <!-- Pestaña: Bitácora -->
    <div v-else-if="activeTab === 'Bitácora'">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <div class="text-caption font-mono" style="color: #475569;">
          Historial de auditoría y registros de acciones administrativas
        </div>
      </v-card>
    </div>

    <!-- Pestaña: Configuración -->
    <div v-else-if="activeTab === 'Configuración'">
      <v-card class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
        <div class="text-caption font-mono" style="color: #475569;">
          Parámetros globales de monitoreo y reintentos SNMP
        </div>
      </v-card>
    </div>

    <!-- Diálogo Agregar Usuario -->
    <v-dialog v-model="dialogUsuario" max-width="450">
      <v-card color="#0d1520" style="border-color: #1a2b42 !important;">
        <v-card-title class="pa-4 font-mono text-subtitle-1 border-b text-white" style="border-color: #1a2b42 !important;">
          Agregar Nuevo Usuario
        </v-card-title>
        <v-card-text class="pa-4">
          <v-text-field v-model="nuevoUsuario.nombre" label="Nombre completo *" class="mb-3" variant="outlined"></v-text-field>
          <v-text-field v-model="nuevoUsuario.correo" label="Correo electrónico *" class="mb-3" variant="outlined"></v-text-field>
          <v-select v-model="nuevoUsuario.rol" :items="['Administrador', 'Operador', 'Consulta']" label="Rol" variant="outlined"></v-select>
        </v-card-text>
        <v-divider style="border-color: #1a2b42 !important;"></v-divider>
        <v-card-actions class="pa-3">
          <v-btn class="font-mono text-caption" color="#cbd5e1" variant="plain" @click="dialogUsuario = false">Cancelar</v-btn>
          <v-spacer></v-spacer>
          <v-btn class="font-mono text-caption px-4" color="#0ea5e9" variant="flat" @click="guardarUsuario">Guardar</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </AppFrame>
</template>

<script lang="ts" setup>
import AppFrame from '@/components/AppFrame.vue'
import { ref, computed, onMounted, shallowRef } from 'vue'
import Swal from 'sweetalert2'

interface Usuario {
  id: number
  avatar: string
  nombre: string
  correo: string
  rol: 'Administrador' | 'Operador' | 'Consulta'
  estado: 'Activo' | 'Inactivo'
  desde: string
}

const activeTab = ref('Usuarios')
const searchUsuario = ref('')
const dialogUsuario = shallowRef(false)

const nuevoUsuario = ref({
  nombre: '',
  correo: '',
  rol: 'Operador' as const
})

const usuarios = ref<Usuario[]>([])

const headersUsuarios = [
  { title: 'NOMBRE', key: 'nombre' },
  { title: 'CORREO', key: 'correo' },
  { title: 'ROL', key: 'rol' },
  { title: 'ESTADO', key: 'estado' },
  { title: 'DESDE', key: 'desde' },
  { title: '', key: 'actions', sortable: false }
] as const

onMounted(() => {
  usuarios.value = [
    { id: 1, avatar: 'AS', nombre: 'Admin Sistema', correo: 'admin@empresa.mx', rol: 'Administrador', estado: 'Activo', desde: '01/01/2026' },
    { id: 2, avatar: 'CM', nombre: 'Carlos Mendoza', correo: 'c.mendoza@empresa.mx', rol: 'Operador', estado: 'Activo', desde: '15/03/2026' },
    { id: 3, avatar: 'AG', nombre: 'Ana García', correo: 'a.garcia@empresa.mx', rol: 'Operador', estado: 'Activo', desde: '15/03/2026' },
    { id: 4, avatar: 'LT', nombre: 'Luis Torres', correo: 'l.torres@empresa.mx', rol: 'Operador', estado: 'Activo', desde: '01/06/2026' },
    { id: 5, avatar: 'MR', nombre: 'María Reyes', correo: 'm.reyes@empresa.mx', rol: 'Consulta', estado: 'Activo', desde: '01/09/2026' },
    { id: 6, avatar: 'PS', nombre: 'Pedro Soto', correo: 'p.soto@empresa.mx', rol: 'Consulta', estado: 'Inactivo', desde: '01/07/2026' },
  ]
})

const filteredUsuarios = computed(() => {
  if (!searchUsuario.value) return usuarios.value
  return usuarios.value.filter(u => u.nombre.toLowerCase().includes(searchUsuario.value.toLowerCase()) || u.correo.toLowerCase().includes(searchUsuario.value.toLowerCase()))
})

const guardarUsuario = () => {
  if (!nuevoUsuario.value.nombre || !nuevoUsuario.value.correo) return

  const initials = nuevoUsuario.value.nombre.split(' ').map(n => n[0]).join('').toUpperCase().slice(0, 2)
  usuarios.value.push({
    id: usuarios.value.length + 1,
    avatar: initials || 'US',
    nombre: nuevoUsuario.value.nombre,
    correo: nuevoUsuario.value.correo,
    rol: nuevoUsuario.value.rol,
    estado: 'Activo',
    desde: '30/09/2026'
  })

  dialogUsuario.value = false

  Swal.fire({
    toast: true,
    position: 'top-end',
    icon: 'success',
    title: 'Usuario registrado',
    showConfirmButton: false,
    timer: 2000,
    background: '#0d1520',
    color: '#cbd5e1'
  })
}
</script>
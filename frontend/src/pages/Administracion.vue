<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="page-head">
      <div>
      <div class="page-eyebrow eyebrow">07 · Sistema</div>
      <h1 class="page-title">Administración</h1>
      <p class="page-sub font-serif">Quién entra y qué puede tocar.</p>
      </div>
    </div>

    <!-- Pestañas -->
    <TabBar v-model="activeTab" :tabs="['Usuarios', 'Bitácora', 'Configuración']" />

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
          color="primary"
          density="comfortable"
          style="color: #fff;"
          variant="flat"
          @click="dialogUsuario = true"
        >
          <v-icon icon="mdi-plus" start size="16"></v-icon>
          Agregar usuario
        </v-btn>
      </div>

      <v-card>
        <v-data-table
          class="bg-transparent"
          :headers="headersUsuarios"
          :items="filteredUsuarios"
        >
          <template v-slot:item.nombre="{ item }">
            <div class="d-flex align-center ga-2">
              <span
                class="d-flex align-center justify-center"
                style="width: 30px; height: 30px; border-radius: var(--radius); font: 650 11px/1 var(--font-display); color: var(--fg-1); background: linear-gradient(140deg, #2A2522, #1C1F28); box-shadow: inset 0 0 0 1px rgba(255, 77, 46, 0.25);"
              >
                {{ item.avatar }}
              </span>
              <span class="font-weight-bold text-white">{{ item.nombre }}</span>
            </div>
          </template>

          <template v-slot:item.correo="{ value }">
            <span class="font-mono text-caption" style="color: var(--fg-3);">{{ value }}</span>
          </template>

          <template v-slot:item.rol="{ value }">
            <span
              class="pill pill--plain pill--info"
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
                  backgroundColor: value === 'Activo' ? 'var(--ok)' : 'var(--fg-3)'
                }"
              ></span>
              <span
                class="text-caption font-mono"
                :style="{ color: value === 'Activo' ? 'var(--ok)' : 'var(--fg-3)' }"
              >
                {{ value }}
              </span>
            </div>
          </template>

          <template v-slot:item.desde="{ value }">
            <span class="font-mono text-caption" style="color: var(--fg-3);">{{ value }}</span>
          </template>

          <template v-slot:item.actions="{ item }">
            <v-select
              v-model="item.rol"
              density="compact"
              hide-details
              :items="['Administrador', 'Operador', 'Consulta']"
              class="ml-auto"
              style="max-width: 170px;"
              variant="solo-filled"
            ></v-select>
          </template>
        </v-data-table>
      </v-card>
    </div>

    <!-- Pestaña: Bitácora -->
    <div v-else-if="activeTab === 'Bitácora'">
      <v-card class="pa-4">
        <div class="text-caption font-mono" style="color: var(--fg-3);">
          Historial de auditoría y registros de acciones administrativas
        </div>
      </v-card>
    </div>

    <!-- Pestaña: Configuración -->
    <div v-else-if="activeTab === 'Configuración'">
      <v-card class="pa-4">
        <div class="text-caption font-mono" style="color: var(--fg-3);">
          Parámetros globales de monitoreo y reintentos SNMP
        </div>
      </v-card>
    </div>

    <!-- Diálogo Agregar Usuario -->
    <v-dialog v-model="dialogUsuario" max-width="450">
      <v-card>
        <v-card-title class="pa-4 font-mono text-subtitle-1 border-b text-white">
          Agregar Nuevo Usuario
        </v-card-title>
        <v-card-text class="pa-4">
          <v-text-field v-model="nuevoUsuario.nombre" label="Nombre completo *" class="mb-3" variant="outlined"></v-text-field>
          <v-text-field v-model="nuevoUsuario.correo" label="Correo electrónico *" class="mb-3" variant="outlined"></v-text-field>
          <v-select v-model="nuevoUsuario.rol" :items="['Administrador', 'Operador', 'Consulta']" label="Rol" variant="outlined"></v-select>
        </v-card-text>
        <v-divider></v-divider>
        <v-card-actions class="pa-3">
          <v-btn  color="secondary" variant="plain" @click="dialogUsuario = false">Cancelar</v-btn>
          <v-spacer></v-spacer>
          <v-btn  color="primary" variant="flat" @click="guardarUsuario">Guardar</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </AppFrame>
</template>

<script lang="ts" setup>
import AppFrame from '@/components/AppFrame.vue'
import TabBar from '@/components/TabBar.vue'
import { ref, computed, onMounted, shallowRef } from 'vue'
import Swal from '@/lib/swal'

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
    background: '#16181F',
    color: '#C9C3B6'
  })
}
</script>
<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="d-flex align-center justify-space-between mb-5">
      <div>
        <h1 class="text-h5 font-weight-bold text-white mb-1">Tickets</h1>
        <div class="text-caption font-mono" style="color: #475569;">
          {{ abiertosCount }} abiertos · {{ enProgresoCount }} en progreso
        </div>
      </div>

      <v-btn
        class="text-capitalize font-mono text-caption"
        color="#0ea5e9"
        density="comfortable"
        rounded="xs"
        style="color: #ffffff;"
        variant="flat"
        @click="openNuevoTicketDialog"
      >
        <v-icon icon="mdi-plus" start size="16"></v-icon>
        Nuevo ticket
      </v-btn>
    </div>

    <v-row dense>
      <!-- Columna Izquierda: Filtros y Lista de Tickets -->
      <v-col cols="12" md="6">
        <!-- Pestañas Filtro -->
        <div class="d-flex ga-1 mb-4">
          <v-btn
            v-for="f in ['Todos', 'Abiertos', 'En progreso', 'Cerrados']"
            :key="f"
            class="text-capitalize font-mono text-caption"
            :color="filtroEstado === f ? '#0ea5e9' : '#0d1520'"
            density="comfortable"
            rounded="xs"
            :style="{ color: filtroEstado === f ? '#ffffff' : '#94a3b8', border: '1px solid #1a2b42' }"
            variant="flat"
            @click="filtroEstado = f"
          >
            {{ f }}
          </v-btn>
        </div>

        <!-- Cards de Tickets -->
        <div class="d-flex flex-column ga-3">
          <v-card
            v-for="ticket in filteredTickets"
            :key="ticket.id"
            class="pa-4 cursor-pointer"
            color="#0d1520"
            :style="{
              border: selectedTicket?.id === ticket.id ? '1px solid #0ea5e9 !important' : '1px solid #1a2b42 !important'
            }"
            @click="selectedTicket = ticket"
          >
            <div class="d-flex align-center justify-space-between mb-2">
              <div class="d-flex align-center ga-2">
                <span class="font-mono text-caption font-weight-bold" style="color: #0ea5e9;">{{ ticket.codigo }}</span>
                <span
                  class="text-caption font-mono px-2 py-0 rounded-xs"
                  :style="{
                    backgroundColor: ticket.prioridad === 'Alta' ? 'rgba(239, 68, 68, 0.2)' : 'rgba(245, 158, 11, 0.2)',
                    color: ticket.prioridad === 'Alta' ? '#ef4444' : '#f59e0b'
                  }"
                >
                  {{ ticket.prioridad }}
                </span>
              </div>
              <span
                class="text-caption font-mono px-2 py-0 rounded-xs"
                :style="{
                  backgroundColor: ticket.estado === 'Abierto' ? 'rgba(239, 68, 68, 0.15)' : ticket.estado === 'En progreso' ? 'rgba(14, 165, 233, 0.15)' : 'rgba(34, 197, 94, 0.15)',
                  color: ticket.estado === 'Abierto' ? '#ef4444' : ticket.estado === 'En progreso' ? '#0ea5e9' : '#22c55e'
                }"
              >
                {{ ticket.estado }}
              </span>
            </div>

            <div class="text-subtitle-1 font-weight-bold text-white mb-1">{{ ticket.titulo }}</div>
            <div class="text-caption text-truncate mb-3" style="color: #cbd5e1; max-width: 100%;">
              {{ ticket.descripcion }}
            </div>

            <div class="d-flex align-center justify-space-between text-caption font-mono" style="color: #475569;">
              <span>Asignado: <strong style="color: #94a3b8;">{{ ticket.asignado }}</strong></span>
              <span>Vence: {{ ticket.vence }}</span>
            </div>
          </v-card>
        </div>
      </v-col>

      <!-- Columna Derecha: Detalle del Ticket Seleccionado -->
      <v-col cols="12" md="6">
        <v-card v-if="selectedTicket" class="pa-4" color="#0d1520" style="border-color: #1a2b42 !important;">
          <div class="d-flex align-center justify-space-between mb-2">
            <div class="d-flex align-center ga-2">
              <span class="font-mono text-caption font-weight-bold" style="color: #0ea5e9;">{{ selectedTicket.codigo }}</span>
              <span
                class="text-caption font-mono px-2 py-0 rounded-xs"
                :style="{
                  backgroundColor: selectedTicket.prioridad === 'Alta' ? 'rgba(239, 68, 68, 0.2)' : 'rgba(245, 158, 11, 0.2)',
                  color: selectedTicket.prioridad === 'Alta' ? '#ef4444' : '#f59e0b'
                }"
              >
                {{ selectedTicket.prioridad }}
              </span>
            </div>
            <span
              class="text-caption font-mono px-2 py-0 rounded-xs"
              :style="{
                backgroundColor: selectedTicket.estado === 'Abierto' ? 'rgba(239, 68, 68, 0.15)' : selectedTicket.estado === 'En progreso' ? 'rgba(14, 165, 233, 0.15)' : 'rgba(34, 197, 94, 0.15)',
                color: selectedTicket.estado === 'Abierto' ? '#ef4444' : selectedTicket.estado === 'En progreso' ? '#0ea5e9' : '#22c55e'
              }"
            >
              {{ selectedTicket.estado }}
            </span>
          </div>

          <h2 class="text-h6 font-weight-bold text-white mb-2">{{ selectedTicket.titulo }}</h2>
          <p class="text-body-2 mb-4" style="color: #cbd5e1;">{{ selectedTicket.descripcion }}</p>

          <v-row dense class="mb-4">
            <v-col cols="6">
              <div class="text-caption font-mono" style="color: #475569;">Asignado a</div>
              <div class="text-body-2 font-mono text-white">{{ selectedTicket.asignado }}</div>
            </v-col>
            <v-col cols="6">
              <div class="text-caption font-mono" style="color: #475569;">Creado</div>
              <div class="text-body-2 font-mono text-white">{{ selectedTicket.creado }}</div>
            </v-col>
            <v-col cols="6" class="mt-2">
              <div class="text-caption font-mono" style="color: #475569;">Vence</div>
              <div class="text-body-2 font-mono text-white">{{ selectedTicket.vence }}</div>
            </v-col>
            <v-col cols="6" class="mt-2">
              <div class="text-caption font-mono" style="color: #475569;">Estado</div>
              <div class="text-body-2 font-mono text-white">{{ selectedTicket.estado }}</div>
            </v-col>
          </v-row>

          <v-divider class="mb-4" style="border-color: #1a2b42 !important;"></v-divider>

          <div class="text-caption font-mono text-uppercase mb-3" style="color: #475569;">Bitácora de Comentarios</div>

          <div class="d-flex flex-column ga-2 mb-4">
            <v-card
              v-for="(comentario, idx) in selectedTicket.comentarios"
              :key="idx"
              class="pa-3"
              color="#090e17"
              style="border: 1px solid #1a2b42 !important;"
            >
              <div class="d-flex justify-space-between align-center mb-1">
                <span class="text-caption font-weight-bold font-mono" style="color: #0ea5e9;">{{ comentario.autor }}</span>
                <span class="text-caption font-mono" style="color: #475569;">{{ comentario.fecha }}</span>
              </div>
              <div class="text-body-2 text-white">{{ comentario.texto }}</div>
            </v-card>
          </div>

          <!-- Formulario Agregar Comentario -->
          <v-textarea
            v-model="nuevoComentario"
            density="compact"
            hide-details
            placeholder="Agregar comentario..."
            rows="2"
            variant="outlined"
            class="mb-3"
          ></v-textarea>

          <div class="d-flex ga-2">
            <v-btn
              class="text-capitalize font-mono text-caption"
              color="#0ea5e9"
              density="comfortable"
              rounded="xs"
              variant="flat"
              @click="agregarComentario"
            >
              Comentar
            </v-btn>

            <v-btn
              v-if="selectedTicket.estado !== 'Cerrado'"
              class="text-capitalize font-mono text-caption"
              color="#1a2b42"
              density="comfortable"
              rounded="xs"
              style="color: #22c55e; border: 1px solid #22c55e;"
              variant="outlined"
              @click="cerrarTicket"
            >
              Cerrar ticket
            </v-btn>
          </div>
        </v-card>
      </v-col>
    </v-row>

    <!-- Diálogo Nuevo Ticket -->
    <v-dialog v-model="dialogNuevo" max-width="500">
      <v-card color="#0d1520" style="border-color: #1a2b42 !important;">
        <v-card-title class="pa-4 font-mono text-subtitle-1 border-b text-white" style="border-color: #1a2b42 !important;">
          Nuevo Ticket de Incidencia
        </v-card-title>
        <v-card-text class="pa-4">
          <v-form ref="formTicketRef" @submit.prevent>
            <v-text-field
              v-model="nuevoTicketForm.titulo"
              label="Título *"
              class="mb-3"
              variant="outlined"
            ></v-text-field>
            <v-textarea
              v-model="nuevoTicketForm.descripcion"
              label="Descripción *"
              rows="3"
              class="mb-3"
              variant="outlined"
            ></v-textarea>
            <v-select
              v-model="nuevoTicketForm.prioridad"
              :items="['Alta', 'Media', 'Baja']"
              label="Prioridad"
              class="mb-3"
              variant="outlined"
            ></v-select>
            <v-text-field
              v-model="nuevoTicketForm.asignado"
              label="Asignado a"
              variant="outlined"
            ></v-text-field>
          </v-form>
        </v-card-text>
        <v-divider style="border-color: #1a2b42 !important;"></v-divider>
        <v-card-actions class="pa-3">
          <v-btn class="font-mono text-caption" color="#cbd5e1" variant="plain" @click="dialogNuevo = false">Cancelar</v-btn>
          <v-spacer></v-spacer>
          <v-btn class="font-mono text-caption px-4" color="#0ea5e9" variant="flat" @click="guardarNuevoTicket">Crear</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </AppFrame>
</template>

<script lang="ts" setup>
import AppFrame from '@/components/AppFrame.vue'
import { ref, computed, onMounted, shallowRef } from 'vue'
import Swal from 'sweetalert2'

interface Comentario {
  autor: string
  fecha: string
  texto: string
}

interface Ticket {
  id: number
  codigo: string
  titulo: string
  descripcion: string
  prioridad: 'Alta' | 'Media' | 'Baja'
  estado: 'Abierto' | 'En progreso' | 'Cerrado'
  asignado: string
  creado: string
  vence: string
  comentarios: Comentario[]
}

const filtroEstado = ref('Todos')
const nuevoComentario = ref('')
const dialogNuevo = shallowRef(false)

const nuevoTicketForm = ref({
  titulo: '',
  descripcion: '',
  prioridad: 'Alta' as const,
  asignado: 'Carlos Mendoza'
})

const tickets = ref<Ticket[]>([])
const selectedTicket = ref<Ticket | null>(null)

onMounted(() => {
  tickets.value = [
    {
      id: 1,
      codigo: 'TKT-001',
      titulo: 'Access-Switch-01',
      descripcion: 'Caída del switch de acceso en piso 2. Se requiere revisión física del equipo y verificación de alimentación eléctrica.',
      prioridad: 'Alta',
      estado: 'Abierto',
      asignado: 'Carlos Mendoza',
      creado: '29/09/2026 09:16',
      vence: '29/09/2026 13:00',
      comentarios: [
        { autor: 'Carlos Mendoza', fecha: '29/09/2026 09:45', texto: 'Revisando en sitio. El equipo no enciende.' }
      ]
    },
    {
      id: 2,
      codigo: 'TKT-002',
      titulo: 'Backup-Server',
      descripcion: 'CPU al 91% en servidor de respaldo. Identificar proceso responsable y liberar recursos.',
      prioridad: 'Alta',
      estado: 'En progreso',
      asignado: 'Ana García',
      creado: '29/09/2026 11:08',
      vence: '29/09/2026 15:00',
      comentarios: []
    },
    {
      id: 3,
      codigo: 'TKT-003',
      titulo: 'Dist-Switch-01',
      descripcion: 'Caída del switch de distribución en la noche. Se restableció el servicio.',
      prioridad: 'Media',
      estado: 'Cerrado',
      asignado: 'Luis Torres',
      creado: '28/09/2026 22:20',
      vence: '29/09/2026 02:00',
      comentarios: []
    }
  ]
  selectedTicket.value = tickets.value[0]
})

const abiertosCount = computed(() => tickets.value.filter(t => t.estado === 'Abierto').length)
const enProgresoCount = computed(() => tickets.value.filter(t => t.estado === 'En progreso').length)

const filteredTickets = computed(() => {
  if (filtroEstado.value === 'Todos') return tickets.value
  return tickets.value.filter(t => t.estado.toLowerCase() === filtroEstado.value.toLowerCase())
})

const agregarComentario = () => {
  if (!nuevoComentario.value.trim() || !selectedTicket.value) return

  selectedTicket.value.comentarios.push({
    autor: 'Admin Sistema',
    fecha: '30/09/2026 15:40',
    texto: nuevoComentario.value
  })

  nuevoComentario.value = ''

  Swal.fire({
    toast: true,
    position: 'top-end',
    icon: 'success',
    title: 'Comentario añadido',
    showConfirmButton: false,
    timer: 2000,
    background: '#0d1520',
    color: '#cbd5e1'
  })
}

const cerrarTicket = () => {
  if (!selectedTicket.value) return

  Swal.fire({
    title: '¿Cerrar ticket?',
    text: `Vas a marcar el ticket ${selectedTicket.value.codigo} como Cerrado.`,
    icon: 'warning',
    showCancelButton: true,
    confirmButtonText: 'Sí, cerrar',
    cancelButtonText: 'Cancelar',
    background: '#0d1520',
    color: '#cbd5e1',
    confirmButtonColor: '#22c55e'
  }).then((result) => {
    if (!result.isConfirmed) return

    selectedTicket.value!.estado = 'Cerrado'

    Swal.fire({
      toast: true,
      position: 'top-end',
      icon: 'success',
      title: 'Ticket cerrado exitosamente',
      showConfirmButton: false,
      timer: 2000,
      background: '#0d1520',
      color: '#cbd5e1'
    })
  })
}

const openNuevoTicketDialog = () => {
  nuevoTicketForm.value = { titulo: '', descripcion: '', prioridad: 'Alta', asignado: 'Carlos Mendoza' }
  dialogNuevo.value = true
}

const guardarNuevoTicket = () => {
  if (!nuevoTicketForm.value.titulo) return

  const nextId = tickets.value.length + 1
  const nuevo: Ticket = {
    id: nextId,
    codigo: `TKT-00${nextId}`,
    titulo: nuevoTicketForm.value.titulo,
    descripcion: nuevoTicketForm.value.descripcion,
    prioridad: nuevoTicketForm.value.prioridad,
    estado: 'Abierto',
    asignado: nuevoTicketForm.value.asignado,
    creado: '30/09/2026 15:41',
    vence: '30/09/2026 18:00',
    comentarios: []
  }

  tickets.value.unshift(nuevo)
  selectedTicket.value = nuevo
  dialogNuevo.value = false

  Swal.fire({
    toast: true,
    position: 'top-end',
    icon: 'success',
    title: 'Ticket creado',
    showConfirmButton: false,
    timer: 2000,
    background: '#0d1520',
    color: '#cbd5e1'
  })
}
</script>
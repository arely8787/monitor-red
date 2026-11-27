<template>
  <AppFrame>
    <!-- Encabezado -->
    <div class="page-head">
      <div>
        <div class="page-eyebrow eyebrow">04 · Operación · {{ abiertosCount }} abiertos · {{ enProgresoCount }} en progreso</div>
        <h1 class="page-title">Tickets</h1>
        <p class="page-sub font-serif">Cada problema, con nombre y dueño.</p>
      </div>

      <v-btn
        v-if="esAdmin"
        color="primary"
        density="comfortable"
        style="color: #fff;"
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
        <div class="d-flex flex-wrap ga-1 mb-4">
          <v-btn
            v-for="f in ['Todos', 'Abiertos', 'En progreso', 'Cerrados']"
            :key="f"
            :color="filtroEstado === f ? 'var(--accent)' : 'var(--ink-2)'"
            density="comfortable"
            :style="{ color: filtroEstado === f ? '#fff' : 'var(--fg-3)', border: '1px solid var(--line-strong)' }"
            variant="flat"
            @click="filtroEstado = f"
          >
            {{ f }}
          </v-btn>
        </div>

        <!-- Cards de Tickets -->
        <TransitionGroup class="d-flex flex-column ga-3 ticket-list" name="list" tag="div">
          <v-card
            v-for="ticket in filteredTickets"
            :key="ticket.id"
            class="pa-4 cursor-pointer"
            :style="{
              border: selectedTicket?.id === ticket.id ? '1px solid var(--accent) !important' : '1px solid var(--line-strong) !important'
            }"
            @click="seleccionar(ticket)"
          >
            <div class="d-flex align-center justify-space-between mb-2">
              <div class="d-flex align-center ga-2">
                <span class="font-mono text-caption font-weight-bold" style="color: var(--info);">{{ ticket.codigo }}</span>
                <span
                  class="pill"
            :class="ticket.prioridad === 'Alta' ? 'pill--crit' : 'pill--warn'"
                >
                  {{ ticket.prioridad }}
                </span>
              </div>
              <span
                class="pill"
            :class="ticket.estado === 'Abierto' ? 'pill--crit' : ticket.estado === 'En progreso' ? 'pill--info' : 'pill--ok'"
              >
                {{ ticket.estado }}
              </span>
            </div>

            <div class="text-subtitle-1 font-weight-bold text-white mb-1">{{ ticket.titulo }}</div>
            <div class="text-caption text-truncate mb-3" style="color: var(--fg-2); max-width: 100%;">
              {{ ticket.descripcion }}
            </div>

            <div class="d-flex align-center justify-space-between text-caption font-mono" style="color: var(--fg-3);">
              <span>Asignado: <strong style="color: var(--fg-3);">{{ ticket.asignado }}</strong></span>
              <span>Vence: {{ ticket.vence }}</span>
            </div>
          </v-card>
        </TransitionGroup>
      </v-col>

      <!-- Columna Derecha: Detalle del Ticket Seleccionado -->
      <v-col ref="detalleRef" cols="12" md="6">
        <Transition mode="out-in" name="swap">
          <v-card :key="selectedTicket.id" v-if="selectedTicket" class="pa-4">
            <div class="d-flex align-center justify-space-between mb-2">
              <div class="d-flex align-center ga-2">
                <span class="font-mono text-caption font-weight-bold" style="color: var(--info);">{{ selectedTicket.codigo }}</span>
                <span
                  class="pill"
              :class="selectedTicket.prioridad === 'Alta' ? 'pill--crit' : 'pill--warn'"
                >
                  {{ selectedTicket.prioridad }}
                </span>
              </div>
              <span
                class="pill"
              :class="selectedTicket.estado === 'Abierto' ? 'pill--crit' : selectedTicket.estado === 'En progreso' ? 'pill--info' : 'pill--ok'"
              >
                {{ selectedTicket.estado }}
              </span>
            </div>
  
            <h2 class="text-h6 font-weight-bold text-white mb-2">{{ selectedTicket.titulo }}</h2>
            <p class="text-body-2 mb-4" style="color: var(--fg-2);">{{ selectedTicket.descripcion }}</p>
  
            <v-row dense class="mb-4">
              <v-col cols="6">
                <div class="text-caption font-mono" style="color: var(--fg-3);">Asignado a</div>
                <div class="text-body-2 font-mono text-white">{{ selectedTicket.asignado }}</div>
              </v-col>
              <v-col cols="6">
                <div class="text-caption font-mono" style="color: var(--fg-3);">Creado</div>
                <div class="text-body-2 font-mono text-white">{{ selectedTicket.creado }}</div>
              </v-col>
              <v-col cols="6" class="mt-2">
                <div class="text-caption font-mono" style="color: var(--fg-3);">Vence</div>
                <div class="text-body-2 font-mono text-white">{{ selectedTicket.vence }}</div>
              </v-col>
              <v-col cols="6" class="mt-2">
                <div class="text-caption font-mono" style="color: var(--fg-3);">Estado</div>
                <div class="text-body-2 font-mono text-white">{{ selectedTicket.estado }}</div>
              </v-col>
            </v-row>
  
            <v-divider class="mb-4"></v-divider>
  
            <div class="text-caption font-mono text-uppercase mb-3" style="color: var(--fg-3);">Bitácora de Comentarios</div>
  
            <div class="d-flex flex-column ga-2 mb-4">
              <v-card
                v-for="(comentario, idx) in selectedTicket.comentarios"
                :key="idx"
                class="pa-3"
                color="var(--ink-1)"
                style="border: 1px solid var(--line-strong) !important;"
              >
                <div class="d-flex justify-space-between align-center mb-1">
                  <span class="text-caption font-weight-bold font-mono" style="color: var(--fg-1);">{{ comentario.autor }}</span>
                  <span class="text-caption font-mono" style="color: var(--fg-3);">{{ comentario.fecha }}</span>
                </div>
                <div class="text-body-2 text-white">{{ comentario.texto }}</div>
              </v-card>
            </div>
  
            <!-- Formulario Agregar Comentario (solo administradores) -->
            <v-textarea
              v-if="esAdmin"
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
                v-if="esAdmin"
                color="primary"
                density="comfortable"
                variant="flat"
                @click="agregarComentario"
              >
                Comentar
              </v-btn>
  
              <v-btn
                v-if="esAdmin && selectedTicket.estado !== 'Cerrado'"
                class="btn-ghost"
                density="comfortable"
                style="color: var(--ok); border: 1px solid var(--ok);"
                variant="outlined"
                @click="cerrarTicket"
              >
                Cerrar ticket
              </v-btn>
            </div>
          </v-card>
        </Transition>
      </v-col>
    </v-row>

    <!-- Diálogo Nuevo Ticket -->
    <v-dialog v-model="dialogNuevo" max-width="500">
      <v-card>
        <v-card-title class="pa-4 font-mono text-subtitle-1 border-b text-white">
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
        <v-divider></v-divider>
        <v-card-actions class="pa-3">
          <v-btn  color="secondary" variant="plain" @click="dialogNuevo = false">Cancelar</v-btn>
          <v-spacer></v-spacer>
          <v-btn  color="primary" variant="flat" @click="guardarNuevoTicket">Crear</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </AppFrame>
</template>

<script lang="ts" setup>
import { useSesion } from '@/composables/useSesion'
import AppFrame from '@/components/AppFrame.vue'
import { ref, computed, onMounted, shallowRef , nextTick } from 'vue'
import { scrollToElement } from '@/composables/useSmoothScroll'
import Swal from '@/lib/swal'

// El lector consulta; solo el administrador modifica (el backend también lo exige).
const { esAdmin } = useSesion()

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

/* En el teléfono el detalle queda debajo de la lista: al elegir, se baja a él. */
const detalleRef = ref<{ $el: HTMLElement }>()
function seleccionar (item: Ticket) {
  selectedTicket.value = item
  if (window.innerWidth >= 960) return
  nextTick(() => {
    const el = detalleRef.value?.$el
    if (el) scrollToElement(el, -72)
  })
}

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
    background: '#16181F',
    color: '#C9C3B6'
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
    background: '#16181F',
    color: '#C9C3B6',
    confirmButtonColor: '#3DCF8E'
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
      background: '#16181F',
      color: '#C9C3B6'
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
    background: '#16181F',
    color: '#C9C3B6'
  })
}
</script>
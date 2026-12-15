<template>
  <AppFrame>
    <div class="page-head">
      <div>
        <div class="page-eyebrow eyebrow">
          07 · Sistema · {{ puedeOperar ? 'todos los destinatarios' : 'tus mensajes' }}
          <template v-if="actualizado"> · actualizado {{ hace(new Date(actualizado).toISOString(), ahora) }}</template>
        </div>

        <h1 class="page-title">Historial WhatsApp</h1>
        <p class="page-sub font-serif">Lo que la red avisó, y qué se hizo al respecto.</p>
      </div>

      <v-btn class="btn-ghost" density="comfortable" :loading="actualizando && estado === 'listo'" @click="actualizarAhora">
        <v-icon icon="mdi-refresh" size="16" start />
        Actualizar
      </v-btn>
    </div>

    <p v-if="errorRefresco" class="note is-warn refresh-warn">
      <v-icon icon="mdi-sync-alert" size="15" />
      No pudimos actualizar: {{ errorRefresco }} Mostramos los últimos datos recibidos.
    </p>

    <!-- Filtros: viajan al backend, no se aplican sobre una sola página. -->
    <div class="toolbar">
      <v-text-field
        v-model="desde"
        class="toolbar__field"
        clearable
        density="compact"
        hide-details
        label="Desde"
        :max="hoy"
        :min="minimo"
        persistent-placeholder
        type="date"
      />

      <v-text-field
        v-model="hasta"
        class="toolbar__field"
        clearable
        density="compact"
        hide-details
        label="Hasta"
        :max="hoy"
        :min="minimo"
        persistent-placeholder
        type="date"
      />

      <v-select
        v-model="filtroNivel"
        class="toolbar__field"
        clearable
        density="compact"
        hide-details
        :items="opciones(nivelInfo)"
        label="Nivel"
      />

      <v-select
        v-model="filtroEnvio"
        class="toolbar__field"
        clearable
        density="compact"
        hide-details
        :items="opciones(envioInfo)"
        label="Envío"
      />

      <v-select
        v-model="filtroAtencion"
        class="toolbar__field"
        clearable
        density="compact"
        hide-details
        :items="opciones(atencionInfo)"
        label="Atención"
      />
    </div>

    <p v-if="errorFechas" class="note is-warn refresh-warn" role="alert">
      <v-icon icon="mdi-calendar-alert" size="15" />
      {{ errorFechas }}
    </p>

    <v-card v-if="estado === 'error'" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title">No pudimos cargar el historial.</div>
      <p class="state__text">{{ error }}</p>
      <v-btn class="btn-ghost" @click="vuelta(true)">Reintentar</v-btn>
    </v-card>

    <v-card v-else-if="estado === 'listo' && items.length === 0" class="state">
      <template v-if="hayFiltros">
        <v-icon class="state__icon" icon="mdi-filter-off-outline" size="28" />
        <div class="state__title">Ninguna notificación coincide con el filtro.</div>
        <v-btn class="btn-ghost" @click="quitarFiltros">Quitar filtros</v-btn>
      </template>

      <template v-else>
        <v-icon class="state__icon" icon="mdi-whatsapp" size="28" />
        <div class="state__title">Todavía no hay notificaciones.</div>

        <p class="state__text">
          Cuando una alerta se abra o se resuelva, aquí quedará el mensaje de WhatsApp que se envió{{ puedeOperar ? '' : ' a tu número' }}.
        </p>

        <v-btn v-if="!puedeOperar" class="btn-ghost" to="/perfil">Revisar mi número</v-btn>
      </template>
    </v-card>

    <v-card v-else>
      <v-data-table
        class="bg-transparent wa-table"
        :headers="headers"
        hide-default-footer
        :items="items"
        :items-per-page="-1"
        :loading="estado === 'cargando'"
        @click:row="(_: Event, { item }: { item: RegistroWhatsapp }) => abrir(item.id)"
      >
        <template #loading>
          <div class="skeleton">
            <span v-for="i in 5" :key="i" class="skeleton__row" :style="{ '--i': i }" />
          </div>
        </template>

        <template #item.creadoEn="{ item }">
          <span class="when font-mono" :title="hace(item.creadoEn, ahora)">
            <span class="nw">{{ fechaCorta(item.creadoEn).split(', ')[0] }},</span> <span class="nw">{{ fechaCorta(item.creadoEn).split(', ')[1] }}</span>
          </span>
        </template>

        <template #item.nivel="{ item }">
          <span class="pill" :class="`pill--${nivelInfo[item.nivel].tono}`">{{ nivelInfo[item.nivel].label }}</span>
        </template>

        <template #item.dispositivo="{ item }">
          <span class="dev">{{ item.dispositivo ?? '—' }}</span>
        </template>

        <template #item.descripcion="{ item }">
          <span class="desc">{{ item.descripcion }}</span>
        </template>

        <template #item.destinatario="{ item }">
          <span class="two">
            <span>{{ item.usuarioNombre ?? 'Usuario eliminado' }}</span>
            <span class="two__sub font-mono">{{ item.telefono }}</span>
          </span>
        </template>

        <template #item.estadoEnvio="{ item }">
          <span class="pill" :class="`pill--${envioInfo[item.estadoEnvio].tono}`" :title="item.ultimoError ?? undefined">
            {{ envioInfo[item.estadoEnvio].label }}
          </span>
        </template>

        <template #item.estadoAtencion="{ item }">
          <span class="pill" :class="`pill--${atencionInfo[item.estadoAtencion].tono}`">{{ atencionInfo[item.estadoAtencion].label }}</span>
        </template>

        <template #item.actions="{ item }">
          <div class="row-actions d-flex ga-1 justify-end">
            <v-btn
              aria-label="Ver mensaje"
              icon="mdi-eye-outline"
              size="x-small"
              variant="text"
              @click.stop="abrir(item.id)"
            />

            <v-btn
              aria-label="Editar nota y estado de atención"
              icon="mdi-pencil-outline"
              size="x-small"
              variant="text"
              @click.stop="abrirEdicion(item)"
            />

            <v-btn
              v-if="esAdmin"
              aria-label="Eliminar del historial"
              icon="mdi-trash-can-outline"
              :loading="eliminando === item.id"
              size="x-small"
              variant="text"
              @click.stop="eliminar(item)"
            />
          </div>
        </template>
      </v-data-table>

      <div v-if="siguiente !== null && estado === 'listo'" class="more">
        <v-btn class="btn-ghost" :disabled="actualizando" :loading="cargandoMas" @click="cargarMas">Cargar más</v-btn>
      </div>
    </v-card>

    <p class="note">
      <v-icon icon="mdi-history" size="15" />
      El historial guarda los últimos 3 meses; lo anterior se borra solo.
    </p>

    <!-- ───────── Ver ───────── -->
    <v-dialog v-model="dlgVer" max-width="560">
      <v-card>
        <v-card-text v-if="detalle.estado === 'cargando'">
          <div class="skeleton" style="padding: 0;">
            <span v-for="i in 3" :key="i" class="skeleton__row" :style="{ '--i': i }" />
          </div>
        </v-card-text>

        <template v-else-if="detalle.estado === 'error'">
          <v-card-title>No pudimos abrir la notificación</v-card-title>
          <v-card-text><p class="state__text">{{ detalle.error }}</p></v-card-text>

          <v-card-actions>
            <v-spacer />
            <v-btn color="secondary" variant="plain" @click="dlgVer = false">Cerrar</v-btn>
          </v-card-actions>
        </template>

        <template v-else-if="detalle.item">
          <v-card-title class="dlg-title">
            <span>Notificación #{{ detalle.item.id }}</span>
            <span class="pill" :class="`pill--${nivelInfo[detalle.item.nivel].tono}`">{{ nivelInfo[detalle.item.nivel].label }}</span>
          </v-card-title>

          <v-card-text>
            <div class="chat">
              <div class="bubble">
                <p class="bubble__text">{{ detalle.item.mensaje }}</p>

                <span class="bubble__meta">
                  {{ horaCorta(detalle.item.enviadoEn ?? detalle.item.creadoEn) }}
                  <v-icon :aria-label="envioInfo[detalle.item.estadoEnvio].label" :icon="envioInfo[detalle.item.estadoEnvio].icono" size="14" />
                </span>
              </div>
            </div>

            <p v-if="detalle.item.ultimoError" class="note" :class="detalle.item.estadoEnvio === 'fallido' ? 'is-crit' : 'is-warn'">
              <v-icon icon="mdi-alert-circle-outline" size="15" />
              <span>{{ detalle.item.estadoEnvio === 'fallido' ? 'No se envió.' : 'El último intento falló; se reintentará solo.' }} {{ detalle.item.ultimoError }}</span>
            </p>

            <dl class="facts">
              <div>
                <dt class="eyebrow">Dispositivo</dt>

                <dd>
                  <router-link v-if="detalle.item.deviceId !== null" class="facts__link" :to="`/dispositivos/${detalle.item.deviceId}`">
                    {{ detalle.item.dispositivo }} <v-icon icon="mdi-arrow-right" size="13" />
                  </router-link>

                  <template v-else>{{ detalle.item.dispositivo ?? '—' }}</template>
                </dd>
              </div>

              <div>
                <dt class="eyebrow">Alerta</dt>

                <dd>
                  <router-link v-if="detalle.item.alertaId !== null" class="facts__link" :to="`/alertas?estado=todas&alerta=${detalle.item.alertaId}`">
                    Alerta #{{ detalle.item.alertaId }} <v-icon icon="mdi-arrow-right" size="13" />
                  </router-link>

                  <template v-else>Sin alerta</template>
                </dd>
              </div>

              <div>
                <dt class="eyebrow">Destinatario</dt>

                <dd>
                  {{ detalle.item.usuarioNombre ?? 'Usuario eliminado' }}
                  <span class="facts__hint font-mono">{{ detalle.item.telefono }}</span>
                </dd>
              </div>

              <div>
                <dt class="eyebrow">Envío</dt>

                <dd>
                  <span class="pill" :class="`pill--${envioInfo[detalle.item.estadoEnvio].tono}`">{{ envioInfo[detalle.item.estadoEnvio].label }}</span>
                  <span class="facts__hint">{{ detalle.item.intentos === 1 ? '1 intento' : `${detalle.item.intentos} intentos` }}</span>
                </dd>
              </div>

              <div>
                <dt class="eyebrow">Creada</dt>
                <dd class="font-mono">{{ fechaCorta(detalle.item.creadoEn) }}</dd>
              </div>

              <div>
                <dt class="eyebrow">Enviada</dt>
                <dd class="font-mono">{{ fechaCorta(detalle.item.enviadoEn) || '—' }}</dd>
              </div>

              <div>
                <dt class="eyebrow">Atención</dt>

                <dd>
                  <span class="pill" :class="`pill--${atencionInfo[detalle.item.estadoAtencion].tono}`">{{ atencionInfo[detalle.item.estadoAtencion].label }}</span>
                </dd>
              </div>

              <div>
                <dt class="eyebrow">Última actualización</dt>
                <dd class="font-mono">{{ fechaCorta(detalle.item.actualizadoEn) }}</dd>
              </div>

              <div class="facts__full">
                <dt class="eyebrow">Nota</dt>
                <dd class="pre">{{ detalle.item.nota || 'Sin nota.' }}</dd>
              </div>

              <div v-if="detalle.item.idExterno" class="facts__full">
                <dt class="eyebrow">ID de Meta</dt>
                <dd class="font-mono pre">{{ detalle.item.idExterno }}</dd>
              </div>
            </dl>
          </v-card-text>

          <v-card-actions>
            <v-btn color="secondary" variant="plain" @click="dlgVer = false">Cerrar</v-btn>
            <v-spacer />
            <v-btn v-if="esAdmin" class="btn-ghost" :loading="eliminando === detalle.item.id" @click="eliminar(detalle.item)">Eliminar</v-btn>
            <v-btn color="primary" @click="abrirEdicion(detalle.item)">Editar</v-btn>
          </v-card-actions>
        </template>
      </v-card>
    </v-dialog>

    <!-- ───────── Editar ───────── -->
    <v-dialog v-model="dlgEditar" max-width="460" :persistent="guardando">
      <v-card v-if="editando">
        <v-card-title>Seguimiento de la notificación #{{ editando.id }}</v-card-title>

        <v-card-text>
          <p class="edit-ctx">{{ editando.dispositivo ?? 'Sin dispositivo' }} · {{ editando.descripcion }}</p>

          <v-select
            v-model="form.estadoAtencion"
            class="mb-2"
            :disabled="guardando"
            :items="opciones(atencionInfo)"
            label="Estado de atención"
          />

          <v-textarea
            v-model="form.nota"
            auto-grow
            counter="2000"
            :disabled="guardando"
            label="Nota (qué se revisó, qué falta)"
            rows="3"
            :rules="[reglaNota]"
          />

          <p class="edit-hint">El mensaje enviado no se puede cambiar: es el registro de lo que se mandó.</p>

          <p v-if="errorForm" class="note is-crit" role="alert">
            <v-icon icon="mdi-alert-circle-outline" size="15" />{{ errorForm }}
          </p>
        </v-card-text>

        <v-card-actions>
          <v-btn color="secondary" :disabled="guardando" variant="plain" @click="dlgEditar = false">Cancelar</v-btn>
          <v-spacer />
          <v-btn color="primary" :disabled="reglaNota(form.nota) !== true" :loading="guardando" @click="guardar">Guardar cambios</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </AppFrame>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { atencionInfo, type DetalleWhatsapp, envioInfo, type EstadoAtencion, type EstadoEnvio, type FiltrosWhatsapp, historialWhatsappApi, type NivelAviso, nivelInfo, type RegistroWhatsapp } from '@/api/historialWhatsapp'
  import AppFrame from '@/components/AppFrame.vue'
  import { useSesion } from '@/composables/useSesion'
  import Swal from '@/lib/swal'
  import { fechaCorta, hace } from '@/lib/tiempo'

  /*
   * Historial de WhatsApp (docs/API_CONTRACT.md). Mismo patrón que Alertas:
   * filtros y detalle en la URL, cursor con "cargar más" y sondeo cada 30 s.
   * El backend decide qué filas ve cada quien y quién puede eliminar.
   */

  const INTERVALO_MS = 30_000
  const PAGINAS_MAX = 20

  const sesion = useSesion()
  const { esAdmin, puedeOperar } = sesion
  const route = useRoute()
  const router = useRouter()

  const headers = [
    { title: 'Fecha y hora', key: 'creadoEn', sortable: false },
    { title: 'Nivel', key: 'nivel', sortable: false },
    { title: 'Dispositivo', key: 'dispositivo', sortable: false },
    { title: 'Descripción', key: 'descripcion', sortable: false },
    { title: 'Destinatario', key: 'destinatario', sortable: false },
    { title: 'Envío', key: 'estadoEnvio', sortable: false },
    { title: 'Atención', key: 'estadoAtencion', sortable: false },
    { title: '', key: 'actions', sortable: false, align: 'end' },
  ] as const

  const opciones = (info: Record<string, { label: string }>) => Object.entries(info).map(([value, i]) => ({ title: i.label, value }))

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  const horaCorta = (iso: string) => fechaCorta(iso).split(', ').at(-1)

  /* ───── Filtros en la URL ───── */
  const q = (k: string) => (typeof route.query[k] === 'string' ? route.query[k] as string : '')

  function ponerQuery (cambios: Record<string, string | null | undefined>) {
    const query = { ...route.query }
    for (const [k, v] of Object.entries(cambios)) {
      if (v) query[k] = v
      else delete query[k]
    }
    router.replace({ query })
  }

  function filtro<T extends string> (clave: string, info: Record<T, unknown>) {
    return computed<T | null>({
      get: () => (Object.hasOwn(info, q(clave)) ? q(clave) as T : null),
      set: v => ponerQuery({ [clave]: v }),
    })
  }
  const filtroNivel = filtro<NivelAviso>('nivel', nivelInfo)
  const filtroEnvio = filtro<EstadoEnvio>('envio', envioInfo)
  const filtroAtencion = filtro<EstadoAtencion>('atencion', atencionInfo)

  /* Fechas: días locales (AAAA-MM-DD), dentro de los últimos 3 meses. */
  const dia = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
  const ahora = ref(Date.now())
  const hoy = computed(() => dia(new Date(ahora.value)))
  const minimo = computed(() => {
    const d = new Date(ahora.value)
    return dia(new Date(d.getFullYear(), d.getMonth(), d.getDate() - 90))
  })

  // Copia local: mientras se escribe una fecha incompleta no se toca el filtro.
  const desde = ref<string | null>(q('desde') || null)
  const hasta = ref<string | null>(q('hasta') || null)
  const errorFechas = computed(() => {
    for (const f of [desde.value, hasta.value]) {
      if (f && (!/^\d{4}-\d{2}-\d{2}$/.test(f) || f < minimo.value || f > hoy.value)) {
        return 'Elige fechas de los últimos 3 meses: es lo que guarda el historial.'
      }
    }
    return desde.value && hasta.value && desde.value > hasta.value ? 'La fecha «Desde» debe ser anterior o igual a «Hasta».' : ''
  })
  /** Último rango válido: con un error en las fechas se conserva la lista que ya se ve. */
  const rango = ref<{ desde: string | null, hasta: string | null }>({ desde: null, hasta: null })
  watch([desde, hasta], () => {
    const nuevo = { desde: desde.value || null, hasta: hasta.value || null }
    if (errorFechas.value || (nuevo.desde === rango.value.desde && nuevo.hasta === rango.value.hasta)) return
    rango.value = nuevo
    ponerQuery(rango.value)
  })
  if (!errorFechas.value) rango.value = { desde: desde.value, hasta: hasta.value }

  const filtrosApi = computed<FiltrosWhatsapp>(() => ({
    desde: rango.value.desde ? new Date(`${rango.value.desde}T00:00:00`).toISOString() : undefined,
    hasta: rango.value.hasta ? new Date(`${rango.value.hasta}T23:59:59.999`).toISOString() : undefined,
    nivel: filtroNivel.value ?? undefined,
    estadoEnvio: filtroEnvio.value ?? undefined,
    estadoAtencion: filtroAtencion.value ?? undefined,
  }))
  const hayFiltros = computed(() => Object.values(filtrosApi.value).some(v => v !== undefined))

  function quitarFiltros () {
    desde.value = null
    hasta.value = null
    rango.value = { desde: null, hasta: null }
    ponerQuery({ desde: null, hasta: null, nivel: null, envio: null, atencion: null })
  }

  /* ───── Datos ───── */
  const items = ref<RegistroWhatsapp[]>([])
  const siguiente = ref<number | null>(null)
  const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const error = ref('')
  const errorRefresco = ref('')
  const actualizado = ref<number | null>(null)
  const actualizando = ref(false)
  const cargandoMas = ref(false)

  let ctrl: AbortController | null = null
  let timer: number | undefined
  let reloj: number | undefined
  let generacion = 0
  let vivo = true

  /** Trae la primera página o, con `hastaId`, todo lo que ya estaba cargado. */
  async function recorrer (f: FiltrosWhatsapp, hastaId: number | null, signal: AbortSignal) {
    const out: RegistroWhatsapp[] = []
    let cursor: number | null = null
    for (let i = 0; i < PAGINAS_MAX; i++) {
      const p = await historialWhatsappApi.pagina({ ...f, cursor, limit: hastaId === null ? 50 : 100 }, signal)
      out.push(...p.items)
      cursor = p.nextCursor
      const ultimo = p.items.at(-1)?.id
      if (cursor === null || hastaId === null || ultimo === undefined || ultimo <= hastaId) break
    }
    return { items: out, siguiente: cursor }
  }

  async function vuelta (reiniciar = false) {
    if (!vivo || sesion.estado.value !== 'autenticado') return
    if (!reiniciar && (actualizando.value || cargandoMas.value)) {
      programar()
      return
    }
    ctrl?.abort()
    const mia = ++generacion
    ctrl = new AbortController()
    const signal = ctrl.signal
    clearTimeout(timer)
    actualizando.value = true
    if (reiniciar) {
      estado.value = 'cargando'
      items.value = []
      siguiente.value = null
      errorRefresco.value = ''
    }
    try {
      const lista = await recorrer(filtrosApi.value, items.value.at(-1)?.id ?? null, signal)
      if (mia !== generacion) return
      items.value = lista.items
      siguiente.value = lista.siguiente
      estado.value = 'listo'
      errorRefresco.value = ''
      actualizado.value = Date.now()
    } catch (error_) {
      if (mia !== generacion || signal.aborted) return
      if (estado.value === 'listo') {
        errorRefresco.value = textoError(error_)
      } else {
        error.value = textoError(error_)
        estado.value = 'error'
      }
    } finally {
      if (mia === generacion) {
        actualizando.value = false
        programar()
      }
    }
  }

  function programar () {
    clearTimeout(timer)
    if (vivo && !document.hidden) timer = window.setTimeout(() => vuelta(), INTERVALO_MS)
  }

  function actualizarAhora () {
    if (estado.value !== 'listo') vuelta(true)
    else if (!actualizando.value) vuelta()
  }

  async function cargarMas () {
    if (siguiente.value === null || actualizando.value) return
    cargandoMas.value = true
    const mia = generacion
    try {
      const p = await historialWhatsappApi.pagina({ ...filtrosApi.value, cursor: siguiente.value, limit: 50 })
      if (mia !== generacion) return
      items.value.push(...p.items)
      siguiente.value = p.nextCursor
    } catch (error_) {
      Swal.fire({ toast: true, icon: 'error', title: textoError(error_) })
    } finally {
      cargandoMas.value = false
    }
  }

  function onVisible () {
    if (document.hidden) clearTimeout(timer)
    else if (!actualizado.value || Date.now() - actualizado.value >= INTERVALO_MS) vuelta()
    else programar()
  }

  function detener () {
    vivo = false
    clearTimeout(timer)
    ctrl?.abort()
    ctrlDetalle?.abort()
  }

  watch(() => sesion.estado.value, e => {
    if (e !== 'autenticado') detener()
  })
  watch(() => JSON.stringify(filtrosApi.value), () => vuelta(true))

  onMounted(() => {
    vuelta(true)
    document.addEventListener('visibilitychange', onVisible)
    reloj = window.setInterval(() => (ahora.value = Date.now()), 15_000)
  })
  onBeforeUnmount(() => {
    detener()
    document.removeEventListener('visibilitychange', onVisible)
    clearInterval(reloj)
  })

  /* ───── Ver (?ver=ID) ───── */
  const detalle = reactive<{ estado: 'cerrado' | 'cargando' | 'listo' | 'error', item: DetalleWhatsapp | null, error: string }>(
    { estado: 'cerrado', item: null, error: '' },
  )
  let ctrlDetalle: AbortController | null = null

  const dlgVer = computed({
    get: () => detalle.estado !== 'cerrado',
    set: v => {
      if (!v) ponerQuery({ ver: null })
    },
  })
  const abrir = (id: number) => ponerQuery({ ver: String(id) })

  watch(() => q('ver'), async v => {
    ctrlDetalle?.abort()
    if (!/^\d+$/.test(v)) {
      detalle.estado = 'cerrado'
      return
    }
    ctrlDetalle = new AbortController()
    const signal = ctrlDetalle.signal
    detalle.estado = 'cargando'
    try {
      const d = await historialWhatsappApi.obtener(Number(v), signal)
      if (signal.aborted) return
      detalle.item = d
      detalle.estado = 'listo'
      reemplazar(d)
    } catch (error_) {
      if (signal.aborted) return
      const noExiste = error_ instanceof ApiError && error_.tipo === 'no-encontrado'
      if (noExiste) quitar(Number(v))
      detalle.error = noExiste ? `No existe la notificación #${v}. Puede que se haya eliminado.` : textoError(error_)
      detalle.estado = 'error'
    }
  }, { immediate: true })

  function reemplazar (d: DetalleWhatsapp) {
    const i = items.value.findIndex(x => x.id === d.id)
    if (i !== -1) items.value[i] = d
    if (detalle.item?.id === d.id) detalle.item = d
  }

  function quitar (id: number) {
    items.value = items.value.filter(x => x.id !== id)
  }

  /* ───── Editar ───── */
  const editando = ref<RegistroWhatsapp | null>(null)
  const dlgEditar = ref(false)
  const guardando = ref(false)
  const errorForm = ref('')
  const form = reactive<{ estadoAtencion: EstadoAtencion, nota: string }>({ estadoAtencion: 'sin_revisar', nota: '' })
  // El backend cuenta caracteres Unicode, no unidades UTF-16.
  const reglaNota = (v: string) => [...(v ?? '').trim()].length <= 2000 || 'Hasta 2000 caracteres.'

  function abrirEdicion (r: RegistroWhatsapp) {
    editando.value = r
    form.estadoAtencion = r.estadoAtencion
    form.nota = r.nota
    errorForm.value = ''
    dlgEditar.value = true
  }

  async function guardar () {
    const r = editando.value
    if (!r) return
    guardando.value = true
    errorForm.value = ''
    try {
      reemplazar(await historialWhatsappApi.editar(r.id, { estadoAtencion: form.estadoAtencion, nota: form.nota ?? '' }))
      dlgEditar.value = false
      Swal.fire({ toast: true, icon: 'success', title: 'Seguimiento guardado' })
      // Con un filtro de atención, la fila puede dejar de coincidir.
      if (filtroAtencion.value) vuelta(true)
    } catch (error_) {
      errorForm.value = textoError(error_)
    } finally {
      guardando.value = false
    }
  }

  /* ───── Eliminar (solo admin; el backend también lo exige) ───── */
  const eliminando = ref<number | null>(null)

  async function eliminar (r: RegistroWhatsapp) {
    const res = await Swal.fire({
      title: '¿Eliminar esta notificación del historial?',
      text: 'Si está pendiente, se cancela el envío.',
      icon: 'warning',
      showCancelButton: true,
      confirmButtonText: 'Sí, eliminar',
      cancelButtonText: 'Cancelar',
      confirmButtonColor: '#FF5D73',
    })
    if (!res.isConfirmed) return
    eliminando.value = r.id
    try {
      await historialWhatsappApi.eliminar(r.id)
      quitar(r.id)
      if (q('ver') === String(r.id)) dlgVer.value = false
      Swal.fire({ toast: true, icon: 'success', title: 'Notificación eliminada' })
    } catch (error_) {
      if (error_ instanceof ApiError && error_.tipo === 'no-encontrado') {
        quitar(r.id)
        if (q('ver') === String(r.id)) dlgVer.value = false
      }
      Swal.fire({ title: 'No se pudo eliminar', text: textoError(error_), icon: 'error', confirmButtonText: 'Entendido' })
    } finally {
      eliminando.value = null
    }
  }
</script>

<style scoped>
.refresh-warn {
  margin: -4px 0 16px;
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 14px;
  margin-bottom: 16px;
}

.toolbar__field {
  flex: 1 1 160px;
  min-width: 150px;
  max-width: 220px;
}

/* ── Celdas ── */
.when {
  font-size: 12.5px;
  color: var(--fg-2);
}

.nw {
  white-space: nowrap;
}

.dev {
  font-weight: 600;
  color: var(--fg-1);
}

.desc {
  display: -webkit-box;
  overflow: hidden;
  max-width: 320px;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
}

.two {
  display: inline-flex;
  flex-direction: column;
  gap: 2px;
}

.two__sub {
  font-size: 11px;
  color: var(--fg-4);
  white-space: nowrap;
}

.wa-table :deep(tbody tr) {
  cursor: pointer;
}

.more {
  display: flex;
  justify-content: center;
  padding: 14px;
  border-top: 1px solid var(--line);
}

/* Entre tableta y escritorio chico: celdas más juntas. */
@media (min-width: 600px) and (max-width: 1280px) {
  .wa-table :deep(th),
  .wa-table :deep(td) {
    padding-inline: 8px !important;
  }
}

/* ── Burbuja: colores propios de WhatsApp en cada tema ── */
.chat {
  --wa-bg: #0B141A;
  --wa-bubble: #005C4B;
  --wa-fg: #E9EDEF;
  --wa-meta: rgba(233, 237, 239, 0.65);

  display: flex;
  justify-content: flex-end;
  margin-bottom: 18px;
  padding: 18px 16px;
  border-radius: var(--radius);
  background: var(--wa-bg);
}

:root[data-tema="claro"] .chat {
  --wa-bg: #EFEAE2;
  --wa-bubble: #D9FDD3;
  --wa-fg: #111B21;
  --wa-meta: #54656F;
}

.bubble {
  position: relative;
  max-width: 92%;
  padding: 8px 10px 6px;
  border-radius: 8px 0 8px 8px;
  background: var(--wa-bubble);
  color: var(--wa-fg);
  box-shadow: 0 1px 1px rgba(0, 0, 0, 0.16);
}

.bubble::after {
  content: '';
  position: absolute;
  top: 0;
  right: -8px;
  border-top: 8px solid var(--wa-bubble);
  border-right: 8px solid transparent;
}

.bubble__text {
  margin: 0;
  font-size: 14px;
  line-height: 1.45;
  white-space: pre-line;
  overflow-wrap: anywhere;
}

.bubble__meta {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
  margin-top: 2px;
  font-size: 11px;
  color: var(--wa-meta);
}

/* ── Detalle ── */
.dlg-title {
  display: flex !important;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.facts {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px 20px;
  margin: 16px 0 0;
}

.facts > div {
  min-width: 0;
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
  line-height: 1.45;
  color: var(--fg-1);
}

.facts dd.font-mono {
  font-size: 12.5px;
}

.facts__hint {
  display: block;
  margin-top: 3px;
  font-size: 12px;
  color: var(--fg-3);
}

.facts__link {
  color: var(--info);
  text-decoration: none;
}

.facts__link:hover {
  text-decoration: underline;
}

.pre {
  white-space: pre-line;
  overflow-wrap: anywhere;
}

.edit-ctx {
  margin: 0 0 16px;
  font-size: 13px;
  color: var(--fg-3);
}

.edit-hint {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--fg-3);
}

@media (max-width: 599px) {
  .toolbar__field {
    flex: 1 1 calc(50% - 7px);
    min-width: 130px;
    max-width: none;
  }

  .two {
    align-items: flex-end;
  }
}
</style>

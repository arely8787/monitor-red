<template>
  <AppFrame>
    <router-link class="back link-arrow" to="/dispositivos">
      <v-icon icon="mdi-arrow-left" size="14" /> Dispositivos
    </router-link>

    <!-- Cargando -->
    <div v-if="carga === 'cargando'" class="skeleton" style="padding: 0;">
      <span v-for="i in 4" :key="i" class="skeleton__row" :style="{ '--i': i, height: i === 1 ? '64px' : '120px' }" />
    </div>

    <!-- No existe -->
    <v-card v-else-if="carga === 'no-existe'" class="state">
      <v-icon class="state__icon" icon="mdi-help-network-outline" size="28" />
      <div class="state__title">Ese equipo no existe.</div>
      <p class="state__text">Quizá lo eliminaron o el enlace está mal. Vuelve al inventario para elegir otro.</p>
      <v-btn class="btn-ghost" to="/dispositivos">Ir a Dispositivos</v-btn>
    </v-card>

    <!-- Error -->
    <v-card v-else-if="carga === 'error'" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title">No pudimos cargar este equipo.</div>
      <p class="state__text">{{ errorCarga }}</p>
      <v-btn class="btn-ghost" @click="cargar">Reintentar</v-btn>
    </v-card>

    <template v-else-if="d">
      <!-- Encabezado -->
      <div class="page-head">
        <div>
          <div class="page-eyebrow eyebrow">{{ tipoLabel[d.tipo] }} · {{ metodoLabel[d.metodo] }}</div>
          <h1 class="page-title">{{ d.nombre }}</h1>

          <p class="page-sub detail-sub">
            <span class="font-mono">{{ d.ip }}</span>
            <span v-if="d.ubicacion"> · {{ d.ubicacion }}</span>
            <span> · Fabricante: {{ oGuion(d.fabricante) }} · Modelo: {{ oGuion(d.modelo) }}</span>
          </p>

          <p v-if="d.descripcion" class="detail-desc">{{ d.descripcion }}</p>
        </div>

        <div class="d-flex align-center ga-2">
          <span class="pill" :class="`pill--${estadoInfo[d.estado].tono}`">{{ estadoInfo[d.estado].label }}</span>

          <template v-if="esAdmin">
            <v-btn class="btn-ghost" density="comfortable" @click="dlg = true">
              <v-icon icon="mdi-pencil-outline" size="16" start />Editar
            </v-btn>

            <v-btn
              aria-label="Eliminar dispositivo"
              class="btn-ghost"
              density="comfortable"
              icon="mdi-delete-outline"
              @click="eliminar"
            />
          </template>
        </div>
      </div>

      <div class="grid">
        <!-- Última observación -->
        <v-card class="pa-4 obs">
          <div class="eyebrow">Última observación</div>

          <template v-if="ultima">
            <div class="obs__head">
              <span class="obs__dot" :class="`is-${tonoMuestra(ultima)}`" />
              <span class="obs__title font-display">{{ textoMuestra(ultima) }}</span>
            </div>

            <p class="obs__code">{{ explicarCodigo(ultima.diagnosticCode) }}</p>

            <div class="obs__time">
              <span>{{ hace(ultima.sampledAt, ahora) }}</span>
              <span class="font-mono text-faint">{{ fechaCorta(ultima.sampledAt) }}</span>
            </div>
          </template>

          <template v-else>
            <div class="obs__title font-display" style="margin-top: 12px;">Sin muestras todavía.</div>

            <p class="obs__code">
              El monitoreo periódico no ha registrado este equipo. Puede estar desactivado o fuera de la lista autorizada del servidor.
            </p>
          </template>
        </v-card>

        <!-- Prueba de conectividad -->
        <v-card class="pa-4 probe">
          <div class="probe__head">
            <div>
              <div class="eyebrow">Prueba de conectividad</div>
              <p class="probe__sub">Diagnóstico manual con el método del equipo. No guarda muestras.</p>
            </div>

            <v-btn
              v-if="esAdmin"
              color="primary"
              :disabled="probando"
              :loading="probando"
              @click="probar"
            >Probar ahora</v-btn>
          </div>

          <Transition mode="out-in" name="swap">
            <div v-if="prueba" :key="prueba.cuando" class="probe__res" :class="prueba.r.ok ? 'is-ok' : 'is-bad'">
              <div class="probe__row">
                <v-icon :icon="prueba.r.ok ? 'mdi-check-circle-outline' : 'mdi-close-circle-outline'" size="20" />
                <span class="probe__verdict font-display">{{ prueba.r.ok ? 'Respondió' : 'No pasó la prueba' }}</span>
                <span class="pill pill--plain pill--mute font-mono">{{ prueba.r.code }}</span>
              </div>

              <p class="probe__msg">{{ explicarCodigo(prueba.r.code) }}</p>
              <p v-if="prueba.r.message" class="probe__raw font-mono">{{ prueba.r.message }}</p>
              <div class="probe__meta font-mono">{{ prueba.r.method }} · {{ hora(prueba.cuando) }}</div>
            </div>

            <p v-else-if="errorPrueba" key="err" class="note is-crit">
              <v-icon icon="mdi-alert-circle-outline" size="15" />{{ errorPrueba }}
            </p>

            <p v-else-if="!esAdmin" key="lector" class="note">
              <v-icon icon="mdi-lock-outline" size="15" />Solo un administrador puede ejecutar la prueba.
            </p>
          </Transition>
        </v-card>

        <!-- Historial de disponibilidad -->
        <v-card class="pa-4 hist">
          <div class="hist__head">
            <div>
              <div class="eyebrow">Historial de disponibilidad</div>
              <p class="hist__sub">{{ historial.length > 0 ? `Últimas ${historial.length} muestras del monitoreo periódico.` : 'Resultados del monitoreo periódico.' }}</p>
            </div>

            <div v-if="resumen.medidas > 0" class="hist__pct">
              <span class="font-display tabular">{{ resumen.pct.toFixed(1) }}<small>%</small></span>
              <span class="text-faint">de {{ resumen.medidas }} medidas respondió</span>
            </div>
          </div>

          <div v-if="historial.length > 0" class="hist__strip" @mouseleave="leida = null">
            <button
              v-for="(m, i) in historial"
              :key="m.id"
              :aria-label="`${fechaCorta(m.sampledAt)}: ${textoMuestra(m)}`"
              class="hist__cell"
              :class="[`is-${tonoMuestra(m)}`, { 'is-on': leida === i }]"
              type="button"
              @focus="leida = i"
              @mouseenter="leida = i"
            />
          </div>

          <div v-if="historial.length > 0" class="hist__read">
            <template v-if="leida !== null && historial[leida]">
              <span class="obs__dot" :class="`is-${tonoMuestra(historial[leida]!)}`" />
              <b>{{ textoMuestra(historial[leida]!) }}</b>
              <span class="font-mono text-faint">{{ fechaCorta(historial[leida]!.sampledAt) }}</span>
              <span v-if="historial[leida]!.diagnosticCode" class="font-mono text-faint">· {{ historial[leida]!.diagnosticCode }}</span>
            </template>

            <template v-else>
              <span class="legend"><i class="is-ok" />Respondió</span>
              <span class="legend"><i class="is-crit" />Sin respuesta</span>
              <span class="legend"><i class="is-mute" />Indeterminado</span>
              <span class="text-faint">· de la más antigua a la más reciente</span>
            </template>
          </div>

          <p v-else class="note">
            <v-icon icon="mdi-information-outline" size="15" />
            No hay muestras de disponibilidad para este equipo.
          </p>
        </v-card>

        <!-- RESTCONF -->
        <v-card v-if="d.metodo === 'restconf'" class="pa-4 kv">
          <div class="eyebrow">RESTCONF</div>

          <dl>
            <div><dt>Puerto</dt><dd class="font-mono">{{ d.restconf?.port ?? '—' }}</dd></div>
            <div v-if="esAdmin"><dt>Usuario</dt><dd class="font-mono">{{ d.restconf?.username || '—' }}</dd></div>

            <div>
              <dt>Credenciales</dt>
              <dd>{{ d.restconf?.credentialsConfigured ? 'Guardadas' : 'Sin configurar' }}</dd>
            </div>
          </dl>

          <p class="note">
            <v-icon icon="mdi-information-outline" size="15" />
            «Guardadas» solo indica que hay credenciales para este destino; no garantiza que el equipo las acepte. Usa la prueba para comprobarlo.
          </p>
        </v-card>

        <!-- Métricas aún no medidas -->
        <v-card class="pa-4 kv">
          <div class="eyebrow">CPU, memoria e interfaces</div>
          <p class="kv__empty font-serif">Aún no se miden.</p>

          <p class="note">
            <v-icon icon="mdi-information-outline" size="15" />
            El servidor todavía no recolecta estas métricas. Se mostrarán cuando exista la recolección por RESTCONF.
          </p>
        </v-card>
      </div>

      <DeviceForm v-model="dlg" :dispositivo="d" @saved="guardado" />
    </template>
  </AppFrame>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import {
    type Dispositivo,
    dispositivosApi,
    estadoInfo,
    explicarCodigo,
    metodoLabel,
    type Muestra,
    oGuion,
    type ResultadoConectividad,
    tipoLabel,
  } from '@/api/dispositivos'
  import AppFrame from '@/components/AppFrame.vue'
  import DeviceForm from '@/components/devices/DeviceForm.vue'
  import { useSesion } from '@/composables/useSesion'
  import Swal from '@/lib/swal'
  import { fechaCorta, hace, hora } from '@/lib/tiempo'

  const route = useRoute()
  const router = useRouter()
  const { esAdmin } = useSesion()

  const d = ref<Dispositivo | null>(null)
  const historial = ref<Muestra[]>([])
  const ultima = ref<Muestra | null>(null)
  const carga = ref<'cargando' | 'listo' | 'error' | 'no-existe'>('cargando')
  const errorCarga = ref('')
  let ctrl: AbortController | null = null

  const id = computed(() => Number(route.params.id))

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  async function cargar () {
    ctrl?.abort()
    ctrl = new AbortController()
    if (!Number.isInteger(id.value) || id.value <= 0) {
      carga.value = 'no-existe'
      return
    }
    carga.value = 'cargando'
    try {
      const [dev, est, hist] = await Promise.all([
        dispositivosApi.obtener(id.value, ctrl.signal),
        dispositivosApi.estado(id.value, ctrl.signal),
        dispositivosApi.historial(id.value, { limit: 120 }, ctrl.signal),
      ])
      d.value = { ...dev, estado: est.estado }
      ultima.value = est.latest
      // El historial llega de la más reciente a la más antigua; se dibuja en orden cronológico.
      // Copia + sort: el tsconfig del proyecto aún no incluye ES2023 (toSorted).
      // eslint-disable-next-line unicorn/no-array-sort
      historial.value = [...hist].sort((a, b) => Date.parse(a.sampledAt) - Date.parse(b.sampledAt) || a.id - b.id)
      carga.value = 'listo'
    } catch (error) {
      if (ctrl.signal.aborted) return
      if (error instanceof ApiError && error.tipo === 'no-encontrado') {
        carga.value = 'no-existe'
        return
      }
      errorCarga.value = textoError(error)
      carga.value = 'error'
    }
  }

  watch(id, cargar)

  const ahora = ref(Date.now())
  let reloj: number | undefined
  onMounted(() => {
    cargar()
    reloj = window.setInterval(() => (ahora.value = Date.now()), 30_000)
  })
  onBeforeUnmount(() => {
    ctrl?.abort()
    clearInterval(reloj)
  })

  /* ───── Muestras ───── */
  const tonoMuestra = (m: Muestra) => (m.available === true ? 'ok' : (m.available === false ? 'crit' : 'mute'))
  const textoMuestra = (m: Muestra) => (m.available === true ? 'Respondió' : (m.available === false ? 'Sin respuesta' : 'Indeterminado'))

  /** Disponibilidad sobre muestras con resultado: las indeterminadas no cuentan ni a favor ni en contra. */
  const resumen = computed(() => {
    const medidas = historial.value.filter(m => m.available !== null)
    const ok = medidas.filter(m => m.available === true).length
    return { medidas: medidas.length, pct: medidas.length > 0 ? (ok / medidas.length) * 100 : 0 }
  })

  const leida = ref<number | null>(null)

  /* ───── Prueba manual ───── */
  const probando = ref(false)
  const prueba = ref<{ r: ResultadoConectividad, cuando: string } | null>(null)
  const errorPrueba = ref<string | null>(null)

  async function probar () {
    if (!d.value) return
    probando.value = true
    errorPrueba.value = null
    try {
      // HTTP 200 puede traer ok:false: se muestra el código, no solo el estado HTTP.
      prueba.value = { r: await dispositivosApi.probar(d.value.id), cuando: new Date().toISOString() }
    } catch (error) {
      prueba.value = null
      errorPrueba.value = error instanceof ApiError && error.tipo === 'limite'
        ? 'Hay demasiadas pruebas en curso. Intenta en unos segundos.'
        : textoError(error)
    } finally {
      probando.value = false
    }
  }

  /* ───── Edición y baja ───── */
  const dlg = ref(false)

  function guardado (nuevo: Dispositivo) {
    d.value = { ...nuevo, estado: d.value?.estado ?? nuevo.estado }
    Swal.fire({ toast: true, icon: 'success', title: 'Cambios guardados' })
  }

  async function eliminar () {
    if (!d.value) return
    const res = await Swal.fire({
      title: `¿Eliminar ${d.value.nombre}?`,
      text: 'Se borra del inventario junto con todo su historial de disponibilidad. No se puede deshacer.',
      icon: 'warning',
      showCancelButton: true,
      confirmButtonText: 'Sí, eliminar',
      cancelButtonText: 'Cancelar',
      confirmButtonColor: '#FF5D73',
    })
    if (!res.isConfirmed) return
    try {
      await dispositivosApi.eliminar(d.value.id)
      Swal.fire({ toast: true, icon: 'success', title: `${d.value.nombre} eliminado` })
      router.replace('/dispositivos')
    } catch (error) {
      Swal.fire({ title: 'No se pudo eliminar', text: textoError(error), icon: 'error', confirmButtonText: 'Entendido' })
    }
  }
</script>

<style scoped>
.back {
  margin-bottom: 18px;
}

.detail-sub {
  font-size: 14px !important;
  font-family: var(--font-body);
  color: var(--fg-3);
}

.detail-desc {
  max-width: 640px;
  margin: 8px 0 0;
  font-size: 14px;
  line-height: 1.5;
  color: var(--fg-2);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.hist {
  grid-column: 1 / -1;
}

/* Última observación */
.obs__head {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 14px 0 6px;
}

.obs__dot {
  width: 9px;
  height: 9px;
  flex: none;
  border-radius: 50%;
  background: var(--fg-4);
}

.obs__dot.is-ok { background: var(--ok); }
.obs__dot.is-crit { background: var(--crit); }

.obs__title {
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.04em;
  color: var(--fg-1);
}

.obs__code {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.45;
  color: var(--fg-3);
}

.obs__time {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 10px;
  padding-top: 10px;
  border-top: 1px solid var(--line);
  font-size: 12.5px;
  color: var(--fg-2);
}

/* Prueba */
.probe__head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
}

.probe__sub,
.hist__sub {
  margin: 6px 0 0;
  font-size: 12.5px;
  color: var(--fg-3);
}

.probe__res {
  margin-top: 14px;
  padding: 12px 14px;
  border-radius: var(--radius);
  box-shadow: inset 0 0 0 1px var(--line);
}

.probe__res.is-ok {
  background: var(--ok-soft);
  box-shadow: inset 0 0 0 1px rgba(61, 207, 142, 0.25);
}

.probe__res.is-bad {
  background: var(--crit-soft);
  box-shadow: inset 0 0 0 1px rgba(255, 93, 115, 0.25);
}

.probe__row {
  display: flex;
  align-items: center;
  gap: 9px;
}

.is-ok .probe__row .v-icon { color: var(--ok); }
.is-bad .probe__row .v-icon { color: var(--crit); }

.probe__verdict {
  flex: 1;
  font-size: 17px;
  font-weight: 600;
  letter-spacing: -0.03em;
  color: var(--fg-1);
}

.probe__msg {
  margin: 8px 0 4px;
  font-size: 13px;
  color: var(--fg-2);
}

.probe__raw {
  margin: 0 0 4px;
  font-size: 11.5px;
  color: var(--fg-3);
  word-break: break-word;
}

.probe__meta {
  font-size: 11px;
  color: var(--fg-4);
}

.probe .note {
  margin-top: 14px;
}

/* Historial */
.hist__head {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  gap: 16px;
  margin-bottom: 14px;
}

.hist__pct {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 2px;
  font-size: 11.5px;
}

.hist__pct .font-display {
  font-size: 28px;
  font-weight: 600;
  letter-spacing: -0.05em;
  line-height: 1;
  color: var(--fg-1);
}

.hist__pct small {
  font-size: 0.5em;
  color: var(--fg-3);
}

.hist__strip {
  display: flex;
  gap: 2px;
  height: 34px;
}

.hist__cell {
  flex: 1 1 0;
  min-width: 3px;
  border-radius: 2px;
  background: rgba(var(--tint-fg), 0.14);
  transition: transform 0.3s var(--ease-spring), filter 0.2s;
  transform-origin: bottom;
}

.hist__cell.is-ok { background: rgba(61, 207, 142, 0.7); }
.hist__cell.is-crit { background: var(--crit); }

.hist__cell.is-on {
  transform: scaleY(1.18);
  filter: brightness(1.3);
}

.hist__read {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 12px;
  min-height: 22px;
  margin-top: 10px;
  font-size: 12.5px;
  color: var(--fg-2);
}

.legend {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.legend i {
  width: 10px;
  height: 10px;
  border-radius: 2px;
  background: rgba(var(--tint-fg), 0.14);
}

.legend i.is-ok { background: rgba(61, 207, 142, 0.7); }
.legend i.is-crit { background: var(--crit); }

/* Clave-valor */
.kv dl {
  margin: 12px 0;
}

.kv dl div {
  display: flex;
  justify-content: space-between;
  height: 30px;
  align-items: center;
  border-bottom: 1px solid var(--line);
  font-size: 13px;
}

.kv dt {
  color: var(--fg-3);
}

.kv dd {
  margin: 0;
  color: var(--fg-1);
}

.kv__empty {
  margin: 12px 0;
  font-size: 22px;
  color: var(--fg-2);
}

@media (max-width: 900px) {
  .grid {
    grid-template-columns: 1fr;
  }

  .probe__head {
    flex-direction: column;
  }
}
</style>

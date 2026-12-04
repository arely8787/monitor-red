<template>
  <!-- Ajustes del monitoreo (GET/PATCH /api/configuracion, solo admin). Se aplican sin reiniciar el backend. -->
  <div>
    <v-card v-if="estado === 'error'" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title font-display">No pudimos cargar la configuración.</div>
      <p class="state__text">{{ error }}</p>
      <v-btn class="btn-ghost" @click="cargar">Reintentar</v-btn>
    </v-card>

    <div v-else-if="estado === 'cargando'" class="skeleton" style="padding: 0; max-width: 620px;">
      <span v-for="i in 3" :key="i" class="skeleton__row" :style="{ '--i': i }" />
    </div>

    <v-card v-else class="pa-6 conf">
      <div class="eyebrow">Monitoreo</div>

      <v-form ref="formRef" class="conf__form" @submit.prevent="guardar">
        <div class="conf__row">
          <div class="conf__text">
            <div class="conf__label">Cada cuánto se revisan los equipos</div>
            <p class="conf__hint">Formato como «30s», «1m», «1m30s» o «2h». Mínimo 1 segundo, máximo 24 horas. Ahora: {{ intervaloTexto(actual!.intervaloMonitoreo) }}.</p>
          </div>

          <v-text-field
            v-model="intervalo"
            class="conf__field"
            density="compact"
            label="Intervalo"
            :rules="[r.intervalo]"
          />
        </div>

        <div class="presets">
          <button
            v-for="p in presets"
            :key="p"
            class="preset"
            :class="{ 'is-on': intervalo === p }"
            type="button"
            @click="intervalo = p"
          >{{ intervaloTexto(p) }}</button>
        </div>

        <div class="conf__row">
          <div class="conf__text">
            <div class="conf__label">Fallos seguidos para abrir una alerta</div>
            <p class="conf__hint">Entre 2 y 100. Con más, se evitan falsas alarmas; con menos, se avisa antes.</p>
          </div>

          <v-text-field
            v-model.number="umbral"
            class="conf__field"
            density="compact"
            label="Fallos"
            max="100"
            min="2"
            :rules="[r.umbral]"
            type="number"
          />
        </div>

        <p class="note">
          <v-icon icon="mdi-information-outline" size="15" />
          Los cambios se aplican al momento, sin reiniciar el servidor, y quedan en la bitácora. Activar o apagar el monitoreo, qué equipos se revisan y las redes permitidas se configuran en el servidor.
        </p>

        <p v-if="errorForm" class="note is-crit">
          <v-icon icon="mdi-alert-circle-outline" size="15" />{{ errorForm }}
        </p>

        <div class="conf__actions">
          <v-btn color="secondary" :disabled="!hayCambios || guardando" variant="plain" @click="restaurar">Deshacer</v-btn>
          <v-btn color="primary" :disabled="!hayCambios" :loading="guardando" type="submit">Guardar cambios</v-btn>
        </div>
      </v-form>
    </v-card>
  </div>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { configuracionApi, type ConfiguracionMonitoreo, intervaloTexto, segundosDe } from '@/api/configuracion'
  import Swal from '@/lib/swal'

  const actual = ref<ConfiguracionMonitoreo | null>(null)
  const intervalo = ref('')
  const umbral = ref<number>(3)
  const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const error = ref('')
  const errorForm = ref<string | null>(null)
  const guardando = ref(false)
  const formRef = ref<{ validate: () => Promise<{ valid: boolean }> }>()
  const presets = ['15s', '30s', '1m0s', '5m0s']
  let ctrl: AbortController | null = null

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  const r = {
    intervalo: (v: string) => {
      const s = segundosDe(v ?? '')
      if (s === null) return 'Usa un formato como 30s, 1m o 1m30s.'
      return (s >= 1 && s <= 86_400) || 'Entre 1 segundo y 24 horas.'
    },
    umbral: (v: number) => (Number.isInteger(v) && v >= 2 && v <= 100) || 'Un entero de 2 a 100.',
  }

  function restaurar () {
    if (!actual.value) return
    intervalo.value = actual.value.intervaloMonitoreo
    umbral.value = actual.value.umbralFallosAlerta
    errorForm.value = null
  }

  async function cargar () {
    ctrl?.abort()
    ctrl = new AbortController()
    estado.value = 'cargando'
    try {
      actual.value = await configuracionApi.obtener(ctrl.signal)
      restaurar()
      estado.value = 'listo'
    } catch (error_) {
      if (ctrl.signal.aborted) return
      error.value = textoError(error_)
      estado.value = 'error'
    }
  }

  onMounted(cargar)
  onBeforeUnmount(() => ctrl?.abort())

  /** Solo lo que cambió (PATCH parcial). El intervalo se compara en segundos: "60s" y "1m0s" son lo mismo. */
  const cambios = computed(() => {
    const a = actual.value
    if (!a) return {}
    const c: Partial<ConfiguracionMonitoreo> = {}
    const s = segundosDe(intervalo.value ?? '')
    if (s !== null && s !== segundosDe(a.intervaloMonitoreo)) c.intervaloMonitoreo = intervalo.value.trim()
    if (umbral.value !== a.umbralFallosAlerta) c.umbralFallosAlerta = umbral.value
    return c
  })
  const hayCambios = computed(() => Object.keys(cambios.value).length > 0)

  async function guardar () {
    errorForm.value = null
    const { valid } = (await formRef.value?.validate()) ?? { valid: false }
    if (!valid || !hayCambios.value) return
    guardando.value = true
    try {
      actual.value = await configuracionApi.actualizar(cambios.value)
      restaurar()
      Swal.fire({ toast: true, icon: 'success', title: 'Configuración guardada' })
    } catch (error_) {
      errorForm.value = textoError(error_)
    } finally {
      guardando.value = false
    }
  }
</script>

<style scoped>
.conf {
  max-width: 680px;
}

.conf__form {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-top: 14px;
}

.conf__row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 170px;
  gap: 16px;
  align-items: start;
}

.conf__label {
  font-weight: 600;
  font-size: 14px;
  color: var(--fg-1);
}

.conf__hint {
  margin: 4px 0 0;
  font-size: 12.5px;
  line-height: 1.45;
  color: var(--fg-3);
}

.presets {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: -6px;
}

.preset {
  padding: 5px 10px;
  border-radius: var(--radius);
  font-size: 12.5px;
  color: var(--fg-2);
  box-shadow: inset 0 0 0 1px var(--line);
  transition: box-shadow 0.2s, color 0.2s;
}

.preset:hover {
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

.preset.is-on {
  color: var(--accent);
  box-shadow: inset 0 0 0 1px var(--accent);
}

.conf__actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

@media (max-width: 600px) {
  .conf__row {
    grid-template-columns: minmax(0, 1fr);
    gap: 8px;
  }
}
</style>

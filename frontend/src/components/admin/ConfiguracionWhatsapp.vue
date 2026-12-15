<template>
  <!-- Ajustes de WhatsApp (GET/PATCH /api/configuracion/whatsapp, solo admin). El servidor los lee en cada aviso. -->
  <div class="wrap">
    <v-card v-if="estado === 'error'" class="state">
      <v-icon class="state__icon is-crit" icon="mdi-cloud-alert-outline" size="28" />
      <div class="state__title font-display">No pudimos cargar los ajustes de WhatsApp.</div>
      <p class="state__text">{{ error }}</p>
      <v-btn class="btn-ghost" @click="cargar">Reintentar</v-btn>
    </v-card>

    <div v-else-if="estado === 'cargando'" class="skeleton" style="padding: 0; max-width: 620px;">
      <span v-for="i in 4" :key="i" class="skeleton__row" :style="{ '--i': i }" />
    </div>

    <v-card v-else class="pa-6 conf">
      <div class="eyebrow">WhatsApp</div>

      <v-form class="conf__form" @submit.prevent="guardar">
        <div class="conf__row">
          <div class="conf__text">
            <div class="conf__label">Notificaciones por WhatsApp</div>
            <p class="conf__hint">Para todos los usuarios. Al apagarlas no sale ningún mensaje y los pendientes se cancelan.</p>
          </div>

          <v-switch
            v-model="form.activo"
            aria-label="Notificaciones por WhatsApp"
            color="success"
            density="compact"
            hide-details
            :label="form.activo ? 'Activas' : 'Apagadas'"
          />
        </div>

        <fieldset class="levels">
          <legend class="conf__label">Qué niveles generan mensaje</legend>

          <label v-for="n in niveles" :key="n.valor" class="level" :class="{ 'is-on': form.niveles.includes(n.valor) }">
            <v-checkbox-btn v-model="form.niveles" :aria-label="nivelInfo[n.valor].label" density="compact" :value="n.valor" />
            <span class="pill" :class="`pill--${nivelInfo[n.valor].tono}`">{{ nivelInfo[n.valor].label }}</span>
            <span class="level__text">{{ n.ayuda }}</span>
          </label>
        </fieldset>

        <p v-if="errorNiveles" class="note is-warn" role="alert">
          <v-icon icon="mdi-alert-outline" size="15" />{{ errorNiveles }}
        </p>

        <div class="conf__row">
          <div class="conf__text">
            <div class="conf__label">Minutos de anti-spam</div>
            <p class="conf__hint">Si la misma alerta del mismo equipo se repite en este tiempo, no se vuelve a avisar. De 0 a 1440 (24 horas); con 0 se avisa siempre.</p>
          </div>

          <v-text-field
            v-model.number="form.antispamMinutos"
            class="conf__field"
            density="compact"
            label="Anti-spam"
            max="1440"
            min="0"
            :rules="[reglaMinutos]"
            suffix="min"
            type="number"
          />
        </div>

        <p class="note">
          <v-icon icon="mdi-information-outline" size="15" />
          Los cambios valen desde el siguiente aviso y quedan en la bitácora. Las notificaciones de la campana siguen llegando en todos los niveles.
        </p>

        <p v-if="errorForm" class="note is-crit" role="alert">
          <v-icon icon="mdi-alert-circle-outline" size="15" />{{ errorForm }}
        </p>

        <div class="conf__actions">
          <v-btn color="secondary" :disabled="!hayCambios || guardando" variant="plain" @click="restaurar">Deshacer</v-btn>

          <v-btn
            class="btn-guardar"
            color="primary"
            :disabled="!hayCambios || !valido"
            :loading="guardando"
            type="submit"
          >Guardar cambios</v-btn>
        </div>
      </v-form>
    </v-card>
  </div>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
  import { ApiError, mensajePorTipo } from '@/api/client'
  import { type AjustesWhatsapp, ajustesWhatsappApi } from '@/api/configuracion'
  import { type NivelAviso, nivelInfo } from '@/api/historialWhatsapp'
  import Swal from '@/lib/swal'

  const niveles: { valor: NivelAviso, ayuda: string }[] = [
    { valor: 'critico', ayuda: 'Un equipo dejó de responder.' },
    { valor: 'medio', ayuda: 'CPU o memoria muy alta, o una interfaz caída.' },
    { valor: 'bajo', ayuda: 'CPU o memoria alta. Puede generar muchos mensajes.' },
    { valor: 'estable', ayuda: 'La alerta se resolvió sola. Solo llega a quien se le avisó al abrirse.' },
  ]

  const actual = ref<AjustesWhatsapp | null>(null)
  const form = reactive<AjustesWhatsapp>({ activo: true, niveles: [], antispamMinutos: 15 })
  const estado = ref<'cargando' | 'listo' | 'error'>('cargando')
  const error = ref('')
  const errorForm = ref('')
  const guardando = ref(false)
  let ctrl: AbortController | null = null

  function textoError (e: unknown) {
    if (!(e instanceof ApiError)) return mensajePorTipo.desconocido
    return e.tipo === 'red' || e.tipo === 'no-disponible' ? mensajePorTipo[e.tipo] : e.message
  }

  const reglaMinutos = (v: unknown) => (typeof v === 'number' && Number.isInteger(v) && v >= 0 && v <= 1440) || 'Un entero de 0 a 1440.'
  const errorNiveles = computed(() => (form.niveles.some(n => n !== 'estable')
    ? ''
    : 'Elige al menos crítico, medio o bajo. Para no enviar nada, apaga las notificaciones.'))
  const valido = computed(() => !errorNiveles.value && reglaMinutos(form.antispamMinutos) === true)

  function restaurar () {
    if (!actual.value) return
    form.activo = actual.value.activo
    form.niveles = [...actual.value.niveles]
    form.antispamMinutos = actual.value.antispamMinutos
    errorForm.value = ''
  }

  async function cargar () {
    ctrl?.abort()
    ctrl = new AbortController()
    const signal = ctrl.signal
    estado.value = 'cargando'
    try {
      actual.value = await ajustesWhatsappApi.obtener(signal)
      restaurar()
      estado.value = 'listo'
    } catch (error_) {
      if (signal.aborted) return
      error.value = textoError(error_)
      estado.value = 'error'
    }
  }

  onMounted(cargar)
  onBeforeUnmount(() => ctrl?.abort())

  /** Solo lo que cambió (PATCH parcial). */
  const cambios = computed(() => {
    const a = actual.value
    const c: Partial<AjustesWhatsapp> = {}
    if (!a) return c
    if (form.activo !== a.activo) c.activo = form.activo
    if (niveles.some(n => form.niveles.includes(n.valor) !== a.niveles.includes(n.valor))) c.niveles = form.niveles
    if (form.antispamMinutos !== a.antispamMinutos) c.antispamMinutos = form.antispamMinutos
    return c
  })
  const hayCambios = computed(() => Object.keys(cambios.value).length > 0)

  async function guardar () {
    if (!valido.value || !hayCambios.value || guardando.value) return
    errorForm.value = ''
    guardando.value = true
    try {
      actual.value = await ajustesWhatsappApi.actualizar(cambios.value)
      restaurar()
      Swal.fire({ toast: true, icon: 'success', title: 'Ajustes de WhatsApp guardados' })
    } catch (error_) {
      errorForm.value = textoError(error_)
    } finally {
      guardando.value = false
    }
  }
</script>

<style scoped>
.wrap {
  margin-top: 16px;
}

.conf {
  max-width: 680px;
}

.conf__form {
  display: flex;
  flex-direction: column;
  gap: 18px;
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

.levels {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 0;
  border: 0;
}

.levels legend {
  margin-bottom: 8px;
}

.level {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 6px 12px 6px 6px;
  border-radius: var(--radius);
  box-shadow: inset 0 0 0 1px var(--line);
  cursor: pointer;
  transition: box-shadow 0.2s;
}

.level:hover,
.level.is-on {
  box-shadow: inset 0 0 0 1px var(--line-strong);
}

.level :deep(.v-selection-control) {
  flex: none;
}

.level .pill {
  flex: none;
}

.level__text {
  flex: 1;
  min-width: 0;
  font-size: 12.5px;
  line-height: 1.4;
  color: var(--fg-3);
}

.level.is-on .level__text {
  color: var(--fg-2);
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

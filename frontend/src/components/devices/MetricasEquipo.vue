<template>
  <!--
    CPU, memoria e interfaces de un equipo (docs/API_CONTRACT.md, "CPU, memoria
    e interfaces implementados"). Solo se miden en equipos RESTCONF; lo que no
    se midió se dice, nunca se dibuja como cero. Las tasas de las interfaces se
    calculan con dos muestras seguidas (el servidor da contadores acumulados).
  -->
  <v-card class="pa-4 met">
    <div class="met__head">
      <div class="eyebrow">CPU, memoria e interfaces</div>
      <span v-if="ultima" class="met__when" :title="fechaCorta(ultima.sampledAt)">medido {{ hace(ultima.sampledAt) }}</span>
    </div>

    <template v-if="dispositivo.metodo !== 'restconf'">
      <p class="met__empty font-serif">No se miden en este equipo.</p>

      <p class="note">
        <v-icon icon="mdi-information-outline" size="15" />
        Se sondea por {{ metodoLabel[dispositivo.metodo] }}: CPU, memoria e interfaces solo se leen en equipos con método RESTCONF.
      </p>
    </template>

    <template v-else-if="!ultima">
      <p class="met__empty font-serif">Todavía no hay métricas.</p>

      <p class="note">
        <v-icon icon="mdi-information-outline" size="15" />
        Se leen en cada sondeo RESTCONF que responde. Si no llegan, revisa la prueba de conectividad (credenciales y certificado) y que el equipo esté en el monitoreo del servidor.
      </p>
    </template>

    <template v-else>
      <div class="met__tiles">
        <!-- CPU -->
        <div class="tile">
          <div class="tile__label">CPU <span class="text-faint">· promedio de 1 minuto</span></div>

          <template v-if="ultima.cpu !== null && ultima.cpu !== undefined">
            <div class="tile__n font-display tabular">{{ ultima.cpu }}<small>%</small></div>

            <svg
              v-if="cpuSerie.length >= 2"
              aria-hidden="true"
              class="spark"
              preserveAspectRatio="none"
              viewBox="0 0 100 30"
            >
              <polyline :points="puntos(cpuSerie)" />
            </svg>

            <div class="tile__sub text-faint">{{ cpuSerie.length >= 2 ? `Últimas ${cpuSerie.length} mediciones` : 'Una sola medición' }}</div>
          </template>

          <div v-else class="tile__none">No se midió en la última muestra.</div>
        </div>

        <!-- Memoria -->
        <div class="tile">
          <div class="tile__label">Memoria <span class="text-faint">· pool Processor</span></div>

          <template v-if="ultima.memoria">
            <div class="tile__n font-display tabular">{{ ultima.memoria.porcentaje.toFixed(1) }}<small>%</small></div>

            <div :aria-label="`Memoria usada ${ultima.memoria.porcentaje.toFixed(1)} %`" class="bar" role="img">
              <i :style="{ width: `${Math.min(100, ultima.memoria.porcentaje)}%` }" />
            </div>

            <div class="tile__sub text-faint">{{ bytes(ultima.memoria.usadaBytes) }} de {{ bytes(ultima.memoria.totalBytes) }}</div>
          </template>

          <div v-else class="tile__none">No se midió en la última muestra.</div>
        </div>
      </div>

      <!-- Interfaces -->
      <div class="met__ifs">
        <div class="tile__label">Interfaces físicas</div>

        <div v-if="ultima.interfaces === null || ultima.interfaces === undefined" class="tile__none">No se midieron en la última muestra.</div>
        <div v-else-if="ultima.interfaces.length === 0" class="tile__none">El equipo no reporta interfaces físicas.</div>

        <div v-else class="scroll">
          <table class="ifs">
            <thead>
              <tr>
                <th>Interfaz</th>
                <th>Estado</th>
                <th class="num">Velocidad</th>
                <th class="num">Entrada</th>
                <th class="num">Salida</th>
                <th class="num">Errores</th>
              </tr>
            </thead>

            <tbody>
              <tr v-for="i in filas" :key="i.nombre">
                <td class="font-mono">{{ i.nombre }}</td>
                <td><span class="pill" :class="`pill--${i.tono}`">{{ i.estado }}</span></td>
                <td class="num font-mono">{{ i.velocidadBps === null ? '—' : bps(i.velocidadBps) }}</td>

                <td class="num font-mono" :title="i.bytesEntrada === null ? '' : `Acumulado: ${bytes(i.bytesEntrada)}`">
                  {{ i.tasaEntrada === null ? '—' : bps(i.tasaEntrada) }}
                </td>

                <td class="num font-mono" :title="i.bytesSalida === null ? '' : `Acumulado: ${bytes(i.bytesSalida)}`">
                  {{ i.tasaSalida === null ? '—' : bps(i.tasaSalida) }}
                </td>

                <td class="num font-mono" :class="{ 'is-bad': i.errores > 0 }">{{ i.erroresTexto }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <p v-if="ultima.interfaces && ultima.interfaces.length > 0" class="met__foot text-faint">
          Entrada y salida son tasas entre las dos últimas mediciones; «—» si solo hay una o los contadores se reiniciaron. Pasa el cursor para ver el acumulado.
        </p>
      </div>
    </template>
  </v-card>
</template>

<script lang="ts" setup>
  import { computed } from 'vue'
  import { type Dispositivo, type InterfazMuestra, metodoLabel, type Muestra } from '@/api/dispositivos'
  import { fechaCorta, hace } from '@/lib/tiempo'

  const props = defineProps<{ dispositivo: Dispositivo, historial: Muestra[] }>()

  /** Tiene alguna métrica medida. */
  function conMetricas (m: Muestra) {
    return (m.cpu !== null && m.cpu !== undefined) || !!m.memoria || Array.isArray(m.interfaces)
  }

  // El historial llega en orden cronológico.
  const medidas = computed(() => props.historial.filter(m => conMetricas(m)))
  const ultima = computed(() => medidas.value.at(-1) ?? null)
  const previa = computed(() => medidas.value.at(-2) ?? null)

  const cpuSerie = computed(() => props.historial.map(m => m.cpu).filter((v): v is number => v !== null && v !== undefined))

  function puntos (serie: number[]) {
    const max = Math.max(100, ...serie)
    return serie.map((v, i) => `${(i / (serie.length - 1)) * 100},${30 - (v / max) * 28 - 1}`).join(' ')
  }

  /** Tasa en bits/s entre dos contadores, solo si no se reiniciaron. */
  function tasa (antes: InterfazMuestra | undefined, ahora: InterfazMuestra, campo: 'bytesEntrada' | 'bytesSalida', dtS: number) {
    const a = antes?.[campo]
    const b = ahora[campo]
    if (!antes || a === null || a === undefined || b === null || dtS <= 0) return null
    if (antes.contadoresDesde !== ahora.contadoresDesde || b < a) return null
    return ((b - a) * 8) / dtS
  }

  const filas = computed(() => {
    const u = ultima.value
    if (!u?.interfaces) return []
    const p = previa.value
    const dtS = p ? (Date.parse(u.sampledAt) - Date.parse(p.sampledAt)) / 1000 : 0
    const previas = new Map((p?.interfaces ?? []).map(i => [i.nombre, i]))
    return u.interfaces.map(i => {
      const antes = previas.get(i.nombre)
      const apagada = i.estadoAdmin === 'down'
      const arriba = i.estadoOper === 'up'
      const errores = (i.erroresEntrada ?? 0) + (i.erroresSalida ?? 0) + (i.descartesEntrada ?? 0) + (i.descartesSalida ?? 0)
      const sinDato = [i.erroresEntrada, i.erroresSalida, i.descartesEntrada, i.descartesSalida].every(x => x === null)
      return {
        ...i,
        estado: estadoTexto(i, apagada, arriba),
        tono: apagada ? 'mute' : (arriba ? 'ok' : 'crit'),
        tasaEntrada: tasa(antes, i, 'bytesEntrada', dtS),
        tasaSalida: tasa(antes, i, 'bytesSalida', dtS),
        errores,
        erroresTexto: sinDato ? '—' : errores.toLocaleString('es-MX'),
      }
    })
  })

  function estadoTexto (i: InterfazMuestra, apagada: boolean, arriba: boolean) {
    if (apagada) return 'Apagada'
    if (arriba) return 'Arriba'
    return i.estadoOper ? `Caída (${i.estadoOper})` : 'Sin dato'
  }

  const nf = new Intl.NumberFormat('es-MX', { maximumFractionDigits: 1 })

  function bytes (n: number) {
    const u = ['B', 'KB', 'MB', 'GB', 'TB']
    let v = n
    let k = 0
    while (v >= 1024 && k < u.length - 1) {
      v /= 1024
      k++
    }
    return `${nf.format(v)} ${u[k]}`
  }

  function bps (n: number) {
    const u = ['b/s', 'kb/s', 'Mb/s', 'Gb/s', 'Tb/s']
    let v = n
    let k = 0
    while (v >= 1000 && k < u.length - 1) {
      v /= 1000
      k++
    }
    return `${nf.format(v)} ${u[k]}`
  }
</script>

<style scoped>
.met {
  grid-column: 1 / -1;
}

.met__head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 12px;
}

.met__when {
  font-size: 12.5px;
  color: var(--fg-3);
}

.met__empty {
  margin: 14px 0 6px;
  font-size: 24px;
  color: var(--fg-1);
}

.met__tiles {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  margin-top: 14px;
}

.tile {
  padding: 14px 16px;
  border-radius: var(--radius);
  background: rgba(var(--tint), 0.03);
  box-shadow: inset 0 0 0 1px var(--line);
}

.tile__label {
  font-size: 13px;
  font-weight: 600;
  color: var(--fg-2);
}

.tile__n {
  margin-top: 8px;
  font-size: 34px;
  font-weight: 600;
  letter-spacing: -0.04em;
  line-height: 1;
  color: var(--fg-1);
}

.tile__n small {
  font-size: 16px;
  margin-left: 2px;
  color: var(--fg-3);
}

.tile__sub {
  margin-top: 8px;
  font-size: 12.5px;
}

.tile__none {
  margin-top: 10px;
  font-size: 13.5px;
  color: var(--fg-3);
}

.spark {
  display: block;
  width: 100%;
  height: 34px;
  margin-top: 10px;
}

.spark polyline {
  fill: none;
  stroke: var(--info);
  stroke-width: 1.5;
  vector-effect: non-scaling-stroke;
}

.bar {
  height: 8px;
  margin-top: 14px;
  border-radius: 2px;
  background: rgba(var(--tint), 0.08);
  overflow: hidden;
}

.bar i {
  display: block;
  height: 100%;
  background: var(--info);
}

.met__ifs {
  margin-top: 18px;
}

.scroll {
  overflow-x: auto;
  margin-top: 8px;
}

.ifs {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}

.ifs th {
  padding: 8px 10px 8px 0;
  text-align: left;
  font: 500 10.5px / 1 var(--font-mono);
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--fg-4);
  border-bottom: 1px solid var(--line);
  white-space: nowrap;
}

.ifs td {
  padding: 9px 10px 9px 0;
  border-bottom: 1px solid var(--line);
  color: var(--fg-2);
  white-space: nowrap;
}

.ifs .num {
  text-align: right;
}

.ifs td.is-bad {
  color: var(--crit);
}

.met__foot {
  margin: 10px 0 0;
  font-size: 12px;
}

@media (max-width: 600px) {
  .met__tiles {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>

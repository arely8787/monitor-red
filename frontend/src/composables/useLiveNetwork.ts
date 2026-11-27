import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { type Dispositivo, dispositivos } from '@/data/mock'

/**
 * Red "viva" de ejemplo: cada sondeo mueve un poco la CPU de los equipos que
 * contestan. Es lo que haría el backend real; aquí lo simulamos para que la
 * interfaz se sienta como un monitor y no como una captura de pantalla.
 *
 * Un solo reloj compartido: varios componentes pueden usarlo sin duplicar
 * intervalos. Se detiene cuando nadie lo usa o la pestaña está oculta.
 */

const INTERVAL = 4000

const devices = reactive<Dispositivo[]>(dispositivos.map(d => ({ ...d })))
const lastPoll = ref(Date.now())
const now = ref(Date.now())
let users = 0
let pollTimer: number | undefined
let clockTimer: number | undefined

function poll () {
  if (document.hidden) return
  for (const d of devices) {
    if (d.estado === 'offline') continue
    const base = dispositivos.find(o => o.id === d.id)?.cpu ?? d.cpu
    // Paseo aleatorio que vuelve a su valor base: se mueve, pero no se va.
    const next = d.cpu + (Math.random() - 0.5) * 6 + (base - d.cpu) * 0.35
    const floor = d.estado === 'warning' ? 80 : 3
    const ceil = d.estado === 'warning' ? 97 : 78
    d.cpu = Math.round(Math.min(ceil, Math.max(floor, next)))
  }
  lastPoll.value = Date.now()
}

function start () {
  if (users++ > 0) return
  pollTimer = window.setInterval(poll, INTERVAL)
  clockTimer = window.setInterval(() => (now.value = Date.now()), 1000)
}

function stop () {
  if (--users > 0) return
  clearInterval(pollTimer)
  clearInterval(clockTimer)
}

export function useLiveNetwork () {
  onMounted(start)
  onBeforeUnmount(stop)

  const secondsSincePoll = computed(() => Math.max(0, Math.round((now.value - lastPoll.value) / 1000)))
  const cpuPromedio = computed(() => {
    const vivos = devices.filter(d => d.estado !== 'offline')
    return vivos.reduce((s, d) => s + d.cpu, 0) / Math.max(1, vivos.length)
  })

  return { devices, lastPoll, secondsSincePoll, cpuPromedio, interval: INTERVAL }
}

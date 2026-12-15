import { computed, readonly, ref } from 'vue'
import { authApi, type Perfil, type Rol } from '@/api/auth'
import { ApiError, onSesionPerdida } from '@/api/client'

/**
 * Sesión del usuario. La autoridad es el backend: aquí solo se recuerda
 * el perfil que devolvió `/api/auth/me` o el login. No se guarda nada en
 * localStorage: al recargar se vuelve a preguntar al servidor.
 *
 * estado:
 * - 'desconocido'  aún no se ha consultado
 * - 'autenticado'  hay perfil vigente
 * - 'anonimo'      el servidor respondió 401
 * - 'sin-servidor' no se pudo comprobar (backend caído o red)
 */
export type EstadoSesion = 'desconocido' | 'autenticado' | 'anonimo' | 'sin-servidor'

const usuario = ref<Perfil | null>(null)
const estado = ref<EstadoSesion>('desconocido')
/** Motivo del último cierre involuntario, para mostrarlo en el login. */
const motivoSalida = ref<string | null>(null)

let consulta: Promise<EstadoSesion> | null = null

/** Consulta la sesión una sola vez aunque varias partes la pidan a la vez. */
function cargar (forzar = false): Promise<EstadoSesion> {
  if (!forzar && estado.value !== 'desconocido' && estado.value !== 'sin-servidor') {
    return Promise.resolve(estado.value)
  }
  if (consulta) {
    return consulta
  }
  consulta = authApi.me()
    .then(p => {
      usuario.value = p
      estado.value = 'autenticado'
      return estado.value
    })
    .catch((error: unknown) => {
      const sinSesion = error instanceof ApiError && error.tipo === 'sin-sesion'
      // Al revalidar, un servidor caído no cierra una sesión que ya estaba abierta.
      if (!sinSesion && estado.value === 'autenticado') {
        return estado.value
      }
      if (sinSesion && estado.value === 'autenticado') {
        motivoSalida.value = 'Tu sesión terminó. Vuelve a entrar para continuar.'
      }
      usuario.value = null
      estado.value = sinSesion ? 'anonimo' : 'sin-servidor'
      return estado.value
    })
    .finally(() => {
      consulta = null
    })
  return consulta
}

function autenticar (p: Perfil) {
  usuario.value = p
  estado.value = 'autenticado'
  motivoSalida.value = null
}

function entrar (email: string, password: string) {
  return authApi.login(email.trim(), password).then(p => {
    if ('seleccionarRol' in p) {
      motivoSalida.value = null
      return p
    }
    autenticar(p)
    return null
  })
}

async function elegirRol (tokenSeleccion: string, rol: Rol) {
  autenticar(await authApi.elegirRol(tokenSeleccion, rol))
}

async function salir () {
  try {
    await authApi.logout()
  } finally {
    // Aunque el servidor no conteste, la sesión local se descarta.
    usuario.value = null
    estado.value = 'anonimo'
  }
}

// Una petición autenticada respondió 401: la sesión venció o se revocó.
onSesionPerdida(() => {
  if (estado.value !== 'autenticado') {
    return
  }
  usuario.value = null
  estado.value = 'anonimo'
  motivoSalida.value = 'Tu sesión terminó. Vuelve a entrar para continuar.'
})

const iniciales = computed(() => {
  const n = usuario.value?.nombre?.trim() ?? ''
  if (!n) {
    return '··'
  }
  const partes = n.split(/\s+/)
  return ((partes[0]?.[0] ?? '') + (partes.length > 1 ? partes.at(-1)![0] : (partes[0]?.[1] ?? ''))).toUpperCase()
})

/*
 * Revalidación: al volver a la pestaña (si pasó más de un minuto) se
 * pregunta al servidor si la sesión sigue viva. Así un cierre desde otro
 * lado, un cambio de rol o el vencimiento se notan sin esperar a un error.
 */
let ultimaRevision = Date.now()
if (typeof document !== 'undefined') {
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState !== 'visible' || estado.value !== 'autenticado') {
      return
    }
    if (Date.now() - ultimaRevision < 60_000) {
      return
    }
    ultimaRevision = Date.now()
    cargar(true)
  })
}

const esAdmin = computed(() => usuario.value?.rol === 'admin')
const puedeOperar = computed(() => esAdmin.value || usuario.value?.rol === 'operador')
const nombres: Record<Rol, string> = { admin: 'Administrador', operador: 'Operador', lector: 'Lector' }
const rolLabel = computed(() => usuario.value ? nombres[usuario.value.rol] : '')
const avisoRoles = computed(() => {
  const perfil = usuario.value
  if (!perfil) {
    return ''
  }
  const otros = perfil.roles.filter(rol => rol !== perfil.rol).map(rol => nombres[rol])
  return otros.length > 0 ? `También puedes entrar como: ${otros.join(', ')}. Cierra sesión para cambiar.` : ''
})

export function useSesion () {
  return {
    usuario: readonly(usuario),
    estado: readonly(estado),
    motivoSalida,
    iniciales,
    esAdmin,
    puedeOperar,
    rolLabel,
    avisoRoles,
    cargar,
    entrar,
    elegirRol,
    salir,
    /** Guarda el perfil que devolvió el servidor tras editarlo. */
    actualizar: (p: Perfil) => {
      usuario.value = p
    },
  }
}

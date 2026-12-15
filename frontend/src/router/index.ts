/**
 * router/index.ts
 *
 * Rutas manuales de ./src/pages/*.vue y guarda de sesión.
 */

import { createRouter, createWebHistory } from 'vue-router'
import { useSesion } from '@/composables/useSesion'
import Swal from '@/lib/swal'
import Administracion from '@/pages/Administracion.vue'
import Alertas from '@/pages/Alertas.vue'
import Dashboard from '@/pages/Dashboard.vue'
import DispositivoDetalle from '@/pages/DispositivoDetalle.vue'
import Dispositivos from '@/pages/Dispositivos.vue'
import HistorialWhatsapp from '@/pages/HistorialWhatsapp.vue'
import Login from '@/pages/Login.vue'
import Notificaciones from '@/pages/Notificaciones.vue'
import Perfil from '@/pages/Perfil.vue'
import Reportes from '@/pages/Reportes.vue'
import Tickets from '@/pages/Tickets.vue'

declare module 'vue-router' {
  interface RouteMeta {
    /** Ruta accesible sin sesión (se muestra sin el marco de la app). */
    publica?: boolean
    /** Solo administradores. El backend lo exige también; esto evita la pantalla rota. */
    soloAdmin?: boolean
  }
}

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/login', component: Login, meta: { publica: true } },
    { path: '/dashboard', component: Dashboard },
    { path: '/dispositivos', component: Dispositivos },
    { path: String.raw`/dispositivos/:id(\d+)`, component: DispositivoDetalle },
    { path: '/alertas', component: Alertas },
    { path: '/tickets', component: Tickets },
    { path: '/reportes', component: Reportes },
    { path: '/notificaciones', component: Notificaciones },
    { path: '/historial-whatsapp', component: HistorialWhatsapp },
    { path: '/administracion', component: Administracion, meta: { soloAdmin: true } },
    { path: '/perfil', component: Perfil },
  ],
})

/*
 * Guarda de sesión. La autoridad es el backend: cada carga en frío consulta
 * /api/auth/me. Sin sesión (o sin servidor) se va al login conservando a
 * dónde se quería ir.
 */
router.beforeEach(async (to, from) => {
  const sesion = useSesion()
  const estado = await sesion.cargar()

  if (to.meta.publica) {
    // Con sesión vigente no tiene caso ver el login: se sigue a donde iba.
    if (estado !== 'autenticado') {
      return true
    }
    const r = to.query.redirect
    return typeof r === 'string' && r.startsWith('/') && !r.startsWith('//') && !r.startsWith('/login') ? r : '/dashboard'
  }

  if (estado === 'autenticado') {
    if (to.meta.soloAdmin && !sesion.esAdmin.value) {
      Swal.fire({ toast: true, icon: 'info', title: 'Esa sección es solo para administradores.' })
      // Si venía de otra pantalla se queda ahí; en carga directa, al Dashboard.
      return from.matched.length > 0 && !from.meta.publica ? false : '/dashboard'
    }
    return true
  }
  return { path: '/login', query: to.fullPath === '/dashboard' ? {} : { redirect: to.fullPath } }
})

export default router

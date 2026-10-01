/**
 * router/index.ts
 *
 * Manual routes for ./src/pages/*.vue
 */

import { createRouter, createWebHistory } from 'vue-router'
import Dashboard from '@/pages/Dashboard.vue'
import Pronto from '@/pages/Pronto.vue'
import Dispositivos from '@/pages/Dispositivos.vue'
import Alertas from '@/pages/Alertas.vue'
import Tickets from '@/pages/Tickets.vue'
import Reportes from '@/pages/Reportes.vue'
import Administracion from '@/pages/Administracion.vue'
import Notificaciones from '@/pages/Notificaciones.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/dashboard', component: Dashboard },
    { path: '/dispositivos', component: Dispositivos },
    { path: '/alertas', component: Alertas },
    { path: '/tickets', component: Tickets },
    { path: '/reportes', component: Reportes },
    { path: '/notificaciones', component: Notificaciones },
    { path: '/administracion', component: Administracion },
    { path: '/perfil', component: Pronto },
  ],
})

export default router
/**
 * router/index.ts
 *
 * AppFrame.vue es el layout: todas las páginas cuelgan de él como rutas hijas.
 */

import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    component: () => import('@/components/AppFrame.vue'),
    children: [
      { path: '', redirect: '/dashboard' },
      { path: 'dashboard', name: 'dashboard', component: () => import('@/pages/Dashboard.vue') },
      { path: 'dispositivos', name: 'dispositivos', component: () => import('@/pages/Dispositivos.vue') },
      { path: 'dispositivos/topologia', name: 'dispositivos-topologia', component: () => import('@/pages/Pronto.vue') },
      { path: 'dispositivos/:id', name: 'dispositivo-detalle', component: () => import('@/pages/DispositivoDetalle.vue') },
      { path: 'alertas', name: 'alertas', component: () => import('@/pages/Alertas.vue') },
      { path: 'tickets', name: 'tickets', component: () => import('@/pages/Tickets.vue') },
      { path: 'reportes', name: 'reportes', component: () => import('@/pages/Reportes.vue') },
      { path: 'notificaciones', name: 'notificaciones', component: () => import('@/pages/Notificaciones.vue') },
      { path: 'administracion', name: 'administracion', component: () => import('@/pages/Administracion.vue') },
      { path: 'perfil', name: 'perfil', component: () => import('@/pages/Pronto.vue') },
      { path: ':pathMatch(.*)*', name: 'no-encontrado', component: () => import('@/pages/NoEncontrada.vue') },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

export default router

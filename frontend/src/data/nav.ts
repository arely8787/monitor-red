export interface NavItem {
  titulo: string
  icono: string
  to: string
  grupo: 'operacion' | 'sistema'
  /** Solo visible y accesible para administradores (el backend también lo exige). */
  soloAdmin?: boolean
}

export const navItems: NavItem[] = [
  { titulo: 'Dashboard', icono: 'mdi-pulse', to: '/dashboard', grupo: 'operacion' },
  { titulo: 'Dispositivos', icono: 'mdi-router-network', to: '/dispositivos', grupo: 'operacion' },
  { titulo: 'Alertas', icono: 'mdi-alert-octagon-outline', to: '/alertas', grupo: 'operacion' },
  { titulo: 'Tickets', icono: 'mdi-ticket-confirmation-outline', to: '/tickets', grupo: 'operacion' },
  { titulo: 'Reportes', icono: 'mdi-chart-box-outline', to: '/reportes', grupo: 'operacion' },
  { titulo: 'Notificaciones', icono: 'mdi-bell-outline', to: '/notificaciones', grupo: 'sistema' },
  { titulo: 'Historial WhatsApp', icono: 'mdi-whatsapp', to: '/historial-whatsapp', grupo: 'sistema' },
  { titulo: 'Administración', icono: 'mdi-tune-variant', to: '/administracion', grupo: 'sistema', soloAdmin: true },
]

/** Secciones visibles para un rol. */
export const navPara = (esAdmin: boolean) => navItems.filter(n => esAdmin || !n.soloAdmin)

/**
 * src/plugins/vuetify.ts
 */

import { createVuetify } from 'vuetify'
import '@mdi/font/css/materialdesignicons.css'
import 'vuetify/styles'
import '@fontsource/inter/400.css'
import '@fontsource/inter/500.css'
import '@fontsource/inter/600.css'
import '@fontsource/jetbrains-mono/400.css'
import '@fontsource/jetbrains-mono/500.css'

export default createVuetify({
  theme: {
    defaultTheme: 'customDark',
    themes: {
      customDark: {
        dark: true,
        colors: {
          background: '#060b14',
          surface: '#0d1520',
          'surface-variant': '#111d2e',
          border: '#1a2b42',
          primary: '#0ea5e9',
          'primary-darken-1': '#0369a1',
          secondary: '#475569',
          success: '#22c55e',
          error: '#ef4444',
          warning: '#f59e0b',
          info: '#0ea5e9',
          'on-background': '#cbd5e1',
          'on-surface': '#cbd5e1',
        },
      },
    },
  },
  defaults: {
    global: {
      density: 'compact',
    },
    VCard: {
      flat: true,
      border: true,
      rounded: 'xs',
      color: 'surface',
    },
    VSheet: {
      border: true,
      rounded: 'xs',
      color: 'surface',
    },
    VBtn: {
      rounded: 'xs',
    },
    VChip: {
      rounded: 'xs',
    },
    VDataTable: {
      density: 'compact',
    },
    VTextField: {
      variant: 'outlined',
      density: 'compact',
    },
    VSelect: {
      variant: 'outlined',
      density: 'compact',
    },
  },
})
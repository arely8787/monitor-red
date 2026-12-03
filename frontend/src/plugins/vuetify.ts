/**
 * src/plugins/vuetify.ts
 *
 * Tema "Pulso": tinta profunda, superficies de vidrio y un solo acento.
 * Los colores de estado (verde / ámbar / rojo) son la única fuente de color
 * fuerte en la interfaz: si algo brilla, es porque importa.
 */

import { createVuetify } from 'vuetify'
import { TEMA_VUETIFY, temaInicial } from '@/composables/useTema'
import '@mdi/font/css/materialdesignicons.css'
import 'vuetify/styles'
import '@fontsource-variable/inter-tight/wght.css'
import '@fontsource/inter/400.css'
import '@fontsource/inter/500.css'
import '@fontsource/inter/600.css'
import '@fontsource/instrument-serif/400-italic.css'
import '@fontsource/jetbrains-mono/400.css'
import '@fontsource/jetbrains-mono/500.css'
import '@/styles/pulso.scss'

export default createVuetify({
  theme: {
    // Arranca con el tema que eligió la persona (lo lee index.html antes de pintar).
    defaultTheme: TEMA_VUETIFY[temaInicial()],
    themes: {
      // Misma idea en papel cálido: estados más oscuros para leerse sobre blanco.
      pulsoClaro: {
        dark: false,
        colors: {
          'background': '#F3F0EA',
          'surface': '#FFFFFF',
          'surface-bright': '#FFFFFF',
          'surface-variant': '#EAE6DD',
          'border': '#D3CCBF',
          'on-info': '#FFFFFF',
          'primary': '#D83C20',
          'primary-darken-1': '#B9301A',
          'secondary': '#645F56',
          'success': '#13804F',
          'error': '#C72A45',
          'warning': '#9A5B00',
          'info': '#2F55C4',
          'on-background': '#3A3732',
          'on-surface': '#3A3732',
          'on-surface-variant': '#3A3732',
          'on-primary': '#FFFFFF',
          'on-success': '#FFFFFF',
          'on-error': '#FFFFFF',
          'on-warning': '#FFFFFF',
        },
        variables: {
          'border-color': '#1C1914',
          'border-opacity': 0.12,
          'high-emphasis-opacity': 0.92,
          'medium-emphasis-opacity': 0.64,
        },
      },
      pulso: {
        dark: true,
        colors: {
          'background': '#0B0C10',
          'surface': '#16181F',
          'surface-bright': '#1C1F28',
          'surface-variant': '#1C1F28',
          'border': '#262A35',
          'on-info': '#0B0C10',
          'primary': '#FF4D2E',
          'primary-darken-1': '#D93A1F',
          'secondary': '#8D877C',
          'success': '#3DCF8E',
          'error': '#FF5D73',
          'warning': '#E6A23C',
          'info': '#9EB6FF',
          'on-background': '#C9C3B6',
          'on-surface': '#C9C3B6',
          'on-primary': '#0B0C10',
          'on-success': '#0B0C10',
          'on-error': '#0B0C10',
          'on-warning': '#0B0C10',
        },
        variables: {
          'border-color': '#F3EFE6',
          'border-opacity': 0.09,
          'high-emphasis-opacity': 0.96,
          'medium-emphasis-opacity': 0.62,
        },
      },
    },
  },
  defaults: {
    global: {
      density: 'compact',
      // Sin ondas de Material: la respuesta al clic es física (escala con resorte).
      ripple: false,
    },
    VCard: {
      flat: true,
      rounded: true,
      color: 'surface',
    },
    VSheet: {
      rounded: true,
      color: 'surface',
    },
    VBtn: {
      rounded: true,
      class: 'text-none',
      variant: 'flat',
    },
    VChip: {
      rounded: true,
    },
    VDataTable: {
      density: 'comfortable',
      hover: true,
      // En teléfono (< 600 px) cada fila se vuelve una tarjeta: nada de
      // desplazamiento horizontal dentro de la página.
      mobileBreakpoint: 'sm',
    },
    VTextField: {
      variant: 'solo-filled',
      density: 'compact',
      flat: true,
      rounded: true,
    },
    VTextarea: {
      variant: 'solo-filled',
      flat: true,
      rounded: true,
    },
    VSelect: {
      variant: 'solo-filled',
      density: 'compact',
      flat: true,
      rounded: true,
    },
    VSwitch: {
      color: 'primary',
      inset: true,
    },
    VDialog: {
      scrim: 'var(--scrim-solid)',
      transition: 'dialog-pop',
    },
    VTooltip: {
      location: 'top',
    },
  },
})

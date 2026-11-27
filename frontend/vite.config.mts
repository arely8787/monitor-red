import { fileURLToPath, URL } from 'node:url'
import Vue from '@vitejs/plugin-vue'
import Fonts from 'unplugin-fonts/vite'
import { build, defineConfig } from 'vite'
import Vuetify, { transformAssetUrls } from 'vite-plugin-vuetify'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [
    Vue({
      template: { transformAssetUrls },
    }),
    // https://github.com/vuetifyjs/vuetify-loader/tree/master/packages/vite-plugin#readme
    Vuetify({
      autoImport: true,
      styles: {
        configFile: 'src/styles/settings.scss',
      },
    }),
    Fonts({
      fontsource: {
        families: [
          {
            name: 'Roboto',
            weights: [100, 300, 400, 500, 700, 900],
            styles: ['normal', 'italic'],
          },
        ],
      },
    }),
  ],
  define: { 'process.env': {} },
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('src', import.meta.url)),
    },
    extensions: [
      '.js',
      '.json',
      '.jsx',
      '.mjs',
      '.ts',
      '.tsx',
      '.vue',
    ],
  },
  server: {
    port: 3000,
    // La API se consume con rutas relativas (/api, /readyz) desde el mismo
    // origen que Pulso: la cookie de sesión queda en localhost:3000 y el
    // backend recibe el Origin del navegador, que debe estar en
    // CORS_ALLOW_ORIGINS. VITE_API_PROXY permite apuntar a otro backend.
    proxy: {
      '/api': { target: process.env.VITE_API_PROXY ?? 'http://127.0.0.1:8081' },
      '/readyz': { target: process.env.VITE_API_PROXY ?? 'http://127.0.0.1:8081' },
      '/healthz': { target: process.env.VITE_API_PROXY ?? 'http://127.0.0.1:8081' },
    },
  },
  build: {
    outDir: '../internal/web/dist',
    emptyOutDir: true,
  },
})



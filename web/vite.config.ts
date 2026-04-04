import { fileURLToPath, URL } from 'node:url'

import tailwindcss from '@tailwindcss/vite'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  build: {
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (!id.includes('node_modules')) {
            return
          }

          if (id.includes('node_modules/@vue/') || id.includes('node_modules/vue/')) {
            return 'vue-core'
          }

          if (id.includes('/vue-router/')) {
            return 'vue-router'
          }

          if (id.includes('/axios/')) {
            return 'axios'
          }

          if (id.includes('/element-plus/')) {
            return 'element-plus'
          }

          if (id.includes('/@element-plus/icons-vue/')) {
            return 'element-plus-icons'
          }

          return 'vendor'
        },
      },
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/healthz': 'http://127.0.0.1:8080',
      '/v1': 'http://127.0.0.1:8080',
    },
  },
})

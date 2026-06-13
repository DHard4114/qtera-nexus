import { defineConfig } from 'vite'
import { fileURLToPath, URL } from 'node:url'
import vue from '@vitejs/plugin-vue'
import autoprefixer from 'autoprefixer'
import tailwindcss from '@tailwindcss/vite'


// https://vite.dev/config/
export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    /* KUNCI PERBAIKAN: Beri tahu Vite agar mengarahkan '@' ke folder 'src' */
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  /* Konfigurasi integrasi Tailwind v4 & PostCSS */
  css: {
    postcss: {
      plugins: [
        autoprefixer(),
      ],
    },
  },
  server: {
  port: 5173,
  proxy: {
    '/api': { target: 'http://localhost:8080', changeOrigin: true }
  }
}
})

import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'

// Режим по умолчанию: development и demo — на моках, production — реальный API.
// Переопределяется переменной окружения VITE_USE_MOCKS (true/false).
export default defineConfig(({ mode }) => ({
  define: {
    'import.meta.env.VITE_USE_MOCKS': JSON.stringify(process.env.VITE_USE_MOCKS ?? String(mode !== 'production')),
  },
  plugins: [vue()],
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  server: {
    port: 5173,
    // Реальный API (Nginx API Gateway) подключается через прокси, когда VITE_USE_MOCKS=false
    proxy: { '/api': { target: process.env.VITE_PROXY_TARGET ?? 'http://localhost:8080', changeOrigin: true } },
  },
  // ECharts (~170 КБ gzip) грузится только вместе со страницей статистики (ленивый маршрут)
  build: { chunkSizeWarningLimit: 600 },
  test: { environment: 'jsdom', include: ['tests/**/*.spec.ts'], globals: false,
    coverage: { provider: 'v8', include: ['src/**/*.{ts,vue}'], exclude: ['src/main.ts', 'src/views/**'], reporter: ['text-summary', 'html'] } },
}))

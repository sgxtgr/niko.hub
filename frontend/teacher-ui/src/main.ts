import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import { router } from './router'
import { configureClient } from '@/api/client'
import { createMockFetch } from '@/api/mock/transport'
import { useAuthStore } from '@/stores/auth'
import './styles/tokens.css'
import './styles/base.css'

const app = createApp(App)
const pinia = createPinia()
app.use(pinia)

const auth = useAuthStore(pinia)
configureClient({
  getToken: () => auth.token,
  // 401 в любом запросе (токен 30 мин / таймаут сессии 60 мин, NFR-09, NFR-12) → на экран входа
  onUnauthorized: () => {
    auth.clear()
    void router.push({ path: '/login', query: { reason: 'expired' } })
  },
  fetchImpl: import.meta.env.VITE_USE_MOCKS === 'true' ? createMockFetch() : null,
})

app.use(router)
app.mount('#app')

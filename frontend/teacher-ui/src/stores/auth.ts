import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { authApi } from '@/api/endpoints'
import type { AuthUser, Role } from '@/api/types'

const STORAGE_KEY = 'niko.session'
// Токен хранится в памяти. Для удобства разработки на моках сессия переживает перезагрузку вкладки;
// на реальном API нужен refresh по HttpOnly-cookie (см. docs/API_GAPS.md).
const persist = import.meta.env.VITE_USE_MOCKS === 'true'

function restore(): { token: string; user: AuthUser } | null {
  if (!persist) return null
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY)
    return raw ? (JSON.parse(raw) as { token: string; user: AuthUser }) : null
  } catch {
    return null
  }
}

export const useAuthStore = defineStore('auth', () => {
  const saved = restore()
  const token = ref<string | null>(saved?.token ?? null)
  const user = ref<AuthUser | null>(saved?.user ?? null)

  const isAuthenticated = computed(() => token.value !== null && user.value !== null)
  const role = computed<Role | null>(() => user.value?.role ?? null)

  async function login(login: string, password: string): Promise<void> {
    const res = await authApi.login({ login, password })
    token.value = res.accessToken
    user.value = res.user
    if (persist) {
      try { sessionStorage.setItem(STORAGE_KEY, JSON.stringify({ token: res.accessToken, user: res.user })) } catch { /* private mode */ }
    }
  }

  function clear(): void {
    token.value = null
    user.value = null
    try { sessionStorage.removeItem(STORAGE_KEY) } catch { /* private mode */ }
  }

  async function logout(): Promise<void> {
    try { await authApi.logout() } catch { /* сессия всё равно сбрасывается локально */ }
    clear()
  }

  return { token, user, isAuthenticated, role, login, logout, clear }
})

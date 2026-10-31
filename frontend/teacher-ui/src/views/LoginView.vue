<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { errorMessage } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import { homeFor } from '@/router'

// Экран входа учителя/администратора. Единый экран авторизации ученика делает Core Frontend (Салюков) —
// при объединении достаточно оставить один из двух, логика (authStore.login) общая.
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const login = ref('')
const password = ref('')
const error = ref<string | null>(route.query.reason === 'expired' ? 'Сессия истекла. Войдите заново.' : null)
const busy = ref(false)
const mocks = import.meta.env.VITE_USE_MOCKS === 'true'

async function submit(): Promise<void> {
  busy.value = true
  error.value = null
  try {
    await auth.login(login.value.trim(), password.value)
    const target = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/') ? route.query.redirect : homeFor(auth.role)
    await router.push(target)
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="login">
    <form class="card login__form" novalidate @submit.prevent="submit">
      <h1>Вход в NIKO.hub</h1>
      <p class="hint">Кабинет учителя и администратора</p>
      <div v-if="error" class="alert alert--bad" role="alert">{{ error }}</div>
      <div class="field">
        <label for="login">Логин</label>
        <input id="login" v-model="login" class="input" autocomplete="username" required />
      </div>
      <div class="field">
        <label for="password">Пароль</label>
        <input id="password" v-model="password" class="input" type="password" autocomplete="current-password" required />
      </div>
      <button type="submit" class="btn" :disabled="busy || !login || !password">{{ busy ? 'Входим…' : 'Войти' }}</button>
      <p v-if="mocks" class="hint">Демо-режим (моки): <span class="mono">teacher / teacher</span> или <span class="mono">admin / admin</span></p>
    </form>
  </main>
</template>

<style scoped>
.login { min-height: 100%; display: grid; place-items: center; padding: 24px; }
.login__form { width: min(400px, 100%); display: flex; flex-direction: column; gap: 14px; padding: 24px; }
</style>

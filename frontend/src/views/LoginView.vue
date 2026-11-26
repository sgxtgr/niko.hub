<template>
  <div class="login-page">
    <!-- Логотип в левом верхнем углу (возврат на лендинг) -->
    <button class="top-logo-btn" title="На главную" @click="router.push('/')">
      <div class="logo-ring">
        <div class="logo-inner"></div>
        <div class="logo-notch"></div>
      </div>
    </button>

    <!-- Полупрозрачный 3D-декор на фоне -->
    <div class="bg-torus" aria-hidden="true"></div>

    <!-- Карточка входа -->
    <form class="login-card" @submit.prevent="handleSubmit" novalidate>
      <h1 class="card-title">Вход</h1>

      <!-- Поле Логин -->
      <div class="field-group">
        <label for="login-input" class="field-label">Логин</label>
        <div class="input-wrapper" :class="{ error: loginError }">
          <input
            id="login-input"
            v-model="login"
            type="text"
            placeholder="Введите логин"
            autocomplete="username"
            @input="clearErrors"
          />
        </div>
      </div>

      <!-- Поле Пароль -->
      <div class="field-group">
        <label for="password-input" class="field-label">Пароль</label>
        <div class="input-wrapper" :class="{ error: passwordError }">
          <input
            id="password-input"
            v-model="password"
            :type="showPassword ? 'text' : 'password'"
            placeholder="Введите пароль"
            autocomplete="current-password"
            @input="clearErrors"
          />
          <button
            type="button"
            class="eye-btn"
            :title="showPassword ? 'Скрыть пароль' : 'Показать пароль'"
            @click="showPassword = !showPassword"
          >
            <!-- Глаз открыт / перечёркнут -->
            <svg
              v-if="!showPassword"
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.8"
            >
              <path d="M1 12s4-7 11-7 11 7 11 7-4 7-11 7-11-7-11-7z" />
              <circle cx="12" cy="12" r="3" />
            </svg>
            <svg
              v-else
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.8"
            >
              <path d="M17.94 17.94A10.94 10.94 0 0 1 12 19c-7 0-11-7-11-7a21.77 21.77 0 0 1 5.06-5.94" />
              <path d="M9.9 4.24A10.94 10.94 0 0 1 12 5c7 0 11 7 11 7a21.8 21.8 0 0 1-3.17 4.27" />
              <line x1="1" y1="1" x2="23" y2="23" />
            </svg>
          </button>
        </div>
      </div>

      <!-- Плашка ошибки -->
      <div v-if="errorMessage" class="error-banner">
        <span class="error-cross">✕</span>
        <span>{{ errorMessage }}</span>
      </div>

      <!-- Кнопка Войти -->
      <div class="submit-row">
        <button type="submit" class="btn-submit" :disabled="isLoading">
          <span>{{ isLoading ? 'Вход...' : 'Войти' }}</span>
          <span class="yellow-triangle">▶</span>
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const login = ref('')
const password = ref('')
const showPassword = ref(false)
const isLoading = ref(false)

const loginError = ref(false)
const passwordError = ref(false)
const errorMessage = ref('')

// Временные тестовые аккаунты (позже заменим на apiClient.post('/auth/login'))
const MOCK_USERS: Record<string, string> = {
  kriper2004: 'secure_password',
  stud1: '1234',
  teach1: '1234',
  admin1: '1234'
}

function clearErrors() {
  loginError.value = false
  passwordError.value = false
  errorMessage.value = ''
}

function handleSubmit() {
  clearErrors()

  const trimmedLogin = login.value.trim()
  const trimmedPassword = password.value.trim()

  // Валидация пустых полей
  if (!trimmedLogin && !trimmedPassword) {
    loginError.value = true
    passwordError.value = true
    errorMessage.value = 'Введите логин и пароль'
    return
  }

  if (!trimmedLogin) {
    loginError.value = true
    errorMessage.value = 'Введите логин'
    return
  }

  if (!trimmedPassword) {
    passwordError.value = true
    errorMessage.value = 'Введите пароль'
    return
  }

  // Проверка учётных данных
  if (MOCK_USERS[trimmedLogin] !== trimmedPassword) {
    loginError.value = true
    passwordError.value = true
    errorMessage.value = 'Неправильный логин или пароль'
    return
  }

  // Успешный вход и роутинг по роли
  localStorage.setItem('niko_user_login', trimmedLogin)

  if (trimmedLogin === 'teach1') {
    router.push('/teacher')
  } else if (trimmedLogin === 'admin1') {
    router.push('/admin')
  } else {
    router.push('/student')
  }
}
</script>

<style scoped>
.login-page {
  position: relative;
  min-height: 100vh;
  width: 100%;
  background: #ffffff;
  color: #111111;
  font-family: 'Inter', system-ui, -apple-system, sans-serif;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

/* Логотип сверху слева */
.top-logo-btn {
  position: absolute;
  top: 20px;
  left: 24px;
  background: none;
  border: none;
  padding: 0;
  cursor: pointer;
  z-index: 10;
}

.logo-ring {
  position: relative;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: linear-gradient(135deg, #666666, #2b2b2b);
  display: flex;
  align-items: center;
  justify-content: center;
}

.logo-inner {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: #ffffff;
}

.logo-notch {
  position: absolute;
  top: 5px;
  right: 5px;
  width: 0;
  height: 0;
  border-left: 5px solid transparent;
  border-right: 5px solid transparent;
  border-bottom: 8px solid #ffffff;
  transform: rotate(45deg);
}

/* Полупрозрачное 3D-кольцо на фоне */
.bg-torus {
  position: absolute;
  width: 560px;
  height: 700px;
  border-radius: 50%;
  border: 90px solid rgba(232, 232, 236, 0.55);
  box-shadow:
    inset 18px 18px 40px rgba(255, 255, 255, 0.9),
    inset -18px -18px 45px rgba(180, 185, 195, 0.45),
    0 20px 60px rgba(160, 165, 175, 0.25);
  transform: rotate(-28deg);
  pointer-events: none;
}

/* Карточка формы */
.login-card {
  position: relative;
  z-index: 5;
  width: 100%;
  max-width: 460px;
  background: rgba(255, 255, 255, 0.96);
  border: 1px solid #333333;
  border-radius: 8px;
  padding: 28px 30px 30px;
  box-shadow: 0 8px 30px rgba(0, 0, 0, 0.04);
}

.card-title {
  font-size: 32px;
  font-weight: 700;
  margin: 0 0 18px;
}

.field-group {
  background: #ceccb6;
  border: 1px solid #9c9a86;
  border-radius: 6px;
  padding: 10px 12px 12px;
  margin-bottom: 14px;
}

.field-label {
  display: block;
  font-size: 16px;
  font-weight: 500;
  margin-bottom: 6px;
}

.input-wrapper {
  position: relative;
  display: flex;
  align-items: center;
  background: #ffffff;
  border: 1px solid #8c8a78;
  border-radius: 6px;
  overflow: hidden;
}

.input-wrapper.error {
  background: #f9dcdc;
  border-color: #c96b6b;
}

.input-wrapper input {
  width: 100%;
  border: none;
  background: transparent;
  padding: 9px 38px 9px 12px;
  font-size: 14px;
  color: #111111;
  outline: none;
}

.input-wrapper.error input,
.input-wrapper.error input::placeholder {
  color: #8f1d1d;
}

.eye-btn {
  position: absolute;
  right: 8px;
  background: none;
  border: none;
  color: #555555;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 4px;
}

/* Плашка ошибки */
.error-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  background: #f9dcdc;
  color: #8f1d1d;
  border-radius: 4px;
  padding: 6px 10px;
  font-size: 13px;
  font-weight: 500;
  margin-bottom: 14px;
}

.error-cross {
  font-size: 14px;
  font-weight: 700;
}

/* Кнопка Войти */
.submit-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 18px;
}

.btn-submit {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-width: 210px;
  background: #b8b59f;
  border: 1px solid #333333;
  border-radius: 6px;
  padding: 10px 16px;
  font-size: 22px;
  font-weight: 700;
  color: #111111;
  cursor: pointer;
}

.btn-submit:hover {
  background: #aca991;
}

.yellow-triangle {
  color: #fff200;
  -webkit-text-stroke: 1.5px #111111;
  font-size: 20px;
}
</style>
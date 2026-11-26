<template>
  <div class="student-page">
    <!-- Шапка -->
    <header class="top-bar">
      <div class="top-left">
        <div class="logo-ring" title="Выйти на экран входа" style="cursor: pointer" @click="router.push('/login')">
          <div class="logo-inner"></div>
          <div class="logo-notch"></div>
        </div>
      </div>

      <div class="top-right">
        <button class="btn-results" @click="router.push('/student/results')">
          Мои результаты
        </button>

        <div class="user-profile">
          <div class="user-text">
            <span class="user-name">Фамилия Имя</span>
            <span v-if="joinedClass" class="user-class">{{ joinedClass }} класс</span>
          </div>
          <div class="user-avatar">👤</div>
        </div>
      </div>
    </header>

    <!-- Основной контент -->
    <main class="content">
      <div class="content-inner">
        <h1 class="page-title">Подготовка к НИКО</h1>

        <!-- Две карточки режимов -->
        <div class="mode-cards">
          <div class="mode-card">
            <h2>Тренировка</h2>
            <p>Решайте задания в своём темпе и смотрите пояснения к ответам</p>
            <button class="btn-card" @click="startTraining">Начать</button>
          </div>

          <div class="mode-card">
            <h2>Симуляция</h2>
            <p>Пройдите пробную работу с ограничением по времени</p>
            <button class="btn-card" @click="router.push('/simulation/instruction')">
              К инструкции
            </button>
          </div>
        </div>

        <!-- Присоединение к классу -->
        <div class="join-section">
          <div class="join-label">
            <div class="join-title">Присоединитесь к классу</div>
            <div class="join-sub">введите код, выданный учителем</div>
          </div>

          <div class="join-form-col">
            <form class="join-box" @submit.prevent="handleJoinClass">
              <input
                v-model="classCode"
                type="text"
                class="code-input"
                :class="{
                  error: joinStatus === 'error',
                  success: joinStatus === 'success'
                }"
                placeholder="Введите код"
                @input="resetJoinStatus"
              />
              <button type="submit" class="btn-join">Присоединиться</button>
            </form>

            <div v-if="joinStatus === 'error'" class="join-feedback error">
              <span class="icon">✕</span>
              <span>{{ joinMessage }}</span>
            </div>

            <div v-if="joinStatus === 'success'" class="join-feedback success">
              <span class="icon">✓</span>
              <span>{{ joinMessage }}</span>
            </div>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useTestStore } from '../stores/testStore'

const router = useRouter()
const store = useTestStore()

const classCode = ref('')
const joinedClass = ref('')
const joinStatus = ref<'idle' | 'error' | 'success'>('idle')
const joinMessage = ref('')

// Временные коды классов из макета
const VALID_CODES: Record<string, string> = {
  '19FHBD6G': '6А',
  '789GSFB3': '6Б',
  '01H034GF': '6В'
}

function resetJoinStatus() {
  if (joinStatus.value !== 'idle') {
    joinStatus.value = 'idle'
    joinMessage.value = ''
  }
}

function handleJoinClass() {
  const code = classCode.value.trim().toUpperCase()

  if (!code) {
    joinStatus.value = 'error'
    joinMessage.value = 'Введите код класса'
    return
  }

  const foundClass = VALID_CODES[code]
  if (!foundClass) {
    joinStatus.value = 'error'
    joinMessage.value = 'Код класса неверный'
    return
  }

  joinedClass.value = foundClass
  joinStatus.value = 'success'
  joinMessage.value = `Вы присоединились к классу ${foundClass}!`
  localStorage.setItem('niko_student_class', foundClass)
}

function startTraining() {
  store.setMode('training')
  router.push('/test')
}

onMounted(() => {
  const savedClass = localStorage.getItem('niko_student_class')
  if (savedClass) {
    joinedClass.value = savedClass
  }
})
</script>

<style scoped>
.student-page {
  min-height: 100vh;
  background: #ffffff;
  color: #111111;
  font-family: 'Inter', system-ui, -apple-system, sans-serif;
  display: flex;
  flex-direction: column;
}

/* Шапка */
.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 24px;
  border-bottom: 1.5px solid #222222;
}

.top-right {
  display: flex;
  align-items: center;
  gap: 20px;
}

.logo-ring {
  position: relative;
  width: 34px;
  height: 34px;
  border-radius: 50%;
  background: linear-gradient(135deg, #666666, #2b2b2b);
  display: flex;
  align-items: center;
  justify-content: center;
}

.logo-inner {
  width: 20px;
  height: 20px;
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

.btn-results {
  background: #f5f4ee;
  border: 1px solid #888888;
  border-radius: 6px;
  padding: 7px 18px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
}

.btn-results:hover {
  background: #ebe9df;
}

.user-profile {
  display: flex;
  align-items: center;
  gap: 10px;
}

.user-text {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  line-height: 1.2;
}

.user-name {
  font-size: 15px;
  font-weight: 500;
}

.user-class {
  font-size: 12px;
  color: #444444;
}

.user-avatar {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  background: #777777;
  color: #ffffff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
}

/* Контент */
.content {
  flex: 1;
  display: flex;
  justify-content: center;
  padding: 48px 24px;
}

.content-inner {
  width: 100%;
  max-width: 780px;
}

.page-title {
  font-size: 32px;
  font-weight: 700;
  margin: 0 0 24px;
}

.mode-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  margin-bottom: 32px;
}

.mode-card {
  background: #ceccb6;
  border: 1px solid #8c8a78;
  border-radius: 6px;
  padding: 24px 28px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.mode-card h2 {
  font-size: 20px;
  font-weight: 700;
  margin: 0 0 12px;
}

.mode-card p {
  font-size: 14px;
  line-height: 1.4;
  margin: 0 0 28px;
  max-width: 260px;
}

.btn-card {
  background: #b1ae97;
  border: 1px solid #555555;
  border-radius: 6px;
  padding: 8px 28px;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  margin-top: auto;
}

.btn-card:hover {
  background: #a3a089;
}

/* Присоединение к классу */
.join-section {
  display: flex;
  align-items: flex-start;
  gap: 28px;
}

.join-label {
  padding-top: 6px;
  min-width: 210px;
}

.join-title {
  font-size: 15px;
  font-weight: 700;
  margin-bottom: 2px;
}

.join-sub {
  font-size: 12px;
  color: #444444;
}

.join-form-col {
  flex: 1;
}

.join-box {
  display: flex;
  align-items: center;
  gap: 8px;
  background: #ceccb6;
  border: 1px solid #8c8a78;
  border-radius: 6px;
  padding: 6px;
  max-width: 440px;
}

.code-input {
  flex: 1;
  background: #ffffff;
  border: 1px solid #888888;
  border-radius: 5px;
  padding: 8px 12px;
  font-size: 14px;
  outline: none;
}

.code-input.error {
  background: #f9dcdc;
  border-color: #c96b6b;
  color: #8f1d1d;
}

.code-input.error::placeholder {
  color: #8f1d1d;
}

.code-input.success {
  background: #e4f7e4;
  border-color: #3d8b40;
  color: #1b6e22;
}

.btn-join {
  background: #b1ae97;
  border: 1px solid #555555;
  border-radius: 5px;
  padding: 8px 16px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
}

.btn-join:hover {
  background: #a3a089;
}

.join-feedback {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
  font-size: 13px;
  font-weight: 500;
}

.join-feedback.error {
  color: #8f1d1d;
}

.join-feedback.success {
  color: #1b6e22;
}

.join-feedback .icon {
  font-size: 16px;
  font-weight: 700;
}
</style>
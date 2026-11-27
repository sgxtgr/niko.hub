<template>
  <div class="questionnaire-page">
    <header class="top-bar">
      <div class="logo-ring" @click="router.push('/student')">
        <div class="logo-inner"></div>
        <div class="logo-notch"></div>
      </div>

      <div class="user-profile">
        <span class="user-name">Фамилия Имя</span>
        <div class="user-avatar">👤</div>
      </div>
    </header>

    <!-- После отправки анкеты -->
    <main v-if="isSubmitted" class="done-screen">
      <h1>Симуляция завершена!</h1>
      <p>Работа на проверке. Результат появится в разделе «Мои результаты»</p>
      <button class="btn-beige" @click="router.push('/student')">
        На главную
      </button>
    </main>

    <!-- Форма анкеты -->
    <main v-else class="content">
      <div class="form-container">
        <h1>Анкета</h1>
        <p class="subtitle">
          Ответь на несколько вопросов о том, как ты учишься.<br />
          Ответы анкеты не влияют на балл за работу.
        </p>

        <form @submit.prevent="submitForm">
          <div class="q-block">
            <p class="q-title">
              1. Как часто ты ищешь дополнительную информацию для школьных заданий?
            </p>
            <label v-for="opt in frequencyOptions" :key="opt" class="radio-row">
              <input v-model="frequency" type="radio" name="freq" :value="opt" />
              <span>{{ opt }}</span>
            </label>
          </div>

          <div class="q-block">
            <p class="q-title">
              2. Какими источниками ты обычно пользуешься, когда нужно разобраться в новой теме?
            </p>
            <textarea
              v-model="sources"
              rows="4"
              class="text-input"
              placeholder="Например: учебник, видеоуроки, энциклопедии..."
            />
          </div>

          <div class="submit-wrap">
            <button type="submit" class="btn-beige">Отправить анкету</button>
          </div>
        </form>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const frequencyOptions = [
  'Почти каждый день',
  'Несколько раз в неделю',
  'Реже одного раза в неделю',
  'Никогда'
]

const frequency = ref('')
const sources = ref('')
const isSubmitted = ref(false)

function submitForm() {
  isSubmitted.value = true
}
</script>

<style scoped>
.questionnaire-page {
  min-height: 100vh;
  background: #ffffff;
  color: #111111;
  font-family: 'Inter', system-ui, -apple-system, sans-serif;
  display: flex;
  flex-direction: column;
}

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 24px;
  border-bottom: 1.5px solid #222222;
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
  cursor: pointer;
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

.user-profile {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 15px;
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
}

.content {
  flex: 1;
  display: flex;
  justify-content: center;
  padding: 40px 24px;
}

.form-container {
  width: 100%;
  max-width: 620px;
}

.form-container h1 {
  text-align: center;
  font-size: 30px;
  margin: 0 0 8px;
}

.subtitle {
  text-align: center;
  font-size: 14px;
  color: #555555;
  margin: 0 0 28px;
}

.q-block {
  margin-bottom: 22px;
}

.q-title {
  font-size: 15px;
  font-weight: 500;
  margin: 0 0 10px;
}

.radio-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  margin-bottom: 6px;
  cursor: pointer;
}

.text-input {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid #888888;
  font-size: 14px;
  font-family: inherit;
  resize: vertical;
}

.submit-wrap {
  display: flex;
  justify-content: center;
  margin-top: 24px;
}

.btn-beige {
  background: #ceccb6;
  border: 1.5px solid #222222;
  border-radius: 6px;
  padding: 9px 28px;
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
}

.done-screen {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: 12px;
}

.done-screen h1 {
  margin: 0;
  font-size: 28px;
}

.done-screen p {
  margin: 0 0 16px;
  font-size: 14px;
  color: #444444;
}
</style>

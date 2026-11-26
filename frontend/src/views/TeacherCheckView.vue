<template>
  <div class="check-app">
    <header class="top-bar">
      <div class="top-left">
        <div class="logo-ring" @click="router.push('/teacher')">
          <div class="logo-inner"></div>
          <div class="logo-notch"></div>
        </div>
        <button class="btn-back" @click="router.push('/teacher')">
          ← Сохранить и выйти из проверки
        </button>
      </div>

      <div class="user-profile">
        <span class="user-name">Фамилия Имя</span>
        <div class="user-avatar">👤</div>
      </div>
    </header>

    <main class="workspace">
      <!-- Слева: задание и ответ ученика -->
      <section class="left-pane">
        <h2 class="stimulus-header">Комплексное задание «ДЕЛОВОЙ АНГЛИЙСКИЙ»</h2>
        <p class="stimulus-instruction">Прочитайте текст.</p>
        <p class="stimulus-paragraph">
          Через 3 месяца Артур заканчивает обучение в колледже бизнеса и торговли. Он задумался о трудоустройстве, чтобы совмещать дальнейшее обучение с работой.
        </p>

        <div class="student-answer-box">
          <div class="answer-label">Ответ ученика (Задание {{ currentQ }}):</div>
          <p class="answer-text">
            «я смогу стать высокооплачиваемым и востребованным специалистом»
          </p>
        </div>
      </section>

      <!-- Справа: система оценивания и выставление балла -->
      <section class="right-pane">
        <div class="questions-bar">
          <span>Вопросы:</span>
          <span class="q-circle active">{{ currentQ }}</span>
        </div>

        <div class="criteria-body">
          <h3>Система оценивания задания</h3>

          <table class="criteria-table">
            <thead>
              <tr>
                <th>Балл</th>
                <th>Содержание критерия</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <td class="score-cell">1</td>
                <td>Выбран верный фрагмент («я смогу стать высокооплачиваемым и востребованным специалистом»).</td>
              </tr>
              <tr>
                <td class="score-cell">0</td>
                <td>Выбран неверный фрагмент, или ответ отсутствует.</td>
              </tr>
            </tbody>
          </table>

          <div class="grade-box">
            <span>Оценка учителя:</span>
            <button
              v-for="n in [0, 1]"
              :key="n"
              class="grade-btn"
              :class="{ selected: selectedScore === n }"
              @click="selectedScore = n"
            >
              {{ n }} {{ n === 1 ? 'балл' : 'баллов' }}
            </button>
          </div>
        </div>
      </section>
    </main>

    <footer class="bottom-bar">
      <button class="btn-prev" :disabled="currentQ === 1" @click="currentQ--">
        ◀ Предыдущий вопрос
      </button>
      <div class="block-indicator">Блок 1 / 3</div>
      <button class="btn-next" @click="handleNext">
        <span>{{ currentQ < 3 ? 'Следующий вопрос' : 'Завершить проверку работы' }}</span>
        <span class="yellow-triangle">▶</span>
      </button>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const currentQ = ref(1)
const selectedScore = ref<number | null>(null)

function handleNext() {
  if (currentQ.value < 3) {
    currentQ.value++
    selectedScore.value = null
  } else {
    alert('Проверка работы завершена!')
    router.push('/teacher')
  }
}
</script>

<style scoped>
.check-app {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: #ffffff;
  color: #111111;
  font-family: 'Inter', system-ui, -apple-system, sans-serif;
}

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 20px;
  border-bottom: 1.5px solid #222222;
}

.top-left,
.user-profile {
  display: flex;
  align-items: center;
  gap: 14px;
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

.btn-back {
  background: #dfdcca;
  border: 1px solid #666666;
  border-radius: 6px;
  padding: 6px 14px;
  font-size: 14px;
  cursor: pointer;
}

.user-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: #777777;
  color: #ffffff;
  display: flex;
  align-items: center;
  justify-content: center;
}

.workspace {
  display: grid;
  grid-template-columns: 1fr 1fr;
  flex: 1;
  min-height: 0;
}

.left-pane {
  border-right: 1.5px solid #222222;
  padding: 20px 24px;
  overflow-y: auto;
}

.stimulus-header {
  text-align: center;
  font-size: 15px;
  margin: 0 0 10px;
}

.stimulus-instruction {
  font-style: italic;
  font-size: 14px;
}

.stimulus-paragraph {
  font-size: 15px;
  line-height: 1.5;
  text-indent: 24px;
}

.student-answer-box {
  margin-top: 24px;
  background: #f5f4ee;
  border: 1px solid #888888;
  border-radius: 6px;
  padding: 14px;
}

.answer-label {
  font-size: 13px;
  font-weight: 700;
  margin-bottom: 6px;
}

.answer-text {
  margin: 0;
  font-size: 15px;
}

.right-pane {
  display: flex;
  flex-direction: column;
}

.questions-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 20px;
  border-bottom: 1.5px solid #222222;
}

.q-circle.active {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: #fff200;
  border: 2px solid #222222;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
}

.criteria-body {
  padding: 18px 24px;
  overflow-y: auto;
}

.criteria-body h3 {
  font-size: 15px;
  margin: 0 0 12px;
}

.criteria-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
  margin-bottom: 24px;
}

.criteria-table th,
.criteria-table td {
  border: 1px solid #444444;
  padding: 8px 10px;
  text-align: left;
}

.criteria-table th {
  background: #eae8dc;
}

.score-cell {
  text-align: center;
  font-weight: 700;
  width: 60px;
}

.grade-box {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 15px;
  font-weight: 600;
}

.grade-btn {
  background: #f5f4ee;
  border: 1.5px solid #666666;
  border-radius: 6px;
  padding: 7px 16px;
  cursor: pointer;
}

.grade-btn.selected {
  background: #8ee69e;
  border-color: #2e7d32;
  font-weight: 700;
}

.bottom-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  border-top: 1.5px solid #222222;
}

.btn-prev {
  background: #f7f6f0;
  border: 1px solid #888888;
  border-radius: 6px;
  padding: 8px 14px;
  cursor: pointer;
}

.btn-prev:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.block-indicator {
  border: 1px solid #888888;
  border-radius: 6px;
  padding: 6px 28px;
  font-size: 14px;
}

.btn-next {
  display: flex;
  align-items: center;
  gap: 12px;
  background: #cdc9b5;
  border: 2px solid #222222;
  border-radius: 6px;
  padding: 8px 16px;
  font-size: 15px;
  font-weight: 500;
  cursor: pointer;
}

.yellow-triangle {
  color: #fff200;
  -webkit-text-stroke: 1.5px #111111;
}
</style>
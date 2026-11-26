<template>
  <div class="niko-app">
    <!-- ВЕРХНЯЯ ПАНЕЛЬ -->
    <header class="top-bar">
      <div class="top-left">
        <!-- Фирменный логотип-кольцо -->
        <div class="logo-ring" title="На главную" @click="handleExit">
          <div class="logo-inner"></div>
          <div class="logo-notch"></div>
        </div>

        <button class="btn-exit" @click="handleExit">
          {{ store.mode === 'training' ? 'Закончить тренировку' : 'Выйти из симуляции' }}
        </button>

        <!-- Временный переключатель режимов для удобного тестирования -->
        <div class="dev-mode-toggle">
          <button
            :class="{ active: store.mode === 'training' }"
            @click="switchMode('training')"
          >
            Тренировка
          </button>
          <button
            :class="{ active: store.mode === 'simulation' }"
            @click="switchMode('simulation')"
          >
            Симуляция
          </button>
        </div>
      </div>

      <!-- Таймер по центру (только в Симуляции) -->
      <div v-if="store.mode === 'simulation'" class="top-center">
        <span class="timer-label">Осталось времени:</span>
        <span class="timer-value" :class="{ warning: timeLeft <= 60 }">
          {{ formattedTime }}
        </span>
      </div>

      <div class="top-right">
        <!-- Кнопка ИИ-помощника (только в Тренировке) -->
        <button
          v-if="store.mode === 'training'"
          class="btn-ai"
          :class="{ open: isAiOpen }"
          @click="isAiOpen = !isAiOpen"
        >
          <span>ИИ-помощник</span>
          <span class="ai-icon">🧩</span>
        </button>

        <div class="user-profile">
          <span class="user-name">Фамилия Имя</span>
          <div class="user-avatar">👤</div>
        </div>
      </div>
    </header>

    <!-- ЭКРАН ЗАВЕРШЕНИЯ -->
    <main v-if="isFinished" class="finished-screen">
      <h2>{{ store.mode === 'simulation' ? 'Симуляция завершена!' : 'Тренировка завершена!' }}</h2>
      <p v-if="store.mode === 'simulation'">
        Работа на проверке. Результат появится в разделе «Мои результаты».
      </p>
      <p v-else>
        Вы ответили на {{ answeredInBlockCount }} из {{ currentBlock.questions.length }} вопросов.
      </p>
      <div class="finished-actions">
        <button class="btn-beige" @click="router.push('/student')">На главную</button>
        <button class="btn-outline" @click="restartAll">Пройти заново</button>
      </div>
    </main>

    <!-- ОСНОВНАЯ ДВУХКОЛОНОЧНАЯ ОБЛАСТЬ -->
    <main v-else class="workspace">
      <!-- ЛЕВАЯ КОЛОНКА: либо ИИ-помощник, либо текст комплексного задания -->
      <section class="left-pane">
        <!-- Чат ИИ-помощника -->
        <div v-if="store.mode === 'training' && isAiOpen" class="ai-panel">
          <div class="ai-header">
            <span>ИИ-помощник</span>
            <button class="ai-close" @click="isAiOpen = false">✕</button>
          </div>

          <div class="ai-messages">
            <div
              v-for="(msg, idx) in aiMessages"
              :key="idx"
              class="ai-bubble"
              :class="msg.role"
            >
              {{ msg.text }}
            </div>
            <div v-if="isAiThinking" class="ai-thinking">••• Помощник думает</div>
          </div>

          <form class="ai-input-bar" @submit.prevent="sendAiMessage">
            <input
              v-model="aiInput"
              type="text"
              placeholder="Введите свой вопрос"
              :disabled="isAiThinking"
            />
            <button type="submit" class="ai-send-btn" :disabled="!aiInput.trim() || isAiThinking">
              ➤
            </button>
          </form>
        </div>

        <!-- Текст комплексного задания -->
        <div v-else class="stimulus-content">
          <h2 class="stimulus-header">{{ currentBlock.header }}</h2>
          <p class="stimulus-instruction">{{ currentBlock.instruction }}</p>
          <h3 class="stimulus-title">{{ currentBlock.title }}</h3>
          <p
            v-for="(paragraph, idx) in currentBlock.paragraphs"
            :key="idx"
            class="stimulus-paragraph"
          >
            {{ paragraph }}
          </p>
        </div>
      </section>

      <!-- ПРАВАЯ КОЛОНКА: навигация по вопросам + само задание -->
      <section class="right-pane">
        <!-- Полоса с кружочками вопросов -->
        <div class="questions-bar">
          <span class="questions-label">Вопросы:</span>
          <div class="question-circles">
            <button
              v-for="(q, index) in currentBlock.questions"
              :key="q.id"
              class="q-circle"
              :class="{
                active: index === store.currentIndex,
                answered: index !== store.currentIndex && Boolean(store.answers[q.id]?.trim())
              }"
              @click="goToQuestion(index)"
            >
              {{ index + 1 }}
            </button>
          </div>
        </div>

        <!-- Тело текущего вопроса -->
        <div v-if="currentQuestion" class="question-body">
          <h3 class="question-title">
            Вопрос {{ store.currentIndex + 1 }} / {{ currentBlock.questions.length }}. {{ currentBlock.title }}
          </h3>
          <p v-if="currentQuestion.instruction" class="question-instruction">
            {{ currentQuestion.instruction }}
          </p>

          <p
            v-for="(p, i) in currentQuestion.text"
            :key="i"
            class="question-paragraph"
          >
            {{ p }}
          </p>

          <p v-if="currentQuestion.prompt" class="question-prompt">
            {{ currentQuestion.prompt }}
          </p>

          <!-- Вариант 1: Текстовое поле -->
          <textarea
            v-if="currentQuestion.type === 'text'"
            class="answer-textarea"
            rows="3"
            placeholder="Введите ваш ответ..."
            :value="store.answers[currentQuestion.id] || ''"
            @input="onAnswerInput(currentQuestion.id, ($event.target as HTMLTextAreaElement).value)"
          />

          <!-- Вариант 2: Выбор одного ответа (радиокнопки) -->
          <div v-else-if="currentQuestion.type === 'radio'" class="radio-group">
            <label
              v-for="opt in currentQuestion.options"
              :key="opt"
              class="radio-option"
            >
              <input
                type="radio"
                :name="currentQuestion.id"
                :value="opt"
                :checked="store.answers[currentQuestion.id] === opt"
                @change="onAnswerInput(currentQuestion.id, opt)"
              />
              <span>{{ opt }}</span>
            </label>
          </div>
        </div>

        <!-- Плашки обратной связи (только в Тренировке) -->
        <div v-if="store.mode === 'training' && currentQuestion" class="feedback-area">
          <div v-if="checkStatus[currentQuestion.id] === 'correct'" class="banner-correct">
            Верно
          </div>
          <div v-else-if="checkStatus[currentQuestion.id] === 'wrong'" class="banner-wrong">
            Неверно. Попробуйте еще раз
          </div>
          <div v-if="shownSolutions[currentQuestion.id]" class="solution-banner">
            <p class="solution-title">Правильный ответ — «{{ currentQuestion.correctAnswer }}»</p>
            <p class="solution-text">{{ currentQuestion.explanation }}</p>
          </div>
        </div>
      </section>
    </main>

    <!-- НИЖНЯЯ ПАНЕЛЬ -->
    <footer v-if="!isFinished" class="bottom-bar">
      <!-- Футер для ТРЕНИРОВКИ -->
      <template v-if="store.mode === 'training'">
        <button class="btn-outline" @click="nextBlock">
          Пропустить комплексное задание
        </button>

        <div class="bottom-right">
          <template v-if="!isCurrentSolvedOrShown">
            <button class="btn-show-answer" @click="showAnswer">
              Показать ответ
            </button>
            <button class="btn-check-answer" @click="checkAnswer">
              Проверить ответ
            </button>
          </template>
          <button v-else class="btn-next-arrow" @click="goNextInTraining">
            <span>{{ isLastQuestionInBlock ? 'Следующее комплексное задание' : 'Следующий вопрос' }}</span>
            <span class="yellow-triangle">▶</span>
          </button>
        </div>
      </template>

      <!-- Футер для СИМУЛЯЦИИ -->
      <template v-else>
        <button
          class="btn-prev-arrow"
          :disabled="store.currentIndex === 0"
          @click="prevQuestion"
        >
          <span class="olive-triangle">◀</span>
          <span>Предыдущий вопрос</span>
        </button>

        <div class="block-indicator">
          Блок {{ currentBlockIndex + 1 }} / {{ blocks.length }}
        </div>

        <button class="btn-next-arrow" @click="goNextInSimulation">
          <span>{{ simulationNextLabel }}</span>
          <span class="yellow-triangle">▶</span>
        </button>
      </template>
    </footer>

    <!-- МОДАЛЬНОЕ ОКНО ПОДТВЕРЖДЕНИЯ ЗАВЕРШЕНИЯ БЛОКА (Симуляция) -->
    <div v-if="showBlockModal" class="modal-backdrop">
      <div class="modal-card">
        <button class="modal-close" @click="showBlockModal = false">✕</button>
        <h3>Вы точно хотите завершить блок {{ currentBlockIndex + 1 }}?</h3>
        <p v-if="unansweredNumbers.length > 0" class="modal-sub">
          Не выполнены задания № {{ unansweredNumbers.join(', ') }}
        </p>
        <p v-else class="modal-sub">
          Все задания блока выполнены.
        </p>
        <button class="btn-modal-confirm" @click="confirmFinishBlock">
          Завершить
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useTestStore, type TestMode } from '../stores/testStore'
import { syncAnswersBatch } from '../api/answerSync'
import { useAiChatSocket } from '../api/aiChatSocket'

interface Question {
  id: string
  type: 'text' | 'radio'
  instruction?: string
  text: string[]
  prompt?: string
  options?: string[]
  correctAnswer: string
  explanation: string
}

interface ComplexBlock {
  id: string
  header: string
  instruction: string
  title: string
  paragraphs: string[]
  questions: Question[]
}

const STORAGE_KEY = 'niko_answers_v2'
const BLOCK_SECONDS = 20 * 60 // 20 минут на блок

const store = useTestStore()
const router = useRouter()

// Мок-данные по макету из Figma
const blocks: ComplexBlock[] = [
  {
    id: 'b1',
    header: 'Комплексное задание «ДЕЛОВОЙ АНГЛИЙСКИЙ»',
    instruction: 'Прочитайте текст.',
    title: 'ДЕЛОВОЙ АНГЛИЙСКИЙ',
    paragraphs: [
      'Через 3 месяца Артур заканчивает обучение в колледже бизнеса и торговли. Он задумался о трудоустройстве, чтобы совмещать дальнейшее обучение с работой. Поговорив с выпускниками колледжа, Артур выяснил интересный факт: ребята, которые наряду с дипломом колледжа демонстрируют хорошее знание английского языка, быстрее находят работу и получают более высокую зарплату.'
    ],
    questions: [
      {
        id: 'b1_q1',
        type: 'text',
        instruction: 'Прочитайте текст, расположенный ниже.',
        text: [
          'Артур размышлял: «Получение дополнительных знаний, конечно, потребует и усилий, и средств. Но в будущем это может пригодиться, я смогу стать высокооплачиваемым и востребованным специалистом». И он решил пойти на курсы делового английского языка.',
          'В чём Артур увидел долгосрочное финансовое преимущество обучения на курсах делового английского?'
        ],
        prompt: 'Для ответа на вопрос выпишите из приведённого выше текста нужный фрагмент.',
        correctAnswer: 'я смогу стать высокооплачиваемым и востребованным специалистом',
        explanation: 'Именно эта фраза описывает долгосрочную финансовую выгоду от обучения.'
      },
      {
        id: 'b1_q2',
        type: 'text',
        text: [
          'Курс «Деловой английский – ИНТЕНСИВ» стоит 36 000 рублей. У Артура накоплено 16 000 рублей. Какую сумму ему необходимо взять в кредит?'
        ],
        prompt: 'Запишите ответ числом (в рублях).',
        correctAnswer: '20000',
        explanation: '36 000 − 16 000 = 20 000 рублей.'
      }
    ]
  },
  {
    id: 'b2',
    header: 'Комплексное задание «СВЕТ»',
    instruction: 'Прочитайте публикацию из блога и комментарии к ней.',
    title: 'СВЕТ',
    paragraphs: [
      'Алиса: Какую красоту устроили в заказнике! Вдоль набережной установили прожекторы, которые подсвечивают лес то зелёным, то красным, то фиолетовым... Говорят, что сияние видно даже из космоса!',
      'Но, как всегда, нашлись экологи, которые требуют демонтировать прожекторы. Якобы подсветка чрезмерно яркая, и птички спать не могут. Хотя подсвечен только первый ряд деревьев, и то не от корней. Используются экологичные светодиодные лампы с малым потреблением электроэнергии. Свет направлен вверх.'
    ],
    questions: [
      {
        id: 'b2_q1',
        type: 'radio',
        text: [
          'Воспользуйтесь текстом блога. С каким утверждением противников подсветки спорит автор блога?'
        ],
        prompt: 'Отметьте один верный вариант ответа.',
        options: [
          'Подсветка не нужна ни горожанам, ни туристам.',
          'Подсветка в заказнике мешает жителям окружающих районов города.',
          'Подсветка может нарушать экологическое равновесие в заказнике.',
          'Подсветка делает пейзаж на границах заказника некрасивым.'
        ],
        correctAnswer: 'Подсветка может нарушать экологическое равновесие в заказнике.',
        explanation: 'Автор спорит с экологами, которые утверждают, что подсветка мешает птицам и вредит природе заказника.'
      }
    ]
  }
]

const currentBlockIndex = ref(0)
const isFinished = ref(false)
const showBlockModal = ref(false)

// Состояния Тренировки
const checkStatus = ref<Record<string, 'correct' | 'wrong' | null>>({})
const shownSolutions = ref<Record<string, boolean>>({})

// Состояния ИИ-помощника (WSS)
const isAiOpen = ref(false)
const aiInput = ref('')
const {
  messages: aiMessages,
  isThinking: isAiThinking,
  connect: connectAiChat,
  sendMessage: sendAiWsMessage,
  disconnect: disconnectAiChat
} = useAiChatSocket()

// Таймер Симуляции
const timeLeft = ref(BLOCK_SECONDS)
let timerInterval: number | null = null

const currentBlock = computed(() => blocks[currentBlockIndex.value])
const currentQuestion = computed(() => currentBlock.value.questions[store.currentIndex])
const isLastQuestionInBlock = computed(
  () => store.currentIndex === currentBlock.value.questions.length - 1
)
const isCurrentSolvedOrShown = computed(() => {
  const id = currentQuestion.value?.id
  if (!id) return false
  return checkStatus.value[id] === 'correct' || Boolean(shownSolutions.value[id])
})

const answeredInBlockCount = computed(() =>
  currentBlock.value.questions.filter((q) => Boolean(store.answers[q.id]?.trim())).length
)

const unansweredNumbers = computed(() =>
  currentBlock.value.questions
    .map((q, idx) => (store.answers[q.id]?.trim() ? null : idx + 1))
    .filter((n): n is number => n !== null)
)

const simulationNextLabel = computed(() => {
  if (!isLastQuestionInBlock.value) return 'Следующий вопрос'
  return currentBlockIndex.value === blocks.length - 1
    ? 'Завершить тестирование'
    : 'Завершить блок'
})

const formattedTime = computed(() => {
  const mins = Math.floor(timeLeft.value / 60)
  const secs = timeLeft.value % 60
  return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
})

function startTimer() {
  stopTimer()
  timerInterval = window.setInterval(() => {
    if (timeLeft.value > 0) {
      timeLeft.value--
    } else {
      stopTimer()
      confirmFinishBlock()
    }
  }, 1000)
}

function stopTimer() {
  if (timerInterval !== null) {
    clearInterval(timerInterval)
    timerInterval = null
  }
}

function switchMode(newMode: TestMode) {
  store.setMode(newMode)
  isAiOpen.value = false
  isFinished.value = false
  if (newMode === 'simulation') {
    timeLeft.value = BLOCK_SECONDS
    startTimer()
  } else {
    stopTimer()
  }
}

function onAnswerInput(questionId: string, value: string) {
  store.setAnswer(questionId, value)
  checkStatus.value[questionId] = null
  localStorage.setItem(STORAGE_KEY, JSON.stringify(store.answers))
}

function checkAnswer() {
  const q = currentQuestion.value
  if (!q) return
  const userVal = (store.answers[q.id] || '').trim().toLowerCase()
  const rightVal = q.correctAnswer.trim().toLowerCase()
  checkStatus.value[q.id] = userVal === rightVal ? 'correct' : 'wrong'
}

function showAnswer() {
  const q = currentQuestion.value
  if (!q) return
  shownSolutions.value[q.id] = true
}

function goToQuestion(index: number) {
  store.currentIndex = index
}

function prevQuestion() {
  if (store.currentIndex > 0) store.currentIndex--
}

function goNextInTraining() {
  if (!isLastQuestionInBlock.value) {
    store.currentIndex++
  } else {
    nextBlock()
  }
}

function nextBlock() {
  if (currentBlockIndex.value < blocks.length - 1) {
    currentBlockIndex.value++
    store.currentIndex = 0
  } else {
    isFinished.value = true
  }
}

function goNextInSimulation() {
  if (!isLastQuestionInBlock.value) {
    store.currentIndex++
  } else {
    showBlockModal.value = true
  }
}

function confirmFinishBlock() {
  showBlockModal.value = false
  syncAnswersBatch(currentBlock.value.id, store.answers)

  if (currentBlockIndex.value < blocks.length - 1) {
    currentBlockIndex.value++
    store.currentIndex = 0
    timeLeft.value = BLOCK_SECONDS
  } else {
    stopTimer()
    isFinished.value = true
  }
}

function handleExit() {
  if (window.confirm('Вы уверены, что хотите выйти?')) {
    stopTimer()
    router.push('/student')
  }
}

function restartAll() {
  isFinished.value = false
  currentBlockIndex.value = 0
  store.currentIndex = 0
  store.answers = {}
  checkStatus.value = {}
  shownSolutions.value = {}
  localStorage.removeItem(STORAGE_KEY)
  if (store.mode === 'simulation') {
    timeLeft.value = BLOCK_SECONDS
    startTimer()
  }
}

function sendAiMessage() {
  const text = aiInput.value.trim()
  if (!text) return
  sendAiWsMessage(text, currentQuestion.value?.id)
  aiInput.value = ''
}

onMounted(() => {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved) {
    try {
      store.answers = JSON.parse(saved)
    } catch {
      localStorage.removeItem(STORAGE_KEY)
    }
  }
  if (store.mode === 'simulation') {
    startTimer()
  }
  connectAiChat()
})

onUnmounted(() => {
  stopTimer()
  disconnectAiChat()
})
</script>

<style scoped>
.niko-app {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: #ffffff;
  color: #111111;
  font-family: 'Inter', system-ui, -apple-system, sans-serif;
  overflow: hidden;
}

/* ВЕРХНЯЯ ПАНЕЛЬ */
.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 20px;
  border-bottom: 1.5px solid #222222;
  background: #ffffff;
  flex-shrink: 0;
}

.top-left,
.top-right {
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

.btn-exit {
  background: #f5a39c;
  border: 1px solid #8c5a56;
  border-radius: 6px;
  padding: 6px 14px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  color: #111111;
}

.btn-exit:hover {
  background: #f08e86;
}

.dev-mode-toggle {
  display: flex;
  border: 1px solid #cccccc;
  border-radius: 6px;
  overflow: hidden;
  margin-left: 8px;
}

.dev-mode-toggle button {
  border: none;
  background: #f5f5f5;
  padding: 4px 10px;
  font-size: 12px;
  cursor: pointer;
  color: #555555;
}

.dev-mode-toggle button.active {
  background: #333333;
  color: #ffffff;
}

.top-center {
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.timer-label {
  font-size: 15px;
}

.timer-value {
  font-size: 20px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.timer-value.warning {
  color: #c0392b;
}

.btn-ai {
  display: flex;
  align-items: center;
  gap: 8px;
  background: #c7a9de;
  border: 1.5px solid #4a3559;
  border-radius: 6px;
  padding: 6px 14px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
}

.btn-ai.open {
  background: #b591d4;
}

.user-profile {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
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
  font-size: 16px;
}

/* ОСНОВНАЯ ОБЛАСТЬ (50 / 50) */
.workspace {
  display: grid;
  grid-template-columns: 1fr 1fr;
  flex: 1;
  min-height: 0;
}

.left-pane {
  border-right: 1.5px solid #222222;
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow-y: auto;
}

.stimulus-content {
  padding: 18px 24px;
}

.stimulus-header {
  text-align: center;
  font-size: 15px;
  font-weight: 700;
  margin: 0 0 10px;
}

.stimulus-instruction {
  font-style: italic;
  font-size: 14px;
  margin: 0 0 10px;
}

.stimulus-title {
  text-align: center;
  font-size: 15px;
  font-weight: 700;
  margin: 0 0 14px;
}

.stimulus-paragraph {
  font-size: 15px;
  line-height: 1.5;
  text-indent: 24px;
  margin: 0 0 12px;
}

/* ИИ-ПОМОЩНИК */
.ai-panel {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.ai-header {
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  background: #c7a9de;
  border-bottom: 1.5px solid #222222;
  padding: 10px;
  font-size: 17px;
  font-weight: 500;
}

.ai-close {
  position: absolute;
  right: 14px;
  background: none;
  border: none;
  font-size: 20px;
  cursor: pointer;
}

.ai-messages {
  flex: 1;
  padding: 16px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  gap: 10px;
}

.ai-bubble {
  max-width: 80%;
  padding: 10px 14px;
  border-radius: 8px;
  font-size: 14px;
  line-height: 1.4;
}

.ai-bubble.ai {
  align-self: flex-start;
  background: #eae0f5;
}

.ai-bubble.user {
  align-self: flex-end;
  background: #e3e3e3;
}

.ai-thinking {
  font-size: 13px;
  color: #555555;
  padding-left: 4px;
}

.ai-input-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  border-top: 1.5px solid #222222;
}

.ai-input-bar input {
  flex: 1;
  padding: 10px 12px;
  border: 1.5px solid #444444;
  border-radius: 4px;
  font-size: 14px;
}

.ai-send-btn {
  background: none;
  border: none;
  font-size: 22px;
  cursor: pointer;
  color: #222222;
}

.ai-send-btn:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}

/* ПРАВАЯ КОЛОНКА */
.right-pane {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.questions-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 20px;
  border-bottom: 1.5px solid #222222;
  flex-shrink: 0;
}

.questions-label {
  font-size: 16px;
}

.question-circles {
  display: flex;
  gap: 8px;
}

.q-circle {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  border: 1.5px solid #222222;
  background: #ffffff;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}

.q-circle.answered {
  background: #c8c6b1;
}

.q-circle.active {
  background: #fff200;
  border-width: 2px;
  font-weight: 700;
}

.question-body {
  flex: 1;
  padding: 18px 24px;
  overflow-y: auto;
}

.question-title {
  font-size: 15px;
  font-weight: 700;
  margin: 0 0 8px;
}

.question-instruction,
.question-prompt {
  font-style: italic;
  font-size: 14px;
  margin: 0 0 12px;
}

.question-paragraph {
  font-size: 15px;
  line-height: 1.5;
  text-indent: 24px;
  margin: 0 0 12px;
}

.answer-textarea {
  width: 100%;
  box-sizing: border-box;
  padding: 10px 12px;
  border: 1px solid #888888;
  font-size: 15px;
  font-family: inherit;
  resize: vertical;
}

.radio-group {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.radio-option {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  font-size: 15px;
  cursor: pointer;
}

/* ОБРАТНАЯ СВЯЗЬ */
.feedback-area {
  flex-shrink: 0;
}

.banner-correct {
  background: #dff7dd;
  color: #1b6e22;
  text-align: center;
  padding: 8px;
  font-size: 14px;
  font-weight: 500;
}

.banner-wrong {
  background: #fadbd8;
  color: #9e2a2b;
  text-align: center;
  padding: 8px;
  font-size: 14px;
  font-weight: 500;
}

.solution-banner {
  background: #e6e4d5;
  border-top: 1px solid #b5b29e;
  padding: 12px 20px;
  font-size: 14px;
}

.solution-title {
  font-weight: 700;
  margin: 0 0 4px;
}

.solution-text {
  margin: 0;
}

/* НИЖНЯЯ ПАНЕЛЬ */
.bottom-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  border-top: 1.5px solid #222222;
  background: #ffffff;
  flex-shrink: 0;
}

.bottom-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.btn-outline {
  background: #f7f6f0;
  border: 1px solid #888888;
  border-radius: 6px;
  padding: 8px 16px;
  font-size: 14px;
  cursor: pointer;
}

.btn-show-answer {
  background: #edf2f5;
  border: 1px solid #888888;
  border-radius: 6px;
  padding: 8px 16px;
  font-size: 14px;
  cursor: pointer;
}

.btn-check-answer {
  background: #8ee69e;
  border: 1px solid #2e7d32;
  border-radius: 6px;
  padding: 8px 18px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
}

.btn-next-arrow {
  display: flex;
  align-items: center;
  gap: 14px;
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
  font-size: 16px;
}

.btn-prev-arrow {
  display: flex;
  align-items: center;
  gap: 8px;
  background: #f7f6f0;
  border: 1px solid #888888;
  border-radius: 6px;
  padding: 8px 14px;
  font-size: 14px;
  cursor: pointer;
}

.btn-prev-arrow:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.olive-triangle {
  color: #e6e28a;
  -webkit-text-stroke: 1px #333333;
}

.block-indicator {
  border: 1px solid #888888;
  border-radius: 6px;
  padding: 6px 28px;
  font-size: 14px;
  font-weight: 500;
}

/* ЭКРАН ЗАВЕРШЕНИЯ */
.finished-screen {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  text-align: center;
}

.finished-actions {
  display: flex;
  gap: 12px;
  margin-top: 8px;
}

.btn-beige {
  background: #cdc9b5;
  border: 1.5px solid #222222;
  border-radius: 6px;
  padding: 10px 24px;
  font-size: 15px;
  font-weight: 500;
  cursor: pointer;
}

/* МОДАЛЬНОЕ ОКНО */
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.35);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 50;
}

.modal-card {
  position: relative;
  background: #eae8dc;
  border: 1.5px solid #222222;
  border-radius: 8px;
  padding: 24px 32px;
  width: 360px;
  text-align: center;
}

.modal-close {
  position: absolute;
  top: 10px;
  right: 12px;
  background: none;
  border: none;
  font-size: 18px;
  cursor: pointer;
}

.modal-card h3 {
  margin: 0 0 8px;
  font-size: 17px;
}

.modal-sub {
  margin: 0 0 20px;
  font-size: 14px;
  color: #444444;
}

.btn-modal-confirm {
  background: #f5a39c;
  border: 1.5px solid #222222;
  border-radius: 6px;
  padding: 8px 28px;
  font-size: 15px;
  font-weight: 500;
  cursor: pointer;
}
</style>
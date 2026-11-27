<template>
  <div class="class-page">
    <!-- Шапка -->
    <header class="top-bar">
      <div class="top-left">
        <div class="logo-ring" @click="router.push('/teacher')">
          <div class="logo-inner"></div>
          <div class="logo-notch"></div>
        </div>
        <button
          class="btn-back"
          @click="showEvents ? (showEvents = false) : router.push('/teacher')"
        >
          {{ showEvents ? `← ${className} класс` : '← Мои классы' }}
        </button>
      </div>

      <div class="user-profile">
        <div class="user-text">
          <span class="user-name">Фамилия Имя</span>
          <span class="user-role">Учитель</span>
        </div>
        <div class="user-avatar">👤</div>
      </div>
    </header>

    <!-- ЭКРАН: СОБЫТИЯ (Отчёт по симуляции) -->
    <main v-if="showEvents" class="content">
      <div class="content-inner">
        <h1 class="page-title">События</h1>
        <p class="events-desc">
          Здесь отображаются события, зафиксированные во время симуляции.<br />
          Например, переключение на другую вкладку браузера или сворачивание окна.
        </p>

        <div v-if="events.length === 0" class="empty-text">События отсутствуют.</div>

        <template v-else>
          <div class="events-head">
            <span>Время</span>
            <span>Ученик</span>
            <span>Событие</span>
          </div>
          <div v-for="(ev, idx) in events" :key="idx" class="events-row">
            <span>{{ ev.time }}</span>
            <span>{{ ev.student }}</span>
            <span class="cell-bold">{{ ev.action }}</span>
          </div>
        </template>
      </div>
    </main>

    <!-- ЭКРАН КЛАССА: УЧЕНИКИ / СТАТИСТИКА -->
    <main v-else class="content">
      <div class="content-inner">
        <div class="class-header-row">
          <h1 class="page-title">{{ className }} класс</h1>
          <div class="class-code-box">
            <span>Код класса:</span>
            <button class="btn-code" @click="copyCode">
              <span>{{ copied ? 'Скопировано' : classCode }}</span>
              <span>⧉</span>
            </button>
          </div>
        </div>

        <!-- Вкладки -->
        <div class="tabs">
          <button
            class="tab-btn"
            :class="{ active: activeTab === 'students' }"
            @click="activeTab = 'students'"
          >
            Ученики
          </button>
          <button
            class="tab-btn"
            :class="{ active: activeTab === 'stats' }"
            @click="activeTab = 'stats'"
          >
            Статистика
          </button>
        </div>

        <!-- ВКЛАДКА: УЧЕНИКИ -->
        <section v-if="activeTab === 'students'">
          <div v-if="students.length === 0" class="empty-class">
            <p class="empty-text">В классе пока нет учеников.</p>
            <div class="invite-row">
              <span>Пригласите их по коду:</span>
              <button class="btn-code" @click="copyCode">
                <span>{{ copied ? 'Скопировано' : classCode }}</span>
                <span>⧉</span>
              </button>
            </div>
          </div>

          <template v-else>
            <div class="students-head">
              <span></span>
              <span>ФИО</span>
              <span>Балл</span>
              <span></span>
              <span></span>
            </div>

            <div v-for="st in students" :key="st.id" class="students-row">
              <input type="checkbox" />
              <span>{{ st.name }}</span>
              <span class="cell-bold">{{ st.score }}</span>
              <button class="btn-olive" @click="showEvents = true">
                Отчет по симуляции
              </button>
              <button class="btn-danger" @click="studentToRemove = st">
                Удалить из класса
              </button>
            </div>
          </template>
        </section>

        <!-- ВКЛАДКА: СТАТИСТИКА -->
        <section v-else class="stats-section">
          <div class="stats-summary">
            <span>Средний балл: <strong>{{ averageScoreText }}</strong></span>
            <span>Учеников в классе: <strong>{{ studentCountDisplay }}</strong></span>
          </div>

          <p class="chart-title">{{ chartTitle }}</p>
          <div v-if="chartData.length" class="bar-chart">
            <div v-for="bar in chartData" :key="bar.label" class="bar-col">
              <div class="bar-track">
                <div class="bar-fill" :style="{ height: bar.value + '%' }"></div>
              </div>
              <span class="bar-label">{{ bar.label }}</span>
            </div>
          </div>
          <p v-else class="empty-text">Статистика по темам пока формируется.</p>
          <p class="chart-axis-label">{{ axisLabel }}</p>
        </section>
      </div>
    </main>

    <!-- МОДАЛКА УДАЛЕНИЯ УЧЕНИКА -->
    <div v-if="studentToRemove" class="modal-backdrop">
      <div class="modal-card">
        <button class="modal-close" @click="studentToRemove = null">✕</button>
        <h3>Удалить ученика?</h3>
        <p class="modal-text">
          Вы точно хотите удалить ученика <strong>{{ studentToRemove.name }}</strong> из класса {{ className }}?
          Прошлые результаты ученика сохранятся, но они больше не будут учитываться в статистике класса.
        </p>
        <button class="btn-modal-delete" @click="confirmRemoveStudent">
          Удалить
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { apiClient } from '../api/client'

const router = useRouter()
const route = useRoute()

const classId = computed(() => (route.params.id as string) || '')
const className = '6А'
const classCode = '19FHBD6G'
const copied = ref(false)
const activeTab = ref<'students' | 'stats'>('students')
const showEvents = ref(false)

const students = ref([
  { id: 's1', name: 'Фамилия Имя Отчество', score: 5 }
])

const studentToRemove = ref<{ id: string; name: string } | null>(null)

const events = ref([
  { time: '14:09:23', student: 'Фамильевич И. О.', action: 'Переключение вкладки браузера' }
])

const averageScoreText = ref('5,0')
const studentCountDisplay = ref<number | string>(1)
const chartTitle = ref('Средний результат, % от максимума за тему')
const axisLabel = ref('Темы заданий')

const defaultChartData = [
  { label: '1.1', value: 80 },
  { label: '1.2', value: 70 },
  { label: '1.3', value: 65 },
  { label: '1.4', value: 85 },
  { label: '2.1', value: 75 },
  { label: '2.2', value: 78 },
  { label: '2.3', value: 60 },
  { label: '2.4', value: 68 },
  { label: '2.5', value: 80 },
  { label: '3.1', value: 90 },
  { label: '3.2', value: 62 },
  { label: '3.3', value: 66 },
  { label: '3.4', value: 74 }
]

const chartData = ref<{ label: string; value: number }[]>([...defaultChartData])

async function fetchStats() {
  if (!classId.value) return
  try {
    const res = await apiClient.get(`/classes/${encodeURIComponent(classId.value)}/stats`)
    if (res.data) {
      if (res.data.averageScore !== null && res.data.averageScore !== undefined) {
        averageScoreText.value = Number(res.data.averageScore).toFixed(1).replace('.', ',')
      } else {
        averageScoreText.value = '—'
      }

      if (res.data.studentCount !== undefined) {
        studentCountDisplay.value = res.data.studentCount
      }

      if (Array.isArray(res.data.topics) && res.data.topics.length > 0) {
        chartData.value = res.data.topics.map((t: { name: string; averageScore: number }) => {
          const raw = Number(t.averageScore) || 0
          const pct = raw <= 1.0 ? raw * 100 : raw
          return {
            label: t.name,
            value: Math.min(100, Math.max(0, Math.round(pct)))
          }
        })
      }
    }
  } catch {
    // При отсутствии сети или данных сохраняем безопасный fallback
  }
}

watch(activeTab, (tab) => {
  if (tab === 'stats') {
    void fetchStats()
  }
})

onMounted(() => {
  void fetchStats()
})

function copyCode() {
  navigator.clipboard?.writeText(classCode)
  copied.value = true
  window.setTimeout(() => (copied.value = false), 1500)
}

function confirmRemoveStudent() {
  if (!studentToRemove.value) return
  students.value = students.value.filter((s) => s.id !== studentToRemove.value?.id)
  studentToRemove.value = null
}
</script>

<style scoped>
.class-page {
  min-height: 100vh;
  background: #ffffff;
  color: #111111;
  font-family: 'Inter', system-ui, -apple-system, sans-serif;
}

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 24px;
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
  padding: 6px 16px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
}

.user-text {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  line-height: 1.2;
}

.user-role {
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
}

.content {
  display: flex;
  justify-content: center;
  padding: 40px 24px;
}

.content-inner {
  width: 100%;
  max-width: 820px;
}

.class-header-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.page-title {
  font-size: 32px;
  font-weight: 700;
  margin: 0;
}

.class-code-box {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
}

.btn-code {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: #ceccb6;
  border: 1px solid #555555;
  border-radius: 5px;
  padding: 5px 12px;
  font-family: monospace;
  font-size: 14px;
  cursor: pointer;
}

.tabs {
  display: flex;
  gap: 24px;
  margin-bottom: 24px;
}

.tab-btn {
  background: none;
  border: none;
  padding: 0;
  font-size: 24px;
  color: #7a7a7a;
  cursor: pointer;
}

.tab-btn.active {
  font-weight: 700;
  color: #111111;
}

/* Ученики */
.students-head,
.students-row {
  display: grid;
  grid-template-columns: 32px 1fr 60px 175px 155px;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
}

.students-head,
.events-head {
  font-size: 13px;
  color: #444444;
}

.students-row,
.events-row {
  background: #dcdac8;
  border-radius: 6px;
  margin-bottom: 8px;
  font-size: 14px;
}

.cell-bold {
  font-weight: 600;
}

.btn-olive {
  background: #b8b59f;
  border: 1px solid #555555;
  border-radius: 5px;
  padding: 5px 12px;
  font-size: 13px;
  cursor: pointer;
}

.btn-danger {
  background: #f5a39c;
  border: 1px solid #8c5a56;
  border-radius: 5px;
  padding: 5px 12px;
  font-size: 13px;
  cursor: pointer;
}

.empty-text {
  font-size: 15px;
  font-weight: 600;
  margin-bottom: 12px;
}

.invite-row {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
}

/* Статистика */
.stats-summary {
  display: flex;
  gap: 32px;
  font-size: 16px;
  padding-top: 12px;
  border-top: 1px solid #cccccc;
  margin-bottom: 24px;
}

.chart-title {
  font-size: 13px;
  font-weight: 600;
  margin: 0 0 12px;
}

.bar-chart {
  display: flex;
  align-items: flex-end;
  gap: 12px;
  height: 180px;
  padding: 12px 12px 0;
  border-left: 1.5px solid #888888;
  border-bottom: 1.5px solid #888888;
}

.bar-col {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  height: 100%;
}

.bar-track {
  flex: 1;
  width: 100%;
  display: flex;
  align-items: flex-end;
}

.bar-fill {
  width: 100%;
  background: #ceccb6;
  border: 1px solid #8c8a78;
  border-bottom: none;
}

.bar-label {
  font-size: 11px;
  color: #444444;
  margin-top: 6px;
}

.chart-axis-label {
  text-align: center;
  font-size: 12px;
  font-weight: 600;
  margin-top: 10px;
}

/* События */
.events-desc {
  font-size: 14px;
  color: #333333;
  margin: 8px 0 24px;
}

.events-head,
.events-row {
  display: grid;
  grid-template-columns: 110px 200px 1fr;
  gap: 12px;
  padding: 8px 14px;
}

/* Модалка */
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
  padding: 24px 28px;
  width: 380px;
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

.modal-text {
  font-size: 14px;
  line-height: 1.45;
  margin: 10px 0 20px;
}

.btn-modal-delete {
  display: block;
  margin: 0 auto;
  background: #b8b59f;
  border: 1.5px solid #222222;
  border-radius: 6px;
  padding: 8px 28px;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
}
</style>
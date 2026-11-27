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
          @click="showEvents ? (showEvents = false) : router.push({ name: 'teacher-home', query: demo ? { demo: '1' } : {} })"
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
          <h1 class="page-title">{{ className ? `${className} класс` : 'Класс' }}</h1>
          <div v-if="classCode" class="class-code-box">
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
          <p v-if="classLoading" role="status">Загрузка класса…</p>
          <p v-else-if="classError" role="alert">{{ classError }}</p>
          <div v-else-if="students.length === 0" class="empty-class">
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
              <button v-if="demo" class="btn-olive" @click="showEvents = true">
                Отчет по симуляции
              </button>
              <span v-else></span>
              <button class="btn-danger" @click="studentToRemove = st; removeError = ''">
                Удалить из класса
              </button>
            </div>
          </template>
        </section>

        <!-- ВКЛАДКА: СТАТИСТИКА -->
        <section v-else class="stats-section">
          <p v-if="demo">Демонстрационные данные</p>
          <p v-if="statsLoading" role="status">Загрузка статистики…</p>
          <div v-else-if="statsError">
            <p role="alert">{{ statsError }}</p>
            <button class="btn-olive" type="button" @click="statsAttempt++">Повторить</button>
          </div>
          <template v-else-if="stats">
            <div class="stats-summary">
              <span>Средний балл: <strong>{{ averageLabel }}</strong></span>
              <span>Учеников: <strong>{{ stats.studentCount }}</strong></span>
            </div>
            <ClassScoreChart v-if="scores.length" :title="chartTitle" :scores="scores" />
            <p v-if="stats.topics.length === 0">Разбивка по темам пока недоступна.</p>
          </template>
        </section>
      </div>
    </main>

    <!-- МОДАЛКА УДАЛЕНИЯ УЧЕНИКА -->
    <div v-if="studentToRemove" class="modal-backdrop">
      <div class="modal-card">
        <button class="modal-close" :disabled="removingStudent" @click="studentToRemove = null">✕</button>
        <h3>Удалить ученика?</h3>
        <p class="modal-text">
          Вы точно хотите удалить ученика <strong>{{ studentToRemove.name }}</strong> из класса {{ className }}?
          Прошлые результаты ученика сохранятся, но они больше не будут учитываться в статистике класса.
        </p>
        <p v-if="removeError" role="alert">{{ removeError }}</p>
        <button class="btn-modal-delete" :disabled="removingStudent" @click="confirmRemoveStudent">
          Удалить
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getClassStats, listClasses, listClassStudents, removeClassStudent, type ClassStats } from '../api/management'
import ClassScoreChart from '../components/ClassScoreChart.vue'

const router = useRouter()
const route = useRoute()
const classId = computed(() => String(route.params.id ?? ''))
const demo = computed(() => route.query.demo === '1' ||
  (!localStorage.getItem('niko_access_token') && ['6a', '6b'].includes(classId.value)))

const liveClassName = ref('')
const liveClassCode = ref('')
const className = computed(() => demo.value
  ? String(history.state?.demoClassName || (classId.value === '6b' ? '6Б' : '6А'))
  : liveClassName.value)
const classCode = computed(() => demo.value
  ? String(history.state?.demoInviteCode || (classId.value === '6b' ? '789GSFB3' : '19FHBD6G'))
  : liveClassCode.value)
const copied = ref(false)
const activeTab = ref<'students' | 'stats'>('students')
const showEvents = ref(false)

const students = ref<{ id: string; name: string; score: number | string }[]>([])
const classLoading = ref(false)
const classError = ref('')

const studentToRemove = ref<{ id: string; name: string } | null>(null)
const removingStudent = ref(false)
const removeError = ref('')

const events = ref([
  { time: '14:09:23', student: 'Фамильевич И. О.', action: 'Переключение вкладки браузера' }
])

const stats = ref<ClassStats | null>(null)
const statsLoading = ref(false)
const statsError = ref('')
const statsAttempt = ref(0)
const scoreFormat = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 2 })
const averageLabel = computed(() => stats.value?.averageScore == null ? '—' : scoreFormat.format(stats.value.averageScore))
const chartTitle = computed(() => stats.value?.topics.length ? 'Средний балл по темам' : 'Средний балл по классу')
const scores = computed(() => {
  if (!stats.value) return []
  if (stats.value.topics.length) return stats.value.topics
  if (stats.value.averageScore == null || stats.value.studentCount === 0) return []
  return [{ name: className.value || 'Класс', averageScore: stats.value.averageScore }]
})

watch([classId, demo], async ([id, isDemo], _, onCleanup) => {
  students.value = []
  liveClassName.value = ''
  liveClassCode.value = ''
  classError.value = ''
  studentToRemove.value = null
  classLoading.value = !isDemo
  if (isDemo) {
    if (['6a', '6b'].includes(id)) students.value = [{ id: 's1', name: 'Фамилия Имя Отчество', score: 5 }]
    return
  }
  const request = new AbortController()
  onCleanup(() => request.abort())
  try {
    const [classes, members] = await Promise.all([
      listClasses(request.signal),
      listClassStudents(id, request.signal),
    ])
    if (request.signal.aborted) return
    const current = classes.find((item) => item.id === id)
    if (!current) {
      classError.value = 'Класс не найден.'
      return
    }
    liveClassName.value = current.name
    liveClassCode.value = current.inviteCode
    students.value = members.map((item) => ({ id: item.id, name: item.displayName, score: '—' }))
  } catch (error) {
    if (!request.signal.aborted) classError.value = error instanceof Error ? error.message : 'Не удалось загрузить класс.'
  } finally {
    if (!request.signal.aborted) classLoading.value = false
  }
}, { immediate: true })

watch([classId, demo, activeTab, statsAttempt], async ([id, isDemo, tab], _, onCleanup) => {
  stats.value = null
  statsError.value = ''
  statsLoading.value = false
  if (tab !== 'stats') return
  if (isDemo) {
    const sample = students.value.length > 0
    stats.value = {
      classId: id, studentCount: students.value.length, averageScore: sample ? 5 : null,
      topics: sample ? [
        { name: 'Математическая грамотность', averageScore: 6 },
        { name: 'Финансовая грамотность', averageScore: 4 },
      ] : [],
    }
    return
  }
  const request = new AbortController()
  onCleanup(() => request.abort())
  statsLoading.value = true
  try {
    const result = await getClassStats(id, request.signal)
    if (!request.signal.aborted) stats.value = result
  } catch (error) {
    if (!request.signal.aborted) statsError.value = error instanceof Error ? error.message : 'Не удалось загрузить статистику.'
  } finally {
    if (!request.signal.aborted) statsLoading.value = false
  }
}, { immediate: true })

function copyCode() {
  navigator.clipboard?.writeText(classCode.value)
  copied.value = true
  window.setTimeout(() => (copied.value = false), 1500)
}

async function confirmRemoveStudent() {
  if (!studentToRemove.value || removingStudent.value) return
  const { id } = studentToRemove.value
  const submittedClass = classId.value
  removingStudent.value = true
  removeError.value = ''
  try {
    if (!demo.value) await removeClassStudent(submittedClass, id)
    if (classId.value !== submittedClass) return
    students.value = students.value.filter((s) => s.id !== id)
    studentToRemove.value = null
  } catch (error) {
    if (classId.value === submittedClass) removeError.value = error instanceof Error ? error.message : 'Не удалось удалить ученика.'
  } finally {
    removingStudent.value = false
  }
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

<template>
  <div class="teacher-page">
    <!-- Шапка -->
    <header class="top-bar">
      <div class="top-left">
        <div class="logo-ring" title="Выйти на вход" @click="router.push('/login')">
          <div class="logo-inner"></div>
          <div class="logo-notch"></div>
        </div>
      </div>

      <div class="user-profile">
        <div class="user-text">
          <span class="user-name">Фамилия Имя</span>
          <span class="user-role">Учитель</span>
        </div>
        <div class="user-avatar">👤</div>
      </div>
    </header>

    <!-- Контент -->
    <main class="content">
      <div class="content-inner">
        <!-- Вкладки + кнопка создания класса -->
        <div class="tabs-row">
          <div class="tabs">
            <button
              class="tab-btn"
              :class="{ active: activeTab === 'classes' }"
              @click="activeTab = 'classes'"
            >
              Мои классы
            </button>
            <button
              class="tab-btn"
              :class="{ active: activeTab === 'to_check' }"
              @click="activeTab = 'to_check'"
            >
              На проверку
            </button>
          </div>

          <button
            v-if="activeTab === 'classes'"
            class="btn-create"
            :disabled="classesLoading"
            @click="openCreateModal"
          >
            <span>+</span> Создать класс
          </button>
        </div>

        <!-- ВКЛАДКА: МОИ КЛАССЫ -->
        <section v-if="activeTab === 'classes'" class="table-section">
          <p v-if="demo">Демонстрационные классы</p>
          <p v-if="classesLoading" role="status">Загрузка классов…</p>
          <p v-else-if="classesError" role="alert">{{ classesError }}</p>
          <p v-else-if="classes.length === 0">Классов пока нет.</p>
          <div class="classes-head">
            <span>Класс</span>
            <span>Ученики</span>
            <span>Работы на проверку</span>
            <span></span>
            <span>Код класса</span>
          </div>

          <div v-for="cls in classes" :key="cls.id" class="classes-row">
            <span class="cell-class-name">{{ cls.name }}</span>
            <span>{{ cls.studentsCount }}</span>
            <span class="cell-bold">{{ cls.toCheckCount }}</span>
            <div>
              <button
                class="btn-olive"
                @click="router.push({ name: 'teacher-class', params: { id: cls.id }, query: demo ? { demo: '1' } : {}, state: demo ? { demoClassName: cls.name, demoInviteCode: cls.code } : {} })"
              >
                Открыть класс
              </button>
            </div>
            <div>
              <button
                class="btn-code"
                :title="copiedCode === cls.code ? 'Скопировано!' : 'Скопировать код'"
                @click="copyCode(cls.code)"
              >
                <span>{{ copiedCode === cls.code ? 'Скопировано' : cls.code }}</span>
                <span class="copy-icon">⧉</span>
              </button>
            </div>
          </div>
        </section>

        <!-- ВКЛАДКА: НА ПРОВЕРКУ -->
        <section v-else class="table-section">
          <p v-if="!demo" class="empty-text">Серверный список работ пока недоступен.</p>
          <p v-else-if="worksToCheck.length === 0" class="empty-text">
            Все работы проверены.
          </p>

          <template v-else>
            <div class="check-head">
              <span></span>
              <span>ФИО</span>
              <span>Класс</span>
              <span></span>
            </div>

            <div v-for="work in worksToCheck" :key="work.id" class="check-row">
              <input type="checkbox" />
              <span class="cell-bold">{{ work.studentName }}</span>
              <span>{{ work.className }}</span>
              <div>
                <button
                  class="btn-olive"
                  @click="router.push(`/teacher/check/${work.id}`)"
                >
                  Проверить
                </button>
              </div>
            </div>
          </template>
        </section>
      </div>
    </main>

    <!-- МОДАЛЬНОЕ ОКНО: СОЗДАНИЕ КЛАССА -->
    <div v-if="showCreateModal" class="modal-backdrop">
      <div class="modal-card">
        <button class="modal-close" @click="closeCreateModal">✕</button>
        <h3>Создание класса</h3>

        <template v-if="!createdClassCode">
          <input
            v-model="newClassName"
            type="text"
            class="modal-input"
            :disabled="creatingClass"
            placeholder="Введите название класса"
            @keyup.enter="createClass"
          />
          <p class="modal-hint">
            После создания класса вам будет выдан его уникальный код — поделитесь им с учениками, чтобы они могли присоединиться к классу
          </p>
          <button
            class="btn-modal-primary"
            :disabled="!newClassName.trim() || creatingClass"
            @click="createClass"
          >
            Создать и получить код
          </button>
          <p v-if="classCreateError" role="alert">{{ classCreateError }}</p>
        </template>

        <template v-else>
          <input
            :value="newClassName"
            type="text"
            class="modal-input success"
            readonly
          />
          <div class="modal-success-msg">
            <span>✓</span> Класс «{{ newClassName }}» успешно создан!
          </div>
          <p class="modal-hint">Скопируйте код класса нажатием на кнопку:</p>
          <button class="btn-code modal-code-btn" @click="copyCode(createdClassCode)">
            <span>{{ copiedCode === createdClassCode ? 'Скопировано!' : createdClassCode }}</span>
            <span class="copy-icon">⧉</span>
          </button>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { createSchoolClass, listClasses } from '../api/management'

const router = useRouter()
const route = useRoute()
const demo = route.query.demo === '1' || !localStorage.getItem('niko_access_token')
const classesLoading = ref(!demo)
const classesError = ref('')

const activeTab = ref<'classes' | 'to_check'>('classes')
const copiedCode = ref('')

const classes = ref<{ id: string; name: string; studentsCount: number | string; toCheckCount: number | string; code: string }[]>(demo ? [
  { id: '6a', name: '6А', studentsCount: 1, toCheckCount: 1, code: '19FHBD6G' },
  { id: '6b', name: '6Б', studentsCount: 1, toCheckCount: 0, code: '789GSFB3' }
] : [])

onMounted(async () => {
  if (demo) return
  try {
    classes.value = (await listClasses()).map((item) => ({
      id: item.id, name: item.name, code: item.inviteCode, studentsCount: '—', toCheckCount: '—',
    }))
  } catch (error) {
    classesError.value = error instanceof Error ? error.message : 'Не удалось загрузить классы.'
  } finally {
    classesLoading.value = false
  }
})

const worksToCheck = ref([
  { id: 'w1', studentName: 'Фамилия Имя Отчество', className: '6А' }
])

// Модалка создания класса
const showCreateModal = ref(false)
const newClassName = ref('')
const createdClassCode = ref('')
const creatingClass = ref(false)
const classCreateError = ref('')
let pendingClass: { name: string; key: string } | undefined

function openCreateModal() {
  newClassName.value = ''
  createdClassCode.value = ''
  classCreateError.value = ''
  showCreateModal.value = true
}

function closeCreateModal() {
  if (creatingClass.value) return
  showCreateModal.value = false
}

function generateCode() {
  const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZ0123456789'
  let res = ''
  for (let i = 0; i < 8; i++) {
    res += chars[Math.floor(Math.random() * chars.length)]
  }
  return res
}

async function createClass() {
  const name = newClassName.value.trim()
  if (!name || creatingClass.value) return
  if (!demo) {
    creatingClass.value = true
    classCreateError.value = ''
    try {
      if (pendingClass?.name !== name) pendingClass = { name, key: crypto.randomUUID() }
      const result = await createSchoolClass(name, pendingClass.key)
      pendingClass = undefined
      if (!classes.value.some((item) => item.id === result.id)) {
        classes.value.unshift({
          id: result.id, name: result.name, code: result.inviteCode, studentsCount: 0, toCheckCount: 0,
        })
      }
      newClassName.value = result.name
      createdClassCode.value = result.inviteCode
    } catch (error) {
      classCreateError.value = error instanceof Error ? error.message : 'Не удалось создать класс.'
    } finally {
      creatingClass.value = false
    }
    return
  }
  const code = generateCode()
  classes.value.push({
    id: `c_${Date.now()}`,
    name,
    studentsCount: 0,
    toCheckCount: 0,
    code
  })
  createdClassCode.value = code
}

function copyCode(code: string) {
  navigator.clipboard?.writeText(code)
  copiedCode.value = code
  window.setTimeout(() => {
    if (copiedCode.value === code) copiedCode.value = ''
  }, 1500)
}
</script>

<style scoped>
.teacher-page {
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

.tabs-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24px;
}

.tabs {
  display: flex;
  gap: 24px;
}

.tab-btn {
  background: none;
  border: none;
  padding: 0;
  font-size: 28px;
  font-weight: 400;
  color: #7a7a7a;
  cursor: pointer;
}

.tab-btn.active {
  font-weight: 700;
  color: #111111;
}

.btn-create {
  display: flex;
  align-items: center;
  gap: 6px;
  background: #dcdac8;
  border: 1px solid #666666;
  border-radius: 6px;
  padding: 7px 16px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
}

.btn-create:hover {
  background: #ceccb6;
}

/* Таблица классов */
.classes-head,
.classes-row {
  display: grid;
  grid-template-columns: 90px 100px 1fr 150px 160px;
  align-items: center;
  gap: 12px;
}

.classes-head,
.check-head {
  font-size: 13px;
  color: #444444;
  padding: 0 12px 8px;
}

.classes-row,
.check-row {
  background: #dcdac8;
  border-radius: 6px;
  margin-bottom: 8px;
  font-size: 15px;
  overflow: hidden;
  padding-right: 10px;
}

.cell-class-name {
  background: #d0cebc;
  padding: 10px 14px;
  font-size: 18px;
  font-weight: 700;
}

.cell-bold {
  font-weight: 600;
}

.btn-olive {
  background: #b8b59f;
  border: 1px solid #555555;
  border-radius: 5px;
  padding: 5px 14px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
}

.btn-olive:hover {
  background: #aaa790;
}

.btn-code {
  display: inline-flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  background: #ceccb6;
  border: 1px solid #555555;
  border-radius: 5px;
  padding: 5px 12px;
  font-size: 13px;
  font-family: monospace;
  cursor: pointer;
  min-width: 120px;
}

/* Таблица "На проверку" */
.check-head,
.check-row {
  display: grid;
  grid-template-columns: 36px 1fr 100px 130px;
  align-items: center;
  gap: 12px;
  padding: 8px 12px;
}

.empty-text {
  font-size: 15px;
  font-weight: 500;
}

/* Модальное окно */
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

.modal-card h3 {
  margin: 0 0 12px;
  font-size: 18px;
}

.modal-input {
  width: 100%;
  padding: 9px 12px;
  border: 1px solid #888888;
  border-radius: 5px;
  font-size: 15px;
  margin-bottom: 10px;
  background: #ffffff;
}

.modal-input.success {
  background: #e4f7e4;
  border-color: #3d8b40;
  color: #1b6e22;
}

.modal-success-msg {
  color: #1b6e22;
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 14px;
}

.modal-hint {
  font-size: 12px;
  line-height: 1.4;
  color: #333333;
  margin: 0 0 16px;
}

.btn-modal-primary {
  display: block;
  margin: 0 auto;
  background: #b8b59f;
  border: 1.5px solid #222222;
  border-radius: 6px;
  padding: 9px 22px;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
}

.btn-modal-primary:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.modal-code-btn {
  display: flex;
  margin: 0 auto;
  font-size: 15px;
  padding: 8px 18px;
}
</style>

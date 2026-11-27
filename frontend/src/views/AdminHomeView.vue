<template>
  <div class="admin-page">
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
          <span class="user-role">Администратор</span>
        </div>
        <div class="user-avatar">👤</div>
      </div>
    </header>

    <!-- Контент -->
    <main class="content">
      <div class="content-inner">
        <p v-if="demo">Демонстрационные данные. Деактивация действует только в этом окне.</p>
        <!-- Вкладки -->
        <div class="tabs">
          <button
            class="tab-btn"
            :class="{ active: activeTab === 'users' }"
            @click="activeTab = 'users'"
          >
            Пользователи
          </button>
          <button
            class="tab-btn"
            :class="{ active: activeTab === 'logs' }"
            @click="activeTab = 'logs'"
          >
            {{ activeTab === 'logs' ? 'Системные логи' : 'Логи' }}
          </button>
        </div>

        <!-- ВКЛАДКА: ПОЛЬЗОВАТЕЛИ -->
        <section v-if="activeTab === 'users'">
          <!-- Выпадающий фильтр по ролям -->
          <div class="filter-wrapper">
            <label for="user-role">Роль</label>
            <select id="user-role" v-model="selectedRole" class="filter-btn" :disabled="saving" @change="offset = 0">
              <option value="">Все роли</option>
              <option v-for="(label, role) in roleLabels" :key="role" :value="role">{{ label }}</option>
            </select>
          </div>

          <p v-if="notice" role="status">{{ notice }}</p>
          <p v-if="loading" role="status">Загрузка пользователей…</p>
          <div v-else-if="listError">
            <p role="alert">{{ listError }}</p>
            <button class="filter-btn" type="button" @click="loadAttempt++">Повторить</button>
            <RouterLink :to="{ name: 'admin-home', query: { demo: '1' } }">Открыть демо</RouterLink>
          </div>
          <p v-else-if="filteredUsers.length === 0">Пользователи не найдены.</p>
          <!-- Таблица пользователей -->
          <div v-else class="users-table">
            <table aria-label="Пользователи">
              <thead>
                <tr>
                  <th scope="col">Логин</th><th scope="col">Роль</th>
                  <th scope="col">Статус уч. записи</th><th scope="col">Действие</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="user in filteredUsers" :key="user.id">
                  <th scope="row">{{ user.email }}</th>
                  <td>{{ roleLabels[user.role] }}</td>
                  <td>{{ user.isActive ? 'Активна' : 'Деактивирована' }}</td>
                  <td>
                    <button
                      v-if="user.isActive"
                      class="btn-deactivate"
                      :aria-label="`Деактивировать ${user.email}`"
                      @click="askToDeactivate(user)"
                    >
                      Деактивировать
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-if="!demo && !loading && !listError && total > pageSize" class="pagination">
            <button class="filter-btn" :disabled="offset === 0 || saving" @click="offset -= pageSize">Назад</button>
            <span>{{ offset + 1 }}–{{ Math.min(offset + pageSize, total) }} из {{ total }}</span>
            <button class="filter-btn" :disabled="offset + pageSize >= total || saving" @click="offset += pageSize">Далее</button>
          </div>
        </section>

        <!-- ВКЛАДКА: СИСТЕМНЫЕ ЛОГИ -->
        <section v-else-if="demo">
          <div class="logs-head">
            <span>Время</span>
            <span>Событие</span>
          </div>

          <div v-for="(log, idx) in logs" :key="idx" class="logs-row">
            <span>{{ log.time }}</span>
            <span>{{ log.event }}</span>
          </div>
        </section>
        <p v-else>Интерфейс системных логов пока не подключён к серверу.</p>
      </div>
    </main>

    <!-- МОДАЛКА ДЕАКТИВАЦИИ -->
    <dialog ref="confirmDialog" class="modal-card" aria-labelledby="deactivation-title" @cancel="onCancel">
      <form v-if="userToDeactivate" @submit.prevent="confirmDeactivate">
        <h3 id="deactivation-title">Деактивация учётной записи</h3>
        <p class="modal-text">
          Вы точно хотите деактивировать учетную запись пользователя
          <strong>{{ userToDeactivate.email }}</strong>?
        </p>
        <p v-if="saveError" role="alert">{{ saveError }}</p>
        <div class="dialog-actions">
          <button class="filter-btn" type="button" autofocus :disabled="saving" @click="confirmDialog?.close()">Отмена</button>
          <button class="btn-modal-confirm" type="submit" :disabled="saving">
            {{ saving ? 'Сохранение…' : 'Подтвердить деактивацию' }}
          </button>
        </div>
      </form>
    </dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { deactivateUser, listUsers, type ManagedUser, type UserRole } from '../api/management'
import { ApiError } from '../api/types'

const router = useRouter()
const route = useRoute()
const hadSession = Boolean(localStorage.getItem('niko_access_token'))
const demo = computed(() => route.query.demo === '1' || !hadSession)

const activeTab = ref<'users' | 'logs'>('users')
const selectedRole = ref<UserRole | ''>('')
const roleLabels: Record<UserRole, string> = { teacher: 'Учитель', student: 'Ученик', admin: 'Администратор' }
const pageSize = 20
const offset = ref(0)
const total = ref(0)
const loading = ref(false)
const listError = ref('')
const loadAttempt = ref(0)
const saving = ref(false)
const saveError = ref('')
const notice = ref('')
const confirmDialog = ref<HTMLDialogElement | null>(null)

const demoUsers = ref<ManagedUser[]>([
  { id: 'stud1', email: 'stud1@example.test', displayName: 'Ученик 1', role: 'student', isActive: true },
  { id: 'stud2', email: 'stud2@example.test', displayName: 'Ученик 2', role: 'student', isActive: true },
  { id: 'teach1', email: 'teach1@example.test', displayName: 'Учитель', role: 'teacher', isActive: true },
  { id: 'admin1', email: 'admin1@example.test', displayName: 'Администратор', role: 'admin', isActive: true },
])
const users = ref<ManagedUser[]>([])

const logs = ref<Array<{ time: string; event: string }>>([
  { time: '04:20:00', event: 'Система запущена' }
])

const userToDeactivate = ref<ManagedUser | null>(null)

const filteredUsers = computed(() => {
  if (!demo.value) return users.value
  return demoUsers.value.filter((user) => !selectedRole.value || user.role === selectedRole.value)
})

watch([demo, selectedRole, offset, loadAttempt], async ([isDemo, role, pageOffset], _, onCleanup) => {
  listError.value = ''
  notice.value = ''
  loading.value = !isDemo
  if (isDemo) return
  const request = new AbortController()
  onCleanup(() => request.abort())
  try {
    const result = await listUsers(pageSize, pageOffset, role || undefined, request.signal)
    if (request.signal.aborted) return
    users.value = result.users
    total.value = result.total
    if (result.total > 0 && pageOffset >= result.total) {
      offset.value = Math.floor((result.total - 1) / pageSize) * pageSize
    }
  } catch (error) {
    if (request.signal.aborted) return
    listError.value = error instanceof ApiError && [404, 405, 501].includes(error.status)
      ? 'Сервер пока не предоставляет список пользователей.'
      : error instanceof Error ? error.message : 'Не удалось загрузить пользователей.'
  } finally {
    if (!request.signal.aborted) loading.value = false
  }
}, { immediate: true })

async function askToDeactivate(user: ManagedUser) {
  userToDeactivate.value = user
  saveError.value = ''
  notice.value = ''
  await nextTick()
  confirmDialog.value?.showModal()
}

function onCancel(event: Event) {
  if (saving.value) event.preventDefault()
}

async function confirmDeactivate() {
  const target = userToDeactivate.value
  if (!target || saving.value) return
  saving.value = true
  saveError.value = ''
  try {
    if (demo.value) {
      target.isActive = false
      logs.value.unshift({
        time: new Date().toTimeString().slice(0, 8),
        event: `Деактивирована демонстрационная учётная запись ${target.email}`,
      })
    } else {
      const updated = await deactivateUser(target.id)
      users.value = users.value.map((user) => user.id === updated.id ? updated : user)
      if (updated.id !== target.id || updated.isActive) {
        saveError.value = 'Сервер не подтвердил деактивацию.'
        return
      }
    }
    confirmDialog.value?.close()
    notice.value = `Учётная запись ${target.email} деактивирована.`
  } catch (error) {
    saveError.value = error instanceof ApiError && [404, 405, 501].includes(error.status)
      ? 'Сервер не выполнил деактивацию. Статус в списке не изменён.'
      : error instanceof Error ? error.message : 'Не удалось деактивировать учётную запись.'
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.admin-page {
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

.tabs {
  display: flex;
  gap: 24px;
  margin-bottom: 24px;
}

.tab-btn {
  background: none;
  border: none;
  padding: 0;
  font-size: 28px;
  color: #7a7a7a;
  cursor: pointer;
}

.tab-btn.active {
  font-weight: 700;
  color: #111111;
}

/* Фильтр по ролям */
.filter-wrapper {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 16px;
}

.filter-btn {
  display: flex;
  align-items: center;
  gap: 10px;
  background: #ceccb6;
  border: 1px solid #555555;
  border-radius: 6px;
  padding: 7px 16px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
}

.users-table {
  overflow-x: auto;
}

.users-table table {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0 6px;
  text-align: left;
  font-size: 14px;
}

.users-table th, .users-table td {
  padding: 8px 12px;
}

.users-table tbody tr {
  background: #dcdac8;
}

.users-table tbody th {
  overflow-wrap: anywhere;
}

.pagination, .dialog-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-top: 16px;
}

.logs-head {
  font-size: 13px;
  color: #444444;
}

.logs-row {
  background: #dcdac8;
  border-radius: 6px;
  margin-bottom: 6px;
  font-size: 14px;
}

.btn-deactivate {
  background: #ceccb6;
  border: 1px solid #555555;
  border-radius: 5px;
  padding: 4px 12px;
  font-size: 13px;
  cursor: pointer;
}

.btn-deactivate:hover {
  background: #bebba3;
}

/* Таблица логов */
.logs-head,
.logs-row {
  display: grid;
  grid-template-columns: 120px 1fr;
  gap: 12px;
  padding: 9px 14px;
}

/* Модалка */
.modal-card::backdrop {
  background: rgba(0, 0, 0, 0.35);
}

.modal-card {
  position: relative;
  background: #eae8dc;
  border: 1.5px solid #222222;
  border-radius: 8px;
  padding: 24px 28px;
  width: min(390px, calc(100% - 32px));
  box-sizing: border-box;
}

.modal-card h3 {
  margin: 0 0 10px;
  font-size: 18px;
}

.modal-text {
  font-size: 14px;
  line-height: 1.45;
  margin: 0 0 20px;
}

.btn-modal-confirm {
  background: #b8b59f;
  border: 1.5px solid #222222;
  border-radius: 6px;
  padding: 8px 24px;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
}
</style>

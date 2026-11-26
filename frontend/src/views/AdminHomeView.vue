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
            <button
              class="filter-btn"
              @click="isDropdownOpen = !isDropdownOpen"
            >
              <span class="filter-arrow">{{ isDropdownOpen ? '▲' : '▼' }}</span>
              <span>{{ selectedRole }}</span>
            </button>

            <div v-if="isDropdownOpen" class="filter-dropdown">
              <button
                v-for="role in roleOptions"
                :key="role"
                class="dropdown-item"
                :class="{ active: selectedRole === role }"
                @click="selectRole(role)"
              >
                {{ role }}
              </button>
            </div>
          </div>

          <!-- Таблица пользователей -->
          <div class="users-head">
            <span></span>
            <span>Логин</span>
            <span>Роль</span>
            <span>Статус уч. записи</span>
            <span>Классы</span>
            <span></span>
          </div>

          <div
            v-for="user in filteredUsers"
            :key="user.login"
            class="users-row"
          >
            <input type="checkbox" />
            <span>{{ user.login }}</span>
            <span>{{ user.role }}</span>
            <span>{{ user.active ? 'Активна' : 'Деактивирована' }}</span>
            <span>{{ user.classes }}</span>
            <div class="action-cell">
              <button
                v-if="user.active"
                class="btn-deactivate"
                @click="userToDeactivate = user"
              >
                Деактивировать
              </button>
            </div>
          </div>
        </section>

        <!-- ВКЛАДКА: СИСТЕМНЫЕ ЛОГИ -->
        <section v-else>
          <div class="logs-head">
            <span>Время</span>
            <span>Событие</span>
          </div>

          <div v-for="(log, idx) in logs" :key="idx" class="logs-row">
            <span>{{ log.time }}</span>
            <span>{{ log.event }}</span>
          </div>
        </section>
      </div>
    </main>

    <!-- МОДАЛКА ДЕАКТИВАЦИИ -->
    <div v-if="userToDeactivate" class="modal-backdrop">
      <div class="modal-card">
        <button class="modal-close" @click="userToDeactivate = null">✕</button>
        <h3>Деактивация учетной записи</h3>
        <p class="modal-text">
          Вы точно хотите деактивировать учетную запись пользователя
          <strong>{{ userToDeactivate.login }}</strong>?
        </p>
        <button class="btn-modal-confirm" @click="confirmDeactivate">
          Деактивировать
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'

interface AdminUser {
  login: string
  role: 'Ученик' | 'Учитель' | 'Администратор'
  active: boolean
  classes: string
}

const router = useRouter()

const activeTab = ref<'users' | 'logs'>('users')
const isDropdownOpen = ref(false)
const selectedRole = ref<string>('Все роли')
const roleOptions = ['Все роли', 'Учитель', 'Ученик', 'Администратор']

const users = ref<AdminUser[]>([
  { login: 'stud1', role: 'Ученик', active: true, classes: '6А' },
  { login: 'stud2', role: 'Ученик', active: true, classes: '6Б' },
  { login: 'teach1', role: 'Учитель', active: true, classes: '6А, 6Б' },
  { login: 'admin1', role: 'Администратор', active: true, classes: '—' }
])

const logs = ref<Array<{ time: string; event: string }>>([
  { time: '04:20:00', event: 'Система запущена' }
])

const userToDeactivate = ref<AdminUser | null>(null)

const filteredUsers = computed(() => {
  if (selectedRole.value === 'Все роли') return users.value
  return users.value.filter((u) => u.role === selectedRole.value)
})

function selectRole(role: string) {
  selectedRole.value = role
  isDropdownOpen.value = false
}

function confirmDeactivate() {
  if (!userToDeactivate.value) return
  const target = userToDeactivate.value
  target.active = false

  const now = new Date()
  const timeStr = now.toTimeString().slice(0, 8)
  logs.value.unshift({
    time: timeStr,
    event: `Деактивирована учетная запись ${target.login}`
  })

  userToDeactivate.value = null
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
  position: relative;
  display: inline-block;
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
  min-width: 150px;
}

.filter-arrow {
  font-size: 11px;
}

.filter-dropdown {
  position: absolute;
  top: calc(100% + 2px);
  left: 0;
  width: 180px;
  background: #bab79e;
  border: 1.5px solid #333333;
  border-radius: 6px;
  overflow: hidden;
  z-index: 20;
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.12);
}

.dropdown-item {
  display: block;
  width: 100%;
  text-align: left;
  background: transparent;
  border: none;
  border-bottom: 1px solid #d5d3c0;
  padding: 9px 14px;
  font-size: 14px;
  cursor: pointer;
}

.dropdown-item:last-child {
  border-bottom: none;
}

.dropdown-item:hover,
.dropdown-item.active {
  background: #a9a68d;
}

/* Таблица пользователей */
.users-head,
.users-row {
  display: grid;
  grid-template-columns: 34px 110px 140px 160px 1fr 145px;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
}

.users-head,
.logs-head {
  font-size: 13px;
  color: #444444;
}

.users-row,
.logs-row {
  background: #dcdac8;
  border-radius: 6px;
  margin-bottom: 6px;
  font-size: 14px;
}

.action-cell {
  display: flex;
  justify-content: flex-end;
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
  width: 390px;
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
  margin: 0 0 10px;
  font-size: 18px;
}

.modal-text {
  font-size: 14px;
  line-height: 1.45;
  margin: 0 0 20px;
}

.btn-modal-confirm {
  display: block;
  margin: 0 auto;
  background: #b8b59f;
  border: 1.5px solid #222222;
  border-radius: 6px;
  padding: 8px 24px;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
}
</style>

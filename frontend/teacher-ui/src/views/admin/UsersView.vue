<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import PaginationBar from '@/components/PaginationBar.vue'
import { useAdminStore } from '@/stores/admin'
import { ROLE_LABEL, formatDateTime } from '@/utils/format'
import type { AdminUser, Role, UserStatus } from '@/api/types'

/** Панель администратора (FR-16, ТЗ 4.2.3): плотная таблица, фильтры, пагинация limit/offset, пакетные операции. */
const store = useAdminStore()
const pendingOne = ref<{ user: AdminUser; next: UserStatus } | null>(null)
const pendingBulk = ref<UserStatus | null>(null)
const ROLES: Role[] = ['student', 'teacher', 'admin']
let timer: ReturnType<typeof setTimeout> | undefined

onMounted(() => store.loadUsers())

function onSearch(): void { clearTimeout(timer); timer = setTimeout(() => void store.applyFilters(), 300) }
const pageOffset = (o: number) => { store.offset = o; return store.loadUsers() }

async function confirmOne(): Promise<void> {
  if (!pendingOne.value) return
  const { user, next } = pendingOne.value
  pendingOne.value = null
  await store.setStatus(user.id, next)
}
async function confirmBulk(): Promise<void> {
  const next = pendingBulk.value
  pendingBulk.value = null
  if (next) await store.bulkSetStatus(next)
}
const bulkMessage = computed(() => `Будет изменён статус учётных записей: ${store.selectedCount}. Заблокированные пользователи не смогут войти в систему.`)
</script>

<template>
  <div class="page">
    <div class="page__head"><h1>Пользователи платформы</h1></div>

    <div v-if="store.error" class="alert alert--bad" role="alert">{{ store.error }}</div>
    <div v-if="store.notice" class="alert alert--ok" role="status">{{ store.notice }}</div>

    <form class="toolbar card" role="search" aria-label="Фильтры пользователей" @submit.prevent="store.applyFilters()">
      <div class="field grow"><label for="q">Поиск по имени или логину</label><input id="q" v-model="store.search" class="input" type="search" @input="onSearch" /></div>
      <div class="field"><label for="role">Роль</label>
        <select id="role" v-model="store.role" class="input" @change="store.applyFilters()"><option value="">Все роли</option><option v-for="r in ROLES" :key="r" :value="r">{{ ROLE_LABEL[r] }}</option></select></div>
      <div class="field"><label for="st">Статус</label>
        <select id="st" v-model="store.status" class="input" @change="store.applyFilters()"><option value="">Любой</option><option value="active">Активные</option><option value="blocked">Заблокированные</option></select></div>
    </form>

    <div v-if="store.selectedCount" class="bulk card" role="region" aria-label="Пакетные операции">
      <strong>Выбрано: {{ store.selectedCount }}</strong>
      <button type="button" class="btn btn--danger-ghost btn--sm" @click="pendingBulk = 'blocked'">Заблокировать выбранных</button>
      <button type="button" class="btn btn--ghost btn--sm" @click="pendingBulk = 'active'">Разблокировать выбранных</button>
    </div>

    <div class="table-wrap">
      <table class="table table--dense">
        <caption class="sr-only">Список пользователей</caption>
        <thead>
          <tr>
            <th scope="col"><input type="checkbox" aria-label="Выбрать всех на странице" :checked="store.allOnPageSelected" @change="store.togglePage()" /></th>
            <th scope="col">Имя</th><th scope="col">Логин</th><th scope="col">Роль</th><th scope="col">Статус</th><th scope="col">Последний вход</th><th scope="col">Действие</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="store.users && !store.users.items.length"><td colspan="7" class="hint">По заданным фильтрам пользователей нет.</td></tr>
          <tr v-for="u in store.users?.items ?? []" :key="u.id">
            <td><input type="checkbox" :aria-label="`Выбрать ${u.displayName}`" :checked="store.selected.includes(u.id)" @change="store.toggle(u.id)" /></td>
            <td>{{ u.displayName }}</td><td class="mono">{{ u.login }}</td><td>{{ ROLE_LABEL[u.role] }}</td>
            <td><span class="badge" :class="u.status === 'active' ? 'badge--ok' : 'badge--bad'">{{ u.status === 'active' ? '✓ Активен' : '⛔ Заблокирован' }}</span></td>
            <td>{{ formatDateTime(u.lastLoginAt) }}</td>
            <td>
              <button v-if="u.status === 'active'" type="button" class="btn btn--danger-ghost btn--sm" :disabled="u.role === 'admin'" :aria-label="`Заблокировать ${u.displayName}`" @click="pendingOne = { user: u, next: 'blocked' }">Заблокировать</button>
              <button v-else type="button" class="btn btn--ghost btn--sm" :aria-label="`Разблокировать ${u.displayName}`" @click="pendingOne = { user: u, next: 'active' }">Разблокировать</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <PaginationBar v-if="store.users" :total="store.users.total" :limit="store.users.limit" :offset="store.users.offset" label="Страницы списка пользователей" @update:offset="pageOffset" />

    <ConfirmDialog v-if="pendingOne" :title="pendingOne.next === 'blocked' ? 'Заблокировать учётную запись?' : 'Разблокировать учётную запись?'"
      :message="`${pendingOne.user.displayName} (${pendingOne.user.login})`" :confirm-label="pendingOne.next === 'blocked' ? 'Заблокировать' : 'Разблокировать'" :danger="pendingOne.next === 'blocked'" @confirm="confirmOne" @cancel="pendingOne = null" />
    <ConfirmDialog v-if="pendingBulk" :title="pendingBulk === 'blocked' ? 'Заблокировать выбранных?' : 'Разблокировать выбранных?'"
      :message="bulkMessage" :confirm-label="pendingBulk === 'blocked' ? 'Заблокировать' : 'Разблокировать'" :danger="pendingBulk === 'blocked'" @confirm="confirmBulk" @cancel="pendingBulk = null" />
  </div>
</template>

<style scoped>
.grow { flex: 1 1 260px; }
.bulk { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; padding: 10px 16px; border-color: var(--accent); background: var(--accent-soft); }
</style>

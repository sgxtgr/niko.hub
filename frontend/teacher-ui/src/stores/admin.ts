import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { adminApi } from '@/api/endpoints'
import { errorMessage } from '@/api/client'
import type { AdminUser, LogEntry, Page, Role, UserStatus } from '@/api/types'

export const useAdminStore = defineStore('admin', () => {
  const LIMIT = 10
  const users = ref<Page<AdminUser> | null>(null)
  const logs = ref<Page<LogEntry> | null>(null)
  const role = ref<Role | ''>('')
  const status = ref<UserStatus | ''>('')
  const search = ref('')
  const offset = ref(0)
  const logLevel = ref<LogEntry['level'] | ''>('')
  const logService = ref('')
  const logOffset = ref(0)
  const selected = ref<string[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const notice = ref<string | null>(null)

  const selectedCount = computed(() => selected.value.length)
  const allOnPageSelected = computed(() => !!users.value?.items.length && users.value.items.every((u) => selected.value.includes(u.id)))

  async function guard(fn: () => Promise<void>): Promise<void> {
    loading.value = true
    error.value = null
    try { await fn() } catch (e) { error.value = errorMessage(e) } finally { loading.value = false }
  }

  const loadUsers = () => guard(async () => {
    users.value = await adminApi.users({
      limit: LIMIT, offset: offset.value,
      role: role.value || undefined, status: status.value || undefined, q: search.value || undefined,
    })
  })

  const loadLogs = () => guard(async () => {
    logs.value = await adminApi.logs({ limit: 15, offset: logOffset.value, level: logLevel.value || undefined, service: logService.value || undefined })
  })

  function applyFilters(): Promise<void> {
    offset.value = 0
    selected.value = []
    return loadUsers()
  }

  function toggle(id: string): void {
    selected.value = selected.value.includes(id) ? selected.value.filter((x) => x !== id) : [...selected.value, id]
  }

  function togglePage(): void {
    const ids = users.value?.items.map((u) => u.id) ?? []
    selected.value = allOnPageSelected.value ? selected.value.filter((id) => !ids.includes(id)) : [...new Set([...selected.value, ...ids])]
  }

  async function setStatus(id: string, next: UserStatus): Promise<void> {
    notice.value = null
    await guard(async () => {
      await adminApi.setStatus(id, next)
      notice.value = next === 'blocked' ? 'Учётная запись заблокирована' : 'Учётная запись разблокирована'
    })
    if (!error.value) await loadUsers()
  }

  async function bulkSetStatus(next: UserStatus): Promise<void> {
    notice.value = null
    const ids = [...selected.value]
    await guard(async () => {
      const res = await adminApi.bulkSetStatus(ids, next)
      notice.value = `${next === 'blocked' ? 'Заблокировано' : 'Разблокировано'} учётных записей: ${res.updated}`
      selected.value = []
    })
    if (!error.value) await loadUsers()
  }

  return {
    LIMIT, users, logs, role, status, search, offset, logLevel, logService, logOffset, selected, loading, error, notice,
    selectedCount, allOnPageSelected, loadUsers, loadLogs, applyFilters, toggle, togglePage, setStatus, bulkSetStatus,
  }
})

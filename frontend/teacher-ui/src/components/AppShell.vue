<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, RouterView, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { ROLE_LABEL } from '@/utils/format'

const auth = useAuthStore()
const router = useRouter()

const links = computed(() => {
  const teacher = [
    { to: '/teacher/classes', label: 'Классы' },
    { to: '/teacher/review', label: 'Проверка работ' },
  ]
  const admin = [
    { to: '/admin/users', label: 'Пользователи' },
    { to: '/admin/logs', label: 'Журнал событий' },
  ]
  return auth.role === 'admin' ? [...teacher, ...admin] : teacher
})

async function logout(): Promise<void> {
  await auth.logout()
  await router.push('/login')
}
</script>

<template>
  <a class="skip-link" href="#main">Перейти к содержимому</a>
  <div class="shell">
    <header class="shell__top">
      <strong class="shell__brand">NIKO.hub</strong>
      <div class="shell__user">
        <span>{{ auth.user?.displayName }} · <span class="shell__role">{{ auth.role ? ROLE_LABEL[auth.role] : '' }}</span></span>
        <button type="button" class="btn btn--ghost btn--sm" @click="logout">Выйти</button>
      </div>
    </header>
    <nav class="shell__nav" aria-label="Основная навигация">
      <RouterLink v-for="l in links" :key="l.to" :to="l.to" class="shell__link">{{ l.label }}</RouterLink>
    </nav>
    <main id="main" class="shell__main" tabindex="-1"><RouterView /></main>
  </div>
</template>

<style scoped>
.shell { display: grid; grid-template-columns: 208px minmax(0, 1fr); grid-template-rows: 52px minmax(0, 1fr); height: 100%; }
.shell__top { grid-column: 1 / -1; display: flex; align-items: center; justify-content: space-between; padding: 0 20px; background: var(--surface); border-bottom: 1px solid var(--border-soft); }
.shell__brand { font-size: 1.125rem; }
.shell__user { display: flex; align-items: center; gap: 14px; color: var(--text-2); }
.shell__role { color: var(--muted); }
.shell__nav { display: flex; flex-direction: column; gap: 4px; padding: 14px 12px; background: var(--surface); border-right: 1px solid var(--border-soft); }
.shell__link { padding: 9px 12px; border-radius: var(--radius); color: var(--text); text-decoration: none; font-weight: 600; border: 2px solid transparent; }
.shell__link:hover { background: var(--surface-2); }
.shell__link.router-link-active { background: var(--accent-soft); color: var(--accent); border-color: var(--accent); }
.shell__main { overflow: auto; padding: 20px 24px; min-width: 0; }
.shell__main:focus { outline: none; }
</style>

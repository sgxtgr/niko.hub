<script setup lang="ts">
import { onMounted } from 'vue'
import PaginationBar from '@/components/PaginationBar.vue'
import { useAdminStore } from '@/stores/admin'
import { formatDateTime } from '@/utils/format'
import type { LogEntry } from '@/api/types'

/** Системные логи в табличном виде с фильтрами (ТЗ 4.2.3). Уровень передан значком и текстом, не только цветом. */
const store = useAdminStore()
const SERVICES = ['gateway', 'core', 'ai-agent', 'recsys', 'auth']
const LEVEL: Record<LogEntry['level'], { cls: string; text: string }> = {
  info: { cls: 'badge--info', text: 'ℹ INFO' },
  warn: { cls: 'badge--warn', text: '⚠ WARN' },
  error: { cls: 'badge--bad', text: '✖ ERROR' },
}
onMounted(() => store.loadLogs())
const apply = () => { store.logOffset = 0; return store.loadLogs() }
const page = (o: number) => { store.logOffset = o; return store.loadLogs() }
</script>

<template>
  <div class="page">
    <div class="page__head"><h1>Журнал событий</h1><button type="button" class="btn btn--ghost btn--sm" @click="store.loadLogs()">Обновить</button></div>
    <div v-if="store.error" class="alert alert--bad" role="alert">{{ store.error }}</div>

    <form class="toolbar card" role="search" aria-label="Фильтры журнала" @submit.prevent="apply">
      <div class="field"><label for="lvl">Уровень</label>
        <select id="lvl" v-model="store.logLevel" class="input" @change="apply"><option value="">Все</option><option value="info">INFO</option><option value="warn">WARN</option><option value="error">ERROR</option></select></div>
      <div class="field"><label for="svc">Сервис</label>
        <select id="svc" v-model="store.logService" class="input" @change="apply"><option value="">Все</option><option v-for="s in SERVICES" :key="s" :value="s">{{ s }}</option></select></div>
    </form>

    <div class="table-wrap">
      <table class="table table--dense">
        <caption class="sr-only">Системные события</caption>
        <thead><tr><th scope="col">Время</th><th scope="col">Уровень</th><th scope="col">Сервис</th><th scope="col">Request-Id</th><th scope="col">Сообщение</th></tr></thead>
        <tbody>
          <tr v-if="store.logs && !store.logs.items.length"><td colspan="5" class="hint">Записей по фильтру нет.</td></tr>
          <tr v-for="l in store.logs?.items ?? []" :key="l.id">
            <td>{{ formatDateTime(l.timestamp) }}</td>
            <td><span class="badge" :class="LEVEL[l.level].cls">{{ LEVEL[l.level].text }}</span></td>
            <td class="mono">{{ l.service }}</td><td class="mono">{{ l.requestId }}</td><td>{{ l.message }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <PaginationBar v-if="store.logs" :total="store.logs.total" :limit="store.logs.limit" :offset="store.logs.offset" label="Страницы журнала" @update:offset="page" />
  </div>
</template>

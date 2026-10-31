<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { useClassesStore } from '@/stores/classes'
import { formatDateTime, formatScore } from '@/utils/format'
import type { ClassStudent } from '@/api/types'

const route = useRoute()
const store = useClassesStore()
const classId = computed(() => String(route.params.id))
const cls = computed(() => store.items.find((c) => c.id === classId.value))
const toRemove = ref<ClassStudent | null>(null)
const done = ref('')

async function load(): Promise<void> {
  if (!store.items.length) await store.load()
  await store.loadStudents(classId.value)
}
onMounted(load)
watch(classId, load)

async function confirmRemove(): Promise<void> {
  if (!toRemove.value) return
  const name = toRemove.value.displayName
  if (await store.removeStudent(classId.value, toRemove.value.id)) {
    done.value = `${name} удалён(а) из класса. История тестирований сохранена.`
    toRemove.value = null
  }
}
</script>

<template>
  <div class="page">
    <div class="page__head">
      <div>
        <RouterLink to="/teacher/classes">← Все классы</RouterLink>
        <h1>{{ cls?.name ?? 'Класс' }}</h1>
        <p v-if="cls" class="hint">Инвайт-код: <span class="mono">{{ cls.inviteCode }}</span> · учеников: {{ store.students.length }}</p>
      </div>
      <RouterLink class="btn link-btn" :to="`/teacher/classes/${classId}/stats`">Статистика класса</RouterLink>
    </div>

    <div v-if="store.error" class="alert alert--bad" role="alert">{{ store.error }}</div>
    <div v-if="done" class="alert alert--ok" role="status">{{ done }}</div>

    <div class="table-wrap">
      <table class="table">
        <caption>Состав класса</caption>
        <thead>
          <tr><th scope="col">Ученик</th><th scope="col">В классе с</th><th scope="col" class="num">Последний балл</th><th scope="col" class="num">Нарушения прокторинга</th><th scope="col">Действия</th></tr>
        </thead>
        <tbody>
          <tr v-if="!store.students.length && !store.loading"><td colspan="5" class="hint">В классе пока нет учеников. Раздайте им инвайт-код.</td></tr>
          <tr v-for="s in store.students" :key="s.id">
            <th scope="row">{{ s.displayName }}</th>
            <td>{{ formatDateTime(s.joinedAt) }}</td>
            <td class="num">{{ formatScore(s.lastScore) }}</td>
            <td class="num">
              <span v-if="s.proctoringIncidents === 0" class="badge badge--ok">✓ нет</span>
              <span v-else class="badge badge--warn">⚠ {{ s.proctoringIncidents }}</span>
            </td>
            <td><button type="button" class="btn btn--danger-ghost btn--sm" :aria-label="`Удалить из класса: ${s.displayName}`" @click="toRemove = s">Удалить из класса</button></td>
          </tr>
        </tbody>
      </table>
    </div>

    <ConfirmDialog
      v-if="toRemove"
      title="Удалить ученика из класса?"
      :message="`${toRemove.displayName} пропадёт из статистики класса. Результаты тестирований сохранятся в базе данных.`"
      confirm-label="Удалить из класса"
      :busy="store.loading"
      @confirm="confirmRemove"
      @cancel="toRemove = null"
    />
  </div>
</template>

<style scoped>
.link-btn { text-decoration: none; display: inline-flex; align-items: center; }
th[scope='row'] { text-transform: none; letter-spacing: 0; font-size: 0.9375rem; background: transparent; color: var(--text); }
</style>

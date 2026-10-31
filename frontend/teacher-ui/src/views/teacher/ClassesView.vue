<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { useClassesStore } from '@/stores/classes'
import { formatDateTime } from '@/utils/format'
import type { ClassRoom } from '@/api/types'

const store = useClassesStore()
const name = ref('')
const grade = ref(7)
const created = ref<ClassRoom | null>(null)
const copied = ref('')
const toDelete = ref<ClassRoom | null>(null)
const nameError = ref('')
const DELETE_WORD = 'УДАЛИТЬ'

onMounted(() => store.load())

async function createClass(): Promise<void> {
  nameError.value = name.value.trim() ? '' : 'Укажите название класса'
  if (nameError.value) return
  const c = await store.create({ name: name.value.trim(), grade: grade.value })
  if (c) { created.value = c; name.value = '' }
}

async function copy(code: string): Promise<void> {
  try { await navigator.clipboard.writeText(code); copied.value = `Код ${code} скопирован` } catch { copied.value = 'Скопируйте код вручную' }
}

async function confirmDelete(): Promise<void> {
  if (!toDelete.value) return
  const id = toDelete.value.id
  if (await store.remove(id)) { if (created.value?.id === id) created.value = null; toDelete.value = null }
}
</script>

<template>
  <div class="page">
    <div class="page__head"><h1>Виртуальные классы</h1></div>

    <section class="card" aria-labelledby="new-class">
      <h2 id="new-class">Создать класс и выдать инвайт-код</h2>
      <form class="toolbar new" novalidate @submit.prevent="createClass">
        <div class="field grow">
          <label for="cname">Название класса</label>
          <input id="cname" v-model="name" class="input" placeholder="Например, 8Б — математическая грамотность" :aria-invalid="!!nameError" aria-describedby="cname-err" />
          <span id="cname-err" class="field__error" role="alert">{{ nameError }}</span>
        </div>
        <div class="field">
          <label for="cgrade">Параллель</label>
          <select id="cgrade" v-model.number="grade" class="input"><option v-for="g in [6, 7, 8, 9, 10]" :key="g" :value="g">{{ g }} класс</option></select>
        </div>
        <button type="submit" class="btn" :disabled="store.loading">Создать класс</button>
      </form>
      <div v-if="created" class="alert alert--ok invite" role="status">
        Класс «{{ created.name }}» создан. Инвайт-код для учеников:
        <strong class="mono invite__code">{{ created.inviteCode }}</strong>
        <button type="button" class="btn btn--ghost btn--sm" @click="copy(created.inviteCode)">Скопировать</button>
      </div>
      <p class="sr-only" aria-live="polite">{{ copied }}</p>
    </section>

    <div v-if="store.error" class="alert alert--bad" role="alert">{{ store.error }}</div>

    <div class="table-wrap">
      <table class="table">
        <caption>Мои классы ({{ store.items.length }})</caption>
        <thead>
          <tr><th scope="col">Класс</th><th scope="col" class="num">Параллель</th><th scope="col" class="num">Учеников</th><th scope="col">Инвайт-код</th><th scope="col">Создан</th><th scope="col">Действия</th></tr>
        </thead>
        <tbody>
          <tr v-if="!store.items.length && !store.loading"><td colspan="6" class="hint">Классов пока нет — создайте первый выше.</td></tr>
          <tr v-for="c in store.items" :key="c.id">
            <th scope="row"><RouterLink :to="`/teacher/classes/${c.id}`">{{ c.name }}</RouterLink></th>
            <td class="num">{{ c.grade }}</td>
            <td class="num">{{ c.studentsCount }}</td>
            <td><span class="mono">{{ c.inviteCode }}</span> <button type="button" class="btn btn--ghost btn--sm" :aria-label="`Копировать код класса ${c.name}`" @click="copy(c.inviteCode)">Копировать</button></td>
            <td>{{ formatDateTime(c.createdAt) }}</td>
            <td class="actions">
              <RouterLink class="btn btn--ghost btn--sm link-btn" :to="`/teacher/classes/${c.id}/stats`">Статистика</RouterLink>
              <button type="button" class="btn btn--danger-ghost btn--sm" :aria-label="`Удалить класс ${c.name}`" @click="toDelete = c">Удалить</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <ConfirmDialog
      v-if="toDelete"
      title="Удалить класс?"
      :message="`Класс «${toDelete.name}» и привязки ${toDelete.studentsCount} учеников будут удалены. Действие нельзя отменить.`"
      confirm-label="Удалить класс"
      :require-text="DELETE_WORD"
      :busy="store.loading"
      @confirm="confirmDelete"
      @cancel="toDelete = null"
    />
  </div>
</template>

<style scoped>
.new { margin-top: 10px; }
.grow { flex: 1 1 280px; }
.invite { margin-top: 12px; display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.invite__code { font-size: 1.25rem; letter-spacing: 0.08em; }
.actions { display: flex; gap: 8px; flex-wrap: wrap; }
.link-btn { text-decoration: none; display: inline-flex; align-items: center; }
th[scope='row'] { text-transform: none; letter-spacing: 0; font-size: 0.9375rem; background: transparent; color: var(--text); }
</style>

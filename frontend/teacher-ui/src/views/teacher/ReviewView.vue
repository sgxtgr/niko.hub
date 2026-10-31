<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useReviewStore } from '@/stores/review'
import { draftTotal, isComplete, maxTotal, scoreState } from '@/utils/grading'
import { formatDateTime } from '@/utils/format'

/**
 * Рабочее место эксперта (FR-10, ТЗ 4.2.2): очередь, текст ответа и критерии — на ОДНОМ экране,
 * без перехода между окнами. Баллы выбираются кнопками 0..max (недопустимое значение ввести нельзя),
 * итог показывается предварительно — окончательную сумму считает сервер.
 */
const store = useReviewStore()
const heading = ref<HTMLElement | null>(null)

const maxScore = computed(() => (store.selected ? maxTotal(store.selected.criteria) : 0))
const total = computed(() => draftTotal(store.draft))
const filled = computed(() => Object.values(store.draft).filter((v) => v !== null).length)
const criteriaCount = computed(() => Object.keys(store.draft).length)

async function save(): Promise<void> {
  if (await store.save()) { await nextTick(); heading.value?.focus() }
}

function onKey(e: KeyboardEvent): void {
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') { e.preventDefault(); void save() }
}
onMounted(() => { void store.load('pending'); window.addEventListener('keydown', onKey) })
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))

const stateLabel = (s: Parameters<typeof scoreState>[0]) => {
  const st = scoreState(s)
  return st === 'pending' ? { cls: 'badge--warn', text: '⏳ Не проверено' }
    : st === 'checked-zero' ? { cls: 'badge--info', text: '✓ Проверено: 0' }
      : { cls: 'badge--ok', text: `✓ Проверено: ${s.totalScore}` }
}
</script>

<template>
  <div class="review">
    <div class="review__head">
      <h1>Проверка работ</h1>
      <p class="hint review__keys">Ctrl + Enter — сохранить оценку и открыть следующую работу</p>
      <div class="tabs" role="group" aria-label="Фильтр очереди">
        <button type="button" class="btn btn--sm" :class="store.filter === 'pending' ? '' : 'btn--ghost'" :aria-pressed="store.filter === 'pending'" @click="store.load('pending')">Ожидают</button>
        <button type="button" class="btn btn--sm" :class="store.filter === 'checked' ? '' : 'btn--ghost'" :aria-pressed="store.filter === 'checked'" @click="store.load('checked')">Проверены</button>
      </div>
    </div>

    <div v-if="store.error" class="alert alert--bad" role="alert">{{ store.error }}</div>
    <p v-if="store.lastSaved" class="alert alert--ok" role="status">{{ store.lastSaved }}</p>

    <div class="review__grid">
      <nav class="card queue" aria-label="Очередь работ">
        <h2 class="queue__title">Очередь · {{ store.queue.length }}</h2>
        <p v-if="!store.queue.length && !store.loading" class="hint">{{ store.filter === 'pending' ? 'Все работы проверены 🎉' : 'Проверенных работ пока нет' }}</p>
        <ul class="queue__list">
          <li v-for="s in store.queue" :key="s.id">
            <button type="button" class="qitem" :class="{ 'qitem--on': s.id === store.selectedId }" :aria-current="s.id === store.selectedId ? 'true' : undefined" @click="store.select(s.id)">
              <span class="qitem__name">{{ s.studentName }}</span>
              <span class="qitem__task">№{{ s.taskNumber }} · {{ s.taskTitle }}</span>
              <span class="badge" :class="stateLabel(s).cls">{{ stateLabel(s).text }}</span>
            </button>
          </li>
        </ul>
      </nav>

      <section v-if="store.selected" class="card answer" aria-labelledby="ans-h">
        <h2 id="ans-h" ref="heading" tabindex="-1">Задание №{{ store.selected.taskNumber }}: {{ store.selected.taskTitle }}</h2>
        <p class="hint">{{ store.selected.studentName }} · сдано {{ formatDateTime(store.selected.submittedAt) }}</p>
        <blockquote class="answer__text" tabindex="0" aria-label="Текст ответа ученика">{{ store.selected.answerText }}</blockquote>
      </section>
      <section v-else class="card answer"><p class="hint">Выберите работу из очереди слева.</p></section>

      <form v-if="store.selected" class="card crit" novalidate aria-label="Критерии оценивания" @submit.prevent="save">
        <h2>Критерии</h2>
        <fieldset v-for="k in store.selected.criteria" :key="k.id" class="k">
          <legend>{{ k.title }} <span class="hint">(0–{{ k.maxScore }})</span></legend>
          <p class="hint k__desc">{{ k.description }}</p>
          <div class="k__opts" :aria-describedby="`err-${k.id}`">
            <template v-for="n in k.maxScore + 1" :key="n">
              <input :id="`${k.id}-${n - 1}`" class="k__radio" type="radio" :name="k.id" :value="n - 1" :checked="store.draft[k.id] === n - 1" @change="store.setScore(k.id, n - 1)" />
              <label class="k__btn" :for="`${k.id}-${n - 1}`"><span v-if="store.draft[k.id] === n - 1" aria-hidden="true">✓ </span>{{ n - 1 }}</label>
            </template>
          </div>
          <span :id="`err-${k.id}`" class="field__error" role="alert">{{ store.fieldErrors[k.id] }}</span>
        </fieldset>
        <div class="crit__foot">
          <div class="crit__total" aria-live="polite">
            <span>Итого (предварительно)</span>
            <strong>{{ isComplete(store.draft) ? `${total} из ${maxScore}` : `— (${filled}/${criteriaCount})` }}</strong>
          </div>
          <button type="submit" class="btn" aria-keyshortcuts="Control+Enter" :disabled="!store.canSave">{{ store.saving ? 'Сохраняем…' : 'Сохранить оценку' }}</button>
        </div>
      </form>
    </div>
  </div>
</template>

<style scoped>
.review { display: flex; flex-direction: column; gap: 10px; height: 100%; min-height: 0; }
.review__head { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
.tabs { display: flex; gap: 8px; }
.review__keys { margin-left: auto; }
.review__grid { display: grid; grid-template-columns: 250px minmax(0, 1fr) 350px; gap: 12px; flex: 1; min-height: 0; }
.review__grid > * { min-height: 0; }
.queue, .answer, .crit { display: flex; flex-direction: column; gap: 8px; overflow: auto; }
.queue__title { font-size: 1rem; }
.queue__list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 6px; }
.qitem { width: 100%; text-align: left; font: inherit; color: var(--text); background: var(--surface); border: 2px solid var(--border-soft); border-radius: var(--radius); padding: 8px 10px; display: flex; flex-direction: column; gap: 3px; cursor: pointer; }
.qitem:hover { border-color: var(--border); background: var(--surface-2); }
.qitem--on { border-color: var(--accent); background: var(--accent-soft); }
.qitem__name { font-weight: 700; }
.qitem__task { color: var(--text-2); font-size: 0.875rem; }
.qitem .badge { align-self: flex-start; }
.answer__text { margin: 6px 0 0; padding: 14px 16px; background: var(--surface-2); border-left: 5px solid var(--accent); border-radius: 6px; font-size: 1.125rem; line-height: 1.65; white-space: pre-wrap; overflow: auto; }
.crit { gap: 6px; padding: 12px 14px; }
.k { border: 0; padding: 0; margin: 0; display: flex; flex-direction: column; gap: 3px; }
.k legend { font-weight: 700; padding: 0; }
.k__desc { margin-bottom: 0; line-height: 1.35; }
.k__opts { display: flex; gap: 6px; flex-wrap: wrap; }
.k__radio { position: absolute; opacity: 0; width: 1px; height: 1px; }
.k__btn { min-width: 52px; min-height: 36px; display: inline-flex; align-items: center; justify-content: center; border: 2px solid var(--border); border-radius: var(--radius); background: var(--surface); color: var(--text); font-weight: 700; cursor: pointer; padding: 0 10px; }
.k__btn:hover { background: var(--surface-2); }
.k__radio:checked + .k__btn { background: var(--accent); color: var(--on-accent); border-color: var(--accent); }
.k__radio:focus-visible + .k__btn { outline: 3px solid var(--focus); outline-offset: 2px; }
.crit__foot { margin-top: auto; display: flex; flex-direction: column; gap: 6px; position: sticky; bottom: 0; background: var(--surface); padding-top: 8px; }
.crit__total { display: flex; justify-content: space-between; align-items: baseline; gap: 8px; padding: 8px 12px; border-radius: var(--radius); background: var(--surface-2); }
.crit__total strong { font-size: 1.125rem; font-variant-numeric: tabular-nums; }
</style>

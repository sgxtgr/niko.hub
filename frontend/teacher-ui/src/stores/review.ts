import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { submissionsApi } from '@/api/endpoints'
import { errorMessage } from '@/api/client'
import type { Submission } from '@/api/types'
import { emptyDraft, isComplete, validateDraft, type Draft } from '@/utils/grading'

export const useReviewStore = defineStore('review', () => {
  const queue = ref<Submission[]>([])
  const filter = ref<'pending' | 'checked'>('pending')
  const selectedId = ref<string | null>(null)
  const draft = ref<Draft>({})
  const loading = ref(false)
  const saving = ref(false)
  const error = ref<string | null>(null)
  const fieldErrors = ref<Record<string, string>>({})
  const lastSaved = ref<string | null>(null)

  const selected = computed(() => queue.value.find((s) => s.id === selectedId.value) ?? null)
  const canSave = computed(() => selected.value !== null && isComplete(draft.value) && !saving.value)

  function select(id: string | null): void {
    selectedId.value = id
    const sub = queue.value.find((s) => s.id === id)
    draft.value = sub ? emptyDraft(sub) : {}
    fieldErrors.value = {}
    lastSaved.value = null
  }

  async function load(status: 'pending' | 'checked' = filter.value): Promise<void> {
    filter.value = status
    loading.value = true
    error.value = null
    try {
      queue.value = (await submissionsApi.list({ status, limit: 100 })).items
      select(queue.value[0]?.id ?? null)
    } catch (e) {
      error.value = errorMessage(e)
    } finally {
      loading.value = false
    }
  }

  function setScore(criterionId: string, value: number): void {
    draft.value = { ...draft.value, [criterionId]: value }
    delete fieldErrors.value[criterionId]
  }

  /** Сохраняет оценку и переходит к следующей непроверенной работе (потоковая проверка). */
  async function save(): Promise<boolean> {
    const sub = selected.value
    if (!sub || saving.value) return false
    const errs = validateDraft(sub.criteria, draft.value)
    fieldErrors.value = errs
    if (Object.keys(errs).length) return false
    saving.value = true
    error.value = null
    try {
      const res = await submissionsApi.grade(sub.id, {
        scores: sub.criteria.map((k) => ({ criterionId: k.id, score: draft.value[k.id] as number })),
      })
      const idx = queue.value.findIndex((s) => s.id === sub.id)
      lastSaved.value = `Оценка сохранена: ${res.totalScore} из ${res.maxScore}`
      if (filter.value === 'pending') {
        queue.value = queue.value.filter((s) => s.id !== sub.id)
        const next = queue.value[Math.min(idx, queue.value.length - 1)]
        const msg = lastSaved.value
        select(next?.id ?? null)
        lastSaved.value = msg
      } else {
        sub.checkStatus = 'checked'
        sub.totalScore = res.totalScore
        sub.scores = { ...draft.value } as Record<string, number>
      }
      return true
    } catch (e) {
      error.value = errorMessage(e)
      return false
    } finally {
      saving.value = false
    }
  }

  return { queue, filter, selectedId, selected, draft, loading, saving, error, fieldErrors, lastSaved, canSave, load, select, setScore, save }
})

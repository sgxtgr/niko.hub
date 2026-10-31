import type { Criterion, Submission } from '@/api/types'

/** Черновик оценки: null = «баллы не выставлены», 0 = «выставлен ноль». Различие критично (ГИАЦ, разд. 4). */
export type Draft = Record<string, number | null>

export function emptyDraft(sub: Pick<Submission, 'criteria' | 'scores'>): Draft {
  return Object.fromEntries(sub.criteria.map((k) => [k.id, sub.scores?.[k.id] ?? null]))
}

export function draftTotal(draft: Draft): number {
  return Object.values(draft).reduce<number>((a, v) => a + (v ?? 0), 0)
}

export function isComplete(draft: Draft): boolean {
  return Object.values(draft).every((v) => v !== null)
}

export function maxTotal(criteria: Criterion[]): number {
  return criteria.reduce((a, k) => a + k.maxScore, 0)
}

/** Локальная проверка до отправки; окончательную проверку и итоговую сумму делает сервер (FR-10). */
export function validateDraft(criteria: Criterion[], draft: Draft): Record<string, string> {
  const errors: Record<string, string> = {}
  for (const k of criteria) {
    const v = draft[k.id]
    if (v === null || v === undefined) errors[k.id] = 'Выберите балл'
    else if (!Number.isInteger(v) || v < 0 || v > k.maxScore) errors[k.id] = `Балл от 0 до ${k.maxScore}`
  }
  return errors
}

export type ScoreState = 'pending' | 'checked' | 'checked-zero'
export function scoreState(sub: Pick<Submission, 'checkStatus' | 'totalScore'>): ScoreState {
  if (sub.checkStatus === 'pending' || sub.totalScore === null) return 'pending'
  return sub.totalScore === 0 ? 'checked-zero' : 'checked'
}

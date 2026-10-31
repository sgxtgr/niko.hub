import { describe, expect, it } from 'vitest'
import { draftTotal, emptyDraft, isComplete, maxTotal, scoreState, validateDraft } from '@/utils/grading'
import type { Criterion } from '@/api/types'

const crit: Criterion[] = [
  { id: 'a', title: 'A', description: '', maxScore: 2 },
  { id: 'b', title: 'B', description: '', maxScore: 1 },
]

describe('логика оценивания', () => {
  it('пустой черновик — null (не выставлено), а не 0', () => {
    const d = emptyDraft({ criteria: crit, scores: null })
    expect(d).toEqual({ a: null, b: null })
    expect(isComplete(d)).toBe(false)
  })
  it('сохранённый ноль остаётся нулём', () => {
    const d = emptyDraft({ criteria: crit, scores: { a: 0, b: 0 } })
    expect(d).toEqual({ a: 0, b: 0 })
    expect(isComplete(d)).toBe(true)
    expect(draftTotal(d)).toBe(0)
  })
  it('сумма и максимум', () => {
    expect(draftTotal({ a: 2, b: 1 })).toBe(3)
    expect(maxTotal(crit)).toBe(3)
  })
  it('валидация: пусто, вне диапазона, не целое', () => {
    expect(validateDraft(crit, { a: null, b: 1 })).toEqual({ a: 'Выберите балл' })
    expect(validateDraft(crit, { a: 3, b: 1.5 })).toEqual({ a: 'Балл от 0 до 2', b: 'Балл от 0 до 1' })
    expect(validateDraft(crit, { a: 2, b: 0 })).toEqual({})
  })
  it('три состояния оценки: pending / checked / checked-zero', () => {
    expect(scoreState({ checkStatus: 'pending', totalScore: null })).toBe('pending')
    expect(scoreState({ checkStatus: 'checked', totalScore: 0 })).toBe('checked-zero')
    expect(scoreState({ checkStatus: 'checked', totalScore: 4 })).toBe('checked')
  })
})

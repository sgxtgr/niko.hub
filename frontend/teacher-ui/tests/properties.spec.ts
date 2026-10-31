// Property-based тесты (Лекция 4: «свойство вместо перечисления примеров»).
import { describe, expect, it } from 'vitest'
import fc from 'fast-check'
import { draftTotal, emptyDraft, isComplete, maxTotal, validateDraft } from '@/utils/grading'
import { contrastRatio } from '@/utils/contrast'
import type { Criterion } from '@/api/types'

const criteriaArb = fc
  .array(fc.integer({ min: 1, max: 5 }), { minLength: 1, maxLength: 8 })
  .map((max): Criterion[] => max.map((m, i) => ({ id: `k${i}`, title: `K${i}`, description: '', maxScore: m })))

/** Допустимый черновик: каждый балл — целое от 0 до maxScore критерия. */
const validDraftArb = (criteria: Criterion[]) =>
  fc.tuple(...criteria.map((k) => fc.integer({ min: 0, max: k.maxScore }))).map((vals) =>
    Object.fromEntries(criteria.map((k, i) => [k.id, vals[i]!])),
  )

const hex = fc.integer({ min: 0, max: 0xffffff }).map((n) => '#' + n.toString(16).padStart(6, '0'))

describe('свойства оценивания', () => {
  it('допустимый черновик проходит валидацию, а сумма в границах [0; max]', () => {
    fc.assert(
      fc.property(
        criteriaArb.chain((c) => fc.tuple(fc.constant(c), validDraftArb(c))),
        ([criteria, draft]) => {
          expect(validateDraft(criteria, draft)).toEqual({})
          const total = draftTotal(draft)
          expect(total).toBeGreaterThanOrEqual(0)
          expect(total).toBeLessThanOrEqual(maxTotal(criteria))
        },
      ),
    )
  })

  it('монотонность: рост балла по одному критерию не уменьшает сумму', () => {
    fc.assert(
      fc.property(
        criteriaArb.chain((c) => fc.tuple(fc.constant(c), validDraftArb(c), fc.nat(c.length - 1))),
        ([criteria, draft, idx]) => {
          const k = criteria[idx]!
          const lower = { ...draft, [k.id]: Math.max(0, draft[k.id]! - 1) }
          expect(draftTotal(draft)).toBeGreaterThanOrEqual(draftTotal(lower))
        },
      ),
    )
  })

  it('любой балл вне [0; max] или нецелый отклоняется', () => {
    fc.assert(
      fc.property(criteriaArb, fc.oneof(fc.integer({ min: -50, max: -1 }), fc.integer({ min: 6, max: 50 }), fc.double({ min: 0.1, max: 0.9 })), (criteria, bad) => {
        const draft = Object.fromEntries(criteria.map((k) => [k.id, k.maxScore]))
        draft[criteria[0]!.id] = bad
        expect(validateDraft(criteria, draft)[criteria[0]!.id]).toBeDefined()
      }),
    )
  })

  it('«не выставлено» (null) никогда не равно «ноль» и не считается завершённым', () => {
    fc.assert(
      fc.property(criteriaArb, (criteria) => {
        const empty = emptyDraft({ criteria, scores: null })
        expect(isComplete(empty)).toBe(false)
        const zeros = emptyDraft({ criteria, scores: Object.fromEntries(criteria.map((k) => [k.id, 0])) })
        expect(isComplete(zeros)).toBe(true)
        expect(draftTotal(zeros)).toBe(draftTotal(empty))
        expect(Object.values(empty).every((v) => v === null)).toBe(true)
      }),
    )
  })
})

describe('свойства контраста (WCAG)', () => {
  it('симметричен и лежит в [1; 21]', () => {
    fc.assert(
      fc.property(hex, hex, (a, b) => {
        const r = contrastRatio(a, b)
        expect(r).toBeCloseTo(contrastRatio(b, a), 10)
        expect(r).toBeGreaterThanOrEqual(1)
        expect(r).toBeLessThanOrEqual(21.0001)
      }),
    )
  })
  it('цвет с самим собой даёт ровно 1', () => {
    fc.assert(
      fc.property(hex, (a) => {
        expect(contrastRatio(a, a)).toBeCloseTo(1, 10)
      }),
    )
  })
})

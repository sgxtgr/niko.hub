import { beforeEach, describe, expect, it } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useReviewStore } from '@/stores/review'
import { useAdminStore } from '@/stores/admin'
import { useMockBackend } from './helpers'

beforeEach(() => setActivePinia(createPinia()))

describe('поток проверки работ', () => {
  it('загружает очередь, выбирает первую, не даёт сохранить неполную оценку', async () => {
    useMockBackend()
    const s = useReviewStore()
    await s.load('pending')
    expect(s.queue.length).toBeGreaterThan(0)
    expect(s.selected).not.toBeNull()
    expect(s.canSave).toBe(false)
    s.setScore(s.selected!.criteria[0]!.id, 1)
    expect(s.canSave).toBe(false)
    expect(await s.save()).toBe(false)
    expect(Object.keys(s.fieldErrors).length).toBe(s.selected!.criteria.length - 1)
  })

  it('сохраняет оценку и автоматически переходит к следующей работе', async () => {
    useMockBackend()
    const s = useReviewStore()
    await s.load('pending')
    const first = s.selected!
    const count = s.queue.length
    first.criteria.forEach((k) => s.setScore(k.id, k.maxScore))
    expect(s.canSave).toBe(true)
    expect(await s.save()).toBe(true)
    expect(s.queue).toHaveLength(count - 1)
    expect(s.selected!.id).not.toBe(first.id)
    expect(s.lastSaved).toMatch(/Оценка сохранена: \d+ из \d+/)
    expect(Object.values(s.draft).every((v) => v === null)).toBe(true)
  })

  it('ошибка сервера показывается пользователю и не теряет работу из очереди', async () => {
    const { db } = useMockBackend()
    const s = useReviewStore()
    await s.load('pending')
    const id = s.selected!.id
    s.selected!.criteria.forEach((k) => s.setScore(k.id, 0))
    db.submissions = db.submissions.filter((x) => x.id !== id) // работа «исчезла» на сервере
    expect(await s.save()).toBe(false)
    expect(s.error).toMatch(/не найден/i)
    expect(s.queue.some((x) => x.id === id)).toBe(true)
  })

  it('режим «Проверены»: нулевая оценка показывается как проверенная', async () => {
    useMockBackend()
    const s = useReviewStore()
    await s.load('pending')
    s.selected!.criteria.forEach((k) => s.setScore(k.id, 0))
    await s.save()
    await s.load('checked')
    expect(s.queue.some((x) => x.totalScore === 0 && x.checkStatus === 'checked')).toBe(true)
  })
})

describe('панель администратора', () => {
  it('выбор страницы, пакетная блокировка, сброс выбора и перезагрузка', async () => {
    useMockBackend('mock-token-admin')
    const a = useAdminStore()
    a.status = 'active'; a.role = 'student'
    await a.applyFilters()
    a.togglePage()
    expect(a.selectedCount).toBe(a.users!.items.length)
    expect(a.allOnPageSelected).toBe(true)
    const n = a.selectedCount
    await a.bulkSetStatus('blocked')
    expect(a.notice).toContain(String(n))
    expect(a.selectedCount).toBe(0)
  })

  it('смена фильтра сбрасывает страницу и выбор', async () => {
    useMockBackend('mock-token-admin')
    const a = useAdminStore()
    await a.loadUsers()
    a.offset = 20
    a.toggle(a.users!.items[0]!.id)
    await a.applyFilters()
    expect(a.offset).toBe(0)
    expect(a.selectedCount).toBe(0)
  })
})

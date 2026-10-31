import { describe, expect, it } from 'vitest'
import { ApiError, request } from '@/api/client'
import { adminApi, classesApi, submissionsApi } from '@/api/endpoints'
import type { Submission } from '@/api/types'
import { useMockBackend } from './helpers'

const code = (p: Promise<unknown>) => p.then(() => 'ok', (e: ApiError) => `${e.status}:${e.code}`)

describe('мок-сервер соблюдает контракт ТЗ v1.2', () => {
  it('RBAC: ученик получает 403 на методы учителя и админа (AC-06)', async () => {
    useMockBackend('mock-token-student')
    expect(await code(classesApi.list())).toBe('403:INSUFFICIENT_PERMISSIONS')
    expect(await code(adminApi.users())).toBe('403:INSUFFICIENT_PERMISSIONS')
  })

  it('учитель не имеет доступа к /admin/*', async () => {
    useMockBackend()
    expect(await code(adminApi.logs())).toBe('403:INSUFFICIENT_PERMISSIONS')
  })

  it('без токена — 401', async () => {
    useMockBackend(null)
    expect(await code(classesApi.list())).toBe('401:UNAUTHORIZED_ACCESS')
  })

  it('создание класса: валидирует, выдаёт инвайт-код из 8 символов', async () => {
    useMockBackend()
    expect(await code(classesApi.create({ name: '  ', grade: 7 }))).toBe('400:VALIDATION_ERROR')
    expect(await code(classesApi.create({ name: 'Х', grade: 3 }))).toBe('400:VALIDATION_ERROR')
    const c = await classesApi.create({ name: '6Г', grade: 6 })
    expect(c.inviteCode).toMatch(/^[A-Z2-9]{8}$/)
    expect((await classesApi.list()).items[0]!.id).toBe(c.id)
  })

  it('мутирующий POST без Idempotency-Key отклоняется (MISSING_IDEMPOTENCY_KEY)', async () => {
    useMockBackend()
    const raw = await (async () => {
      const { createMockFetch } = await import('@/api/mock/transport')
      const f = createMockFetch({ latencyMs: 0 })
      const res = await f('/api/v1/classes', { method: 'POST', headers: { Authorization: 'Bearer mock-token-teacher' }, body: JSON.stringify({ name: 'a', grade: 7 }) })
      return res.json() as Promise<{ code: string }>
    })()
    expect(raw.code).toBe('MISSING_IDEMPOTENCY_KEY')
  })

  it('удаление ученика уменьшает состав, но не ломает класс (FR-15)', async () => {
    const { db } = useMockBackend()
    const before = db.students.c1!.length
    const s = (await classesApi.students('c1')).items[0]!
    await classesApi.removeStudent('c1', s.id)
    expect((await classesApi.students('c1')).total).toBe(before - 1)
    expect(db.classes.find((c) => c.id === 'c1')!.studentsCount).toBe(before - 1)
    expect(await code(classesApi.removeStudent('c1', s.id))).toBe('404:RESOURCE_NOT_FOUND')
  })

  it('проверка работы: сервер сам считает итог, балл вне 0..max → 422', async () => {
    useMockBackend()
    const sub: Submission = (await submissionsApi.list({ status: 'pending' })).items[0]!
    const k = sub.criteria
    expect(await code(submissionsApi.grade(sub.id, { scores: k.map((x) => ({ criterionId: x.id, score: x.maxScore + 1 })) }))).toBe('422:BUSINESS_LOGIC_VIOLATION')
    expect(await code(submissionsApi.grade(sub.id, { scores: [{ criterionId: k[0]!.id, score: 1 }] }))).toBe('400:VALIDATION_ERROR')
    const res = await submissionsApi.grade(sub.id, { scores: k.map((x) => ({ criterionId: x.id, score: x.maxScore })) })
    expect(res.totalScore).toBe(res.maxScore)
    expect((await submissionsApi.list({ status: 'pending' })).items.some((s) => s.id === sub.id)).toBe(false)
  })

  it('«0 баллов» и «не проверено» различимы: ноль — это checked, null — pending', async () => {
    useMockBackend()
    const sub = (await submissionsApi.list({ status: 'pending' })).items[0]!
    expect(sub.totalScore).toBeNull()
    const res = await submissionsApi.grade(sub.id, { scores: sub.criteria.map((x) => ({ criterionId: x.id, score: 0 })) })
    expect(res.totalScore).toBe(0)
    const checked = (await submissionsApi.list({ status: 'checked' })).items.find((s) => s.id === sub.id)!
    expect(checked.checkStatus).toBe('checked')
    expect(checked.totalScore).toBe(0)
  })

  it('пользователи: пагинация limit/offset и фильтры по роли', async () => {
    useMockBackend('mock-token-admin')
    const p1 = await adminApi.users({ limit: 10, offset: 0 })
    const p2 = await adminApi.users({ limit: 10, offset: 10 })
    expect(p1.items).toHaveLength(10)
    expect(p1.total).toBe(47)
    expect(p1.items[0]!.id).not.toBe(p2.items[0]!.id)
    const teachers = await adminApi.users({ role: 'teacher', limit: 100 })
    expect(teachers.items.every((u) => u.role === 'teacher')).toBe(true)
    expect(teachers.total).toBe(teachers.items.length)
  })

  it('пакетная блокировка работает, администратора заблокировать нельзя', async () => {
    useMockBackend('mock-token-admin')
    const students = (await adminApi.users({ role: 'student', status: 'active', limit: 3 })).items
    const res = await adminApi.bulkSetStatus(students.map((u) => u.id), 'blocked')
    expect(res.updated).toBe(3)
    const admin = (await adminApi.users({ role: 'admin', limit: 1 })).items[0]!
    expect(await code(adminApi.bulkSetStatus([admin.id], 'blocked'))).toBe('422:BUSINESS_LOGIC_VIOLATION')
    expect(await code(adminApi.setStatus(admin.id, 'blocked'))).toBe('422:BUSINESS_LOGIC_VIOLATION')
  })

  it('журнал: фильтр по уровню и сервису', async () => {
    useMockBackend('mock-token-admin')
    const errs = await adminApi.logs({ level: 'error', limit: 100 })
    expect(errs.items.length).toBeGreaterThan(0)
    expect(errs.items.every((l) => l.level === 'error')).toBe(true)
  })

  it('прокторинг: события класса фильтруются по типу и не раскрывают studentId', async () => {
    useMockBackend()
    const all = await classesApi.proctoringEvents('c1', { limit: 100 })
    const tabs = await classesApi.proctoringEvents('c1', { type: 'tab_switch', limit: 100 })
    expect(tabs.total).toBeLessThanOrEqual(all.total)
    expect(tabs.items.every((e) => e.eventType === 'tab_switch')).toBe(true)
    expect('studentId' in all.items[0]!).toBe(false)
  })

  it('статистика: averageScore=null допустим (нет данных), структура графиков полная', async () => {
    useMockBackend()
    const s = await classesApi.stats('c1')
    expect(s.dynamics).toHaveLength(8)
    expect(s.levelDistribution).toHaveLength(3)
    expect(s.weakTopics).toHaveLength(9)
    const sum = s.levelDistribution[0]!
    expect(sum.belowBasic + sum.basic + sum.aboveBasic).toBe(s.studentsCount)
    expect(await code(classesApi.stats('nope'))).toBe('404:RESOURCE_NOT_FOUND')
  })

  it('неизвестный маршрут → 404 problem+json', async () => {
    useMockBackend()
    expect(await code(request('GET', '/unknown'))).toBe('404:RESOURCE_NOT_FOUND')
  })
})

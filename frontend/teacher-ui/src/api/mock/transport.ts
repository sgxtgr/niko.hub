import type { AdminUser, AuthUser, GradeRequest, Problem, Role, UserStatus } from '../types'
import { buildStats, createMockDb, type MockDb } from './data'

/**
 * Мок-бэкенд: реализует контракт ТЗ v1.2 в памяти браузера (fetch-совместимая функция).
 * Проверяет те же правила, что и настоящий сервер: Idempotency-Key, RBAC (403), валидацию (400/422).
 * Демо-аккаунты (только для моков): teacher / teacher, admin / admin.
 */
const ACCOUNTS: Record<string, { password: string; user: AuthUser }> = {
  teacher: { password: 'teacher', user: { id: 'u-1001', login: 'teacher', displayName: 'Ирина Петровна Смирнова', role: 'teacher' } },
  admin: { password: 'admin', user: { id: 'u-1000', login: 'admin', displayName: 'Администратор платформы', role: 'admin' } },
}

export interface MockOptions {
  latencyMs?: number
  db?: MockDb
}

const json = (status: number, body: unknown, extra: Record<string, string> = {}): Response =>
  new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json', ...extra },
  })

const problem = (status: number, code: string, title: string, detail = '', errors?: Problem['errors']): Response =>
  json(status, { type: `https://niko.hub/errors/${code.toLowerCase()}`, title, status, detail, code, errors } satisfies Problem)

const page = <T,>(all: T[], q: URLSearchParams) => {
  const limit = Math.min(Math.max(Number(q.get('limit') ?? 10) || 10, 1), 100)
  const offset = Math.max(Number(q.get('offset') ?? 0) || 0, 0)
  return { items: all.slice(offset, offset + limit), total: all.length, limit, offset }
}

export function createMockFetch(opts: MockOptions = {}) {
  const db = opts.db ?? createMockDb()
  const latency = opts.latencyMs ?? 180
  const sleep = (ms: number) => new Promise<void>((r) => setTimeout(r, ms))

  const roleOf = (headers: Headers): Role | null => {
    const m = /^Bearer mock-token-(teacher|admin|student)$/.exec(headers.get('Authorization') ?? '')
    return (m?.[1] as Role | undefined) ?? null
  }

  async function handle(method: string, path: string, q: URLSearchParams, headers: Headers, body: unknown): Promise<Response> {
    const rid = headers.get('X-Request-Id') ?? 'mock'
    const withRid = (res: Response) => { res.headers.set('X-Request-Id', rid); return res }

    if (method === 'POST' && path === '/auth/login') {
      const b = body as { login?: string; password?: string } | undefined
      const acc = b?.login ? ACCOUNTS[b.login] : undefined
      if (!acc || acc.password !== b?.password) return withRid(problem(401, 'UNAUTHORIZED_ACCESS', 'Неверные учётные данные', 'Логин или пароль указаны неверно.'))
      return withRid(json(200, { accessToken: `mock-token-${acc.user.role}`, expiresIn: 1800, user: acc.user }))
    }

    const role = roleOf(headers)
    if (!role) return withRid(problem(401, 'UNAUTHORIZED_ACCESS', 'Требуется вход', 'Access-токен отсутствует или просрочен.'))
    if (method === 'POST' && !headers.get('Idempotency-Key')) {
      return withRid(problem(400, 'MISSING_IDEMPOTENCY_KEY', 'Нет заголовка Idempotency-Key', 'Мутирующий POST должен содержать Idempotency-Key.'))
    }
    if (method === 'POST' && path === '/auth/logout') return withRid(new Response(null, { status: 204 }))

    const isAdminRoute = path.startsWith('/admin/')
    const allowed = isAdminRoute ? role === 'admin' : role === 'teacher' || role === 'admin'
    if (!allowed) return withRid(problem(403, 'INSUFFICIENT_PERMISSIONS', 'Недостаточно прав', 'Роль не допускает обращения к этому методу.'))

    // ---- Классы
    if (method === 'GET' && path === '/classes') return withRid(json(200, page(db.classes, q)))
    if (method === 'POST' && path === '/classes') {
      const b = body as { name?: string; grade?: number } | undefined
      const errors: NonNullable<Problem['errors']> = []
      if (!b?.name?.trim()) errors.push({ field: 'name', message: 'Укажите название класса' })
      if (!Number.isInteger(b?.grade) || (b?.grade ?? 0) < 6 || (b?.grade ?? 0) > 10) errors.push({ field: 'grade', message: 'Класс должен быть от 6 до 10' })
      if (errors.length) return withRid(problem(400, 'VALIDATION_ERROR', 'Ошибка валидации', '', errors))
      const alphabet = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789'
      const code = Array.from({ length: 8 }, () => alphabet[Math.floor(Math.random() * alphabet.length)]).join('')
      const created = { id: `c${db.classes.length + 1}-${Date.now() % 100000}`, name: b!.name!.trim(), grade: b!.grade!, inviteCode: code, studentsCount: 0, createdAt: new Date().toISOString() }
      db.classes.unshift(created)
      db.students[created.id] = []
      db.events[created.id] = []
      return withRid(json(201, created))
    }
    let m = /^\/classes\/([^/]+)$/.exec(path)
    if (m && method === 'DELETE') {
      const i = db.classes.findIndex((c) => c.id === m![1])
      if (i < 0) return withRid(problem(404, 'RESOURCE_NOT_FOUND', 'Класс не найден'))
      db.classes.splice(i, 1)
      return withRid(new Response(null, { status: 204 }))
    }
    m = /^\/classes\/([^/]+)\/students$/.exec(path)
    if (m && method === 'GET') {
      if (!db.classes.some((c) => c.id === m![1])) return withRid(problem(404, 'RESOURCE_NOT_FOUND', 'Класс не найден'))
      return withRid(json(200, page(db.students[m[1]!] ?? [], q)))
    }
    m = /^\/classes\/([^/]+)\/students\/([^/]+)$/.exec(path)
    if (m && method === 'DELETE') {
      const list = db.students[m[1]!]
      const i = list?.findIndex((s) => s.id === m![2]) ?? -1
      if (!list || i < 0) return withRid(problem(404, 'RESOURCE_NOT_FOUND', 'Ученик не найден в классе'))
      list.splice(i, 1) // исторические данные тестирований остаются в БД (FR-15)
      const cls = db.classes.find((c) => c.id === m![1])
      if (cls) cls.studentsCount = list.length
      return withRid(new Response(null, { status: 204 }))
    }
    m = /^\/classes\/([^/]+)\/stats$/.exec(path)
    if (m && method === 'GET') {
      const stats = buildStats(db, m[1]!)
      return withRid(stats ? json(200, stats) : problem(404, 'RESOURCE_NOT_FOUND', 'Класс не найден'))
    }
    m = /^\/classes\/([^/]+)\/proctoring-events$/.exec(path)
    if (m && method === 'GET') {
      const type = q.get('type')
      const all = (db.events[m[1]!] ?? []).filter((e) => !type || e.eventType === type)
      const p = page(all, q)
      return withRid(json(200, { ...p, items: p.items.map(({ studentId: _s, ...rest }) => rest) }))
    }

    // ---- Проверка работ
    if (method === 'GET' && path === '/submissions') {
      const status = q.get('status')
      return withRid(json(200, page(db.submissions.filter((s) => !status || s.checkStatus === status), q)))
    }
    m = /^\/submissions\/([^/]+)\/grade$/.exec(path)
    if (m && method === 'POST') {
      const sub = db.submissions.find((s) => s.id === m![1])
      if (!sub) return withRid(problem(404, 'RESOURCE_NOT_FOUND', 'Работа не найдена'))
      const b = body as GradeRequest | undefined
      if (!b || !Array.isArray(b.scores) || b.scores.length !== sub.criteria.length) {
        return withRid(problem(400, 'VALIDATION_ERROR', 'Ошибка валидации', '', [{ field: 'scores', message: 'Нужны баллы по всем критериям' }]))
      }
      for (const s of b.scores) {
        const crit = sub.criteria.find((k) => k.id === s.criterionId)
        if (!crit || !Number.isInteger(s.score) || s.score < 0 || s.score > crit.maxScore) {
          return withRid(problem(422, 'BUSINESS_LOGIC_VIOLATION', 'Недопустимый балл', `Балл по критерию «${crit?.title ?? s.criterionId}» должен быть от 0 до ${crit?.maxScore ?? 0}.`))
        }
      }
      sub.scores = Object.fromEntries(b.scores.map((s) => [s.criterionId, s.score]))
      sub.totalScore = b.scores.reduce((a, s) => a + s.score, 0) // итог считает сервер
      sub.checkStatus = 'checked'
      return withRid(json(200, { submissionId: sub.id, checkStatus: 'checked', totalScore: sub.totalScore, maxScore: sub.maxScore }))
    }

    // ---- Администрирование
    if (method === 'GET' && path === '/admin/users') {
      const r = q.get('role'); const st = q.get('status'); const text = (q.get('q') ?? '').trim().toLowerCase()
      const all = db.users.filter((u) => (!r || u.role === r) && (!st || u.status === st) && (!text || u.displayName.toLowerCase().includes(text) || u.login.includes(text)))
      return withRid(json(200, page(all, q)))
    }
    m = /^\/admin\/users\/([^/]+)$/.exec(path)
    if (m && method === 'PATCH') {
      const u = db.users.find((x) => x.id === m![1])
      const status = (body as { status?: UserStatus } | undefined)?.status
      if (!u) return withRid(problem(404, 'RESOURCE_NOT_FOUND', 'Пользователь не найден'))
      if (status !== 'active' && status !== 'blocked') return withRid(problem(400, 'VALIDATION_ERROR', 'Ошибка валидации', '', [{ field: 'status', message: 'Допустимо active или blocked' }]))
      if (u.role === 'admin' && status === 'blocked') return withRid(problem(422, 'BUSINESS_LOGIC_VIOLATION', 'Нельзя блокировать администратора'))
      u.status = status
      return withRid(json(200, u satisfies AdminUser))
    }
    if (method === 'POST' && path === '/admin/users/bulk-status') {
      const b = body as { ids?: string[]; status?: UserStatus } | undefined
      if (!b?.ids?.length || (b.status !== 'active' && b.status !== 'blocked')) return withRid(problem(400, 'VALIDATION_ERROR', 'Ошибка валидации'))
      const targets = db.users.filter((u) => b.ids!.includes(u.id))
      if (b.status === 'blocked' && targets.some((u) => u.role === 'admin')) return withRid(problem(422, 'BUSINESS_LOGIC_VIOLATION', 'Нельзя блокировать администратора', 'Снимите отметку с учётной записи администратора.'))
      targets.forEach((u) => { u.status = b.status! })
      return withRid(json(200, { updated: targets.length }))
    }
    if (method === 'GET' && path === '/admin/logs') {
      const lvl = q.get('level'); const svc = q.get('service')
      return withRid(json(200, page(db.logs.filter((l) => (!lvl || l.level === lvl) && (!svc || l.service === svc)), q)))
    }

    return withRid(problem(404, 'RESOURCE_NOT_FOUND', 'Метод не найден', `${method} ${path}`))
  }

  return async function mockFetch(input: string, init: RequestInit = {}): Promise<Response> {
    if (latency) await sleep(latency)
    const url = new URL(input, 'http://mock.local')
    const path = url.pathname.replace(/^.*\/api\/v1/, '') || '/'
    const headers = new Headers(init.headers)
    let body: unknown
    if (typeof init.body === 'string' && init.body) {
      try { body = JSON.parse(init.body) } catch { return problem(400, 'VALIDATION_ERROR', 'Некорректный JSON') }
    }
    return handle((init.method ?? 'GET').toUpperCase(), path, url.searchParams, headers, body)
  }
}

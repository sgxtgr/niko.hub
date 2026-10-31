import type {
  AdminUser, ClassRoom, ClassStats, ClassStudent, Criterion, LiteracyKind, LogEntry, ProctoringEvent,
  ProctoringEventType, Role, Submission,
} from '../types'

/** Детерминированный ГПСЧ (mulberry32): сид фиксирован, чтобы тесты и демо были воспроизводимы. */
export function rng(seed: number): () => number {
  let a = seed >>> 0
  return () => {
    a = (a + 0x6d2b79f5) >>> 0
    let t = a
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

const FIRST = ['Алексей', 'Мария', 'Иван', 'Анна', 'Дмитрий', 'София', 'Артём', 'Полина', 'Кирилл', 'Ева', 'Максим', 'Алиса', 'Егор', 'Вера', 'Тимур', 'Дарья', 'Роман', 'Ксения', 'Никита', 'Варвара']
const LAST = ['Орлов', 'Соколова', 'Лебедев', 'Кузнецова', 'Морозов', 'Волкова', 'Фёдоров', 'Новикова', 'Зайцев', 'Павлова', 'Семёнов', 'Голубева', 'Виноградов', 'Богданова', 'Воробьёв']
const iso = (d: Date) => d.toISOString()
const NOW = Date.UTC(2026, 9, 31, 10, 0, 0)
const DAY = 86_400_000

export interface MockDb {
  classes: ClassRoom[]
  students: Record<string, ClassStudent[]>
  submissions: Submission[]
  events: Record<string, (ProctoringEvent & { studentId: string })[]>
  users: AdminUser[]
  logs: LogEntry[]
}

const CRITERIA: Criterion[] = [
  { id: 'k1', title: 'Постановка задачи', description: 'Верно выделены исходные данные и то, что нужно найти', maxScore: 2 },
  { id: 'k2', title: 'Ход решения', description: 'Решение логично, вычисления выполнены без ошибок', maxScore: 2 },
  { id: 'k3', title: 'Вывод', description: 'Сделан обоснованный вывод в терминах условия задачи', maxScore: 1 },
]

const TASKS: { title: string; answer: string }[] = [
  { title: 'Вклад или копилка', answer: 'Вклад на 12 месяцев под 8% годовых даёт 10 000 × 1,08 = 10 800 ₽, то есть доход 800 ₽. Копилка без процентов остаётся 10 000 ₽. Значит, вклад выгоднее на 800 ₽. Но если деньги понадобятся раньше срока, проценты могут сгореть, поэтому нужно учитывать условия досрочного снятия.' },
  { title: 'Рост растения', answer: 'За первую неделю растение выросло на 3 см, за вторую на 4 см. Скорость роста увеличилась, потому что у растения больше листьев и оно получает больше света. Вывод: если освещение сохранится, к четвёртой неделе высота составит около 20 см.' },
  { title: 'Скидки в магазине', answer: 'Сначала скидка 20% на куртку: 5000 × 0,8 = 4000 ₽. Потом ещё 10% по карте: 4000 × 0,9 = 3600 ₽. Общая скидка не 30%, а 28%, так как вторая скидка считается от уже сниженной цены.' },
  { title: 'Энергопотребление', answer: 'Лампа накаливания 60 Вт за 5 часов расходует 0,3 кВт·ч, светодиодная на 8 Вт — 0,04 кВт·ч. Разница 0,26 кВт·ч в день. При тарифе 7 ₽ за кВт·ч экономия около 1,8 ₽ в день, это примерно 660 ₽ в год на одну лампу.' },
]

function makeStudents(r: () => number, n: number, prefix: string): ClassStudent[] {
  const used = new Set<string>()
  const out: ClassStudent[] = []
  while (out.length < n) {
    const name = `${LAST[Math.floor(r() * LAST.length)]} ${FIRST[Math.floor(r() * FIRST.length)]}`
    if (used.has(name)) continue
    used.add(name)
    out.push({
      id: `${prefix}-s${out.length + 1}`,
      displayName: name,
      joinedAt: iso(new Date(NOW - (10 + Math.floor(r() * 40)) * DAY)),
      lastScore: r() < 0.12 ? null : Math.round((8 + r() * 22) * 10) / 10,
      proctoringIncidents: r() < 0.55 ? 0 : 1 + Math.floor(r() * 5),
    })
  }
  return out
}

export function createMockDb(seed = 2610): MockDb {
  const r = rng(seed)
  const classes: ClassRoom[] = [
    { id: 'c1', name: '7А — функциональная грамотность', grade: 7, inviteCode: 'K7A9X2QM', studentsCount: 0, createdAt: iso(new Date(NOW - 45 * DAY)) },
    { id: 'c2', name: '8Б — математическая грамотность', grade: 8, inviteCode: 'M8B4TR7P', studentsCount: 0, createdAt: iso(new Date(NOW - 30 * DAY)) },
    { id: 'c3', name: '9В — естественно-научная грамотность', grade: 9, inviteCode: 'N9V3WZ5D', studentsCount: 0, createdAt: iso(new Date(NOW - 12 * DAY)) },
  ]
  const students: MockDb['students'] = {
    c1: makeStudents(r, 14, 'c1'),
    c2: makeStudents(r, 11, 'c2'),
    c3: makeStudents(r, 9, 'c3'),
  }
  classes.forEach((c) => { c.studentsCount = students[c.id]!.length })

  const submissions: Submission[] = []
  for (let i = 0; i < 14; i++) {
    const cls = classes[i % 3]!
    const st = students[cls.id]![i % students[cls.id]!.length]!
    const task = TASKS[i % TASKS.length]!
    const checked = i % 4 === 3
    const scores = checked ? Object.fromEntries(CRITERIA.map((k) => [k.id, Math.floor(r() * (k.maxScore + 1))])) : null
    submissions.push({
      id: `sub-${100 + i}`,
      classId: cls.id,
      studentName: st.displayName,
      taskNumber: 15 + (i % 4),
      taskTitle: task.title,
      answerText: task.answer,
      submittedAt: iso(new Date(NOW - (i + 1) * 3_600_000 * 5)),
      criteria: CRITERIA,
      checkStatus: checked ? 'checked' : 'pending',
      scores,
      totalScore: scores ? Object.values(scores).reduce((a, b) => a + b, 0) : null,
      maxScore: CRITERIA.reduce((a, k) => a + k.maxScore, 0),
    })
  }

  const types: ProctoringEventType[] = ['tab_switch', 'focus_lost', 'copy', 'paste', 'fullscreen_exit']
  const events: MockDb['events'] = {}
  for (const c of classes) {
    const list: MockDb['events'][string] = []
    let n = 0
    for (const s of students[c.id]!) {
      for (let k = 0; k < s.proctoringIncidents; k++) {
        list.push({
          id: `ev-${c.id}-${++n}`,
          studentId: s.id,
          studentName: s.displayName,
          eventType: types[Math.floor(r() * types.length)]!,
          occurredAt: iso(new Date(NOW - Math.floor(r() * 14 * DAY))),
          taskNumber: r() < 0.2 ? null : 1 + Math.floor(r() * 20),
        })
      }
    }
    list.sort((a, b) => b.occurredAt.localeCompare(a.occurredAt))
    events[c.id] = list
  }

  const roles: Role[] = ['student', 'student', 'student', 'student', 'teacher', 'admin']
  const users: AdminUser[] = Array.from({ length: 47 }, (_, i) => {
    const role = i === 0 ? 'admin' : i === 1 ? 'teacher' : roles[Math.floor(r() * roles.length)]!
    const name = `${LAST[Math.floor(r() * LAST.length)]} ${FIRST[Math.floor(r() * FIRST.length)]}`
    return {
      id: `u-${1000 + i}`,
      login: `user${1000 + i}`,
      displayName: name,
      role,
      status: r() < 0.1 ? 'blocked' : 'active',
      createdAt: iso(new Date(NOW - (5 + Math.floor(r() * 60)) * DAY)),
      lastLoginAt: r() < 0.1 ? null : iso(new Date(NOW - Math.floor(r() * 9 * DAY))),
    }
  })

  const services = ['gateway', 'core', 'ai-agent', 'recsys', 'auth']
  const messages: [LogEntry['level'], string][] = [
    ['info', 'Пользователь вошёл в систему'],
    ['info', 'Вариант КИМ загружен из объектного хранилища'],
    ['warn', 'Превышен лимит запросов с одного IP (429)'],
    ['warn', 'Ответ LLM-провайдера медленнее 10 с'],
    ['error', 'Таймаут внешней LLM (504 LLM_GATEWAY_TIMEOUT)'],
    ['info', 'Идемпотентный повтор: возвращён кэшированный результат'],
    ['error', 'Не удалось записать событие прокторинга в шину'],
  ]
  const logs: LogEntry[] = Array.from({ length: 80 }, (_, i) => {
    const [level, message] = messages[Math.floor(r() * messages.length)]!
    return {
      id: `log-${i + 1}`,
      timestamp: iso(new Date(NOW - i * 7 * 60_000)),
      level,
      service: services[Math.floor(r() * services.length)]!,
      requestId: `req-${Math.floor(r() * 0xffffff).toString(16).padStart(6, '0')}`,
      message,
    }
  })

  return { classes, students, submissions, events, users, logs }
}

const LITERACY: LiteracyKind[] = ['math', 'science', 'finance']
const TOPICS: Record<LiteracyKind, string[]> = {
  math: ['Проценты и доли', 'Анализ графиков', 'Вероятность'],
  science: ['Работа с данными', 'Физические явления', 'Экология'],
  finance: ['Вклады и кредиты', 'Бюджет семьи', 'Скидки и налоги'],
}

export function buildStats(db: MockDb, classId: string): ClassStats | null {
  const cls = db.classes.find((c) => c.id === classId)
  if (!cls) return null
  const students = db.students[classId] ?? []
  const r = rng(classId.split('').reduce((a, ch) => a + ch.charCodeAt(0), 7))
  const scored = students.filter((s) => s.lastScore !== null)
  const averageScore = scored.length ? Math.round((scored.reduce((a, s) => a + (s.lastScore ?? 0), 0) / scored.length) * 10) / 10 : null
  let base = 14 + r() * 4
  const dynamics = Array.from({ length: 8 }, (_, i) => {
    base += (r() - 0.35) * 2
    return { date: new Date(NOW - (7 - i) * 7 * DAY).toISOString(), averageScore: Math.round(base * 10) / 10 }
  })
  const n = Math.max(students.length, 1)
  const levelDistribution = LITERACY.map((literacy) => {
    const below = Math.round(n * (0.15 + r() * 0.2))
    const above = Math.round(n * (0.15 + r() * 0.25))
    return { literacy, belowBasic: below, basic: Math.max(n - below - above, 0), aboveBasic: above }
  })
  const weakTopics = LITERACY.flatMap((literacy) =>
    TOPICS[literacy].map((topic) => ({ topic, literacy, errorRate: Math.round((0.1 + r() * 0.65) * 100) / 100 })),
  )
  return {
    classId,
    studentsCount: students.length,
    averageScore,
    maxScore: 35,
    incidentsCount: (db.events[classId] ?? []).length,
    dynamics,
    levelDistribution,
    weakTopics,
  }
}

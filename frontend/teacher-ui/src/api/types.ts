/* Типы контрактов API (ТЗ v1.2, разд. 7). Ключи — camelCase, даты — ISO 8601 UTC. */

export type Role = 'student' | 'teacher' | 'admin'

export interface AuthUser {
  id: string
  login: string
  displayName: string
  role: Role
}

export interface LoginRequest {
  login: string
  password: string
}

export interface LoginResponse {
  accessToken: string
  /** Access-JWT живёт 30 минут (NFR-09) */
  expiresIn: number
  user: AuthUser
}

/** Offset-пагинация (ТЗ 7.2): limit/offset в запросе. */
export interface Page<T> {
  items: T[]
  total: number
  limit: number
  offset: number
}

export interface PageQuery {
  limit?: number
  offset?: number
}

/* ---- Классы (FR-14, FR-15) ---- */
export interface ClassRoom {
  id: string
  name: string
  grade: number
  inviteCode: string
  studentsCount: number
  createdAt: string
}
export interface CreateClassRequest {
  name: string
  grade: number
}
export interface ClassStudent {
  id: string
  displayName: string
  joinedAt: string
  lastScore: number | null
  proctoringIncidents: number
}

/* ---- Статистика (FR-12) ---- */
export type LiteracyKind = 'math' | 'science' | 'finance'

export interface ClassStats {
  classId: string
  studentsCount: number
  /** null — по классу ещё нет проверенных работ (это не «0 баллов») */
  averageScore: number | null
  maxScore: number
  incidentsCount: number
  dynamics: { date: string; averageScore: number }[]
  levelDistribution: {
    literacy: LiteracyKind
    belowBasic: number
    basic: number
    aboveBasic: number
  }[]
  weakTopics: { topic: string; literacy: LiteracyKind; errorRate: number }[]
}

/* ---- Ручная проверка (FR-10) ---- */
export interface Criterion {
  id: string
  title: string
  description: string
  maxScore: number
}
/** pending — не проверено (балл null); checked — проверено (0 — честный ноль). */
export type CheckStatus = 'pending' | 'checked'

export interface Submission {
  id: string
  classId: string
  studentName: string
  taskNumber: number
  taskTitle: string
  answerText: string
  submittedAt: string
  criteria: Criterion[]
  checkStatus: CheckStatus
  scores: Record<string, number> | null
  totalScore: number | null
  maxScore: number
}
export interface GradeRequest {
  scores: { criterionId: string; score: number }[]
}
export interface GradeResponse {
  submissionId: string
  checkStatus: 'checked'
  /** Итог пересчитывает сервер (FR-10) */
  totalScore: number
  maxScore: number
}

/* ---- Прокторинг (FR-05, AC-03) ---- */
export type ProctoringEventType = 'tab_switch' | 'focus_lost' | 'copy' | 'paste' | 'fullscreen_exit'
export interface ProctoringEvent {
  id: string
  studentName: string
  eventType: ProctoringEventType
  occurredAt: string
  taskNumber: number | null
}

/* ---- Администрирование (FR-16) ---- */
export type UserStatus = 'active' | 'blocked'
export interface AdminUser {
  id: string
  login: string
  displayName: string
  role: Role
  status: UserStatus
  createdAt: string
  lastLoginAt: string | null
}
export interface UserListQuery extends PageQuery {
  role?: Role
  status?: UserStatus
  q?: string
}
export interface LogEntry {
  id: string
  timestamp: string
  level: 'info' | 'warn' | 'error'
  service: string
  requestId: string
  message: string
}
export interface LogListQuery extends PageQuery {
  level?: LogEntry['level']
  service?: string
}

/* ---- Ошибки RFC 9457 (ТЗ 7.4) ---- */
export type ErrorCode =
  | 'VALIDATION_ERROR'
  | 'MISSING_IDEMPOTENCY_KEY'
  | 'UNAUTHORIZED_ACCESS'
  | 'INSUFFICIENT_PERMISSIONS'
  | 'RESOURCE_NOT_FOUND'
  | 'STATE_CONFLICT'
  | 'BUSINESS_LOGIC_VIOLATION'
  | 'TOO_MANY_REQUESTS'
  | 'INTERNAL_SERVER_ERROR'
  | 'NETWORK_ERROR'
  | (string & {})

export interface Problem {
  type: string
  title: string
  status: number
  detail: string
  code: ErrorCode
  errors?: { field: string; message: string }[]
}

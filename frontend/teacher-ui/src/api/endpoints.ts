import { api } from './client'
import type {
  AdminUser, ClassRoom, ClassStats, ClassStudent, CreateClassRequest, GradeRequest, GradeResponse,
  LogEntry, LogListQuery, LoginRequest, LoginResponse, Page, PageQuery, ProctoringEvent,
  ProctoringEventType, Role, Submission, UserListQuery, UserStatus,
} from './types'

/**
 * Реестр операций. Помечено, что есть в ТЗ v1.2 (табл. 7.2), а что — ПРЕДЛОЖЕНО фронтендом
 * и требует согласования с системным аналитиком (см. docs/API_GAPS.md).
 */
export const authApi = {
  login: (body: LoginRequest) => api.post<LoginResponse>('/auth/login', body, { skipAuthRedirect: true }), // ТЗ
  logout: () => api.post<void>('/auth/logout'), // ТЗ
}

export const classesApi = {
  list: (q: PageQuery = {}) => api.get<Page<ClassRoom>>('/classes', { limit: q.limit ?? 50, offset: q.offset ?? 0 }), // ПРЕДЛОЖЕНО
  create: (body: CreateClassRequest) => api.post<ClassRoom>('/classes', body), // ТЗ: POST /classes
  remove: (classId: string) => api.delete(`/classes/${classId}`), // ПРЕДЛОЖЕНО
  students: (classId: string) => api.get<Page<ClassStudent>>(`/classes/${classId}/students`, { limit: 100, offset: 0 }), // ПРЕДЛОЖЕНО
  removeStudent: (classId: string, studentId: string) => api.delete(`/classes/${classId}/students/${studentId}`), // ПРЕДЛОЖЕНО (FR-15)
  stats: (classId: string) => api.get<ClassStats>(`/classes/${classId}/stats`), // ТЗ: GET /classes/{class_id}/stats
  proctoringEvents: (classId: string, q: PageQuery & { type?: ProctoringEventType } = {}) =>
    api.get<Page<ProctoringEvent>>(`/classes/${classId}/proctoring-events`, { limit: q.limit ?? 10, offset: q.offset ?? 0, type: q.type }), // ПРЕДЛОЖЕНО (AC-03)
}

export const submissionsApi = {
  list: (q: PageQuery & { status?: 'pending' | 'checked' } = {}) =>
    api.get<Page<Submission>>('/submissions', { limit: q.limit ?? 50, offset: q.offset ?? 0, status: q.status }), // ПРЕДЛОЖЕНО
  grade: (submissionId: string, body: GradeRequest) =>
    api.post<GradeResponse>(`/submissions/${submissionId}/grade`, body), // ТЗ: POST /submissions/{sub_id}/grade
}

export const adminApi = {
  users: (q: UserListQuery = {}) =>
    api.get<Page<AdminUser>>('/admin/users', { limit: q.limit ?? 10, offset: q.offset ?? 0, role: q.role, status: q.status, q: q.q }), // ПРЕДЛОЖЕНО
  setStatus: (userId: string, status: UserStatus) => api.patch<AdminUser>(`/admin/users/${userId}`, { status }), // ПРЕДЛОЖЕНО
  bulkSetStatus: (ids: string[], status: UserStatus) =>
    api.post<{ updated: number }>('/admin/users/bulk-status', { ids, status }), // ПРЕДЛОЖЕНО (пакетные операции, ТЗ 4.2.3)
  logs: (q: LogListQuery = {}) =>
    api.get<Page<LogEntry>>('/admin/logs', { limit: q.limit ?? 15, offset: q.offset ?? 0, level: q.level, service: q.service }), // ПРЕДЛОЖЕНО
}

export type { Role }

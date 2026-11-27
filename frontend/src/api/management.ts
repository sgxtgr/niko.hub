import { apiClient } from './client'

export type UserRole = 'student' | 'teacher' | 'admin'

export interface ManagedUser {
  id: string
  email: string
  displayName: string
  role: UserRole
  isActive: boolean
}

export interface SchoolClass {
  id: string
  name: string
  inviteCode: string
}

interface ClassStudent {
  id: string
  displayName: string
}

export interface ClassStats {
  classId: string
  studentCount: number
  averageScore: number | null
  topics: { name: string; averageScore: number }[]
}

type Page<Key extends string, Item> = Record<Key, Item[]> & { total: number }

async function fetchAll<Key extends string, Item>(path: string, key: Key, signal?: AbortSignal) {
  const items: Item[] = []
  while (true) {
    const { data } = await apiClient.get<Page<Key, Item>>(path, {
      params: { limit: 100, offset: items.length },
      signal,
    })
    const batch: Item[] = data[key]
    items.push(...batch)
    if (batch.length === 0 || items.length >= data.total) return items
  }
}

export function listClasses(signal?: AbortSignal) {
  return fetchAll<'classes', SchoolClass>('/classes', 'classes', signal)
}

export async function createSchoolClass(name: string, idempotencyKey: string) {
  const { data } = await apiClient.post<SchoolClass>('/classes', { name }, {
    headers: { 'Idempotency-Key': idempotencyKey },
  })
  return data
}

export function listClassStudents(classId: string, signal?: AbortSignal) {
  return fetchAll<'students', ClassStudent>(
    `/classes/${encodeURIComponent(classId)}/students`, 'students', signal,
  )
}

export async function removeClassStudent(classId: string, studentId: string) {
  await apiClient.delete(`/classes/${encodeURIComponent(classId)}/students/${encodeURIComponent(studentId)}`)
}

export async function getClassStats(classId: string, signal?: AbortSignal) {
  const { data } = await apiClient.get<ClassStats>(`/classes/${encodeURIComponent(classId)}/stats`, { signal })
  return data
}

export async function listUsers(limit: number, offset: number, role?: UserRole, signal?: AbortSignal) {
  const { data } = await apiClient.get<Page<'users', ManagedUser>>('/users', {
    params: { limit, offset, role },
    signal,
  })
  return data
}

export async function deactivateUser(userId: string) {
  const { data } = await apiClient.patch<ManagedUser>(`/users/${encodeURIComponent(userId)}/status`, {
    isActive: false,
  })
  return data
}

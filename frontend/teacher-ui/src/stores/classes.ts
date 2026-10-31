import { ref } from 'vue'
import { defineStore } from 'pinia'
import { classesApi } from '@/api/endpoints'
import { errorMessage } from '@/api/client'
import type { ClassRoom, ClassStudent, CreateClassRequest } from '@/api/types'

export const useClassesStore = defineStore('classes', () => {
  const items = ref<ClassRoom[]>([])
  const students = ref<ClassStudent[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function run<T>(fn: () => Promise<T>): Promise<T | undefined> {
    loading.value = true
    error.value = null
    try { return await fn() } catch (e) { error.value = errorMessage(e); return undefined } finally { loading.value = false }
  }

  const load = () => run(async () => { items.value = (await classesApi.list()).items })
  const loadStudents = (classId: string) => run(async () => { students.value = (await classesApi.students(classId)).items })

  async function create(body: CreateClassRequest): Promise<ClassRoom | undefined> {
    const created = await run(() => classesApi.create(body))
    if (created) items.value = [created, ...items.value]
    return created
  }

  async function remove(classId: string): Promise<boolean> {
    const ok = await run(async () => { await classesApi.remove(classId); return true })
    if (ok) items.value = items.value.filter((c) => c.id !== classId)
    return ok === true
  }

  async function removeStudent(classId: string, studentId: string): Promise<boolean> {
    const ok = await run(async () => { await classesApi.removeStudent(classId, studentId); return true })
    if (ok) students.value = students.value.filter((s) => s.id !== studentId)
    return ok === true
  }

  return { items, students, loading, error, load, loadStudents, create, remove, removeStudent }
})

import { ref } from 'vue'
import { defineStore } from 'pinia'
import { classesApi } from '@/api/endpoints'
import { errorMessage } from '@/api/client'
import type { ClassStats, Page, ProctoringEvent, ProctoringEventType } from '@/api/types'

export const useStatsStore = defineStore('stats', () => {
  const stats = ref<ClassStats | null>(null)
  const events = ref<Page<ProctoringEvent> | null>(null)
  const eventType = ref<ProctoringEventType | ''>('')
  const eventOffset = ref(0)
  const loading = ref(false)
  const eventsLoading = ref(false)
  const error = ref<string | null>(null)
  const EVENTS_LIMIT = 8

  async function load(classId: string): Promise<void> {
    loading.value = true
    error.value = null
    stats.value = null
    eventOffset.value = 0
    eventType.value = ''
    try {
      const [s] = await Promise.all([classesApi.stats(classId), loadEvents(classId)])
      stats.value = s
    } catch (e) {
      error.value = errorMessage(e)
    } finally {
      loading.value = false
    }
  }

  async function loadEvents(classId: string): Promise<void> {
    eventsLoading.value = true
    try {
      events.value = await classesApi.proctoringEvents(classId, {
        limit: EVENTS_LIMIT,
        offset: eventOffset.value,
        type: eventType.value || undefined,
      })
    } catch (e) {
      error.value = errorMessage(e)
    } finally {
      eventsLoading.value = false
    }
  }

  return { stats, events, eventType, eventOffset, loading, eventsLoading, error, EVENTS_LIMIT, load, loadEvents }
})

import { ref } from 'vue'
import { apiClient } from './client'
import { ApiError } from './types'

export interface AnswerItem {
  questionId: string
  value: string
  updatedAt: string
}

interface PendingBatch {
  idempotencyKey: string
  attemptId: string
  answers: AnswerItem[]
}

const QUEUE_STORAGE_KEY = 'niko_pending_answers_queue'

export const isOnline = ref(typeof navigator !== 'undefined' ? navigator.onLine : true)
export const syncStatus = ref<'idle' | 'syncing' | 'offline' | 'synced' | 'error'>('idle')

let isSyncing = false

function generateIdempotencyKey(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `niko-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`
}

function loadQueue(): PendingBatch[] {
  try {
    const raw = localStorage.getItem(QUEUE_STORAGE_KEY)
    return raw ? JSON.parse(raw) : []
  } catch {
    return []
  }
}

function saveQueue(queue: PendingBatch[]) {
  if (queue.length === 0) {
    localStorage.removeItem(QUEUE_STORAGE_KEY)
  } else {
    localStorage.setItem(QUEUE_STORAGE_KEY, JSON.stringify(queue))
  }
}

/**
 * Ставит массив ответов в очередь и сразу пытается отправить.
 * Если пакет для этой попытки уже ждёт отправки — обновляет ответы,
 * сохраняя тот же idempotencyKey до успешной доставки.
 */
export async function syncAnswersBatch(attemptId: string, answersMap: Record<string, string>) {
  const answers: AnswerItem[] = Object.entries(answersMap).map(([questionId, value]) => ({
    questionId,
    value,
    updatedAt: new Date().toISOString()
  }))

  const queue = loadQueue()
  const existingIndex = queue.findIndex((b) => b.attemptId === attemptId)

  if (existingIndex !== -1) {
    queue[existingIndex].answers = answers
  } else {
    queue.push({
      idempotencyKey: generateIdempotencyKey(),
      attemptId,
      answers
    })
  }

  saveQueue(queue)
  await flushAnswersQueue()
}

/**
 * Отправляет все накопленные пакеты из очереди на сервер
 */
export async function flushAnswersQueue() {
  if (isSyncing) return

  const queue = loadQueue()
  if (queue.length === 0) {
    syncStatus.value = 'idle'
    return
  }

  if (!navigator.onLine) {
    isOnline.value = false
    syncStatus.value = 'offline'
    return
  }

  isSyncing = true
  syncStatus.value = 'syncing'

  const remaining: PendingBatch[] = []

  for (const batch of queue) {
    try {
      await apiClient.post(
        `/attempts/${batch.attemptId}/answers/batch`,
        { answers: batch.answers },
        {
          headers: {
            'Idempotency-Key': batch.idempotencyKey
          }
        }
      )
      // Успешно отправлено — в remaining не добавляем
    } catch (err) {
      // Если обрыв сети (status === 0) или ошибка сервера (5xx) — оставляем в очереди с тем же ключом
      if (err instanceof ApiError && (err.status === 0 || err.status >= 500)) {
        remaining.push(batch)
      } else {
        // Ошибка клиента (4xx) — логируем, чтобы не зацикливать очередь
        console.error('Ошибка отправки ответов:', err)
      }
    }
  }

  saveQueue(remaining)
  isSyncing = false

  if (remaining.length === 0) {
    syncStatus.value = 'synced'
  } else {
    syncStatus.value = navigator.onLine ? 'error' : 'offline'
  }
}

/**
 * Подписка на события восстановления/потери связи браузера
 */
export function initAnswerSyncListeners() {
  window.addEventListener('online', () => {
    isOnline.value = true
    flushAnswersQueue()
  })

  window.addEventListener('offline', () => {
    isOnline.value = false
    syncStatus.value = 'offline'
  })

  // Пробуем доотправить, если что-то осталось с прошлой сессии
  if (navigator.onLine) {
    flushAnswersQueue()
  }
}
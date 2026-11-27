import { apiClient } from '../api/client'
import { ApiError } from '../api/types'
import type { ProctorEvent } from './proctoring'

interface ProctorEventBatchPayload {
  sessionId: string
  events: ProctorEvent[]
}

interface InFlightBatch {
  idempotencyKey: string
  events: ProctorEvent[]
}

interface PersistedQueueState {
  sessionId: string
  events: ProctorEvent[]
  inFlight: InFlightBatch | null
}

export interface EventSenderOptions {
  testId: string
  sessionId: string
  flushIntervalMs?: number
  onSessionConflict?: () => void
}

export interface EventSender {
  start: () => void
  stop: () => void
  enqueue: (event: ProctorEvent) => void
  flush: () => Promise<void>
  clearQueue: () => void
}

const QUEUE_KEY_PREFIX = 'niko:proctoring:queue:'
const MAX_BATCH_SIZE = 250
const MAX_QUEUE_SIZE = 2000
const DEFAULT_FLUSH_INTERVAL_MS = 12_000
const BASE_BACKOFF_MS = 2_000
const MAX_BACKOFF_MS = 30_000

function getStorageKey(sessionId: string): string {
  return `${QUEUE_KEY_PREFIX}${sessionId}`
}

function readQueueState(sessionId: string): PersistedQueueState {
  try {
    const raw = localStorage.getItem(getStorageKey(sessionId))
    if (!raw) {
      return { sessionId, events: [], inFlight: null }
    }
    const parsed = JSON.parse(raw) as Partial<PersistedQueueState>
    if (parsed.sessionId !== sessionId || !Array.isArray(parsed.events)) {
      return { sessionId, events: [], inFlight: null }
    }
    const inFlight =
      parsed.inFlight &&
      typeof parsed.inFlight.idempotencyKey === 'string' &&
      Array.isArray(parsed.inFlight.events) &&
      parsed.inFlight.events.length > 0
        ? parsed.inFlight
        : null

    return {
      sessionId,
      events: parsed.events,
      inFlight
    }
  } catch {
    return { sessionId, events: [], inFlight: null }
  }
}

function writeQueueState(state: PersistedQueueState): void {
  try {
    if (state.events.length === 0 && state.inFlight === null) {
      localStorage.removeItem(getStorageKey(state.sessionId))
      return
    }
    localStorage.setItem(getStorageKey(state.sessionId), JSON.stringify(state))
  } catch {
    // Игнорируем переполнение квоты storage, сохраняя очередь в памяти
  }
}

function extractErrorDetails(err: unknown): { status: number; retryAfterMs: number } {
  if (err instanceof ApiError) {
    return {
      status: err.status,
      retryAfterMs: 5_000
    }
  }
  return { status: 0, retryAfterMs: 5_000 }
}

export function createEventSender(options: EventSenderOptions): EventSender {
  const {
    testId,
    sessionId,
    flushIntervalMs = DEFAULT_FLUSH_INTERVAL_MS,
    onSessionConflict
  } = options

  let state: PersistedQueueState = readQueueState(sessionId)
  let running = false
  let sending = false
  let intervalId: number | null = null
  let retryTimerId: number | null = null
  let nextAllowedSendAt = 0
  let consecutiveFailures = 0

  const clearRetryTimer = (): void => {
    if (retryTimerId !== null) {
      window.clearTimeout(retryTimerId)
      retryTimerId = null
    }
  }

  const scheduleRetry = (delayMs: number): void => {
    clearRetryTimer()
    nextAllowedSendAt = Date.now() + delayMs
    if (!running) return
    retryTimerId = window.setTimeout(() => {
      retryTimerId = null
      void flush()
    }, delayMs)
  }

  const clearQueue = (): void => {
    state = { sessionId, events: [], inFlight: null }
    writeQueueState(state)
    clearRetryTimer()
  }

  const enqueue = (event: ProctorEvent): void => {
    if (state.events.length >= MAX_QUEUE_SIZE) {
      state.events.shift()
    }
    state.events.push(event)
    writeQueueState(state)

    if (running && state.events.length >= MAX_BATCH_SIZE) {
      void flush()
    }
  }

  const flush = async (): Promise<void> => {
    if (sending) return
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      return
    }
    if (Date.now() < nextAllowedSendAt) {
      return
    }

    if (state.inFlight === null) {
      if (state.events.length === 0) return
      const batchEvents = state.events.splice(0, MAX_BATCH_SIZE)
      state.inFlight = {
        idempotencyKey: crypto.randomUUID(),
        events: batchEvents
      }
      writeQueueState(state)
    }

    const batchToSend = state.inFlight
    const payload: ProctorEventBatchPayload = {
      sessionId,
      events: batchToSend.events.map((ev) => ({
        id: ev.id,
        type: ev.type,
        occurredAt: ev.occurredAt
      }))
    }

    sending = true
    try {
      await apiClient.post(
        `/tests/${encodeURIComponent(testId)}/events`,
        payload,
        {
          headers: {
            'Idempotency-Key': batchToSend.idempotencyKey,
            'X-Request-Id': crypto.randomUUID()
          }
        }
      )

      state.inFlight = null
      consecutiveFailures = 0
      nextAllowedSendAt = 0
      writeQueueState(state)

      if (state.events.length > 0 && running) {
        sending = false
        await flush()
        return
      }
    } catch (error: unknown) {
      const { status, retryAfterMs } = extractErrorDetails(error)

      if (status === 409) {
        clearQueue()
        onSessionConflict?.()
      } else if (status === 429) {
        scheduleRetry(retryAfterMs)
      } else if (status >= 400 && status < 500) {
        state.inFlight = null
        consecutiveFailures = 0
        writeQueueState(state)
      } else {
        consecutiveFailures += 1
        const backoffMs = Math.min(
          BASE_BACKOFF_MS * Math.pow(2, consecutiveFailures - 1),
          MAX_BACKOFF_MS
        )
        scheduleRetry(backoffMs)
      }
    } finally {
      sending = false
    }
  }

  const handleOnline = (): void => {
    nextAllowedSendAt = 0
    clearRetryTimer()
    void flush()
  }

  const start = (): void => {
    if (running) return
    running = true
    window.addEventListener('online', handleOnline)
    intervalId = window.setInterval(() => {
      void flush()
    }, flushIntervalMs)

    if (state.inFlight !== null || state.events.length > 0) {
      void flush()
    }
  }

  const stop = (): void => {
    if (!running) return
    running = false
    window.removeEventListener('online', handleOnline)
    if (intervalId !== null) {
      window.clearInterval(intervalId)
      intervalId = null
    }
    clearRetryTimer()
  }

  return {
    start,
    stop,
    enqueue,
    flush,
    clearQueue
  }
}
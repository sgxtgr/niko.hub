import { onMounted, onUnmounted, watch, type Ref } from 'vue'
import { useTestStore } from '../stores/testStore'
import { createProctoringController } from './proctoring'
import { createEventSender } from './eventSender'
import { createAnswerCache } from './answerCache'

export interface ProctoringSessionContext {
  userId: string
  testId: string
  sessionId: string
}

export interface UseProctoringOptions {
  isFinished: Ref<boolean>
  context?: ProctoringSessionContext
}

export interface UseProctoringReturn {
  restoreCachedAnswers: () => Record<string, string> | null
  clearCachedAnswers: () => void
  flushTelemetryNow: () => Promise<void>
}

const HEARTBEAT_INTERVAL_MS = 10_000

/**
 * TODO(NIKO-session): Заменить заглушку на получение реальных userId из authStore
 * и testId/sessionId из ответа POST /api/v1/tests/{test_id}/sessions
 * (схема TestSession { id, testId, mode, status, deadlineAt }).
 */
export function resolveProctoringContext(): ProctoringSessionContext {
  return {
    userId: '00000000-0000-4000-8000-000000000001',
    testId: '00000000-0000-4000-8000-000000000010',
    sessionId: '00000000-0000-4000-8000-000000000100'
  }
}

export function useProctoring(options: UseProctoringOptions): UseProctoringReturn {
  const store = useTestStore()
  const ctx = options.context ?? resolveProctoringContext()

  let heartbeatTimerId: number | null = null
  let simulationActive = false

  const sender = createEventSender({
    testId: ctx.testId,
    sessionId: ctx.sessionId,
    onSessionConflict: () => {
      stopSimulationProctoring(false)
    }
  })

  const controller = createProctoringController((event) => {
    sender.enqueue(event)
  })

  const answerCache = createAnswerCache(ctx.userId, ctx.sessionId)

  const emitHeartbeat = (): void => {
    if (!simulationActive) return
    sender.enqueue({
      id: crypto.randomUUID(),
      type: 'heartbeat',
      occurredAt: new Date().toISOString()
    })
  }

  const startHeartbeat = (): void => {
    stopHeartbeat()
    emitHeartbeat()
    heartbeatTimerId = window.setInterval(emitHeartbeat, HEARTBEAT_INTERVAL_MS)
  }

  const stopHeartbeat = (): void => {
    if (heartbeatTimerId !== null) {
      window.clearInterval(heartbeatTimerId)
      heartbeatTimerId = null
    }
  }

  const startSimulationProctoring = (): void => {
    if (simulationActive) return
    simulationActive = true
    controller.start()
    sender.start()
    startHeartbeat()
  }

  const stopSimulationProctoring = (flushRemaining: boolean): void => {
    if (!simulationActive) return
    simulationActive = false
    stopHeartbeat()
    controller.stop()
    if (flushRemaining) {
      void sender.flush()
    }
    sender.stop()
  }

  const handlePageHide = (): void => {
    answerCache.flushNow()
    if (simulationActive) {
      void sender.flush()
    }
  }

  watch(
    () => [store.mode, options.isFinished.value] as const,
    ([mode, finished]) => {
      if (mode === 'simulation' && !finished) {
        startSimulationProctoring()
      } else {
        stopSimulationProctoring(true)
      }
    },
    { immediate: true }
  )

  onMounted(() => {
    answerCache.start(() => store.answers)
    window.addEventListener('pagehide', handlePageHide)
  })

  onUnmounted(() => {
    window.removeEventListener('pagehide', handlePageHide)
    answerCache.stop()
    stopSimulationProctoring(true)
  })

  return {
    restoreCachedAnswers: () => answerCache.restore(),
    clearCachedAnswers: () => answerCache.clear(),
    flushTelemetryNow: () => sender.flush()
  }
}
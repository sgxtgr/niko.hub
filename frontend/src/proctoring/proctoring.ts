export type ProctorEventType =
  | 'visibility_hidden'
  | 'blur'
  | 'clipboard_blocked'
  | 'heartbeat'

export interface ProctorEvent {
  id: string
  type: ProctorEventType
  occurredAt: string
}

export type ProctorEventCallback = (event: ProctorEvent) => void

export interface ProctoringController {
  start: () => void
  stop: () => void
  isRunning: () => boolean
}

const VISIBILITY_TO_BLUR_DEDUP_MS = 500
const BLUR_DEBOUNCE_MS = 300
const CLIPBOARD_DEBOUNCE_MS = 150

function createEvent(type: ProctorEventType): ProctorEvent {
  return {
    id: crypto.randomUUID(),
    type,
    occurredAt: new Date().toISOString()
  }
}

export function createProctoringController(
  onEvent: ProctorEventCallback
): ProctoringController {
  let active = false
  let lastVisibilityHiddenTs = 0
  let lastBlurTs = 0
  let lastClipboardTs = 0

  const emit = (type: ProctorEventType): void => {
    if (!active) return
    onEvent(createEvent(type))
  }

  const handleVisibilityChange = (): void => {
    if (!active) return
    if (document.visibilityState === 'hidden') {
      lastVisibilityHiddenTs = performance.now()
      emit('visibility_hidden')
    }
  }

  const handleWindowBlur = (): void => {
    if (!active) return
    const now = performance.now()

    if (
      document.visibilityState === 'hidden' ||
      now - lastVisibilityHiddenTs < VISIBILITY_TO_BLUR_DEDUP_MS
    ) {
      return
    }

    if (now - lastBlurTs < BLUR_DEBOUNCE_MS) {
      return
    }

    lastBlurTs = now
    emit('blur')
  }

  const handleClipboardOrContext = (event: Event): void => {
    if (!active) return
    event.preventDefault()

    const now = performance.now()
    if (now - lastClipboardTs < CLIPBOARD_DEBOUNCE_MS) {
      return
    }

    lastClipboardTs = now
    emit('clipboard_blocked')
  }

  const start = (): void => {
    if (active) return
    active = true
    lastVisibilityHiddenTs = 0
    lastBlurTs = 0
    lastClipboardTs = 0

    document.addEventListener('visibilitychange', handleVisibilityChange)
    window.addEventListener('blur', handleWindowBlur)
    document.addEventListener('copy', handleClipboardOrContext, { capture: true })
    document.addEventListener('cut', handleClipboardOrContext, { capture: true })
    document.addEventListener('paste', handleClipboardOrContext, { capture: true })
    document.addEventListener('contextmenu', handleClipboardOrContext, { capture: true })
  }

  const stop = (): void => {
    if (!active) return
    active = false

    document.removeEventListener('visibilitychange', handleVisibilityChange)
    window.removeEventListener('blur', handleWindowBlur)
    document.removeEventListener('copy', handleClipboardOrContext, { capture: true })
    document.removeEventListener('cut', handleClipboardOrContext, { capture: true })
    document.removeEventListener('paste', handleClipboardOrContext, { capture: true })
    document.removeEventListener('contextmenu', handleClipboardOrContext, { capture: true })
  }

  return {
    start,
    stop,
    isRunning: () => active
  }
}
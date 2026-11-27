export interface CachedAnswersPayload {
  version: number
  savedAt: string
  answers: Record<string, string>
  checksum: string
}

export interface AnswerCacheController {
  start: (getAnswers: () => Record<string, string>) => void
  stop: () => void
  flushNow: () => void
  restore: () => Record<string, string> | null
  clear: () => void
}

const CACHE_PREFIX = 'niko:answers:'
const LEGACY_CACHE_KEY = 'niko_answers_v2'
const CACHE_SCHEMA_VERSION = 1
const SAVE_INTERVAL_MS = 5_000

function buildCacheKey(userId: string, sessionId: string): string {
  return `${CACHE_PREFIX}${userId}:${sessionId}`
}

function sanitizeAndCanonicalize(rawAnswers: Record<string, string>): {
  cleanAnswers: Record<string, string>
  canonicalJson: string
} {
  const sortedKeys = Object.keys(rawAnswers).sort()
  const cleanAnswers: Record<string, string> = {}

  for (const key of sortedKeys) {
    const val = rawAnswers[key]
    if (typeof val === 'string') {
      cleanAnswers[key] = val
    }
  }

  return {
    cleanAnswers,
    canonicalJson: JSON.stringify(cleanAnswers)
  }
}

function computeChecksum(
  version: number,
  userId: string,
  sessionId: string,
  canonicalJson: string
): string {
  const input = `v${version}:${userId}:${sessionId}:${canonicalJson}`
  let h1 = 0x811c9dc5
  let h2 = 0x050c5d1f

  for (let i = 0; i < input.length; i++) {
    const code = input.charCodeAt(i)
    h1 ^= code
    h1 = Math.imul(h1, 0x01000193)
    h2 ^= code
    h2 = Math.imul(h2, 0x01000193)
  }

  return `${(h1 >>> 0).toString(16).padStart(8, '0')}${(h2 >>> 0).toString(16).padStart(8, '0')}`
}

export function clearAnswerCache(userId: string, sessionId: string): void {
  try {
    localStorage.removeItem(buildCacheKey(userId, sessionId))
    localStorage.removeItem(LEGACY_CACHE_KEY)
  } catch {
    // ignore
  }
}

export function clearAllAnswerCaches(): void {
  try {
    const keysToRemove: string[] = [LEGACY_CACHE_KEY]
    for (let i = 0; i < localStorage.length; i++) {
      const key = localStorage.key(i)
      if (key && key.startsWith(CACHE_PREFIX)) {
        keysToRemove.push(key)
      }
    }
    for (const key of keysToRemove) {
      localStorage.removeItem(key)
    }
  } catch {
    // ignore
  }
}

export function createAnswerCache(
  userId: string,
  sessionId: string
): AnswerCacheController {
  const storageKey = buildCacheKey(userId, sessionId)
  let timerId: number | null = null
  let getter: (() => Record<string, string>) | null = null
  let lastSavedChecksum: string | null = null

  const saveIfChanged = (): void => {
    if (!getter) return

    const { cleanAnswers, canonicalJson } = sanitizeAndCanonicalize(getter())
    const checksum = computeChecksum(
      CACHE_SCHEMA_VERSION,
      userId,
      sessionId,
      canonicalJson
    )

    if (checksum === lastSavedChecksum) {
      return
    }

    const payload: CachedAnswersPayload = {
      version: CACHE_SCHEMA_VERSION,
      savedAt: new Date().toISOString(),
      answers: cleanAnswers,
      checksum
    }

    try {
      localStorage.setItem(storageKey, JSON.stringify(payload))
      localStorage.removeItem(LEGACY_CACHE_KEY)
      lastSavedChecksum = checksum
    } catch {
      // Игнорируем ошибку квоты storage
    }
  }

  const restore = (): Record<string, string> | null => {
    try {
      const raw = localStorage.getItem(storageKey)
      if (!raw) return null

      const parsed = JSON.parse(raw) as Partial<CachedAnswersPayload>
      if (
        parsed.version !== CACHE_SCHEMA_VERSION ||
        typeof parsed.checksum !== 'string' ||
        typeof parsed.answers !== 'object' ||
        parsed.answers === null
      ) {
        localStorage.removeItem(storageKey)
        return null
      }

      const { cleanAnswers, canonicalJson } = sanitizeAndCanonicalize(
        parsed.answers as Record<string, string>
      )
      const expectedChecksum = computeChecksum(
        CACHE_SCHEMA_VERSION,
        userId,
        sessionId,
        canonicalJson
      )

      if (expectedChecksum !== parsed.checksum) {
        localStorage.removeItem(storageKey)
        return null
      }

      lastSavedChecksum = expectedChecksum
      return cleanAnswers
    } catch {
      localStorage.removeItem(storageKey)
      return null
    }
  }

  const start = (getAnswers: () => Record<string, string>): void => {
    stop()
    getter = getAnswers
    timerId = window.setInterval(saveIfChanged, SAVE_INTERVAL_MS)
  }

  const stop = (): void => {
    if (timerId !== null) {
      window.clearInterval(timerId)
      timerId = null
    }
  }

  const clear = (): void => {
    lastSavedChecksum = null
    clearAnswerCache(userId, sessionId)
  }

  return {
    start,
    stop,
    flushNow: saveIfChanged,
    restore,
    clear
  }
}
import { configureClient } from '@/api/client'
import { createMockFetch } from '@/api/mock/transport'
import { createMockDb } from '@/api/mock/data'

export function useMockBackend(token: string | null = 'mock-token-teacher') {
  const db = createMockDb()
  let unauthorized = 0
  configureClient({
    baseUrl: '/api/v1',
    getToken: () => token,
    onUnauthorized: () => { unauthorized++ },
    fetchImpl: createMockFetch({ latencyMs: 0, db }),
  })
  return { db, unauthorizedCount: () => unauthorized }
}

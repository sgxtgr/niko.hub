import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, configureClient, errorMessage, request } from '@/api/client'

function capture(res: Response | (() => Response)) {
  const calls: { url: string; init: RequestInit }[] = []
  configureClient({
    baseUrl: '/api/v1', getToken: () => 'tok', onUnauthorized: () => {},
    fetchImpl: async (url, init) => { calls.push({ url, init: init ?? {} }); return typeof res === 'function' ? res() : res },
  })
  return calls
}
async function fail(p: Promise<unknown>): Promise<ApiError> {
  try { await p } catch (e) { return e as ApiError }
  throw new Error('ожидалась ошибка')
}
const hdr = (c: { init: RequestInit }, name: string) => new Headers(c.init.headers).get(name)

describe('HTTP-клиент (конвенции ТЗ 7.1)', () => {
  beforeEach(() => configureClient({ fetchImpl: null }))

  it('GET: Bearer и X-Request-Id есть, Idempotency-Key нет', async () => {
    const calls = capture(new Response('{}', { status: 200 }))
    await request('GET', '/classes', { query: { limit: 5, offset: 10, skip: undefined } })
    expect(calls[0]!.url).toBe('/api/v1/classes?limit=5&offset=10')
    expect(hdr(calls[0]!, 'Authorization')).toBe('Bearer tok')
    expect(hdr(calls[0]!, 'X-Request-Id')).toBeTruthy()
    expect(hdr(calls[0]!, 'Idempotency-Key')).toBeNull()
    expect(calls[0]!.init.credentials).toBe('include')
  })

  it('POST: каждому вызову — свой Idempotency-Key (UUID)', async () => {
    const calls = capture(() => new Response('{}', { status: 200 }))
    await request('POST', '/classes', { body: { name: 'a' } })
    await request('POST', '/classes', { body: { name: 'a' } })
    const k1 = hdr(calls[0]!, 'Idempotency-Key')
    const k2 = hdr(calls[1]!, 'Idempotency-Key')
    expect(k1).toMatch(/^[0-9a-f-]{36}$/)
    expect(k1).not.toBe(k2)
    expect(hdr(calls[0]!, 'Content-Type')).toBe('application/json')
  })

  it('RFC 9457: ошибка превращается в ApiError с code и errors', async () => {
    capture(new Response(JSON.stringify({ type: 't', title: 'x', status: 400, detail: 'd', code: 'VALIDATION_ERROR', errors: [{ field: 'name', message: 'Пусто' }] }), { status: 400, headers: { 'Content-Type': 'application/problem+json' } }))
    const err = await fail(request('POST', '/classes', { body: {} }))
    expect(err).toBeInstanceOf(ApiError)
    expect(err.code).toBe('VALIDATION_ERROR')
    expect(err.status).toBe(400)
    expect(errorMessage(err)).toBe('Пусто')
  })

  it('429: читает Retry-After', async () => {
    capture(new Response(JSON.stringify({ title: 'many', status: 429, code: 'TOO_MANY_REQUESTS' }), { status: 429, headers: { 'Retry-After': '17' } }))
    const err = await fail(request('GET', '/x'))
    expect(err.retryAfter).toBe(17)
    expect(errorMessage(err)).toContain('17')
  })

  it('401 вызывает onUnauthorized, кроме skipAuthRedirect (логин)', async () => {
    const onUnauthorized = vi.fn()
    configureClient({ onUnauthorized, getToken: () => null, fetchImpl: async () => new Response(JSON.stringify({ status: 401, code: 'UNAUTHORIZED_ACCESS' }), { status: 401 }) })
    await request('GET', '/classes').catch(() => {})
    await request('POST', '/auth/login', { body: {}, skipAuthRedirect: true }).catch(() => {})
    expect(onUnauthorized).toHaveBeenCalledTimes(1)
  })

  it('сетевой сбой → NETWORK_ERROR', async () => {
    configureClient({ fetchImpl: async () => { throw new TypeError('fail') } })
    const err = await fail(request('GET', '/x'))
    expect(err.code).toBe('NETWORK_ERROR')
  })

  it('204 → undefined', async () => {
    capture(new Response(null, { status: 204 }))
    expect(await request('DELETE', '/classes/1')).toBeUndefined()
  })
})

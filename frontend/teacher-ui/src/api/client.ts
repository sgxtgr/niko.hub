import type { Problem } from './types'

/**
 * HTTP-клиент по конвенциям ТЗ v1.2, таблица 7.1:
 *  - Bearer JWT (access), refresh — HttpOnly-cookie (credentials: 'include');
 *  - Idempotency-Key (UUID) на каждый мутирующий POST;
 *  - X-Request-Id для сквозной трассировки;
 *  - ошибки application/problem+json (RFC 9457) → ApiError с полем code.
 */
export class ApiError extends Error {
  readonly problem: Problem
  readonly requestId: string | undefined
  /** Секунды из заголовка Retry-After (429) */
  readonly retryAfter: number | undefined

  constructor(problem: Problem, requestId?: string, retryAfter?: number) {
    super(problem.detail || problem.title)
    this.name = 'ApiError'
    this.problem = problem
    this.requestId = requestId
    this.retryAfter = retryAfter
  }
  get status(): number { return this.problem.status }
  get code(): string { return this.problem.code }
}

type FetchLike = (input: string, init?: RequestInit) => Promise<Response>

interface ClientConfig {
  baseUrl: string
  getToken: () => string | null
  onUnauthorized: () => void
  fetchImpl: FetchLike | null
}

const config: ClientConfig = {
  baseUrl: import.meta.env.VITE_API_BASE_URL ?? '/api/v1',
  getToken: () => null,
  onUnauthorized: () => {},
  fetchImpl: null,
}

export function configureClient(patch: Partial<ClientConfig>): void {
  Object.assign(config, patch)
}

export type Query = Record<string, string | number | boolean | undefined | null>

export interface RequestOptions {
  query?: Query
  body?: unknown
  /** Не вызывать onUnauthorized при 401 (для /auth/login) */
  skipAuthRedirect?: boolean
}

const newId = (): string =>
  typeof crypto !== 'undefined' && 'randomUUID' in crypto
    ? crypto.randomUUID()
    : `${Date.now().toString(16)}-${Math.random().toString(16).slice(2)}`

export function buildUrl(baseUrl: string, path: string, query?: Query): string {
  const params = new URLSearchParams()
  for (const [k, v] of Object.entries(query ?? {})) {
    if (v !== undefined && v !== null && v !== '') params.set(k, String(v))
  }
  const qs = params.toString()
  return `${baseUrl}${path}${qs ? `?${qs}` : ''}`
}

async function parseProblem(res: Response): Promise<Problem> {
  try {
    const data = (await res.json()) as Partial<Problem>
    return {
      type: data.type ?? 'about:blank',
      title: data.title ?? res.statusText,
      status: data.status ?? res.status,
      detail: data.detail ?? '',
      code: data.code ?? 'INTERNAL_SERVER_ERROR',
      errors: data.errors,
    }
  } catch {
    return {
      type: 'about:blank',
      title: res.statusText || 'Ошибка',
      status: res.status,
      detail: '',
      code: res.status >= 500 ? 'INTERNAL_SERVER_ERROR' : 'VALIDATION_ERROR',
    }
  }
}

export async function request<T>(method: string, path: string, opts: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = {
    Accept: 'application/json',
    'X-Request-Id': newId(),
  }
  const token = config.getToken()
  if (token) headers.Authorization = `Bearer ${token}`
  if (opts.body !== undefined) headers['Content-Type'] = 'application/json'
  // Повторная отправка той же операции обязана нести тот же ключ — поэтому ключ создаётся на вызов.
  if (method === 'POST') headers['Idempotency-Key'] = newId()

  const doFetch: FetchLike = config.fetchImpl ?? ((i, init) => fetch(i, init))
  let res: Response
  try {
    res = await doFetch(buildUrl(config.baseUrl, path, opts.query), {
      method,
      headers,
      credentials: 'include',
      body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
    })
  } catch {
    throw new ApiError({
      type: 'about:blank',
      title: 'Нет связи с сервером',
      status: 0,
      detail: 'Проверьте подключение к сети и повторите попытку.',
      code: 'NETWORK_ERROR',
    })
  }

  const requestId = res.headers.get('X-Request-Id') ?? headers['X-Request-Id']
  if (!res.ok) {
    if (res.status === 401 && !opts.skipAuthRedirect) config.onUnauthorized()
    const retry = Number(res.headers.get('Retry-After'))
    throw new ApiError(await parseProblem(res), requestId, Number.isFinite(retry) && retry > 0 ? retry : undefined)
  }
  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}

export const api = {
  get: <T>(path: string, query?: Query) => request<T>('GET', path, { query }),
  post: <T>(path: string, body?: unknown, opts?: Omit<RequestOptions, 'body'>) =>
    request<T>('POST', path, { ...opts, body }),
  patch: <T>(path: string, body?: unknown) => request<T>('PATCH', path, { body }),
  delete: <T = void>(path: string) => request<T>('DELETE', path),
}

/** Человекочитаемое сообщение по коду ошибки — без привязки к тексту сервера (ТЗ 7.4). */
export function errorMessage(err: unknown): string {
  if (!(err instanceof ApiError)) return 'Что-то пошло не так. Повторите попытку.'
  switch (err.code) {
    case 'NETWORK_ERROR': return 'Нет связи с сервером. Проверьте подключение к сети.'
    case 'UNAUTHORIZED_ACCESS': return 'Сессия истекла. Войдите заново.'
    case 'INSUFFICIENT_PERMISSIONS': return 'Недостаточно прав для этого действия.'
    case 'RESOURCE_NOT_FOUND': return 'Объект не найден — возможно, он уже удалён.'
    case 'VALIDATION_ERROR': return err.problem.errors?.map((e) => e.message).join('; ') || 'Проверьте введённые данные.'
    case 'BUSINESS_LOGIC_VIOLATION': return err.problem.detail || 'Операция нарушает правила проверки.'
    case 'STATE_CONFLICT': return 'Состояние изменилось. Обновите страницу и повторите.'
    case 'TOO_MANY_REQUESTS': return `Слишком много запросов. Повторите через ${err.retryAfter ?? 30} с.`
    default: return 'Ошибка сервера. Попробуйте позже.'
  }
}

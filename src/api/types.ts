/**
 * Стандартный формат ошибки RFC 9457 (application/problem+json)
 */
export interface ProblemDetails {
  type?: string
  title: string
  status: number
  detail?: string
  instance?: string
  /** Дополнительное поле для ошибок валидации (часто возвращается бэкендом) */
  errors?: Record<string, string[]>
}

/**
 * Единый класс ошибки для всего фронтенда
 */
export class ApiError extends Error {
  public readonly status: number
  public readonly type: string
  public readonly title: string
  public readonly detail?: string
  public readonly instance?: string
  public readonly errors?: Record<string, string[]>

  constructor(problem: ProblemDetails) {
    super(problem.detail || problem.title)
    this.name = 'ApiError'
    this.status = problem.status
    this.type = problem.type || 'about:blank'
    this.title = problem.title
    this.detail = problem.detail
    this.instance = problem.instance
    this.errors = problem.errors
  }
}
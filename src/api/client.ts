import axios, { AxiosError, type InternalAxiosRequestConfig } from 'axios'
import { ApiError, type ProblemDetails } from './types'

export const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8000/api/v1',
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
    Accept: 'application/json, application/problem+json'
  }
})

// 1. Request Interceptor — автоматически подставляем JWT-токен, если он есть
apiClient.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  const token = localStorage.getItem('niko_access_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 2. Response Interceptor — приводим все ошибки к формату RFC 9457 (ApiError)
apiClient.interceptors.response.use(
  (response) => response,
  (error: AxiosError<Partial<ProblemDetails>>) => {
    // Нет ответа от сервера (нет интернета, CORS или бэкенд выключен)
    if (!error.response) {
      return Promise.reject(
        new ApiError({
          type: 'about:blank',
          title: 'Ошибка сети',
          status: 0,
          detail: 'Не удалось связаться с сервером. Проверьте подключение к интернету.'
        })
      )
    }

    const { status, data } = error.response

    // Если токен протух (401) — чистим хранилище
    if (status === 401) {
      localStorage.removeItem('niko_access_token')
    }

    // Парсим RFC 9457 (или собираем фоллбэк, если сервер ответил не по стандарту)
    const problem: ProblemDetails = {
      type: data?.type || 'about:blank',
      title: data?.title || getDefaultTitle(status),
      status: data?.status || status,
      detail: data?.detail || error.message,
      instance: data?.instance,
      errors: data?.errors
    }

    return Promise.reject(new ApiError(problem))
  }
)

function getDefaultTitle(status: number): string {
  switch (status) {
    case 400:
      return 'Некорректный запрос'
    case 401:
      return 'Требуется авторизация'
    case 403:
      return 'Доступ запрещён'
    case 404:
      return 'Ресурс не найден'
    case 422:
      return 'Ошибка валидации данных'
    case 500:
      return 'Внутренняя ошибка сервера'
    default:
      return `Ошибка HTTP ${status}`
  }
}
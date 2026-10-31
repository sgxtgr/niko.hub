const dtf = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'short', timeStyle: 'short' })
const df = new Intl.DateTimeFormat('ru-RU', { day: '2-digit', month: '2-digit' })

export const formatDateTime = (iso: string | null): string => (iso ? dtf.format(new Date(iso)) : '—')
export const formatShortDate = (iso: string): string => df.format(new Date(iso))
export const formatScore = (v: number | null, digits = 1): string =>
  v === null ? '—' : v.toLocaleString('ru-RU', { maximumFractionDigits: digits })
export const formatPercent = (v: number): string => `${Math.round(v * 100)}%`

export const ROLE_LABEL = { student: 'Ученик', teacher: 'Учитель', admin: 'Администратор' } as const
export const LITERACY_LABEL = {
  math: 'Математическая',
  science: 'Естественно-научная',
  finance: 'Финансовая',
} as const
export const EVENT_LABEL = {
  tab_switch: 'Переключение вкладки',
  focus_lost: 'Потеря фокуса окна',
  copy: 'Копирование',
  paste: 'Вставка',
  fullscreen_exit: 'Выход из полноэкранного режима',
} as const

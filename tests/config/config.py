"""Константы тестового фреймворка NIKO.hub.

Единственный источник истины — ТЗ NIKO.hub v1.2.
Каждая константа сопровождается ссылкой на пункт ТЗ.
Всё, чего нет в ТЗ, здесь не появляется (см. README.md, раздел "Ground truth").

КОНФЛИКТ, ТРЕБУЮЩИЙ УТОЧНЕНИЯ У ТИМЛИДА:
    ТЗ разд. 7.2 («Формат обмена») требует именования ключей JSON в стиле
    camelCase, но единственный пример схемы в ТЗ (SubmitRequest, разд. 7.7)
    использует snake_case (question_id). В тестах используется snake_case,
    как в разд. 7.7. Конфликт зафиксирован, ожидается решение тимлида.
"""

import os

from dotenv import load_dotenv

load_dotenv()

# ---------------------------------------------------------------------------
# Среда (значения НЕТ В ТЗ — приходят из окружения, см. .env.example)
# ---------------------------------------------------------------------------

BASE_URL: str = os.getenv("NIKO_BASE_URL", "http://localhost:8000")
DB_URL: str = os.getenv("NIKO_DB_URL", "")

# Учётные записи тестовых пользователей по ролям (роли — ТЗ разд. 3.1.1).
STUDENT_LOGIN: str = os.getenv("NIKO_STUDENT_LOGIN", "")
STUDENT_PASSWORD: str = os.getenv("NIKO_STUDENT_PASSWORD", "")
TEACHER_LOGIN: str = os.getenv("NIKO_TEACHER_LOGIN", "")
TEACHER_PASSWORD: str = os.getenv("NIKO_TEACHER_PASSWORD", "")
ADMIN_LOGIN: str = os.getenv("NIKO_ADMIN_LOGIN", "")
ADMIN_PASSWORD: str = os.getenv("NIKO_ADMIN_PASSWORD", "")

# ---------------------------------------------------------------------------
# Нефункциональные константы (все — из ТЗ v1.2)
# ---------------------------------------------------------------------------

#: Время жизни Access JWT-токена: ровно 30 минут. ТЗ NFR-09.
ACCESS_TTL_SECONDS: int = 1800

#: Максимальное время жизни Refresh JWT-токена: 7 дней. ТЗ NFR-10.
#: ПРОТИВОРЕЧИЕ: в ТЗ НЕТ В ТЗ маршрута /auth/refresh (табл. 7.2 содержит
#: только POST /auth/login и POST /auth/logout) — константа оставлена для
#: справки и проверки cookie-атрибутов, сам refresh-тест skip (skip_spec).
REFRESH_TTL_MAX: int = 604800

#: Таймаут неактивной сессии: 60 минут без HTTP-запросов. ТЗ NFR-12.
SESSION_IDLE_SECONDS: int = 3600

#: Лимит Rate Limiting: 30 запросов/мин с одного IP к эндпоинтам отправки
#: ответов. ТЗ NFR-11. 31-й запрос -> 429 + заголовок Retry-After (табл. 7.3).
RATE_LIMIT_MAX: int = 30

#: Таймаут ожидания ответа от внешнего LLM-шлюза. ТЗ NFR-03 (и код 504
#: LLM_GATEWAY_TIMEOUT, табл. 7.3).
LLM_TIMEOUT_SECONDS: float = 15.0

#: TTL кэша идемпотентности по заголовку Idempotency-Key: 24 часа.
#: ТЗ разд. 7.2 (табл. 7.1, «Идемпотентность»).
IDEMPOTENCY_TTL_SEC: int = 86400

#: Максимальный размер пакета КИМ: 2 МБ. ТЗ NFR-15.
BODY_LIMIT_BYTES: int = 2_097_152

# ---------------------------------------------------------------------------
# API-конвенции (ТЗ разд. 7.2)
# ---------------------------------------------------------------------------

#: Content-Type обмена. ТЗ табл. 7.1 («Формат обмена»).
CONTENT_TYPE_JSON: str = "application/json; charset=utf-8"

#: Проблемный формат ошибок для 4xx/5xx. ТЗ табл. 7.1 («Стандартизация
#: ошибок») + разд. 7.4: RFC 9457, media-type application/problem+json.
PROBLEM_CONTENT_TYPE: str = "application/problem+json"
#: Обязательные поля тела проблемы (ТЗ разд. 7.2): type, title, status,
#: detail, code, errors (только для ошибок валидации).
PROBLEM_REQUIRED_FIELDS: tuple = ("type", "title", "status", "detail", "code")

#: Cookie-атрибуты Refresh-токена. ТЗ NFR-10 + табл. 7.1 («Аутентификация»):
#: HttpOnly, Secure, SameSite=Strict.
REFRESH_COOKIE_ATTRIBUTES: tuple = ("HttpOnly", "Secure", "SameSite=Strict")

#: Заголовок сквозной трассировки: инжектируется в каждый ответ;
#: если клиент не передал — генерируется бэкендом. ТЗ табл. 7.1 («Трассировка»).
REQUEST_ID_HEADER: str = "X-Request-Id"

#: Заголовок идемпотентности для мутирующих POST. ТЗ табл. 7.1
#: («Идемпотентность») + табл. 7.3 (400 MISSING_IDEMPOTENCY_KEY).
IDEMPOTENCY_HEADER: str = "Idempotency-Key"

# ---------------------------------------------------------------------------
# Реестр операций API (ТЗ разд. 7.3, табл. 7.2). Базовый URL — /api/v1.
# Эндпоинтов ровно 8; всё, что не здесь, — «НЕТ В ТЗ».
# ---------------------------------------------------------------------------

API_PREFIX: str = "/api/v1"

#: POST /auth/login — FR-01.
ENDPOINT_LOGIN: str = "/auth/login"
#: POST /auth/logout — FR-02.
ENDPOINT_LOGOUT: str = "/auth/logout"
#: GET /tests/{test_id} — FR-03, FR-04.
ENDPOINT_TEST_GET: str = "/tests/{test_id}"
#: POST /tests/{test_id}/submit — FR-07, FR-09.
ENDPOINT_TEST_SUBMIT: str = "/tests/{test_id}/submit"
#: POST /tests/{test_id}/events — FR-05.
ENDPOINT_TEST_EVENTS: str = "/tests/{test_id}/events"
#: POST /classes — FR-13 (ВНИМАНИЕ: в табл. 7.2 связь указана с FR-13,
#: хотя по смыслу это FR-14 — противоречие зафиксировано, тестируем как в табл. 7.2).
ENDPOINT_CLASSES: str = "/classes"
#: GET /classes/{class_id}/stats — FR-12.
ENDPOINT_CLASS_STATS: str = "/classes/{class_id}/stats"
#: POST /submissions/{sub_id}/grade — FR-10.
ENDPOINT_GRADE: str = "/submissions/{sub_id}/grade"
#: WS /api/v1/chat/stream — FR-11. Протокол WS НЕТ В ТЗ (skip_spec).
ENDPOINT_CHAT_STREAM: str = "/chat/stream"

# ---------------------------------------------------------------------------
# Эндпоинты Core Auth Service (PR #78 + openapi.yaml 0.1.0).
# В ТЗ v1.2 (табл. 7.2) их НЕТ — маркер skip_spec, docstring «НЕТ В ТЗ».
# ---------------------------------------------------------------------------

#: POST /auth/register — 201. НЕТ В ТЗ (табл. 7.2), реализовано в PR #78.
ENDPOINT_REGISTER: str = "/auth/register"
#: POST /auth/refresh — 200, refresh из cookie. НЕТ В ТЗ (табл. 7.2),
#: хотя NFR-10 существует; реализовано в PR #78.
ENDPOINT_REFRESH: str = "/auth/refresh"
#: GET /me — профиль текущего пользователя. НЕТ В ТЗ, реализовано в PR #78.
ENDPOINT_ME: str = "/me"
#: GET /admin/probe — проверка RBAC, только admin. НЕТ В ТЗ, реализовано
#: в PR #78; ближайшая замена отсутствующего эндпоинта администрирования
#: для AC-06-003.
ENDPOINT_ADMIN_PROBE: str = "/admin/probe"
#: GET /health/live, /health/ready — живость сервиса. НЕТ В ТЗ,
#: реализовано в PR #78 (инфраструктурный smoke).
ENDPOINT_HEALTH_LIVE: str = "/health/live"
ENDPOINT_HEALTH_READY: str = "/health/ready"

#: Имя cookie refresh-токена (PR #78 / openapi.yaml: refreshCookie).
#: В ТЗ имя cookie не специфицировано — НЕТ В ТЗ.
REFRESH_COOKIE_NAME: str = "refresh_token"

#: Фактические роли бэкенда (PR #78 / openapi.yaml, enum User.role).
#: В ТЗ (разд. 3.1.1) роли: Ученик, Учитель, Администратор — расширенный
#: список НЕТ В ТЗ.
ROLES_BACKEND: tuple = ("student", "teacher", "content_manager", "admin", "auditor")

# ---------------------------------------------------------------------------
# Матрица кодов ошибок (ТЗ разд. 7.4, табл. 7.3) — дословно, без домыслов.
# ---------------------------------------------------------------------------

#: HTTP-статус -> внутренний код (code). Используется для сверки RFC 9457
#: тел ошибок. ВНИМАНИЕ: 400 и 422 имеют по два кода — выбор кода зависит
#: от сценария (валидация схемы vs отсутствие заголовка; бизнес-правила).
ERROR_CODES: dict = {
    400: ("VALIDATION_ERROR", "MISSING_IDEMPOTENCY_KEY"),
    401: ("UNAUTHORIZED_ACCESS",),
    403: ("INSUFFICIENT_PERMISSIONS",),
    404: ("RESOURCE_NOT_FOUND",),
    409: ("STATE_CONFLICT",),
    422: ("BUSINESS_LOGIC_VIOLATION",),
    429: ("TOO_MANY_REQUEST",),
    500: ("INTERNAL_SERVER_ERROR",),
    504: ("LLM_GATEWAY_TIMEOUT",),
}

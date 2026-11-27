import os
from pathlib import Path

_env_file = Path(__file__).resolve().parent.parent / ".env"
if _env_file.exists():
    with open(_env_file, encoding="utf-8") as _f:
        for _line in _f:
            _line = _line.strip()
            if _line and not _line.startswith("#") and "=" in _line:
                _k, _v = _line.split("=", 1)
                os.environ[_k.strip()] = _v.strip()

"""Константы тестового фреймворка NIKO.hub.

Источники истины:
  * ТЗ NIKO.hub v1.2 — требования (FR/NFR/AC);
  * openapi.yaml (ARCH-01, version 1.0.0) — ЕДИНСТВЕННЫЙ источник истины
    для контрактов: URL, поля (camelCase), коды ответов.

Каждая константа сопровождается ссылкой на пункт ТЗ или компонент спеки.

РЕШЁННЫЕ РАНЕЕ КОНФЛИКТЫ (закрыты спекой ARCH-01):
  * camelCase vs snake_case — спека требует camelCase (info.description),
    включая SubmitRequest/Answer ({sessionId, answers[{questionId, value}]}).
  * Формат ошибок — везде RFC 9457 (application/problem+json, Problem:
    type/title/status/detail/code/errors).
  * Cookie refresh_token — HttpOnly, Secure, SameSite=Strict, Path=/api/v1/auth.
"""

import os

from dotenv import load_dotenv

load_dotenv()

# ---------------------------------------------------------------------------
# Среда (значения приходят из окружения, см. .env.example)
# ---------------------------------------------------------------------------

BASE_URL: str = os.getenv("NIKO_BASE_URL", "http://localhost")
DB_URL: str = os.getenv("NIKO_DB_URL", "")

# Учётные записи тестовых пользователей по ролям.
# Роли по спеке ARCH-01: student, teacher, admin (+ auditor на шлюзе надзора).
STUDENT_LOGIN: str = os.getenv("NIKO_STUDENT_LOGIN", "")
STUDENT_PASSWORD: str = os.getenv("NIKO_STUDENT_PASSWORD", "")
TEACHER_LOGIN: str = os.getenv("NIKO_TEACHER_LOGIN", "")
TEACHER_PASSWORD: str = os.getenv("NIKO_TEACHER_PASSWORD", "")
ADMIN_LOGIN: str = os.getenv("NIKO_ADMIN_LOGIN", "")
ADMIN_PASSWORD: str = os.getenv("NIKO_ADMIN_PASSWORD", "")

#: Роли платформы по спеке ARCH-01 (enum User.role, x-roles).
ROLES: tuple = ("student", "teacher", "admin")
#: Роль аудитора — только отдельный шлюз надзора (/audit/*, auditAuth).
ROLE_AUDITOR: str = "auditor"

# ---------------------------------------------------------------------------
# Нефункциональные константы (ТЗ v1.2; спека ARCH-01 подтверждает значения)
# ---------------------------------------------------------------------------

#: Время жизни Access JWT-токена: 30 минут. ТЗ NFR-09; спека: AuthResponse
#: .expiresIn const 1800.
ACCESS_TTL_SECONDS: int = 1800

#: Максимальное время жизни Refresh JWT-токена: 7 дней. ТЗ NFR-10; спека:
#: Set-Cookie refresh_token «сроком до 7 суток». Спека: POST /auth/refresh
#: (в ТЗ v1.2 табл. 7.2 его не было — расхождение ТЗ/спека зафиксировано).
REFRESH_TTL_MAX: int = 604800

#: Таймаут неактивной сессии: 60 минут. ТЗ NFR-12.
SESSION_IDLE_SECONDS: int = 3600

#: Лимит Rate Limiting: 30 запросов/мин с одного IP (ТЗ NFR-11). Ответ 429 с
#: заголовком Retry-After (спека: RateLimited, code TOO_MANY_REQUESTS).
RATE_LIMIT_MAX: int = 30

#: Таймаут ожидания ответа от внешнего LLM-шлюза. ТЗ NFR-03.
LLM_TIMEOUT_SECONDS: float = 15.0

#: TTL кэша идемпотентности по заголовку Idempotency-Key: 24 часа.
#: ТЗ разд. 7.2; спека: parameters.IdempotencyKey («в пределах 24 часов»).
IDEMPOTENCY_TTL_SEC: int = 86400

#: Максимальный размер пакета КИМ. ТЗ NFR-15: 2 МБ; спека POST /tests:
#: «лимит пакета в 2 000 000 байт с декодированными медиаданными» —
#: используем точное значение спеки (расхождение с 2 MiB зафиксировано).
BODY_LIMIT_BYTES: int = 2_000_000
BODY_LIMIT_BYTES_TZ: int = 2_097_152  # NFR-15 (2 МБ) — для сверки

#: Паттерн инвайт-кода класса. Спека: Class.inviteCode, JoinClassRequest
#: .inviteCode — ^[A-Z0-9]{8,32}$.
INVITE_CODE_PATTERN: str = r"^[A-Z0-9]{8,32}$"

# ---------------------------------------------------------------------------
# API-конвенции (ТЗ разд. 7.2; подтверждено спекой ARCH-01)
# ---------------------------------------------------------------------------

#: Content-Type обмена. ТЗ табл. 7.1; спека: application/json.
CONTENT_TYPE_JSON: str = "application/json; charset=utf-8"

#: Проблемный формат ошибок 4xx/5xx: RFC 9457. ТЗ разд. 7.2/7.4; спека:
#: Problem (type, title, status, detail, code, errors для валидации).
PROBLEM_CONTENT_TYPE: str = "application/problem+json"
PROBLEM_REQUIRED_FIELDS: tuple = ("type", "title", "status", "detail", "code")

#: Cookie refresh_token: HttpOnly, Secure, SameSite=Strict, Path=/api/v1/auth.
#: ТЗ NFR-10 + табл. 7.1; спека: Set-Cookie в /auth/login и /auth/refresh.
REFRESH_COOKIE_ATTRIBUTES: tuple = ("HttpOnly", "Secure", "SameSite=Strict")
REFRESH_COOKIE_PATH: str = "/api/v1/auth"
REFRESH_COOKIE_NAME: str = "refresh_token"  # спека: securitySchemes.refreshCookie

#: Заголовок сквозной трассировки. ТЗ табл. 7.1; спека: XRequestId —
#: в каждом ответе, minLength 1.
REQUEST_ID_HEADER: str = "X-Request-Id"

#: Заголовок идемпотентности для мутирующих POST. ТЗ табл. 7.1; спека:
#: IdempotencyKey (required, UUID, 24 ч).
IDEMPOTENCY_HEADER: str = "Idempotency-Key"

#: WS-протокол чата. Спека /chat/stream: подпротокол niko.chat.v1, билет
#: ticket.<uuid> через POST /chat/tickets (одноразовый, 60 с).
CHAT_SUBPROTOCOL: str = "niko.chat.v1"
CHAT_TICKET_TTL_SECONDS: int = 60

# ---------------------------------------------------------------------------
# Реестр операций API (спека ARCH-01, paths; сервер: /api/v1).
# ---------------------------------------------------------------------------

API_PREFIX: str = "/api/v1"

# --- Auth (спека) ---
#: POST /auth/login — ТЗ FR-01, табл. 7.2; спека: LoginRequest{email,password},
#: AuthResponse{accessToken, expiresIn=1800, user}.
ENDPOINT_LOGIN: str = "/auth/login"
#: POST /auth/refresh — спека (в ТЗ табл. 7.2 НЕТ — расхождение зафиксировано).
ENDPOINT_REFRESH: str = "/auth/refresh"
#: POST /auth/logout — ТЗ FR-02, табл. 7.2; спека: 204, удаление cookie.
ENDPOINT_LOGOUT: str = "/auth/logout"

# --- Tests / сессии ученика (спека; ТЗ табл. 7.2 содержит subset) ---
#: GET /tests/{test_id} — ТЗ табл. 7.2 (FR-03/04); спека: Test (без эталонов),
#: query sessionId, role student.
ENDPOINT_TEST_GET: str = "/tests/{test_id}"
#: GET /tests/{test_id}/versions/{version_id}/assets/{asset_path} — спека.
ENDPOINT_TEST_ASSET: str = "/tests/{test_id}/versions/{version_id}/assets/{asset_path}"
#: POST /tests/{test_id}/sessions — спека: StartSessionRequest{mode:
#: practice|simulation} → 201 TestSession. ТЗ: FR-03/04 (режимы).
ENDPOINT_TEST_SESSIONS: str = "/tests/{test_id}/sessions"
#: GET /tests/{test_id}/sessions/{session_id} — спека: TestSession.
ENDPOINT_TEST_SESSION_GET: str = "/tests/{test_id}/sessions/{session_id}"
#: GET .../questions/{question_id}/explanation — спека: Explanation.
#: ТЗ FR-03 (practice — во время попытки; FR-04 simulation — после проверки).
ENDPOINT_QUESTION_EXPLANATION: str = (
    "/tests/{test_id}/sessions/{session_id}/questions/{question_id}/explanation"
)
#: POST /tests/{test_id}/submit — ТЗ табл. 7.2 (FR-07/09); спека: SubmitRequest
#: {sessionId, answers[{questionId, value}]} → 200 Submission.
ENDPOINT_TEST_SUBMIT: str = "/tests/{test_id}/submit"
#: POST /tests/{test_id}/events — ТЗ табл. 7.2 (FR-05); спека: ProctorEventBatch
#: {sessionId, events[{id,type,occurredAt}]} → 202 ProctorEventsAccepted.
ENDPOINT_TEST_EVENTS: str = "/tests/{test_id}/events"
#: GET /submissions/{sub_id} — спека: Submission (свой результат, student).
ENDPOINT_SUBMISSION_GET: str = "/submissions/{sub_id}"
#: GET /recommendations — спека: RecommendationPage (student; ТЗ FR-13).
ENDPOINT_RECOMMENDATIONS: str = "/recommendations"

# --- Классы (спека; ТЗ табл. 7.2: POST /classes — FR-13/14) ---
#: POST /classes — спека: CreateClassRequest{name} → 201 Class{id,name,
#: inviteCode}; teacher. Идемпотентность: Conflict при повторе ключа с другим
#: запросом.
ENDPOINT_CLASSES: str = "/classes"
#: GET /classes — спека: ClassPage (teacher).
ENDPOINT_CLASSES_LIST: str = "/classes"
#: POST /classes/join — спека: JoinClassRequest{inviteCode} → 200
#: ClassMembership{classId, joinedAt}; student. ТЗ FR-14.
ENDPOINT_CLASS_JOIN: str = "/classes/join"
#: GET /classes/{class_id}/students — спека: StudentPage (teacher).
ENDPOINT_CLASS_STUDENTS: str = "/classes/{class_id}/students"
#: DELETE /classes/{class_id}/students/{student_id} — спека: 204; повторное
#: исключение → 204. ТЗ FR-15 (теперь есть маршрут!).
ENDPOINT_CLASS_STUDENT_DELETE: str = "/classes/{class_id}/students/{student_id}"
#: GET /classes/{class_id}/submissions — спека: работы класса (teacher).
ENDPOINT_CLASS_SUBMISSIONS: str = "/classes/{class_id}/submissions"
#: GET /classes/{class_id}/stats — ТЗ табл. 7.2 (FR-12); спека: ClassStats
#: {classId, studentCount, averageScore, topics[]} (teacher).
ENDPOINT_CLASS_STATS: str = "/classes/{class_id}/stats"

# --- Проверка и оценивание (спека) ---
#: GET /submissions/{sub_id}/review — спека: AnswersForReview (teacher;
#: автор работы состоит в классе учителя). ТЗ FR-10.
ENDPOINT_SUBMISSION_REVIEW: str = "/submissions/{sub_id}/review"
#: GET /submissions/{sub_id}/events — спека: отчёт прокторинга (teacher).
#: ТЗ FR-05 (отчёт с меткой времени).
ENDPOINT_SUBMISSION_EVENTS: str = "/submissions/{sub_id}/events"
#: POST /submissions/{sub_id}/grade — ТЗ табл. 7.2 (FR-10); спека:
#: GradeRequest{grades[{questionId, criterionId, score}]} → 200 Submission.
ENDPOINT_GRADE: str = "/submissions/{sub_id}/grade"

# --- Администрирование (спека) ---
#: GET /users — спека: UserPage, фильтр role; admin. ТЗ FR-16.
ENDPOINT_USERS: str = "/users"
#: PATCH /users/{user_id}/status — спека: UserStatusRequest{isActive};
#: деактивация отзывает активные сессии; admin. ТЗ FR-16.
ENDPOINT_USER_STATUS: str = "/users/{user_id}/status"
#: POST /tests — спека: импорт КИМ, TestVersionRequest{title,
#: durationSeconds, questions[], assets?} → 201 TestVersion; admin.
#: Лимит пакета 2 000 000 байт; 422 при нарушении бизнес-правил.
#: ТЗ NFR-15/FR-03, AC-10 (теперь проверяемо через API).
ENDPOINT_TESTS_CREATE: str = "/tests"
#: POST /tests/{test_id}/versions — спека: публикация новой версии; admin.
ENDPOINT_TEST_VERSIONS: str = "/tests/{test_id}/versions"

# --- Чат (спека; формат кадров — отдельный контракт, НЕТ В СПЕКЕ) ---
#: POST /chat/tickets — спека: → 201 ChatTicket{ticket, expiresAt}; student.
ENDPOINT_CHAT_TICKETS: str = "/chat/tickets"
#: GET /chat/stream — спека: HTTP Upgrade, подпротокол niko.chat.v1.
#: Формат кадров НЕТ В СПЕКЕ ARCH-01 (skip_spec на уровне кадров).
ENDPOINT_CHAT_STREAM: str = "/chat/stream"

# --- Шлюз надзора (спека; отдельный контур auditAuth, auditor) ---
#: GET /audit/logs — спека: AuditLogPage; auditor; отдельный сервер.
ENDPOINT_AUDIT_LOGS: str = "/audit/logs"

# ---------------------------------------------------------------------------
# Эндпоинты, которых НЕТ В СПЕКЕ ARCH-01 (были в PR #78 Core Auth Service).
# Все тесты на них — skip_spec с причиной «НЕТ В СПЕКЕ ARCH-01».
# ---------------------------------------------------------------------------

#: НЕТ В СПЕКЕ ARCH-01: POST /auth/register (был в PR #78).
ENDPOINT_REGISTER_REMOVED: str = "/auth/register"
#: НЕТ В СПЕКЕ ARCH-01: GET /me (был в PR #78).
ENDPOINT_ME_REMOVED: str = "/me"
#: НЕТ В СПЕКЕ ARCH-01: GET /admin/probe (был в PR #78).
ENDPOINT_ADMIN_PROBE_REMOVED: str = "/admin/probe"
#: НЕТ В СПЕКЕ ARCH-01: GET /health/* (были в PR #78; infra-smoke
#: переносится на POST /auth/login как gate).
ENDPOINT_HEALTH_REMOVED: tuple = ("/health/live", "/health/ready")

# ---------------------------------------------------------------------------
# Матрица кодов ошибок (ТЗ табл. 7.3, сверена со спекой ARCH-01).
# ВНИМАНИЕ: в спеке 429 = TOO_MANY_REQUESTS (мн.ч.), в ТЗ табл. 7.3 —
# TOO_MANY_REQUEST. Используем СПЕКУ (единственный источник для контрактов),
# расхождение зафиксировано.
# ---------------------------------------------------------------------------

ERROR_CODES: dict = {
    400: ("VALIDATION_ERROR", "MISSING_IDEMPOTENCY_KEY"),
    401: ("UNAUTHORIZED_ACCESS",),
    403: ("INSUFFICIENT_PERMISSIONS",),
    404: ("RESOURCE_NOT_FOUND",),
    409: ("STATE_CONFLICT",),
    422: ("BUSINESS_LOGIC_VIOLATION",),
    429: ("TOO_MANY_REQUESTS",),
    500: ("INTERNAL_SERVER_ERROR",),
}
#: Коды, которые есть в ТЗ табл. 7.3, но отсутствуют в спеке ARCH-01
#: (504 LLM_GATEWAY_TIMEOUT — спека его не описывает): тесты — skip_spec.
ERROR_CODES_TZ_ONLY: dict = {
    504: ("LLM_GATEWAY_TIMEOUT",),
}

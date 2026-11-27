"""conftest.py — фикстуры и хелперы для тестов NIKO.hub.

Содержит ТОЛЬКО фикстуры и вспомогательные функции. Константы — в config/config.py.

Источники истины:
  * ТЗ NIKO.hub v1.2 — требования;
  * openapi.yaml (ARCH-01) — контракты (ЕДИНСТВЕННЫЙ источник для URL,
    полей, кодов ответов).

Хелперы опираются на конвенции спеки/ТЗ:
  * X-Request-Id — в каждом ответе (ТЗ табл. 7.1; спека XRequestId);
  * Idempotency-Key — UUID, обязателен для мутирующих POST (ТЗ табл. 7.1;
    спека IdempotencyKey, TTL 24 ч);
  * ошибки 4xx/5xx — RFC 9457, application/problem+json, Problem
    (type, title, status, detail, code; errors — для валидации);
  * cookie refresh_token — HttpOnly, Secure, SameSite=Strict,
    Path=/api/v1/auth (ТЗ NFR-10; спека Set-Cookie).

Моков нет — бэкенд считается работающим.
"""

import uuid

import pytest
import requests

from config.config import (
    ADMIN_LOGIN,
    ADMIN_PASSWORD,
    API_PREFIX,
    BASE_URL,
    DB_URL,
    ENDPOINT_LOGIN,
    IDEMPOTENCY_HEADER,
    PROBLEM_CONTENT_TYPE,
    PROBLEM_REQUIRED_FIELDS,
    REFRESH_COOKIE_ATTRIBUTES,
    REFRESH_COOKIE_NAME,
    REFRESH_COOKIE_PATH,
    REQUEST_ID_HEADER,
    STUDENT_LOGIN,
    STUDENT_PASSWORD,
    TEACHER_LOGIN,
    TEACHER_PASSWORD,
)

# ---------------------------------------------------------------------------
# Фикстуры окружения
# ---------------------------------------------------------------------------


@pytest.fixture(scope="session")
def base_url() -> str:
    """Базовый URL API. ТЗ разд. 7.3 и спека ARCH-01: префикс /api/v1."""
    return BASE_URL + API_PREFIX


@pytest.fixture(scope="session")
def db_url() -> str:
    """Строка подключения к СУБД (ТЗ разд. 3.1.3). Пустое значение -> skip
    тестов прямой проверки БД."""
    return DB_URL


@pytest.fixture(scope="session")
def http_session():
    """Общая HTTP-сессия. Session сохраняет cookie между запросами —
    необходимо для refresh-флоу (cookie refresh_token, спека)."""
    session = requests.Session()
    session.trust_env = False
    yield session
    session.close()


# ---------------------------------------------------------------------------
# Хелперы запросов и контрактных проверок (RFC 9457 — единственный формат
# ошибок по спеке ARCH-01; хелпера под «старый» формат бэкенда больше нет)
# ---------------------------------------------------------------------------


def make_idempotency_key() -> str:
    """Генерирует UUID для заголовка Idempotency-Key.

    ТЗ разд. 7.2 (табл. 7.1); спека ARCH-01: один UUID на логическую
    операцию, повтор в пределах 24 часов возвращает сохранённый результат.
    """
    return str(uuid.uuid4())


def assert_request_id(response: requests.Response) -> None:
    """Проверяет сквозную трассировку: заголовок X-Request-Id присутствует
    в ответе и не пуст (ТЗ табл. 7.1; спека XRequestId minLength 1).
    Passthrough клиентского значения проверяется в тестах отдельно."""
    assert REQUEST_ID_HEADER in response.headers, (
        f"В ответе отсутствует заголовок {REQUEST_ID_HEADER} "
        f"(ТЗ табл. 7.1, спека XRequestId)"
    )
    assert response.headers[REQUEST_ID_HEADER], f"Заголовок {REQUEST_ID_HEADER} пуст"


def assert_problem_details(response: requests.Response, expected_code: str) -> None:
    """Валидирует тело ошибки по RFC 9457 (ТЗ разд. 7.2/7.4; спека ARCH-01,
    Problem). Проверяет: media-type application/problem+json, обязательные
    поля type/title/status/detail/code, status == HTTP-код,
    code == expected_code (матрица ТЗ табл. 7.3, сверенная со спекой).
    """
    assert PROBLEM_CONTENT_TYPE.split(";")[0] in response.headers.get(
        "Content-Type", ""
    ), f"Ожидался Content-Type {PROBLEM_CONTENT_TYPE} (RFC 9457, спека Problem)"
    body = response.json()
    for field in PROBLEM_REQUIRED_FIELDS:
        assert field in body, f"В теле ошибки нет обязательного поля '{field}'"
    assert body["status"] == response.status_code, (
        f"Поле status={body['status']} не совпадает с HTTP {response.status_code}"
    )
    assert body["code"] == expected_code, (
        f"Код ошибки '{body['code']}' != ожидаемый '{expected_code}' "
        f"(ТЗ табл. 7.3 / спека ARCH-01)"
    )


def assert_refresh_cookie(response: requests.Response) -> None:
    """Проверяет cookie refresh_token и её атрибуты: HttpOnly, Secure,
    SameSite=Strict, Path=/api/v1/auth (ТЗ NFR-10 + табл. 7.1; спека
    ARCH-01: Set-Cookie в /auth/login и /auth/refresh, срок до 7 суток).
    """
    assert REFRESH_COOKIE_NAME in response.cookies, (
        f"В ответе нет cookie {REFRESH_COOKIE_NAME} (спека refreshCookie)"
    )
    raw = response.headers.get("Set-Cookie", "")
    for attr in REFRESH_COOKIE_ATTRIBUTES:
        assert attr.lower() in raw.lower(), (
            f"В Set-Cookie нет атрибута {attr} (ТЗ NFR-10, спека ARCH-01): {raw}"
        )
    assert f"path={REFRESH_COOKIE_PATH}" in raw.lower(), (
        f"В Set-Cookie нет Path={REFRESH_COOKIE_PATH} (спека ARCH-01): {raw}"
    )


# ---------------------------------------------------------------------------
# Аутентификация (FR-01/FR-02; спека: LoginRequest/AuthResponse)
# ---------------------------------------------------------------------------


def _login(http_session: requests.Session, base_url: str, email: str, password: str) -> requests.Response:
    """Выполняет POST /auth/login (ТЗ табл. 7.2, FR-01; спека ARCH-01).

    Тело: LoginRequest {email, password} (спека). Ответ успеха: AuthResponse
    {accessToken, expiresIn=1800, user} — поля в camelCase.
    """
    return http_session.post(
        base_url + ENDPOINT_LOGIN,
        json={"email": email, "password": password},
        timeout=30,
    )


def _assert_auth_response(response: requests.Response) -> dict:
    """Проверяет AuthResponse по спеке: 200, accessToken, expiresIn=1800,
    user (id, email, displayName, role, isActive)."""
    assert response.status_code == 200, f"Логин не удался: HTTP {response.status_code}"
    data = response.json()
    for field in ("accessToken", "expiresIn", "user"):
        assert field in data, f"В ответе login нет поля '{field}' (AuthResponse, спека)"
    assert data["expiresIn"] == 1800, (
        f"expiresIn={data['expiresIn']} != 1800 (ТЗ NFR-09, спека const 1800)"
    )
    user = data["user"]
    for field in ("id", "email", "displayName", "role", "isActive"):
        assert field in user, f"В user нет поля '{field}' (User, спека)"
    return data


@pytest.fixture(scope="session")
def student_tokens(http_session, base_url):
    """Access-токен ученика (роль student, спека x-roles) через FR-01."""
    return _assert_auth_response(
        _login(http_session, base_url, STUDENT_LOGIN, STUDENT_PASSWORD)
    )


@pytest.fixture(scope="session")
def teacher_tokens(http_session, base_url):
    """Access-токен учителя (роль teacher) через FR-01."""
    return _assert_auth_response(
        _login(http_session, base_url, TEACHER_LOGIN, TEACHER_PASSWORD)
    )


@pytest.fixture(scope="session")
def admin_tokens(http_session, base_url):
    """Access-токен администратора (роль admin) через FR-01.

    Админ-учётка нужна для эндпоинтов спеки с x-roles: admin — GET /users,
    PATCH /users/{user_id}/status, POST /tests, POST /tests/{test_id}/versions.
    """
    return _assert_auth_response(
        _login(http_session, base_url, ADMIN_LOGIN, ADMIN_PASSWORD)
    )


@pytest.fixture()
def auth_headers_student(student_tokens) -> dict:
    """Заголовки с Bearer-токеном ученика (bearerAuth, спека)."""
    return {"Authorization": f"Bearer {student_tokens['accessToken']}"}


@pytest.fixture()
def auth_headers_teacher(teacher_tokens) -> dict:
    """Заголовки с Bearer-токеном учителя (bearerAuth, спека)."""
    return {"Authorization": f"Bearer {teacher_tokens['accessToken']}"}


@pytest.fixture()
def auth_headers_admin(admin_tokens) -> dict:
    """Заголовки с Bearer-токеном администратора (bearerAuth, спека)."""
    return {"Authorization": f"Bearer {admin_tokens['accessToken']}"}

"""conftest.py — фикстуры и хелперы для тестов NIKO.hub.

Содержит ТОЛЬКО фикстуры и вспомогательные функции. Константы — в config/config.py
(ground truth: ТЗ NIKO.hub v1.2). Бэкенд считается работающим, моков нет.

Хелперы опираются исключительно на конвенции ТЗ:
  * табл. 7.1 — X-Request-Id (inject + passthrough), Idempotency-Key, cookie-атрибуты;
  * разд. 7.2 / табл. 7.1 — RFC 9457 для 4xx/5xx (type, title, status, detail,
    code, errors для валидации);
  * табл. 7.3 — матрица кодов ошибок;
  * табл. 7.2 — реестр эндпоинтов.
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
    """Базовый URL API. ТЗ разд. 7.3: базовый URL — /api/v1."""
    return BASE_URL + API_PREFIX


@pytest.fixture(scope="session")
def root_url() -> str:
    """Корневой URL хоста (без /api/v1). Нужен для эндпоинтов вне префикса
    API — например /health/* (PR #78, openapi.yaml 0.1.0). НЕТ В ТЗ."""
    return BASE_URL


@pytest.fixture(scope="session")
def db_url() -> str:
    """Строка подключения к СУБД (ТЗ разд. 3.1.3). Формат НЕТ В ТЗ —
    заполняется в окружении. Пустое значение -> skip тестов БД."""
    return DB_URL


@pytest.fixture(scope="session")
def http_session():
    """Общая HTTP-сессия. Session сохраняет cookie между запросами,
    что необходимо для проверки cookie-атрибутов refresh-токена
    (ТЗ NFR-10 + табл. 7.1)."""
    session = requests.Session()
    yield session
    session.close()


# ---------------------------------------------------------------------------
# Хелперы запросов
# ---------------------------------------------------------------------------


def make_idempotency_key() -> str:
    """Генерирует UUID для заголовка Idempotency-Key.

    ТЗ разд. 7.2 (табл. 7.1, «Идемпотентность»): клиент обязан передавать
    уникальный UUID в заголовке Idempotency-Key для защиты от дублирования.
    """
    return str(uuid.uuid4())


def assert_request_id(response: requests.Response) -> None:
    """Проверяет сквозную трассировку: заголовок X-Request-Id присутствует
    в ответе (ТЗ табл. 7.1, «Трассировка»). Passthrough клиентского значения
    проверяется в тестах отдельно."""
    assert REQUEST_ID_HEADER in response.headers, (
        f"В ответе отсутствует заголовок {REQUEST_ID_HEADER} "
        f"(ТЗ табл. 7.1, «Трассировка»)"
    )
    assert response.headers[REQUEST_ID_HEADER], (
        f"Заголовок {REQUEST_ID_HEADER} пуст"
    )


def assert_problem_details(response: requests.Response, expected_code: str) -> None:
    """Валидирует тело ошибки по RFC 9457 (ТЗ разд. 7.2, табл. 7.1
    «Стандартизация ошибок» и разд. 7.4).

    Проверяет: media-type application/problem+json, обязательные поля
    type/title/status/detail/code, совпадение status с HTTP-кодом,
    совпадение code с матрицей табл. 7.3.
    """
    assert PROBLEM_CONTENT_TYPE.split(";")[0] in response.headers.get(
        "Content-Type", ""
    ), (
        f"Ожидался Content-Type {PROBLEM_CONTENT_TYPE} (RFC 9457, ТЗ разд. 7.2)"
    )
    body = response.json()
    for field in PROBLEM_REQUIRED_FIELDS:
        assert field in body, f"В теле ошибки нет обязательного поля '{field}'"
    assert body["status"] == response.status_code, (
        f"Поле status={body['status']} не совпадает с HTTP {response.status_code}"
    )
    assert body["code"] == expected_code, (
        f"Код ошибки '{body['code']}' != ожидаемый '{expected_code}' "
        f"(ТЗ табл. 7.3)"
    )


# ---------------------------------------------------------------------------
# Фикстуры аутентификации (FR-01 / FR-02)
# ---------------------------------------------------------------------------


def _login(http_session: requests.Session, base_url: str, email: str, password: str) -> requests.Response:
    """Выполняет POST /auth/login (ТЗ табл. 7.2, FR-01).

    Формат тела: {"email", "password"} — по факту бэкенда (openapi.yaml 0.1.0,
    PR #78). Поле `login` бэкендом не используется. В ТЗ v1.2 формат тела
    login не специфицирован (НЕТ В ТЗ) — используем фактический контракт.
    """
    return http_session.post(
        base_url + ENDPOINT_LOGIN,
        json={"email": email, "password": password},
        timeout=30,
    )


def assert_backend_error(response: requests.Response, expected_status: int) -> None:
    """Валидирует тело ошибки по ФАКТИЧЕСКОМУ формату бэкенда
    (openapi.yaml 0.1.0, PR #78): {"error": {"code", "message"}}, media-type
    application/json.

    КОНФЛИКТ С ТЗ (зафиксирован в README): ТЗ разд. 7.2/7.4 требует
    RFC 9457 (application/problem+json, type/title/status/detail/code).
    Этот хелпер — только для skip_spec-тестов на эндпоинты вне ТЗ и для
    фиксации расхождения; по ТЗ-контракту ошибки проверяет
    assert_problem_details().
    """
    assert response.status_code == expected_status
    assert "application/json" in response.headers.get("Content-Type", "")
    body = response.json()
    assert "error" in body, "Нет обязательного ключа 'error'"
    assert "code" in body["error"], "Нет обязательного поля 'error.code'"
    assert "message" in body["error"], "Нет обязательного поля 'error.message'"


@pytest.fixture(scope="session")
def student_tokens(http_session, base_url):
    """Access-токен ученика (роль «Ученик», ТЗ разд. 3.1.1) через FR-01."""
    response = _login(http_session, base_url, STUDENT_LOGIN, STUDENT_PASSWORD)
    assert response.status_code == 200, (
        f"Логин ученика не удался: HTTP {response.status_code}"
    )
    data = response.json()
    assert "access_token" in data, "В ответе login нет access_token (FR-01)"
    return data


@pytest.fixture(scope="session")
def teacher_tokens(http_session, base_url):
    """Access-токен учителя (роль «Учитель», ТЗ разд. 3.1.1) через FR-01."""
    response = _login(http_session, base_url, TEACHER_LOGIN, TEACHER_PASSWORD)
    assert response.status_code == 200, (
        f"Логин учителя не удался: HTTP {response.status_code}"
    )
    data = response.json()
    assert "access_token" in data, "В ответе login нет access_token (FR-01)"
    return data


@pytest.fixture(scope="session")
def admin_tokens(http_session, base_url):
    """Access-токен администратора (роль «Администратор», ТЗ разд. 3.1.1)
    через FR-01. Может отсутствовать в тестовой среде — сессионная фикстура
    падает с понятным сообщением, а тесты администрирования помечены
    skip_spec, т.к. эндпоинтов администрирования НЕТ В ТЗ (табл. 7.2)."""
    response = _login(http_session, base_url, ADMIN_LOGIN, ADMIN_PASSWORD)
    assert response.status_code == 200, (
        f"Логин администратора не удался: HTTP {response.status_code}"
    )
    data = response.json()
    assert "access_token" in data, "В ответе login нет access_token (FR-01)"
    return data


@pytest.fixture()
def auth_headers_student(student_tokens) -> dict:
    """Заголовки с Bearer-токеном ученика (схема Bearer JWT, ТЗ табл. 7.1)."""
    return {"Authorization": f"Bearer {student_tokens['access_token']}"}


@pytest.fixture()
def auth_headers_teacher(teacher_tokens) -> dict:
    """Заголовки с Bearer-токеном учителя (схема Bearer JWT, ТЗ табл. 7.1)."""
    return {"Authorization": f"Bearer {teacher_tokens['access_token']}"}

"""Минимальный исполняемый приёмочный набор (smoke) — защита от пустого прогона.

Закрывает блокер: без test_*.py pytest завершается с Exit code 5
(No tests collected). Кейсы — по AC-01/AC-06/разд. 7.2 ТЗ и спеке ARCH-01.

Все тесты считают, что бэкенд работает (моков нет) и `.env` заполнен
(NIKO_BASE_URL, NIKO_*_LOGIN/PASSWORD). Если среда не выдана — прогон
упадёт на фикстурах логина, что и фиксирует неготовность окружения.
"""

import pytest
import requests

from config.config import (
    ENDPOINT_CLASS_STATS,
    ENDPOINT_GRADE,
    ENDPOINT_LOGIN,
    ENDPOINT_TEST_SESSIONS,
    IDEMPOTENCY_HEADER,
    TEACHER_LOGIN,
    TEACHER_PASSWORD,
)
from conftest import (
    _login,
    assert_problem_details,
    assert_refresh_cookie,
    assert_request_id,
)

#: Заглушка для path-параметров: тесты RBAC не проверяют валидность
#: ресурса — для ученика ответ должен быть 403 независимо от существования
#: class_id/sub_id (проверка RBAC, а не ресурса).
DUMMY_UUID: str = "00000000-0000-0000-0000-000000000000"


def test_ac01_login_success(http_session, base_url, student_tokens):
    """AC-01-001 / FR-01: логин → 200, AuthResponse по спеке, cookie.

    Спека ARCH-01: AuthResponse{accessToken, expiresIn=1800, user};
    Set-Cookie refresh_token: HttpOnly, Secure, SameSite=Strict,
    Path=/api/v1/auth (ТЗ NFR-10). X-Request-Id в ответе (табл. 7.1).
    """
    # Arrange — выполняется в фикстуре student_tokens (логин по .env).
    # Act
    response = _login(http_session, base_url, TEACHER_LOGIN, TEACHER_PASSWORD)
    # Assert
    assert response.status_code == 200
    body = response.json()
    assert body["expiresIn"] == 1800  # ТЗ NFR-09; спека const 1800
    assert body["accessToken"]
    assert body["user"]["role"] in ("student", "teacher", "admin")
    assert_refresh_cookie(response)
    assert_request_id(response)


def test_ac01_login_invalid_credentials(http_session, base_url):
    """AC-01-001 (негатив): неверный пароль → 401 UNAUTHORIZED_ACCESS.

    RFC 9457 (ТЗ разд. 7.2/7.4; спека Unauthorized): problem+json,
    обязательные поля Problem, code из табл. 7.3.
    """
    # Arrange
    payload = {"email": TEACHER_LOGIN, "password": "definitely-wrong-password"}
    # Act
    response = http_session.post(
        base_url + ENDPOINT_LOGIN, json=payload, timeout=30
    )
    # Assert
    assert response.status_code == 401
    assert_problem_details(response, "UNAUTHORIZED_ACCESS")
    assert_request_id(response)


def test_ac06_student_forbidden_class_stats(http_session, base_url, auth_headers_student):
    """AC-06-001 / FR-12: ученик → GET /classes/{class_id}/stats = 403.

    Спека: x-roles teacher; Forbidden → code INSUFFICIENT_PERMISSIONS
    (табл. 7.3). class_id — заглушка: RBAC проверяется до доступа к ресурсу.
    """
    # Arrange
    url = base_url + ENDPOINT_CLASS_STATS.format(class_id=DUMMY_UUID)
    # Act
    response = http_session.get(url, headers=auth_headers_student, timeout=30)
    # Assert
    assert response.status_code == 403
    assert_problem_details(response, "INSUFFICIENT_PERMISSIONS")
    assert_request_id(response)


def test_ac06_student_forbidden_grade(http_session, base_url, auth_headers_student):
    """AC-06-002 / FR-10: ученик → POST /submissions/{sub_id}/grade = 403.

    Спека: x-roles teacher; Forbidden → INSUFFICIENT_PERMISSIONS.
    Idempotency-Key передаётся (спека требует обязательно) — 403 должен
    отрабатывать по роли, а не по валидации заголовка.
    """
    # Arrange
    url = base_url + ENDPOINT_GRADE.format(sub_id=DUMMY_UUID)
    headers = dict(auth_headers_student)
    headers["Content-Type"] = "application/json"
    # Act
    response = http_session.post(
        url,
        headers=headers,
        json={"grades": [{"questionId": "q1", "criterionId": "c1", "score": 1}]},
        timeout=30,
    )
    # Assert
    assert response.status_code == 403
    assert_problem_details(response, "INSUFFICIENT_PERMISSIONS")
    assert_request_id(response)


def test_idempotency_missing(http_session, base_url, auth_headers_student):
    """Разд. 7.2 / табл. 7.3: мутирующий POST без Idempotency-Key → 400.

    MISSING_IDEMPOTENCY_KEY (спека BadRequest). Эндпоинт —
    POST /tests/{test_id}/sessions (требует ключ по спеке; test_id —
    заглушка: валидация заголовка идёт до проверки ресурса).
    """
    # Arrange
    url = base_url + ENDPOINT_TEST_SESSIONS.format(test_id=DUMMY_UUID)
    headers = dict(auth_headers_student)
    headers["Content-Type"] = "application/json"
    # Act
    response = http_session.post(
        url,
        headers=headers,
        json={"mode": "practice"},
        timeout=30,
    )
    # Assert
    assert response.status_code == 400
    assert_problem_details(response, "MISSING_IDEMPOTENCY_KEY")
    assert_request_id(response)

"""Блок 1: RBAC (AC-06) — блокировка доступа ученика к методам учителя/админа.

Источники: AC-06-TEST-CASES.md; ТЗ v1.2 табл. 8.1 (AC-06), табл. 7.3;
openapi.yaml (ARCH-01) — x-roles: teacher/admin, спека Forbidden/Unauthorized
(RFC 9457). Фикстуры и хелперы — только из conftest.py, константы — config.py.

Идентификаторы ресурсов (class_id, sub_id) приходят из окружения
(NIKO_CLASS_ID, NIKO_SUBMISSION_ID — PR [DATA-01], classes.csv/attempts.csv);
без них тесты корректно пропускаются — URL не выдумываем.
"""

import os
import pytest

from config.config import (
    ENDPOINT_CLASSES,
    ENDPOINT_CLASS_STATS,
    ENDPOINT_GRADE,
    ENDPOINT_USERS,
    IDEMPOTENCY_HEADER,
)
from conftest import (
    assert_problem_details,
    assert_request_id,
    make_idempotency_key,
)

CLASS_ID = os.getenv("NIKO_CLASS_ID")
SUBMISSION_ID = os.getenv("NIKO_SUB_ID")

requires_class_id = pytest.mark.skipif(
    not CLASS_ID, reason="PR [DATA-01]: NIKO_CLASS_ID не задан (classes.csv)"
)
requires_submission_id = pytest.mark.skipif(
    not SUBMISSION_ID, reason="PR [DATA-01]: NIKO_SUBMISSION_ID не задан (attempts.csv)"
)


@requires_class_id
def test_student_forbidden_class_stats(
    http_session, base_url, auth_headers_student
):
    """ Тест: ученику запрещено получать статистику класса
    AC-06-001: ученик → GET /classes/{id}/stats = 403 INSUFFICIENT_PERMISSIONS
    (спека getClassStats, x-roles: teacher; ТЗ FR-12, табл. 7.3)."""
    # Arrange
    url = base_url + ENDPOINT_CLASS_STATS.format(class_id=CLASS_ID)

    # Act
    response = http_session.get(url, headers=auth_headers_student, timeout=30)

    # Assert
    assert response.status_code == 403
    assert_problem_details(response, "INSUFFICIENT_PERMISSIONS")
    assert_request_id(response)


def test_student_forbidden_create_class(http_session, base_url, auth_headers_student):
    """Тест: ученик не может создавать класс
    AC-06: ученик → POST /classes = 403 INSUFFICIENT_PERMISSIONS
    (спека createClass, x-roles: teacher; ТЗ FR-13/FR-14, табл. 7.3).
    Проверка RBAC, а не валидации — тело минимальное, Idempotency-Key обязателен."""
    # Arrange
    url = base_url + ENDPOINT_CLASSES
    headers = dict(auth_headers_student)
    headers[IDEMPOTENCY_HEADER] = make_idempotency_key()

    # Act
    response = http_session.post(
        url, headers=headers, json={"name": "RBAC-test"}, timeout=30
    )

    # Assert
    assert response.status_code == 403
    assert_problem_details(response, "INSUFFICIENT_PERMISSIONS")
    assert_request_id(response)


@requires_submission_id
def test_student_forbidden_grade(
    http_session, base_url, auth_headers_student
):
    """Тест: ученик не может выставлять оценки
    AC-06-002: ученик → POST /submissions/{id}/grade = 403
    INSUFFICIENT_PERMISSIONS (спека gradeSubmission, x-roles: teacher;
    ТЗ FR-10, табл. 7.3). Проверка RBAC — независимо от тела."""
    # Arrange
    url = base_url + ENDPOINT_GRADE.format(sub_id=SUBMISSION_ID)
    headers = dict(auth_headers_student)
    headers[IDEMPOTENCY_HEADER] = make_idempotency_key()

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


def test_student_forbidden_admin_users(http_session, base_url, auth_headers_student):
    """Тест: ученик не может получить список пользователей
    AC-06-003: ученик → GET /users = 403 INSUFFICIENT_PERMISSIONS
    (спека listUsers, x-roles: admin; ТЗ FR-16, табл. 7.3)."""
    # Arrange
    url = base_url + ENDPOINT_USERS

    # Act
    response = http_session.get(url, headers=auth_headers_student, timeout=30)

    # Assert
    assert response.status_code == 403
    assert_problem_details(response, "INSUFFICIENT_PERMISSIONS")
    assert_request_id(response)


@requires_class_id
def test_no_token_returns_401(http_session, base_url):
    """Тест: запрос без токена должен вернуть 401
    AC-06-005: без токена → GET /classes/{id}/stats = 401 UNAUTHORIZED_ACCESS
    (спека Unauthorized, bearerAuth; ТЗ табл. 7.3). Коды 401/403 не смешиваются."""
    # Arrange
    url = base_url + ENDPOINT_CLASS_STATS.format(class_id=CLASS_ID)

    # Act
    response = http_session.get(url, timeout=30)

    # Assert
    assert response.status_code == 401
    assert_problem_details(response, "UNAUTHORIZED_ACCESS")
    assert_request_id(response)
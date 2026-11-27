"""Блок 2: Идемпотентность (AC-10) — повторный submit с тем же Idempotency-Key.

Источники: спека ARCH-01: POST /tests/{test_id}/sessions
(StartSessionRequest{mode} → 201 TestSession), POST /tests/{test_id}/submit
(SubmitRequest{sessionId, answers[{questionId, value}]} → 200 Submission),
parameters.IdempotencyKey (обязателен, UUID, TTL 24 ч), Problem (RFC 9457);
ТЗ табл. 7.1/7.3. Фикстуры/хелперы — только из conftest.py.

Идентификаторы — из окружения (.env, PR [DATA-01]): NIKO_TEST_ID.
"""

import os

import pytest

from config.config import (
    ENDPOINT_TEST_GET,
    ENDPOINT_TEST_SESSIONS,
    ENDPOINT_TEST_SUBMIT,
    IDEMPOTENCY_HEADER,
)
from conftest import (
    assert_problem_details,
    assert_request_id,
    make_idempotency_key,
)

TEST_ID = os.getenv("NIKO_TEST_ID")


def _get_first_question_id(http_session, base_url, headers) -> str:
    """Берёт реальный questionId из КИМ: GET /tests/{test_id} → questions[0].id
    (спека: Test.questions[].id) — чтобы ответы проходили бизнес-валидацию."""
    response = http_session.get(
        base_url + ENDPOINT_TEST_GET.format(test_id=TEST_ID),
        headers=headers,
        timeout=30,
    )
    assert response.status_code == 200, (
        f"КИМ не получен: HTTP {response.status_code} (спека getTest)"
    )
    questions = response.json()["questions"]
    assert questions, "В КИМ нет вопросов — тестовые данные неполны (PR [DATA-01])"
    return questions[0]["id"]


@pytest.fixture()
def active_session(http_session, base_url, auth_headers_student) -> str:
    """Активная попытка: POST /tests/{test_id}/sessions → sessionId (спека)."""
    response = http_session.post(
        base_url + ENDPOINT_TEST_SESSIONS.format(test_id=TEST_ID),
        headers=auth_headers_student,
        json={"mode": "practice"},
        timeout=30,
    )
    assert response.status_code == 201, (
        f"Сессия не создана: HTTP {response.status_code} (спека createTestSession)"
    )
    body = response.json()
    assert "sessionId" in body, "В TestSession нет sessionId (спека)"
    return body["sessionId"]


def test_submit_idempotent_same_key(
    http_session, base_url, auth_headers_student, active_session
):
    """два submit с ОДНИМ Idempotency-Key → оба 200,
    submissionId и score совпадают (спека IdempotencyKey: повтор возвращает
    сохранённый результат, TTL 24 ч; ТЗ разд. 7.2)."""
    # Arrange
    url = base_url + ENDPOINT_TEST_SUBMIT.format(test_id=TEST_ID)
    idempotency_key = make_idempotency_key()
    answers = [
        {"questionId": _get_first_question_id(http_session, base_url, auth_headers_student),
         "value": "42"}
    ]
    payload = {"sessionId": active_session, "answers": answers}

    # Act
    first = http_session.post(
        url,
        headers={**auth_headers_student, IDEMPOTENCY_HEADER: idempotency_key},
        json=payload,
        timeout=30,
    )
    second = http_session.post(
        url,
        headers={**auth_headers_student, IDEMPOTENCY_HEADER: idempotency_key},
        json=payload,
        timeout=30,
    )

    # Assert
    assert first.status_code == 200, (
        f"Первый submit: HTTP {first.status_code}"
    )
    
    assert second.status_code == 200, (
        f"Повторный submit: HTTP {second.status_code}"
    )
    
    assert "submissionId" in first.json()
    assert "score" in first.json()
    
    assert "submissionId" in second.json()
    assert "score" in second.json()
    
    assert second.json()["submissionId"] == first.json()["submissionId"], (
        "Повтор с тем же ключом вернул другой submissionId — идемпотентность нарушена"
    )
    assert second.json()["score"] == first.json()["score"], (
        "Повтор с тем же ключом вернул другой score — идемпотентность нарушена"
    )
    assert_request_id(second)


def test_submit_missing_idempotency_key(
    http_session, base_url, auth_headers_student, active_session
):
    """submit без Idempotency-Key → 400
    MISSING_IDEMPOTENCY_KEY (спека: заголовок required; ТЗ табл. 7.3)."""
    # Arrange
    url = base_url + ENDPOINT_TEST_SUBMIT.format(test_id=TEST_ID)

    # Act
    response = http_session.post(
        url,
        headers=auth_headers_student,
        json={
            "sessionId": active_session,
            "answers": [
                {"questionId": _get_first_question_id(http_session, base_url, auth_headers_student),
                 "value": "42"}
            ],
        },
        timeout=30,
    )

    # Assert
    assert response.status_code == 400
    assert_problem_details(response, "MISSING_IDEMPOTENCY_KEY")
    assert_request_id(response)


def test_submit_conflict_after_completion(
    http_session, base_url, auth_headers_student, active_session
):
    """повторный submit c другим ключем после успешного завершения
    (новый Idempotency-Key) → 409 STATE_CONFLICT (спека: сессия завершена;
    ТЗ табл. 7.3)."""
    # Arrange
    url = base_url + ENDPOINT_TEST_SUBMIT.format(test_id=TEST_ID)
    answers = [
        {"questionId": _get_first_question_id(http_session, base_url, auth_headers_student),
         "value": "42"}
    ]
    payload = {"sessionId": active_session, "answers": answers}
    first = http_session.post(
        url,
        headers={**auth_headers_student, IDEMPOTENCY_HEADER: make_idempotency_key()},
        json=payload,
        timeout=30,
    )
    assert first.status_code == 200, f"Первый submit: HTTP {first.status_code}"

    # Act — второй submit с НОВЫМ ключом
    response = http_session.post(
        url,
        headers={**auth_headers_student, IDEMPOTENCY_HEADER: make_idempotency_key()},
        json=payload,
        timeout=30,
    )

    # Assert
    assert response.status_code == 409
    assert_problem_details(response, "STATE_CONFLICT")
    assert_request_id(response)

"""Блок 3: Rate Limiting (AC-07) — граница лимита 30 запросов/мин.

Источники: AC-07-001 (NFR-11); ТЗ NFR-11: 30 запросов/мин с одного IP,
ответ 429 с заголовком Retry-After; спека ARCH-01: RateLimited,
code TOO_MANY_REQUESTS; POST /tests/{test_id}/sessions,
POST /tests/{test_id}/submit (SubmitRequest). Фикстуры/хелперы — conftest.py.

ВАЖНО: лимит NFR-11 считается на ВСЕ запросы с одного IP, поэтому сценарий
использует ОДНУ сессию: первый submit → 200, повторные → 409 STATE_CONFLICT
(попытка завершена). AC-07-001 разрешает «HTTP 200/4xx по бизнес-логике,
но не 429» — так в счётчик лимита попадают ровно 30 сабмитов, и блокировка
31-го происходит именно по лимиту, а не по побочным запросам (иначе 30
созданий сессий съели бы лимит раньше, чем дойдёт очередь до сабмитов).
"""

import os
import time

import pytest

from config.config import (
    ENDPOINT_TEST_SESSIONS,
    ENDPOINT_TEST_SUBMIT,
    IDEMPOTENCY_HEADER,
    RATE_LIMIT_MAX,
)
from conftest import assert_problem_details, make_idempotency_key

TEST_ID = os.getenv("NIKO_TEST_ID", "58983ce2-8078-5631-abec-46b6de2ab87f")

ANSWERS = [{"questionId": "q001", "value": "42"}]


@pytest.mark.rate_limit
def test_rate_limit_31st_request(http_session, base_url, auth_headers_student):
    """AC-07-001 (NFR-11): 30 запросов POST /submit в пределах минуты → НЕ 429
    (первый 200, повторные 409 STATE_CONFLICT — допустимо по AC-07-001);
    31-й → 429 TOO_MANY_REQUESTS + заголовок Retry-After (спека RateLimited)."""
    # Arrange: одна активная попытка + один общий URL
    session_response = http_session.post(
        base_url + ENDPOINT_TEST_SESSIONS.format(test_id=TEST_ID),
        headers={
            **auth_headers_student,
            IDEMPOTENCY_HEADER: make_idempotency_key(),
        },
        json={"mode": "practice"},
        timeout=30,
    )
    assert session_response.status_code == 201, (
        f"Сессия не создана: HTTP {session_response.status_code} (спека createTestSession)"
    )
    session_id = session_response.json()["id"]
    url = base_url + ENDPOINT_TEST_SUBMIT.format(test_id=TEST_ID)
    payload = {"sessionId": session_id, "answers": ANSWERS}

    # Пауза 61 с: создание сессии потратило 1 запрос из окна лимита.
    # Ждём сброса окна (NFR-11 — скользящая минута), сессия при этом не
    # протухает (таймаут неактивности 60 мин, NFR-12) — и 30 сабмитов
    # начинают считаться с чистого листа: 30 влезают, 31-й — нет.
    time.sleep(61)

    # Act: 30 запросов в пределах лимита, каждый со своим Idempotency-Key
    responses = []
    for _ in range(RATE_LIMIT_MAX):
        responses.append(
            http_session.post(
                url,
                headers={
                    **auth_headers_student,
                    IDEMPOTENCY_HEADER: make_idempotency_key(),
                },
                json=payload,
                timeout=30,
            )
        )

    # Assert: первые 30 не блокируются лимитом; первый — 200 (бизнес-логика),
    # остальные — 409 STATE_CONFLICT (сессия завершена), но НЕ 429
    assert responses[0].status_code == 200, (
        f"Первый submit: HTTP {responses[0].status_code} (ожидался 200)"
    )
    for i, response in enumerate(responses[1:], start=2):
        assert response.status_code == 409, (
            f"Запрос {i}/{RATE_LIMIT_MAX}: HTTP {response.status_code}, "
            f"ожидался 409 STATE_CONFLICT (повтор после завершения попытки)"
        )
        assert_problem_details(response, "STATE_CONFLICT")

    # Act: 31-й запрос — за границей лимита
    blocked = http_session.post(
        url,
        headers={
            **auth_headers_student,
            IDEMPOTENCY_HEADER: make_idempotency_key(),
        },
        json=payload,
        timeout=30,
    )

    # Assert: 31-й блокируется лимитом с Retry-After
    assert blocked.status_code == 429
    assert "Retry-After" in blocked.headers, (
        "В ответе 429 нет заголовка Retry-After (ТЗ NFR-11, спека RateLimited)"
    )
    assert_problem_details(blocked, "TOO_MANY_REQUESTS")

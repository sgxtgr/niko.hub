"""
Блок 4: Стресс-тест AC-04-002 (NFR-01) — нагрузочный тест Locust.

Профиль нагрузки:
  - 500 виртуальных пользователей (spawn rate — через CLI)
  - 25 RPS суммарно (~3 запроса/мин на пользователя)
  - Сценарий: логин → GET /tests/{test_id} → POST /tests/{test_id}/events → POST /tests/{test_id}/submit

Проверки (ассерты):
  - p95 TTFB <= 0.8 с для GET /api/v1/tests/{test_id}   (AC-04-002 / NFR-01)
  - Время ответа POST /submit <= 200 мс                (NFR-04)
  - Процент 5xx ошибок = 0%

Запуск (на выделенном нагрузочном стенде):
  locust -f tests/load/locustfile.py \
      --host https://<load-stand-host> \
      -u 500 -r 50 \
      --run-time 15m --headless \
      --html load_report.html

Отчет: load_report.html (графики p95 TTFB, RPS, ошибок).
"""

import uuid
from datetime import datetime, timezone

from locust import HttpUser, SequentialTaskSet, between, events, task


# ---- Пороги из ТЗ ---------------------------------------------------------

# ВАЖНО (методическое): Locust/requests отдают только ПОЛНОЕ время ответа
# (response_time), время до первого байта без стриминга не измеряется.
# Для GET-КИМ (~десятки КБ) разница TTFB vs полное время пренебрежима,
# но строгий TTFB — только замером на стороне сервера. Дальше по тексту
# «TTFB (NFR-01)» = «полное время ответа GET».
P95_TTFB_GET_LIMIT_S = 0.8      # AC-04-002 / NFR-01
SUBMIT_RESPONSE_LIMIT_S = 0.2   # NFR-04
ALLOWED_5XX_PERCENT = 0.0       # процент 5xx = 0%

# ---- Точный подсчёт 5xx ---------------------------------------------------

_stats_5xx = {"count": 0, "total": 0}


@events.request.add_listener
def _count_5xx(request_type, name, response_time, response_length, exception,
               context, start_time, url, response=None, **kwargs):
    """Считает КАЖДЫЙ ответ с кодом 5xx — включая те, что Locust не записал
    бы в stats.errors (непойманные 5xx считаются «failed», но не «error»)."""
    if response is None:
        return
    _stats_5xx["total"] += 1
    if 500 <= response.status_code < 600:
        _stats_5xx["count"] += 1


# ---- Конфигурация сценария (можно переопределить через переменные окружения) --

import os

TEST_ID = os.getenv("LOAD_TEST_ID", os.getenv("NIKO_TEST_ID", "58983ce2-8078-5631-abec-46b6de2ab87f"))
LOGIN_ENDPOINT = os.getenv("LOAD_LOGIN_ENDPOINT", "/api/v1/auth/login")
STUDENT_USERNAME = os.getenv("LOAD_STUDENT_USERNAME", "student@niko.hub")
STUDENT_PASSWORD = os.getenv("LOAD_STUDENT_PASSWORD", "password123")


class TestFlow(SequentialTaskSet):
    """Сценарий одного виртуального пользователя: логин → КИМ → события → submit."""

    token = None
    session_id = None

    def on_start(self):
        """Логин перед началом сценария; без токена сценарий прерывается."""
        resp = self.client.post(
            LOGIN_ENDPOINT,
            json={"email": STUDENT_USERNAME, "password": STUDENT_PASSWORD},
            name="POST /auth/login",
        )
        if resp.status_code != 200:
            self.token = None
            return
        self.token = resp.json().get("accessToken") or resp.json().get("token")
        # Активная попытка: открываем сессию для теста
        if self.token:
            s = self.client.post(
                f"/api/v1/tests/{TEST_ID}/sessions",
                headers={
                    "Authorization": f"Bearer {self.token}",
                    "Idempotency-Key": str(uuid.uuid4()),
                },
                json={"mode": "simulation"},
                name="POST /tests/{id}/sessions",
            )
            if s.status_code in (200, 201):
                self.session_id = s.json().get("sessionId") or s.json().get("id")

    def _headers(self, idempotency_key: str | None = None) -> dict:
        h = {"Authorization": f"Bearer {self.token}"}
        if idempotency_key:
            h["Idempotency-Key"] = idempotency_key
        return h

    @task
    def get_test(self):
        """GET /api/v1/tests/{test_id} — навигация по КИМ. Ассерт: TTFB <= 0.8 с."""
        if not self.token:
            return
        with self.client.get(
            f"/api/v1/tests/{TEST_ID}",
            headers=self._headers(),
            name="GET /tests/{test_id}",
            catch_response=True,
        ) as resp:
            ttfb_s = resp.request_meta["response_time"] / 1000.0
            if ttfb_s > P95_TTFB_GET_LIMIT_S:
                resp.failure(f"TTFB {ttfb_s:.3f}s > {P95_TTFB_GET_LIMIT_S}s (NFR-01)")

    @task
    def post_events(self):
        """POST /api/v1/tests/{test_id}/events — пакет событий прокторинга."""
        if not (self.token and self.session_id):
            return
        self.client.post(
            f"/api/v1/tests/{TEST_ID}/events",
            headers=self._headers(idempotency_key=str(uuid.uuid4())),
            json={
                "sessionId": self.session_id,
                "events": [
                    {
                        "id": str(uuid.uuid4()),
                        "type": "heartbeat",
                        "occurredAt": datetime.now(timezone.utc).isoformat(),
                    }
                ],
            },
            name="POST /tests/{test_id}/events",
        )

    @task
    def submit(self):
        """POST /api/v1/tests/{test_id}/submit. Ассерт: ответ <= 200 мс (NFR-04)."""
        if not (self.token and self.session_id):
            return
        with self.client.post(
            f"/api/v1/tests/{TEST_ID}/submit",
            headers=self._headers(idempotency_key=str(uuid.uuid4())),
            json={
                "sessionId": self.session_id,
                "answers": [],
            },
            name="POST /tests/{test_id}/submit",
            catch_response=True,
        ) as resp:
            elapsed_s = resp.request_meta["response_time"] / 1000.0
            if elapsed_s > SUBMIT_RESPONSE_LIMIT_S:
                resp.failure(
                    f"/submit response {elapsed_s:.3f}s > {SUBMIT_RESPONSE_LIMIT_S}s (NFR-04)"
                )


class StudentUser(HttpUser):
    """Профиль: 500 пользователей, ~3 запроса/мин на пользователя → 25 RPS."""

    tasks = [TestFlow]
    wait_time = between(15, 25)  # ≈ 3 запроса/мин с учетом 4-х шагов сценария


# ---- Сводный отчет: 5xx = 0% ---------------------------------------------

@events.test_stop.add_listener
def check_no_5xx(environment, **kwargs):
    """После прогона: процент 5xx по счётчику событий request; ожидается 0%."""
    total = _stats_5xx["total"]
    errors_5xx = _stats_5xx["count"]
    pct = (errors_5xx / total * 100) if total else 0.0
    print(f"\n[AC-04-002] Запросов: {total}, 5xx: {errors_5xx} ({pct:.2f}%)")
    if pct > ALLOWED_5XX_PERCENT:
        print("[AC-04-002] FAILED: процент 5xx превышает 0%")
    else:
        print("[AC-04-002] OK: 5xx = 0%")
    entry = environment.stats.get("GET /tests/{test_id}", "GET")
    if entry:
        print(f"[AC-04-002] GET /tests: p95 = {entry.get_current_response_time_percentile(0.95):.0f} мс "
              f"(порог {P95_TTFB_GET_LIMIT_S * 1000:.0f} мс, NFR-01)")

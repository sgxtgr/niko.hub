# NIKO.hub — QA Automation (Sprint 1: подготовка среды тестирования)

Автор: Аникина А.А., QA Automation, NIKO.hub.
Дедлайн спринта 1: **22.11**.

## Статус спринта 1

| Артефакт | Статус |
| :--- | :--- |
| `requirements.txt`, `pytest.ini` (маркеры, cov, html) | ✅ готово |
| `config/config.py` — константы ТЗ со ссылками на пункты | ✅ готово |
| `.env.example` — шаблон окружения | ✅ готово |
| `conftest.py` — фикстуры и хелперы (клиент, токены, RFC 9457) | ✅ готово |
| `scripts/run_tests.sh` / `run_tests.bat` — прогоны с изоляцией | ✅ готово |
| Тест-кейсы AC-01…AC-10 (`tests/docs/AC-XX-TEST-CASES.md`) | ✅ готово |
| **Тестовый код (`tests/test_*.py`)** | ⏳ **не написан — следующий этап** |

Среда тестирования подготовлена: тест-кейсы, константы и
хелперы готовы к реализации; сами тесты появятся следующим этапом
(см. «Go test»).

## Ground truth

- **ТЗ NIKO.hub v1.2** — единственный источник истины для требований.
- **openapi.yaml 0.1.0 (PR #78, Core Auth Service)** — фактический контракт
  бэкенда для auth-эндпоинтов. Где контракт расходится с ТЗ — фиксируется
  конфликт (см. «Противоречия ТЗ», №5–6).
- **PR [DATA-01]** — синтетические данные (CSV, seed 42).

Правила работы:

1. Не выдумываются URL, поля, коды ответов, которых нет в ТЗ / спеке.
2. Если чего-то нет в ТЗ — `НЕТ В ТЗ` + маркер `skip_spec` с причиной.
3. Все константы — в `config/config.py`, каждая со ссылкой на пункт ТЗ.
4. Моков нет — бэкенд считается работающим.
5. Код тестов — AAA-паттерн, docstring со ссылкой на ТЗ.
6. Противоречия фиксируются явно.


## Структура

```
niko_qa/
├── config/config.py       # константы ТЗ (НЕ фикстуры)
├── conftest.py            # фикстуры и хелперы (клиент, токены, RFC 9457)
├── pytest.ini             # маркеры: skip_backend, skip_spec, flaky, rate_limit
├── requirements.txt
├── scripts/run_tests.sh   # Linux/macOS
├── scripts/run_tests.bat  # Windows
├── tests/
│   ├── docs/              # AC-XX-TEST-CASES.md + ALL-TEST-CASES.md — ground truth
│   └── test_*.py          # ⏳ тестовый код — планируется
└── reports/               # артефакты прогонов (не коммитить)
```

## Маркеры

- `skip_backend` — эндпоинта нет в реализованном бэкенде (PR #78);
  тест будет написан, но пропускается до появления эндпоинта.
- `skip_spec` — контракта/поведения **нет в ТЗ v1.2** (эндпоинт есть в
  бэкенде, например `/auth/register`, `/admin/probe`), либо «unit-тест
  бэкенда, вне API-фреймворка». Причина — в docstring.
- `flaky` — нестабильный тест; отдельный прогон, не блокирует пайплайн.
- `rate_limit` — Rate Limiting (NFR-11); строго изолированный прогон.

## Противоречия ТЗ (зафиксировано)

1. **camelCase vs snake_case.** Разд. 7.2 требует camelCase, но единственная
   схема в ТЗ (SubmitRequest, разд. 7.7) использует snake_case (`question_id`).
   Тесты будут использовать snake_case по разд. 7.7. **Уточнить у тимлида.**
2. **`POST /classes` связан с FR-13**, хотя по содержанию это FR-14.
   Тестируется по табл. 7.2 (источник истины для маршрутов). **У тимлида.**
3. **Logout (FR-02).** В ТЗ точный код ответа не специфицирован; факт
   бэкенда (PR #78) — **204**. В кейсах зафиксировано 204.
4. **`/auth/refresh` отсутствует в табл. 7.2** при наличии NFR-10; в бэкенде
   (PR #78) реализован. Тесты — `skip_spec` (см. раздел про PR #78).
5. **Формат ошибок.** ТЗ разд. 7.2/7.4 требует RFC 9457
   (`application/problem+json`, type/title/status/detail/code); фактический
   бэкенд (PR #78) возвращает `{"error": {"code", "message"}}` с
   `application/json`. В conftest готовы оба хелпера: `assert_problem_details`
   (по ТЗ) и `assert_backend_error` (фактический, для skip_spec-тестов).
   **ТЗ-контрактные тесты будут красными до решения тимлида.**
6. **Cookie SameSite.** ТЗ NFR-10 + табл. 7.1 — `SameSite=Strict`; бэкенд
   (PR #78) выставляет `SameSite=Lax` (HttpOnly совпадает). **У тимлида.**

## Core Auth Service (PR #78, openapi.yaml 0.1.0)

Фактический контракт бэкенда (не входит в ТЗ v1.2):

- Эндпоинты: `POST /auth/register` (201, требует Idempotency-Key),
  `POST /auth/login` (200), `POST /auth/refresh` (200, cookie),
  `POST /auth/logout` (204), `GET /me`, `GET /admin/probe`,
  `GET /health/live`, `GET /health/ready`.
- Тело логина/регистрации: `{"email", "password"}` (поле `login` не
  используется — `_login` в conftest уже под это настроен).
- Ответ успеха: `{"access_token", "token_type": "Bearer",
  "expires_in": 1800, "user": {...}}`.
- Роли: `student, teacher, content_manager, admin, auditor` (в ТЗ — три роли,
  расхождение зафиксировано).
- Подтверждено кодом: bcrypt cost=12 (NFR-13 ✔), Access TTL 1800 с
  (NFR-09 ✔), Refresh TTL 7 дн (NFR-10 ✔).
- В PR #78 **нет**: `/tests/*`, `/classes*`, `/submissions/*/grade`,
  WS `/chat/stream`, seed-учёток — все связанные кейсы помечены `skip_backend`.

Тесты на эндпоинты вне ТЗ пока стоят с маркером `skip_spec`

## Нет в ТЗ (skip_spec до уточнения)

- Форматы тел: `CreateClassRequest` (FR-14), `ClassStats` (FR-12),
  `GradeRequest` (FR-10), КИМ/Question (FR-03/04), `ProctoringEvent` (FR-05).
- WS-протокол чата `/api/v1/chat/stream` (AC-08/FR-11) — не описан.
- `/admin/users` (FR-16) — эндпоинта нет; суррогат для RBAC — `/admin/probe`.
- Удаление ученика из класса (FR-15) — маршрута нет в табл. 7.2.
- Mock clock, Playwright, Locust, нагрузочный стенд — инфраструктура,
  запросить у DevOps (вместе с метриками PostgreSQL: `pg_stat_activity`,
  `pg_stat_database`).
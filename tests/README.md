# Статус

| Артефакт | Статус |
| :--- | :--- |
| `requirements.txt`, `pytest.ini` (маркеры, cov, html) | ✅ готово |
| `config/config.py` — константы со ссылками на ТЗ и спеку | ✅ готово |
| `.env.example` — шаблон окружения | ✅ готово |
| `conftest.py` — фикстуры и хелперы (RFC 9457, cookie) | ✅ готово |
| `scripts/run_tests.sh` / `run_tests.bat` — прогоны с изоляцией | ✅ готово |
| Тест-кейсы AC-01…AC-10 (`tests/docs/AC-XX-TEST-CASES.md`) | ✅ готово (сверены со спекой ARCH-01) |
| Сводная таблица `tests/docs/ALL-TEST-CASES.md` | ✅ готово |
| **Тестовый код (`tests/test_*.py`)** | ⏳ **не написан — следующий этап** |

## Ground truth

- **openapi.yaml (ARCH-01, version 1.0.0)** — ЕДИНСТВЕННЫЙ источник истины
для контрактов: URL, поля (camelCase), коды ответов, заголовки, cookie.
- **ТЗ NIKO.hub v1.2** — источник требований (FR/NFR/AC). При расхождении
ТЗ ↔ спека по контракту — приоритет у спеки, расхождение фиксируется здесь.
- **PR [DATA-01]** — синтетические данные (CSV, seed 42).

Правила работы:

1. Не выдумываются URL, поля, коды ответов, которых нет в спеке/ТЗ.
2. Если чего-то нет в спеке — `НЕТ В СПЕКЕ ARCH-01` + маркер `skip_spec`
с причиной в docstring.
3. Все константы — в `config/config.py`, со ссылками на ТЗ/спеку.
4. Моков нет — бэкенд считается работающим.
5. Код тестов — AAA-паттерн, docstring со ссылкой на ТЗ/спеку.
6. Противоречия и расхождения фиксируются явно (см. ниже).

## Установка

```bash
python -m venv .venv && source .venv/bin/activate   # Windows: .venv\Scripts\activate
pip install -r requirements.txt
cp .env.example .env                                 # заполнить реальными значениями
```

Заполнение `.env`:

- `NIKO_BASE_URL` — хост бэкенда (спека: server `/api/v1`; хост в спеке не задан — из выдачи среды).
- `NIKO_*_LOGIN/PASSWORD` — учётки из `profiles.csv` (PR [DATA-01]),
пароли — из выдачи среды.

## Запуск тестов

```bash
# Linux/macOS
bash scripts/run_tests.sh            # полный прогон: основные -> flaky -> rate_limit
bash scripts/run_tests.sh quick      # только основные тесты

# Windows
scripts\run_tests.bat                # полный прогон
scripts\run_tests.bat quick
```

Режимы: `full` (по умолчанию), `quick` (без flaky/rate_limit), `flaky`, `rate`
(изолированный Rate Limiting, NFR-11).

> Rate Limiting-тесты отправляют >30 запросов/мин и получают 429; в общем
> прогоне они «съедят» лимит для соседних тестов, поэтому всегда идут
> отдельным последним прогоном.

## Структура

```javascript
niko_qa/
├── config/config.py       # константы ТЗ/спеки (НЕ фикстуры)
├── conftest.py            # фикстуры и хелперы (RFC 9457, cookie)
├── pytest.ini             # маркеры: skip_backend, skip_spec, flaky, rate_limit
├── requirements.txt
├── scripts/run_tests.sh   # Linux/macOS
├── scripts/run_tests.bat  # Windows
├── tests/
│   ├── docs/              # AC-XX-TEST-CASES.md + ALL-TEST-CASES.md — ground truth
│   └── test_*.py          # ⏳ тестовый код — планируется (см. «Go test»)
└── reports/               # артефакты прогонов (не коммитить)
```

## Маркеры

- `skip_spec` — контракта/поведения **нет в спеке ARCH-01** (например,
`POST /auth/register`, `GET /me`, `GET /admin/probe`, формат WS-кадров,
код 504) либо проверка вне API-фреймворка. Причина — в docstring.
- `skip_backend` — (резерв) эндпоинт есть в спеке, но не реализован в текущем
бэкенде; пропускается до появления.
- `flaky` — нестабильный тест; отдельный прогон, не блокирует пайплайн.
- `rate_limit` — Rate Limiting (NFR-11); строго изолированный прогон.

## Закрытые спекой ARCH-01 конфликты (ранее зафиксированные, сняты)

1. **camelCase vs snake_case** — закрыто: спека требует camelCase
(`accessToken`, `sessionId`, `questionId`, `inviteCode` и т.д.).
2. **Формат ошибок** — закрыто: везде RFC 9457, `application/problem+json`,
Problem (`type/title/status/detail/code/errors`). Хелпер в conftest —
только `assert_problem_details`.
3. **Cookie SameSite** — закрыто: `refresh_token` с `HttpOnly, Secure,
SameSite=Strict, Path=/api/v1/auth`, срок до 7 суток (ТЗ NFR-10 ✔).

## Оставшиеся расхождения ТЗ ↔ спека (контракт — по спеке)

1. **429 код ошибки.** ТЗ табл. 7.3 — `TOO_MANY_REQUEST`; спека —
`TOO_MANY_REQUESTS`. Тесты используют форму спеки.
2. **Лимит пакета КИМ.** ТЗ NFR-15 — 2 МБ (2 097 152); спека `POST /tests` —
2 000 000 байт с декодированными медиаданными. Тесты используют спеку
(`BODY_LIMIT_BYTES = 2_000_000`).
3. **`POST /auth/refresh`.** В ТЗ табл. 7.2 отсутствует (были только
login/logout); в спеке есть — тестируется по спеке.
4. **Отрицательный балл при ручной проверке.** ТЗ табл. 7.3 (пример 422) vs
спека `GradeRequest.score minimum 0` → 400 `VALIDATION_ERROR`. Превышение
`Criterion.maxScore` — 422 `BUSINESS_LOGIC_VIOLATION` (спека).
5. **`POST /classes` ↔ FR-13/FR-14.** Табл. 7.2 связывает маршрут с FR-13,
по содержанию — FR-14; в спеке — createClass (teacher). Тестируется по спеке.
6. **Роли.** ТЗ разд. 3.1.1 — «Ученик/Учитель/Администратор»; спека —
`student/teacher/admin` (+ `auditor` на отдельном шлюзе `/audit/*`,
который не принимает JWT платформы).
7. **Код 504 `LLM_GATEWAY_TIMEOUT`** есть в ТЗ табл. 7.3, но отсутствует в
спеке (для чата описаны 400/401/403/429/500) — skip_spec до появления.

## НЕТ В СПЕКЕ ARCH-01 (skip_spec)

- Формат кадров WS чата — «задаётся контрактом ИИ-чата отдельно» (спека, `GET /chat/stream`). HTTP-часть (билеты `POST /chat/tickets`, рукопожатие) есть и тестируется.
- Mock clock, Playwright, Locust/JMeter, нагрузочный стенд, мок-сервер LLM — инфраструктура; метрики PostgreSQL (`pg_stat_activity`, `pg_stat_database`) — запросить у DevOps.

## Реестр операций (спека ARCH-01)

Auth: `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`.
Tests: `GET /tests/{test_id}` (+query `sessionId`),
`GET /tests/{test_id}/versions/{version_id}/assets/{asset_path}`,
`POST /tests/{test_id}/sessions`, `GET /tests/{test_id}/sessions/{session_id}`,
`GET .../questions/{question_id}/explanation`, `POST /tests/{test_id}/submit`,
`POST /tests/{test_id}/events` (202).
Submissions: `GET /submissions/{sub_id}`, `GET /submissions/{sub_id}/review`,
`GET /submissions/{sub_id}/events`, `POST /submissions/{sub_id}/grade`.
Recommendations: `GET /recommendations`.
Classes: `POST /classes` (201), `GET /classes`, `POST /classes/join`,
`GET /classes/{class_id}/students`, `DELETE /classes/{class_id}/students/{student_id}`
(FR-15 — теперь есть маршрут!), `GET /classes/{class_id}/submissions`,
`GET /classes/{class_id}/stats`.
Admin: `GET /users` (фильтр `role`), `PATCH /users/{user_id}/status`,
`POST /tests` (импорт КИМ, лимит 2 000 000 байт), `POST /tests/{test_id}/versions`.
Chat: `POST /chat/tickets` (билет 60 с), `GET /chat/stream` (WS,
`niko.chat.v1`). Audit (отдельный контур, auditor): `GET /audit/logs`.

## Синтетические данные (PR [DATA-01], seed 42)

| Файл | Поля | Использование |
| :--- | :--- | :--- |
| `profiles.csv` | `email`, `role` | Учётки для `.env` (`NIKO_*_LOGIN`) |
| `classes.csv` | `class_id` | `GET /classes/{class_id}/stats` и др. |
| `sessions.csv` | `test_id` | `GET /tests/{test_id}`, `sessions`, `submit`, `events` |
| `attempts.csv` | `sub_id` | `GET /submissions/{sub_id}`, `review`, `grade` |

Идентификаторы детерминированы (seed 42) — стабильны между прогонами, можно ссылаться в баг-репортах. Паролей в CSV нет — из выдачи среды.
# ALL-TEST-CASES — сводная таблица (NIKO.hub QA Automation)

Ground truth: спека ARCH-01 (openapi.yaml 1.0.0 — контракты) + ТЗ v1.2
(требования) + PR [DATA-01] (данные). Расхождения ТЗ↔спеки — в README.

Легенда статуса: 

**auto** — автоматизируется (Pytest) 

**manual** — ручной прогон 

**skip_spec** — нет в спеке ARCH-01

**blocked** — ждёт инфраструктуру/стенд 

⏳ тестовый код ещё не написан.

| AC | Кейс | Проверяет (ТЗ) | Метод | Статус |
| :--- | :--- | :--- | :--- | :--- |
| AC-01 | AC-01-001 | FR-01 логин, JWT, cookie (NFR-09/10) | API | auto |
| AC-01 | AC-01-002 | FR-03/04 КИМ без эталонов | API | auto |
| AC-01 | AC-01-003 | FR-07/09 сессия, автозавершение, автопроверка ≤200 мс (NFR-04) | API | auto (flaky-замер) |
| AC-01 | AC-01-004 | FR-10 review + grade, 400/422 | API | auto |
| AC-01 | AC-01-005 | FR-14 класс + инвайт-код, join, идемпотентность | API | auto |
| AC-01 | AC-01-006 | FR-02 logout 204, удаление cookie, 401 после | API | auto |
| AC-02 | AC-02-001 | NFR-05 автосохранение 5 с | UI | manual |
| AC-02 | AC-02-002 | FR-06 offline 15 мин (приём ≤15 мин после deadlineAt) | UI | manual |
| AC-02 | AC-02-003 | FR-06/07/09 доставка ответов, идемпотентность | API | auto |
| AC-02 | AC-02-004 | NFR-11 легальная отправка не блокируется | API | auto (rate_limit) |
| AC-03 | AC-03-001 | FR-05 фиксация фокуса, метка времени | UI | manual |
| AC-03 | AC-03-002 | FR-05 events → 202, 400 без Idempotency-Key | API | auto |
| AC-03 | AC-03-003 | 401 на events без токена | API | auto |
| AC-03 | AC-03-004 | FR-05 отчёт учителю (GET /submissions/{id}/events) | API | auto |
| AC-04 | AC-04-001 | NFR-01 smoke GET, TTFB-ориентир | API | auto (flaky) |
| AC-04 | AC-04-002 | NFR-01 p95 ≤0,8 с @500 VU | Нагрузка | blocked (стенд, Locust) |
| AC-04 | AC-04-003 | NFR-16 ≤100 коннектов к СУБД | Нагрузка | blocked (метрики PostgreSQL у DevOps) |
| AC-05 | AC-05-001 | NFR-02 LCP ≤2,0 с | Инструментальный | manual |
| AC-05 | AC-05-002 | Эталонные условия разд. 6.1 | Чек-лист ПМИ | manual |
| AC-06 | AC-06-001 | Ученик → 403 на /classes/{id}/stats (FR-12) | API | auto |
| AC-06 | AC-06-002 | Ученик → 403 на /submissions/{id}/grade (FR-10) | API | auto |
| AC-06 | AC-06-003 | Ученик → 403 на GET /users (FR-16) | API | auto |
| AC-06 | AC-06-004 | Учитель → 200 на свои методы (регрессия) | API | auto |
| AC-06 | AC-06-005 | Аноним → 401 (не 403) | API | auto |
| AC-07 | AC-07-001 | NFR-11 граница 30/31 → 429 | API | auto (rate_limit) |
| AC-07 | AC-07-002 | 429 + Retry-After + TOO_MANY_REQUESTS (RFC 9457) | API | auto (rate_limit) |
| AC-07 | AC-07-003 | Снятие лимита через 60 с | API | auto (rate_limit, flaky) |
| AC-07 | AC-07-004 | 400 MISSING_IDEMPOTENCY_KEY вместо 429 | API | auto (rate_limit) |
| AC-08 | AC-08-001 | FR-11 билет на WS (201, 60 с) | API | auto |
| AC-08 | AC-08-002 | FR-11 WS-handshake (101, niko.chat.v1) | API | частично auto (кадры — skip_spec) |
| AC-08 | AC-08-003 | NFR-03 ответ LLM ≤15,0 с | Демонстрация | частично manual (кадры — skip_spec) |
| AC-08 | AC-08-004 | NFR-03 таймаут, заглушка; 504 — НЕТ В СПЕКЕ | manual | manual + skip_spec |
| AC-08 | AC-08-005 | NFR-18 500 WS без деградации | Нагрузка | blocked (стенд) |
| AC-09 | AC-09-001 | NFR-14 плеер @1280×720 | UI | manual |
| AC-09 | AC-09-002 | NFR-14 дашборд @1280×720 | UI | manual |
| AC-09 | AC-09-003 | NFR-17 контраст WCAG 2.1 AA | Инструментальный | manual |
| AC-10 | AC-10-001 | AC-10 422 на дубли ID вопросов/критериев | API | auto (admin) |
| AC-10 | AC-10-002 | 400 VALIDATION_ERROR на несоответствие схеме | API | auto (admin) |
| AC-10 | AC-10-003 | 201 на валидный КИМ; лимит 2 000 000 байт (NFR-15) | API | auto (admin) |
| AC-10 | AC-10-004 | Смежно: 400 на нарушение SubmitRequest | API | auto |
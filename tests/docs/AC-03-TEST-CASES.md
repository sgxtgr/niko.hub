# AC-03 — Прокторинг: фиксация переключения вкладок

**Проверяемое условие (ТЗ табл. 8.1):** в режиме «Симуляция» фиксируется 100 %
фактов переключения вкладок/сворачивания окна; логи отображаются у учителя.
**Связанные требования:** FR-05. **Метод по ТЗ:** ручная демонстрация /
автоматизированный UI-тест (Selenium/Playwright).

> Контракты событий теперь есть в спеке ARCH-01: `POST /tests/{test_id}/events`
> (202, `ProctorEventBatch{sessionId, events[]}`), отчёт учителю —
> `GET /submissions/{sub_id}/events`. Формат `ProctorEvent{id, type,
> occurredAt}` больше не «НЕТ В ТЗ».

---

## AC-03-001 — Фиксация потери фокуса (FR-05, UI)

- **Предусловия:** ученик в режиме «Симуляция», попытка активна (спека:
события относятся к собственной попытке в режиме simulation).
- **Шаги:**

1. Переключиться на другую вкладку / свернуть окно несколько раз.
2. Завершить попытку (`submit`); учитель открывает отчёт.

- **Ожидаемый результат:** каждое событие зафиксировано и отражается в отчёте
учителя **с меткой времени** (`occurredAt`, спека; FR-05).
- **Статус:** manual — `@pytest.mark.skip(reason="manual: нужен браузер (Playwright НЕТ В ТЗ)")`.

## AC-03-002 — Отправка пакета событий на сервер (API-часть)

- **Предусловия:** ученик авторизован; активная попытка simulation (`sessionId`
из `TestSession`); `test_id` — из sessions.csv (PR [DATA-01]).
- **Шаги:**

1. `POST /api/v1/tests/{test_id}/events` с `ProctorEventBatch{sessionId,
   events:[{id (uuid), type, occurredAt}]}` и `Idempotency-Key` (спека
   submitProctorEvents). `type` — из enum спеки: `visibility_hidden`,
   `blur`, `clipboard_blocked`, `heartbeat`.
2. Проверить: HTTP **202**, тело `ProctorEventsAccepted{accepted}` —
   количество принятых событий (спека; асинхронная обработка — Event Bus,
   ТЗ табл. 7.1).
3. Проверить: `X-Request-Id` в ответе (спека XRequestId).
4. Негатив: без `Idempotency-Key` → 400 `MISSING_IDEMPOTENCY_KEY`
   (спека BadRequest; табл. 7.3, разд. 7.2).
5. Негатив: пустой `events` (minItems 1) → 400 `VALIDATION_ERROR` (спека).

- **Ожидаемый результат:** события приняты асинхронно, дедупликация по `id`
события (спека, description).
- **Статус:** auto. Эндпоинт есть в спеке — `skip_backend` и `skip_spec`
(структура тела) сняты.

## AC-03-003 — События не принимаются без авторизации

- **Предусловия:** токен отсутствует/просрочен.
- **Шаги:**

1. `POST /api/v1/tests/{test_id}/events` без Bearer-токена.
2. Проверить: HTTP 401 `UNAUTHORIZED_ACCESS` (спека Unauthorized; табл. 7.3).

- **Ожидаемый результат:** анонимная отправка событий отклонена.
- **Статус:** auto. Эндпоинт есть в спеке — `skip_backend` снят.

## AC-03-004 — Отчёт о прокторинге у учителя (API-часть FR-05)

- **Предусловия:** учитель авторизован; `sub_id` — из attempts.csv (PR [DATA-01]);
  автор работы состоит в классе учителя (спека, description).
- **Шаги:**

1. `GET /api/v1/submissions/{sub_id}/events?limit=&offset=` → 200:
   `{events:[ProctorEvent], limit, offset, total}` (спека listSubmissionEvents;
   offset-пагинация — ТЗ табл. 7.1).
2. Проверить: каждое событие содержит `id`, `type`, `occurredAt`; метки времени
   в ISO 8601 UTC (ТЗ разд. 7.2).
3. Негатив: ученик (не teacher) → 403 `INSUFFICIENT_PERMISSIONS` (спека
   Forbidden, x-roles: teacher — пересекается с AC-06).

- **Ожидаемый результат:** отчёт доступен владельцу класса с полными событиями
и метками времени (FR-05).
- **Статус:** auto.

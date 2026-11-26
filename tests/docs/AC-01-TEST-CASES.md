# AC-01 — Критический базовый сценарий (End-to-End)

**Проверяемое условие (ТЗ табл. 8.1):** реализованы 100 % критических функциональных
требований базового сценария тестирования, управления классами и автоматической
проверки. Метод: прохождение ПМИ (E2E) без блокирующих и критических дефектов.
**Связанные требования:** FR-01, FR-02, FR-04, FR-07, FR-09, FR-10, FR-13.

> Контракты — по спеке ARCH-01 (openapi.yaml 1.0.0), camelCase, ошибки RFC 9457.

---

## AC-01-001 — Авторизация и выдача JWT (FR-01)

- **Предусловия:** учётки ученика/учителя заведены в среде (см. `.env`).
Источник: profiles.csv (PR [DATA-01], seed 42).
- **Шаги:**

1. `POST /api/v1/auth/login` с телом `LoginRequest{email, password}` (Arrange/Act).
2. Проверить ответ (Assert): HTTP 200, `AuthResponse{accessToken, expiresIn, user}`.

- **Ожидаемый результат:** HTTP 200; `accessToken` — JWT; `expiresIn = 1800`
(NFR-09, const в спеке); `user{id, email, displayName, role, isActive}`;
cookie `refresh_token` с атрибутами `HttpOnly, Secure, SameSite=Strict,
Path=/api/v1/auth `(NFR-10; спека Set-Cookie); в ответе есть `X-Request-Id`
(ТЗ табл. 7.1; спека XRequestId).
- **Статус:** auto (ready), если данные заполнены в `.env`.

## AC-01-002 — Получение безопасного представления КИМ (FR-03/FR-04)

- **Предусловия:** ученик авторизован; `test_id` — из sessions.csv (PR [DATA-01]).
- **Шаги:**

1. `GET /api/v1/tests/{test_id}` с Bearer-токеном ученика (role student).
2. Проверить: HTTP 200, `Test{id, versionId, title, questions[], assets?}`,
`Content-Type: application/json`, `X-Request-Id` (спека getTest).
3. Структурно: каждый `Question{id, type(short|extended), prompt, topic,
maxScore}`; `type` соответствует спеке.

- **Ожидаемый результат:** представление КИМ **исключает эталоны и закрытые
критерии** (спека, description getTest) — правильных ответов нет (FR-04);
с query `sessionId` возвращается закреплённая версия попытки.
- **Статус:** auto. Эталоны: `GET .../questions/{question_id}/explanation` —
в practice доступен во время попытки, в simulation — только после финальной
проверки (спека; FR-03/FR-04).

## AC-01-003 — Сессия, автозавершение по таймеру и автопроверка (FR-07 + FR-09)

- **Предусловия:** ученик авторизован; `test_id` — из sessions.csv (PR [DATA-01]).
Mock clock **НЕТ В ТЗ/спеке** → реальный таймер.
- **Шаги:**

1. `POST /api/v1/tests/{test_id}/sessions` с `StartSessionRequest{mode:
"simulation"} `и `Idempotency-Key` → 201 `TestSession{id, testId,
versionId, mode, status, startedAt, deadlineAt}` (спека startTestSession).
2. По `deadlineAt` система завершает попытку (таймер вызывает ту же операцию,
что и ручная отправка — спека, description submitTest).
3. `POST /api/v1/tests/{test_id}/submit` с `SubmitRequest{sessionId,
answers[{questionId, value}]} `и `Idempotency-Key` → 200 `Submission{id,
sessionId, submittedAt, score, gradingStatus}` (FR-07, FR-09).
4. Повторный `submit` → 409 `STATE_CONFLICT` (спека Conflict; после
серверного окна приёма — спека).
5. Замер автопроверки ≤ 200 мс (NFR-04).

- **Ожидаемый результат:** попытка завершена автоматически, первичные баллы
начислены без учителя (FR-09); повторная отправка отклонена 409.
- **Статус:** auto; замер NFR-04 — flaky (зависит от нагрузки среды).

## AC-01-004 — Ручная проверка развёрнутых ответов (FR-10)

- **Предусловия:** учитель авторизован; `sub_id` — из attempts.csv (PR [DATA-01]);
автор работы состоит в классе учителя (спека x-roles + description).
- **Шаги:**

1. `GET /api/v1/submissions/{sub_id}/review` → 200 `AnswersForReview{
submissionId, answers[{questionId, value, criteria[]}]}` (спека
getSubmissionForReview).
2. `POST /api/v1/submissions/{sub_id}/grade` с `GradeRequest{grades[{
questionId, criterionId, score}]} `и `Idempotency-Key` → 200 `Submission`
(спека gradeSubmission; баллы сохраняются с пересчётом суммы — FR-10).
3. Негатив: `score < 0` → **400 VALIDATION_ERROR** (спека: score minimum 0,
InvalidRequest). РАСХОЖДЕНИЕ С ТЗ: табл. 7.3 пример 422
BUSINESS_LOGIC_VIOLATION для отрицательного балла — контракт спеки
приоритетнее, зафиксировано в README.
4. Негатив: превышение `Criterion.maxScore` → 422 `BUSINESS_LOGIC_VIOLATION`
(спека: сервер проверяет максимум по версии КИМ).

- **Ожидаемый результат:** баллы сохранены в БД, итоговая сумма пересчитана (FR-10).
- **Статус:** auto.

## AC-01-005 — Генерация класса и инвайт-кода (FR-14 / табл. 7.2: FR-13)

- **Предусловия:** учитель авторизован (x-roles: teacher). Противоречие ТЗ
(табл. 7.2 связывает `POST /classes` с FR-13) зафиксировано в README.
- **Шаги:**

1. `POST /api/v1/classes` с `CreateClassRequest{name}` (1–120 симв.) и
`Idempotency-Key` → 201 `Class{id, name, inviteCode}` (спека createClass).
2. Проверить: `inviteCode` соответствует паттерну `^[A-Z0-9]{8,32}$` (спека).
3. Идемпотентность: повтор с тем же ключом и другим телом → 409
`STATE_CONFLICT` (спека Conflict: «повторное использование ключа с другим
запросом»); повтор с тем же телом → сохранённый результат (24 ч, ТЗ 7.2).
4. Позитивная связка: ученик `POST /classes/join` с `JoinClassRequest{
inviteCode} `→ 200 `ClassMembership{classId, joinedAt}` (FR-14).

- **Ожидаемый результат:** класс создан, инвайт-код уникален и валиден по паттерну.
- **Статус:** auto.

## AC-01-006 — Выход из системы (FR-02)

- **Предусловия:** пользователь авторизован.
- **Шаги:**

1. `POST /api/v1/auth/logout` с Bearer-токеном.
2. Проверить: HTTP **204**, тело отсутствует (спека logout; точный код в ТЗ
не специфицирован — факт из спеки).
3. Проверить `Set-Cookie`: удаление `refresh_token` (тот же Path,
Max-Age=0 — спека).
4. Попытка доступа к защищённому эндпоинту прежним токеном → 401
`UNAUTHORIZED_ACCESS` (инвалидация сессии, FR-02; табл. 7.3/спека).

- **Ожидаемый результат:** сессия отозвана, refresh-cookie уничтожена,
access-токен отклоняется.
- **Статус:** auto.
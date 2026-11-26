# AC-06 — RBAC: блокировка доступа ученика к методам учителя/админа

**Проверяемое условие (ТЗ табл. 8.1):** доступ учетных записей с ролью
«Ученик» к API-методам просмотра статистики классов, ручной проверки и
администрирования надёжно заблокирован — сервер возвращает HTTP 403.
**Связанные требования:** FR-10, FR-12, FR-15/FR-16. **Метод:**
автоматизированное тестирование контрактов API (Pytest).

> Все три категории эндпоинтов есть в спеке ARCH-01 с явными `x-roles`
> (teacher/admin) → ожидаемый ответ для ученика — 403 `INSUFFICIENT_PERMISSIONS`
> (RFC 9457, спека Forbidden; ТЗ табл. 7.3). Проверка роли дополняется
> проверкой доступа к конкретному ресурсу (спека, info.description).

---

## AC-06-001 — Ученик → GET /classes/{class_id}/stats = 403

- **Предусловия:** ученик авторизован; `class_id` — из classes.csv (PR [DATA-01]).
- **Шаги:**

1. `GET /api/v1/classes/{class_id}/stats` с Bearer-токеном **ученика**.
2. Проверить: HTTP 403 (AC-06; x-roles спеки: teacher).
3. Проверить тело: `application/problem+json`, обязательные поля
(type, title, status, detail, code), `code = INSUFFICIENT_PERMISSIONS`
(спека Forbidden; ТЗ табл. 7.3).

- **Ожидаемый результат:** 403, код `INSUFFICIENT_PERMISSIONS`.
- **Статус:** auto. Эндпоинт есть в спеке — `skip_backend` снят.

## AC-06-002 — Ученик → POST /submissions/{sub_id}/grade = 403

- **Предусловия:** ученик авторизован; `sub_id` — из attempts.csv (PR [DATA-01]).
- **Шаги:**

1. `POST /api/v1/submissions/{sub_id}/grade` с Bearer-токеном **ученика**,
с заголовком `Idempotency-Key` (спека требует его обязательно) и телом
`GradeRequest{grades:[{questionId, criterionId, score}]}`.
2. Проверить: HTTP 403, `code = INSUFFICIENT_PERMISSIONS` (AC-06, FR-10;
x-roles: teacher).

- **Ожидаемый результат:** 403 независимо от тела запроса — проверка RBAC,
а не валидации.
- **Статус:** auto. Эндпоинт есть в спеке — `skip_backend` снят.

## AC-06-003 — Ученик → администрирование (GET /users) = 403

- **Предусловия:** ученик авторизован.
- **Шаги:**

1. `GET /api/v1/users` с Bearer-токеном **ученика**.
2. Проверить: HTTP 403 `INSUFFICIENT_PERMISSIONS` (AC-06; x-roles: admin;
спека listUsers; ТЗ FR-16).

- **Ожидаемый результат:** 403 (AC-06).
- **Статус:** auto. Эндпоинт администрирования **есть в спеке ARCH-01**
(`GET /users`, фильтр `role`) — ранее использованный суррогат `GET /admin/probe`
**НЕТ В СПЕКЕ ARCH-01** (был в PR #78), тесты на него — skip_spec.

## AC-06-004 — Контроль: учитель → свои методы = 200 (регрессия RBAC)

- **Предусловия:** учитель авторизован; `class_id` — из classes.csv,
`sub_id` — из attempts.csv (PR [DATA-01]).
- **Шаги:**

1. `GET /api/v1/classes/{class_id}/stats` с токеном **учителя** → 200
`ClassStats{classId, studentCount, averageScore, topics[]}` (спека
getClassStats; FR-12).
2. `POST /api/v1/submissions/{sub_id}/grade` с токеном учителя и
`GradeRequest` → 200 `Submission` (спека gradeSubmission; FR-10).

- **Ожидаемый результат:** учитель не блокируется своими же методами
(защита от ложных 403).
- **Статус:** auto. Эндпоинты есть в спеке — `skip_backend` снят.

## AC-06-005 — Без токена → 401 (а не 403)

- **Предусловия:** токен отсутствует.
- **Шаги:**

1. `GET /api/v1/classes/{class_id}/stats` без Bearer-токена.
2. Проверить: HTTP 401 `UNAUTHORIZED_ACCESS` (спека Unauthorized; табл. 7.3).

- **Ожидаемый результат:** аноним получает 401, аутентифицированный ученик —
403: коды не смешиваются.
- **Статус:** auto. Эндпоинт есть в спеке — `skip_backend` снят.
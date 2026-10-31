# Что нужно согласовать по API (для Конкина А.М. и Васильева Н.Г.)

В реестре операций ТЗ v1.2 (табл. 7.2) для кабинета учителя и администратора есть только три метода:
`POST /classes`, `GET /classes/{class_id}/stats`, `POST /submissions/{sub_id}/grade`
(плюс `POST /auth/login`, `POST /auth/logout`). Для работающего интерфейса этого мало.
Ниже — методы, которые фронтенд **предложил** (в `src/api/endpoints.ts` помечены `ПРЕДЛОЖЕНО`).
Пока их нет в `openapi.yaml`, они работают только на моках. Нужно либо согласовать их, либо сказать, как делать иначе.

Соглашения те же, что в ТЗ 7.2: camelCase, ISO 8601 UTC, Bearer JWT, `Idempotency-Key` на POST,
ошибки RFC 9457 с полем `code`, пагинация `limit`/`offset` и ответ `{ items, total, limit, offset }`.

| # | Метод | Зачем | Требование | Роли |
|---|-------|-------|------------|------|
| 1 | `GET /classes` | список классов учителя | FR-14 | teacher, admin |
| 2 | `DELETE /classes/{classId}` | удаление класса (с двухшаговым подтверждением) | ТЗ 4.2.2 | teacher, admin |
| 3 | `GET /classes/{classId}/students` | состав класса | FR-15 | teacher, admin |
| 4 | `DELETE /classes/{classId}/students/{studentId}` | убрать ученика из класса, история остаётся | FR-15 | teacher, admin |
| 5 | `GET /classes/{classId}/proctoring-events?type=&limit=&offset=` | журнал прокторинга в кабинете учителя | FR-05, AC-03 | teacher, admin |
| 6 | `GET /submissions?status=pending\|checked&limit=&offset=` | очередь работ на ручную проверку | FR-10 | teacher, admin |
| 7 | `GET /admin/users?role=&status=&q=&limit=&offset=` | список пользователей с фильтром по ролям | FR-16 | admin |
| 8 | `PATCH /admin/users/{id}` `{ "status": "active"\|"blocked" }` | блокировка одной учётной записи | FR-16 | admin |
| 9 | `POST /admin/users/bulk-status` `{ "ids": [...], "status": "..." }` | пакетные операции (ТЗ 4.2.3) | FR-16 | admin |
| 10 | `GET /admin/logs?level=&service=&limit=&offset=` | системные логи | ТЗ 4.2.3 | admin |

## Формы данных, на которые рассчитан интерфейс

Полные типы — `src/api/types.ts`. Главное:

- **Работа на проверку** (`Submission`): `id, studentName, taskNumber, taskTitle, answerText, submittedAt,
  criteria[{id,title,description,maxScore}], checkStatus: "pending"|"checked", scores|null, totalScore|null, maxScore`.
  Критерии приходят **вместе с работой** (иначе экран проверки не поместится на один экран, ТЗ 4.2.2).
- **Оценка** (`POST /submissions/{id}/grade`): `{ "scores": [{ "criterionId": "k1", "score": 2 }, ...] }` →
  `{ submissionId, checkStatus: "checked", totalScore, maxScore }`. Итог **считает сервер** (FR-10), клиент
  показывает его только предварительно. Недопустимый балл — `422 BUSINESS_LOGIC_VIOLATION`.
- **Статистика** (`GET /classes/{id}/stats`): `studentsCount, averageScore|null, maxScore, incidentsCount,
  dynamics[{date,averageScore}], levelDistribution[{literacy, belowBasic, basic, aboveBasic}],
  weakTopics[{topic, literacy, errorRate 0..1}]`. `averageScore = null` — «нет проверенных работ», а не «0».
- **Событие прокторинга**: `id, studentName, eventType, occurredAt, taskNumber|null`. Значения `eventType` взяты
  из формата ГИАЦ (`tab_switch`, `focus_lost`, `copy`, `paste`, `fullscreen_exit`), чтобы не вводить второй словарь.

## Вопросы, без ответа на которые на реальном API не заработает

1. **Как восстанавливать сессию после перезагрузки страницы?** Refresh-токен лежит в HttpOnly-cookie (ТЗ 7.1),
   значит нужен метод `POST /auth/refresh`, которого нет в реестре. На моках сессия хранится в `sessionStorage`,
   на реальном API этого делать нельзя (токен доступен XSS).
2. **Что возвращает `POST /auth/login` кроме токена?** Фронту нужны `user { id, login, displayName, role }`,
   иначе придётся делать отдельный `GET /me`.
3. **Может ли админ открывать кабинет учителя?** Сейчас роль `admin` допущена ко всем экранам учителя.
4. **Откуда берутся имена учеников?** На экране учителя показываются `displayName`; ГИАЦ получает только
   псевдонимы (152-ФЗ). Нужно подтвердить, что учитель видит ФИО своих учеников, а админ-логи — нет.
5. **Уровни НИКО** (`belowBasic / basic / aboveBasic`) и коды направлений (`math / science / finance`) —
   это значения фронтенда; сверить с условными кодами 91/92/93, которые Тагир обещал ГИАЦ.

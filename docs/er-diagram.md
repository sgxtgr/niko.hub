# ARCH-01 · Модель данных NIKO.hub

Основа — ТЗ НИКО v1.3, разделы 5–8, и задача #57. В диаграмме отмечены первичные и внешние ключи. Миграция PostgreSQL содержит полную схему и ограничения, а `openapi.yaml` описывает HTTP-интерфейс для этой модели.

```mermaid
erDiagram
    users ||--o{ auth_sessions : "авторизуется"
    users ||--o{ classes : "ведёт"
    users ||--o{ class_memberships : "вступает"
    classes ||--o{ class_memberships : "содержит"
    tests ||--o{ test_versions : "имеет версии"
    test_versions |o--o| tests : "текущая версия"
    users ||--o{ test_versions : "публикует"
    test_versions ||--o{ test_sessions : "закреплена в"
    users ||--o{ test_sessions : "проходит"
    test_sessions ||--o{ proctoring_events : "фиксирует события"
    test_sessions ||--o| submissions : "завершается отправкой"
    submissions ||--o{ submission_answers : "содержит"
    submission_answers ||--o{ answer_grades : "проверяется по критериям"
    users ||--o{ answer_grades : "оценивает"
    users ||--o{ idempotency_keys : "отправляет запросы"

    users {
        uuid id PK
        text email UK
        text display_name
        text role
        boolean is_active
    }
    auth_sessions {
        uuid id PK
        uuid user_id FK
        bytea refresh_token_hash UK
        timestamptz last_seen_at
        timestamptz expires_at
        timestamptz revoked_at
    }
    classes {
        uuid id PK
        uuid teacher_id FK
        text name
        text invite_code UK
    }
    class_memberships {
        uuid class_id PK, FK
        uuid student_id PK, FK
        timestamptz joined_at
    }
    tests {
        uuid id PK
        uuid current_version_id FK
    }
    test_versions {
        uuid id PK
        uuid test_id FK
        integer version_number
        text title
        text bucket
        text object_key
        text object_version_id
        integer duration_seconds
        uuid created_by FK
    }
    test_sessions {
        uuid id PK
        uuid student_id FK
        uuid test_id FK
        uuid test_version_id FK
        text mode
        text status
        timestamptz started_at
        timestamptz deadline_at
        timestamptz closed_at
    }
    proctoring_events {
        uuid id PK
        uuid session_id FK
        text event_type
        timestamptz occurred_at
        timestamptz created_at
    }
    submissions {
        uuid id PK
        uuid session_id FK, UK
        timestamptz submitted_at
    }
    submission_answers {
        uuid submission_id PK, FK
        text question_id PK
        text value
        text answer_type
        integer auto_score
    }
    answer_grades {
        uuid submission_id PK, FK
        text question_id PK, FK
        text criterion_id PK
        uuid teacher_id FK
        integer score
    }
    idempotency_keys {
        uuid user_id PK, FK
        text operation PK
        uuid key PK
        bytea request_hash
        smallint http_status
        jsonb response_body
        timestamptz expires_at
    }
```

## Правила хранения и доступа

- **Классы.** Учитель владеет классом. Ученик вступает по уникальному коду. Исключение удаляет запись о членстве и сохраняет попытки и результаты. Статистика класса рассчитывается по текущему составу. Проверка ролей и принадлежности ресурсов выполняется в Core API.
- **КИМ и версии.** PostgreSQL хранит метаданные, MinIO хранит пакет заданий, медиа, эталоны и критерии. Для публикации Core API записывает новый объект с версионированием и в одной транзакции регистрирует версию и обновляет `tests.current_version_id`. Составные внешние ключи гарантируют, что текущая версия и версия попытки принадлежат указанному тесту. Уже опубликованные версии сохраняются для привязанных попыток. ID вопросов и критериев проверяются по закреплённой версии пакета.
- **Попытки и баллы.** У каждого ученика может быть одна активная попытка по тесту и только одна финальная отправка на попытку. Закрытие попытки, сохранение ответов и запись результата идемпотентности выполняются в одной транзакции. Краткие ответы сверяются с эталоном. Ручные оценки сохраняются по одному критерию на вопрос, итог считается из автоматических и ручных баллов.
- **Повтор запроса.** Ключ включает пользователя, операцию и UUID из `Idempotency-Key`. Хеш запроса учитывает параметры маршрута и тело. При повторе того же запроса в течение 24 часов Core API возвращает сохранённые статус и ответ, а при другом содержимом возвращает `409 STATE_CONFLICT`. Конкурентные повторы сериализуются в транзакции. Фоновая очистка удаляет истёкшие ключи.
- **Авторизация.** Access JWT действует 30 минут и содержит идентификатор авторизационной сессии в claim `sid`, равный `auth_sessions.id`. На каждом запросе Core API проверяет подпись и срок JWT, затем по `sid` читает `auth_sessions` и проверяет, что пользователь активен, сессия не отозвана (`revoked_at IS NULL`), не истёк срок refresh-сессии и `last_seen_at` не старше 60 минут. При успешном запросе обновляется `last_seen_at`. `POST /auth/logout` выставляет `revoked_at` в текущей сессии, поэтому ещё действующий Access JWT перестаёт приниматься до истечения своих 30 минут. Чёрный список Access JWT не используется. Хеши паролей и refresh-токенов хранятся в базе. Учётные данные аудиторов обслуживает отдельный шлюз.
- **Прокторинг.** `proctoring_events` хранит события `visibility_hidden`, `blur`, `clipboard_blocked` и `heartbeat` для попытки. Клиент отправляет их через `POST /tests/{test_id}/events`, Kafka-консьюмер записывает их в PostgreSQL, а учитель получает их через `GET /submissions/{sub_id}/events`.
- **Аудит.** События прокторинга передаются через Kafka и сохраняются в `proctoring_events`. Для надзора миграция создаёт агрегированную витрину `audit_test_summary` без идентификаторов пользователей. При настройке инфраструктуры отдельной учётной записи шлюза назначается только чтение согласованных витрин. Системные логи выдаются через шлюз в согласованном составе.

## Решения для согласования при ревью

- Маршруты из таблицы 7.2 ТЗ сохранены. Добавленные маршруты конкретизируют сценарии, для которых в таблице нет пути, включая запуск попытки, вступление в класс, администрирование и аудит. Названия полей используют camelCase по §7.2. Например, `questionId` заменяет `question_id` из примера §7.7 в теле JSON. Path-параметры из реестра ТЗ сохраняют свои имена.
- Для симуляции контракт временно допускает доставку финальной отправки до 15 минут после `deadlineAt`. Клиент блокирует ввод в момент дедлайна. Это решение связывает офлайн-доставку из AC-02 с правилами §7.4 о поздней сдаче. Команде нужно подтвердить допустимое окно и момент окончательного истечения попытки. Обработчик старта учитывает истечение этого окна перед созданием новой попытки.
- Для входа, обновления токенов, выхода и выдачи одноразового билета WSS повтор не кэшируется. Для подключения браузера к WSS предложен одноразовый билет с возвратом подпротокола `niko.chat.v1`. Формат кадров согласуется с командой ИИ-чата. Адрес шлюза надзора в спецификации задан шаблонным значением. Порог в пять учеников для витрины и состав выдаваемых логов подлежат согласованию.
- Формат данных генератора из PR #77 нужно сверить с миграцией перед слиянием. Для форматов импорта КИМ и прокторинга требуется ревью соответствующих команд. Заморозка контракта версии 1.0.0 выполняется после согласования по §7.6 ТЗ.

## Применение миграции

Для пустой базы PostgreSQL 13 или новее из корня репозитория:

```sh
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f backend/migrations/000001_initial_schema.up.sql
```

Для проверки отката в одноразовой тестовой базе:

```sh
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f backend/migrations/000001_initial_schema.down.sql
```

Откат удаляет таблицы и хранящиеся в них данные. Файлы миграции образуют одну пару с версией `000001`.

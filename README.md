# 🎓 Тренажерная веб-платформа подготовки к НИКО (NIKO.hub)

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Elixir](https://img.shields.io/badge/Elixir-4B275F?style=for-the-badge&logo=elixir&logoColor=white)
![Vue.js](https://img.shields.io/badge/Vue.js-35495E?style=for-the-badge&logo=vuedotjs&logoColor=4FC08D)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-316192?style=for-the-badge&logo=postgresql&logoColor=white)
![Kafka](https://img.shields.io/badge/Apache_Kafka-231F20?style=for-the-badge&logo=apachekafka&logoColor=white)
![MinIO](https://img.shields.io/badge/MinIO-C7202C?style=for-the-badge&logo=minio&logoColor=white)

**Дисциплина:** Разработка IT-проектов (МАИ, 8 институт)  
**Команда разработчиков:** №3.1  
**Заказчик:** Команда Надзора 0.1 (Рособрнадзор)

---

## 🎯 О проекте

**NIKO.hub** — это устойчивая микросервисная веб-платформа для автоматизации самоподготовки учащихся 6–10 классов к национальным исследованиям качества образования (НИКО). Платформа специализируется на отработке метапредметных навыков по ключевым направлениям функциональной грамотности (математическая, естественно-научная, финансовая).

### 🔑 Ключевые возможности:
* **Адаптивная лента (RecSys):** Динамический подбор заданий на основе текущего уровня знаний и истории ошибок.
* **Интерактивный ИИ-репетитор:** Полнодуплексный мини-чат на WebSockets, предоставляющий 4 уровня пошаговых подсказок (без раскрытия ответов) на базе RAG и LLM.
* **Два режима работы:** Свободная тренировка с разборами и строгая симуляция экзамена с неагрессивным таймером.
* **Клиентский прокторинг:** Жесткий контроль академической честности (фиксация смены вкладок, потери фокуса, блокировка буфера обмена).
* **Отказоустойчивость:** Локальное кэширование вводимых ответов при обрывах интернета до 15 минут с последующей идемпотентной синхронизацией.
* **Изолированный аудит:** Выделенный Read-Only шлюз для систем Рособрнадзора (доступ к логам и деперсонализированным SQL-витринам по 152-ФЗ).

---

## 🏗 Архитектура платформы

Проект построен на базе распределенной микросервисной архитектуры с событийно-ориентированным взаимодействием (Pub/Sub). 

![Архитектура NIKO.hub](docs/architecture.png)

### 🛠 Технологический стек
*   **Архитектура и API:** Микросервисы, REST API (OpenAPI 3.1, Scalar), WebSockets
*   **Backend & AI:** Go (Gin / Fiber / Echo, pgx / SQLX), Elixir + OTP (акторная модель), LLM API, RAG
*   **Frontend & AppSec:** Vue.js, TypeScript, Pinia, Chart.js / ECharts, Browser API (прокторинг)
*   **Базы данных, хранилища и брокеры:** PostgreSQL, MinIO (S3) с Bucket Versioning, Apache Kafka
*   **Data & QA:** Python (Pandas, NumPy, Faker, Pytest, Locust), Go (`go test`), JMeter
*   **Инфраструктура и DevOps:** Docker, Docker Compose, Nginx (API Gateway, Rate Limiting), GitHub Actions (CI/CD)
*   **Дизайн и контент:** Figma, Typst (оцифровка заданий), JSON

---

## 👥 Состав команды

Для обеспечения параллельной разработки команда из 10 человек разделена на 4 функциональных департамента.

### 1. Департамент архитектуры и серверной разработки
| Участник | Роли в проекте |
| :--- | :--- |
| **Сагиров Т.И.** | Team Lead, DevOps & CI/CD Engineer, Technical Writer |
| **Конкин А.М.** | System Analyst, Backend Developer (Go) |
| **Васильев Н.Г.** | Core Backend Developer, Security Engineer |

### 2. Департамент ИИ, данных и обеспечения качества
| Участник | Роли в проекте |
| :--- | :--- |
| **Щеголев Т.Д.** | AI Agent Engineer (Elixir/OTP), Highload Backend Developer |
| **Штыков В.С.** | Data Analyst, Recommendation Systems Engineer |
| **Аникина А.А.** | QA Automation & Load Testing Engineer |

### 3. Департамент клиентской разработки
| Участник | Роли в проекте |
| :--- | :--- |
| **Салюков Н.А.** | Core Frontend Developer (Плеер тестирования, SPA) |
| **Герасимов В.С.** | Frontend Developer (Интерфейс учителя, Дашборды) |
| **Самитов И.И.** | Client-Side AppSec Engineer, Frontend Developer |

### 4. Департамент продукта и контента
| Участник | Роли в проекте |
| :--- | :--- |
| **Соловьев Д.В.** | UX/UI Designer, Content Engineer (Typst) |

---
*Документация и спецификации API находятся в папке `/docs`.*

## 🚀 Core backend

В репозитории находится первый backend-инкремент: Core-сервис на Go с PostgreSQL,
JWT-аутентификацией и RBAC. Общая схема БД и контракт
[`docs/openapi.yaml`](https://github.com/sgxtgr/niko.hub/blob/feature/57-arch-01/docs/openapi.yaml)
поддерживаются в [ARCH-01 (PR #80)](https://github.com/sgxtgr/niko.hub/pull/80).

### Что реализовано

* регистрация с обязательным `displayName` и вход по email/паролю, пароли хэшируются bcrypt (cost 12);
* access JWT на 30 минут и refresh JWT на срок до 7 дней в `HttpOnly` cookie с `SameSite=Strict`;
* серверные refresh-сессии, ротация токена при обновлении и отзыв при выходе;
* роли `student`, `teacher`, `admin`;
* поля JSON в camelCase, ошибки в формате `application/problem+json`;
* middleware аутентификации, RBAC и валидации UUID в `Idempotency-Key`;
* строгий CORS allowlist с поддержкой credential-запросов frontend;
* liveness/readiness endpoints, graceful shutdown и request ID;
* общая SQL-схема ARCH-01, Docker Compose и unit-тесты security-компонентов.

Новая учётная запись всегда получает роль `student`. Назначение привилегированных
ролей намеренно не выставлено в публичный API; до появления административного
контура это делается оператором напрямую в БД.

### Подготовка схемы БД

По умолчанию запуск использует `backend/migrations/000001_initial_schema.up.sql`
из ARCH-01. Пока PR #80 открыт, можно взять схему из отдельного checkout.
В корне репозитория выполните:

```bash
git fetch origin refs/pull/80/head
git worktree add --detach ../niko-hub-arch FETCH_HEAD
```

В терминале, в котором будете запускать сервис, выполните:

```bash
cd backend
export CORE_SCHEMA_FILE=../../niko-hub-arch/backend/migrations/000001_initial_schema.up.sql
```

### Запуск через Docker Compose

Выполните в папке `backend`:

```bash
docker compose up --build
```

PostgreSQL будет доступен на `localhost:5432`, API — на
`http://localhost:8080`. Миграция ARCH-01 автоматически применяется только
при инициализации пустой базы PostgreSQL. Для отдельного запуска с новой схемой
используйте другой проект Compose, например `docker compose -p niko-arch up --build`,
предварительно остановив старый запуск, чтобы освободить порты.

Проверка сервиса:

```bash
curl http://localhost:8080/health/ready
```

Регистрация (ключ идемпотентности должен быть UUID):

```bash
curl -i -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: 8b537b13-b7ab-4cf3-bdc8-26c506a4191c" \
  -d '{"email":"student@example.com","password":"change-me-123","displayName":"Student"}'
```

Ответ содержит access token, а refresh token устанавливается в cookie. Для
браузерного клиента запросы `refresh` и `logout` должны отправляться с
credentials. В production необходимо задать случайный `JWT_SECRET` длиной не
менее 32 символов, включить `COOKIE_SECURE=true` и завершать TLS на gateway.

### Локальная разработка без Docker

Требуются Go 1.27+ и PostgreSQL 17+. Выполните в папке `backend`:

```bash
cp .env.example .env
set -a
. ./.env
set +a
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "${CORE_SCHEMA_FILE:-migrations/000001_initial_schema.up.sql}"
go mod download
go test ./...
go run ./cmd/api
```

Конфигурация читается из переменных окружения; файл `.env` самим приложением не
загружается. Полный перечень переменных приведён в
[`backend/.env.example`](backend/.env.example).

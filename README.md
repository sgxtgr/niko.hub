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
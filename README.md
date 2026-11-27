# 🎓 Тренажерная веб-платформа подготовки к НИКО (NIKO.hub)

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Vue 3](https://img.shields.io/badge/Vue.js-3.x-35495E?style=for-the-badge&logo=vuedotjs&logoColor=4FC08D)](https://vuejs.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.x-3178C6?style=for-the-badge&logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16+-316192?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Kafka](https://img.shields.io/badge/Apache_Kafka-7.x-231F20?style=for-the-badge&logo=apachekafka&logoColor=white)](https://kafka.apache.org/)
[![Docker Compose](https://img.shields.io/badge/Docker_Compose-v2-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://docs.docker.com/compose/)

> **Дисциплина:** Разработка IT-проектов (МАИ, Институт №8 «Компьютерные науки»)  
> **Команда:** №3.1  
> **Заказчик:** Рособрнадзор (Команда Надзора 0.1 — Аккредитация и тех. аудит)  
> **Техническое задание:** ТВП НИКО.ТЗ.001 v1.3

---

## 🎯 О проекте

**NIKO.hub** — микросервисная программная платформа для автоматизации самоподготовки учащихся 6–10 классов к Национальным исследованиям качества образования (НИКО; НСИ). Платформа реализует диагностику метапредметных умений по математической, естественно-научной и финансовой грамотности.

### Ключевые возможности

* **Два режима тестирования:**
  * *«Тренировка»* — свободное решение задач с мгновенным показом эталонных ответов и разборов.
  * *«Симуляция»* — контрольный экзамен с обратным отсчётом таймера, отложенным показом баллов и античитом.
* **Адаптивная лента (RecSys):** Динамический подбор заданий на основе карты компетенций, уровня подготовки и истории типичных ошибок учащегося.
* **Интерактивный ИИ-репетитор:** Полнодуплексный чат по протоколу WebSockets, предоставляющий 4 уровня наводящих подсказок без раскрытия прямого решения.
* **Клиентский прокторинг:** Фиксация потери фокуса окна, смены вкладок и перехват системного буфера обмена с логированием инцидентов для учителя.
* **Отказоустойчивость сессий (AC-02):** Локальное кэширование вводимых ответов при обрыве связи до 15 минут с последующей идемпотентной синхронизацией.
* **Витрина внешнего аудита (Надзор):** Выделенный Read-Only контур экспорта деперсонализированных данных (152-ФЗ) со строгой схемой валидации (`schema_nadzor_v03.json`).

---

## 🏗 Архитектура системы

Платформа построена по распределённой микросервисной архитектуре с разделением OLTP-нагрузки и аналитического контура:

* **API Gateway (Nginx):** единая точка входа, терминация TLS, Rate Limiting (до 120 req/min), маршрутизация запросов к сервисам.
* **Core Backend (Go / Gin):** управление экзаменационными сессиями, приём ответов, аутентификация (JWT + HTTP-only cookies) и ролевая модель RBAC.
* **RecSys Service (Go):** фоновая обработка событий через Transactional Outbox, выдача персональных рекомендаций и сбор аналитики классов.
* **Chat Orchestrator:** поддержание длительных WebSocket-соединений и in-memory оркестрация контекста диалогов с внешними LLM API.
* **PostgreSQL:** персистентное реляционное хранилище пользователей, вариантов КИМ и журнала сдач.
* **Apache Kafka:** асинхронная шина событий для телеметрии прокторинга и аналитики.
* **MinIO (S3):** версионированное хранилище статических медиаматериалов и JSON-пакетов заданий.

---

## ⚡ Быстрый старт

### 1. Клонирование и настройка окружения
```bash
git clone https://github.com/sgxtgr/niko.hub.git
cd niko.hub
cp .env.example .env
```

### 2. Запуск сервисов
```bash
docker compose up -d --build
```

### 3. Маршруты и локальные порты
| Сервис | Точка входа | Описание |
| :--- | :--- | :--- |
| **Frontend SPA** | `http://localhost:5173` | Интерфейс тестирования, плеер заданий и дашборд учителя |
| **API Gateway** | `http://localhost/` | Проксирование `/api/v1/`, `/recommendations` и WebSocket `/chat/stream` |
| **Core API** | `http://localhost:8080` | Ядро системы (проверка готовности: `GET /health/ready`) |
| **RecSys API** | `http://localhost:8082` | Микросервис рекомендаций и статистики |
| **MinIO Console**| `http://localhost:9001` | Панель управления объектным хранилищем КИМ |

---

## 📂 Структура репозитория

* `backend/core` — основной сервис бизнес-логики и аутентификации (Go).
* `backend/recsys` — микросервис рекомендательной системы и витрин (Go).
* `backend/chat_orchestrator` — WebSocket-шлюз диалогов с ИИ.
* `backend/migrations` — SQL-миграции схем базы данных.
* `frontend` — клиентское SPA-приложение (Vue 3, Pinia, TypeScript).
* `gateway` — конфигурация Nginx API Gateway.
* `data/exports` — демонстрационные датасеты и витрины для Надзора (CSV).
* `docs/openapi.yaml` — контракт взаимодействия API (OpenAPI 3.1).
* `docs/data` — JSON-схемы валидации экспортных витрин (`schema_nadzor_v03.json`).
* `docs/answers` — защитные аналитические материалы (A01–A05, G10).
* `tests/load` — сценарии нагрузочного тестирования (Locust).

---

## 👥 Команда разработки (Группа №3.1)

* **Сагиров Т. И.** — Team Lead, DevOps & CI/CD Engineer, Technical Writer
* **Конкин А. М.** — System Analyst, Backend Developer (Go)
* **Васильев Н. Г.** — Core Backend Developer, Security Engineer
* **Щеголев Т. Д.** — AI Agent Engineer, Highload Backend Developer
* **Штыков В. С.** — Data Analyst, Recommendation Systems Engineer
* **Аникина А. А.** — QA Automation & Load Testing Engineer
* **Салюков Н. А.** — Core Frontend Developer (Плеер тестирования, SPA)
* **Герасимов В. С.** — Frontend Developer (Интерфейс учителя, Дашборды)
* **Самитов И. И.** — Client-Side AppSec Engineer, Frontend Developer
* **Соловьев Д. В.** — UX/UI Designer, Content Engineer (Typst)

---

## 📄 Ссылки на документацию
* [Спецификация OpenAPI 3.1](docs/openapi.yaml)
* [Контракт схемы витрины Надзора](docs/data/schema_nadzor_v03.json)
* [Защитные материалы и ревизия ТЗ](docs/answers/konkin_defense_A01_A05_G10.md)

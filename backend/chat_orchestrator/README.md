# Chat Orchestrator (AI-01)

Микросервис Elixir 1.18+ / Erlang OTP 27+: Mix-приложение с OTP Supervisor и Bandit/WebSock. Каждое WebSocket-соединение обслуживается отдельным процессом сервера; история сообщений не хранится.

## Локальный запуск

Из корня репозитория:

```sh
cd backend/chat_orchestrator
mix local.hex --force
mix deps.get
mix test
mix run --no-halt
```

В другом терминале:

```sh
curl -f http://127.0.0.1:4001/health
npx wscat -c ws://127.0.0.1:4001/api/v1/chat/stream -s niko.chat.v1
```

После подключения отправить:

```json
{"type":"user_message","questionId":null,"text":"Как решить задачу?"}
```

Ответ: JSON с `type: "error"`, `code: "not_implemented"` и текстом о том, что ИИ ещё не подключён. Невалидный JSON или пустой текст возвращает `invalid_message`. Ping/pong и закрытие обслуживает WebSocket-сервер.

## Границы спринта 1

- Только локальный HTTP/WS на 127.0.0.1:4001. Upgrade разрешён только в `MIX_ENV=dev`; в production возвращается 401. Не проксировать dev-сервер наружу.
- Путь и подпротокол соответствуют OpenAPI из ARCH-01 (#57). Для локальной проверки билет пока не требуется. Запросы с query-параметрами (включая JWT) запрещены; браузерные Origin ограничены локальным Vite.
- Перед интеграцией #69 необходимо реализовать одноразовый билет (60 секунд), проверку исходной сессии, согласовать клиент с `/api/v1/chat/stream` и включить TLS на шлюзе. Не принимать JWT из URL.
- LLM, RAG, история диалога, маршрутизация Nginx и Docker/CI не входят в AI-01. Нет отдельного GenServer на каждую сессию: процесс WebSocket уже выполняет эту роль.

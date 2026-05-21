# Архитектура системы — Вариант 27: Автоматизация тестирования ПО

## Диаграмма взаимодействия

```mermaid
sequenceDiagram
    participant Client as Клиент
    participant API as FastAPI
    participant Orch as Orchestrator
    participant NATS as NATS Broker
    participant A1 as Agent instance:1
    participant A2 as Agent instance:2
    participant A3 as Agent instance:3

    Client->>API: POST /tasks/generate
    API->>Orch: send_task_with_retry()
    Orch->>NATS: publish tasks.generate
    NATS-->>A1: deliver task (queue group)
    Note over A1,A3: NATS распределяет задачи между агентами
    A1->>NATS: publish tasks.completed
    NATS-->>Orch: deliver result
    Orch-->>API: return result
    API-->>Client: 200 OK + test_cases
```

## Компоненты системы

### FastAPI (`orchestartor/api.py`)
REST API сервис — точка входа для клиентов. Принимает HTTP запросы,
передаёт задачи оркестратору, возвращает результат. Эндпоинты:
`POST /tasks/generate`, `GET /health`.

### Orchestrator (`orchestartor/orchestrator.py`)
Управляющий компонент на Python + asyncio. Отправляет задачи в NATS,
ожидает результаты, сопоставляет по task_id. Реализует retry (3 попытки)
и таймаут (30 секунд). Каждые 30 секунд выводит метрики.

### NATS Broker (`docker-compose.yml`)
Брокер сообщений. Топики:
- `tasks.generate` — задачи для агентов
- `tasks.completed` — результаты от агентов

Queue Group `test-generator-group` обеспечивает балансировку нагрузки
между экземплярами агента.

### test-generator agent (`agents/test-generator/main.go`)
Агент на Go. Подписывается на `tasks.generate` через Queue Group,
генерирует тест-кейсы, публикует результат в `tasks.completed`.
Поддерживает языки: `go`, `python`. Пишет логи в консоль и файл.
Атомарный счётчик обработанных задач.

## Топики NATS

| Топик | Направление | Описание |
|---|---|---|
| tasks.generate | Orchestrator → Agent | Задача на генерацию тестов |
| tasks.completed | Agent → Orchestrator | Результат выполнения |
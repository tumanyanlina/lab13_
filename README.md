# Лабораторная работа №13
## Мультиагентные системы: разработка распределённых интеллектуальных агентов

Студент: Туманян Лина Врежовна
Группа: 220032-11
Вариант: 27 (Автоматизация тестирования ПО)
Уровень сложности: Средний

---

## Выполненные задания
- Задание 1 — Определение агентов и их ролей
- Задание 2 — Разработка прототипа агента на Go
- Задание 3 — Разработка оркестратора на Python
- Задание 4 — Настройка коммуникации через NATS
- Задание 5 — Логирование и мониторинг
- Задание 6 — Обработка ошибок и таймаутов
- Задание 7 — Запуск нескольких агентов одного типа
- Задание 8 — Создание API для запуска задач
- Задание 9 — Тестирование системы
- Задание 10 — Документирование архитектуры

---

## Стек
- Go 1.22 — агенты
- Python 3.11 — оркестратор, FastAPI
- NATS 2.10 — брокер сообщений
- Docker / Docker Compose — инфраструктура

---

## Структура проекта
```
lab13/
├── agents/
│   └── test-generator/
│       ├── main.go
│       ├── main_test.go
│       └── go.mod
├── orchestartor/
│   ├── orchestrator.py
│   ├── api.py
│   ├── requirements.txt
│   └── tests/
│       └── test_orchestrator.py
├── docs/
│   └── agents.md
├── docker-compose.yml
├── .gitignore
├── .dockerignore
├── prompt_log.md
└── README.md
```

---

## Задание 1 — Определение агентов и их ролей

Описание всех агентов системы находится в `docs/agents.md`.

| Агент | Роль |
|---|---|
| test-generator | Принимает описание модуля и генерирует тест-кейсы |
| test-runner | Запускает тесты и возвращает результаты |
| coverage-analyzer | Анализирует покрытие кода тестами |
| report-generator | Формирует итоговый отчёт по результатам |

---

## Задание 2 — Разработка прототипа агента на Go

Агент `test-generator` подписывается на топик `tasks.generate` в NATS,
принимает JSON-задачу, генерирует тест-кейсы и публикует результат в `tasks.completed`.

### Запуск
```powershell
cd agents/test-generator
go mod tidy
go run main.go
```

### Вывод
```
2026/05/22 00:15:21 [INFO] test-generator connected to NATS at nats://127.0.0.1:4222
2026/05/22 00:15:21 [INFO] test-generator listening on tasks.generate
```

---

## Задание 3 — Разработка оркестратора на Python

Оркестратор на asyncio и nats-py отправляет задачи агентам, ожидает результаты
и обрабатывает таймауты.

### Установка зависимостей
```powershell
cd orchestartor
pip install -r requirements.txt
```

### Файлы
- `orchestartor/orchestrator.py` — класс Orchestrator
- `orchestartor/requirements.txt` — зависимости

---

## Задание 4 — Настройка коммуникации через NATS

NATS разворачивается через Docker Compose. Агент слушает `tasks.generate`,
оркестратор публикует туда задачи и слушает `tasks.completed`.

### Запуск NATS
```powershell
docker-compose up -d
```

### Проверка
Открыть в браузере: http://localhost:8222/healthz

### Вывод
```json
{"status": "ok"}
```

---

## Задание 5 — Логирование и мониторинг

Агент пишет логи одновременно в консоль и файл `agent-{instance_id}.log`.
Оркестратор пишет в консоль и `orchestrator.log`.
Каждые 30 секунд оркестратор выводит метрики: tasks_sent, tasks_completed, pending.

### Формат логов агента
```
[instance:1] 2026/05/22 00:28:39 [INFO] received task test-0 for module calculator
[instance:1] 2026/05/22 00:28:39 [INFO] task test-0 completed: 3 test cases generated, total processed: 1
```

---

## Задание 6 — Обработка ошибок и таймаутов

В оркестраторе реализован метод `send_task_with_retry` — повторяет отправку
задачи до 3 раз при сбое с задержкой 2 секунды между попытками.

### Логика
- Таймаут ожидания результата — 30 секунд
- При таймауте или ошибке — повтор, не более 3 раз
- После 3 неудач — исключение с логом

---

## Задание 7 — Запуск нескольких агентов одного типа

Используется NATS Queue Groups — механизм балансировки нагрузки.
Агенты подписываются на одну группу `test-generator-group` и NATS
автоматически распределяет задачи между ними.

### Запуск 3 агентов
```powershell
# Терминал 1
$env:INSTANCE_ID="1"; go run main.go

# Терминал 2
$env:INSTANCE_ID="2"; go run main.go

# Терминал 3
$env:INSTANCE_ID="3"; go run main.go
```

### Вывод — распределение 6 задач между агентами
```
[instance:1] received task test-0 → completed (total: 1)

[instance:2] received task test-1 → completed (total: 1)
[instance:2] received task test-4 → completed (total: 2)

[instance:3] received task test-2 → completed (total: 1)
[instance:3] received task test-3 → completed (total: 2)
[instance:3] received task test-5 → completed (total: 3)
```

6 задач распределились между тремя агентами автоматически.

---

## Быстрый старт

```powershell
# 1. Поднять NATS
docker-compose up -d

# 2. Запустить агент
cd agents/test-generator
$env:INSTANCE_ID="1"; go run main.go

# 3. Установить зависимости оркестратора
cd orchestartor
pip install -r requirements.txt

# 4. Запустить API
python api.py
```
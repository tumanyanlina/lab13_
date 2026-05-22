Prompt Log — Лабораторная работа №13
Вариант 27: Автоматизация тестирования ПО

Студент: Туманян Лина Врежовна
Группа: 220032-11
Уровень: средний
Модель ИИ: Claude


Задание 1: Инициализация проекта

Промпт №1.1 (инициализация проекта)

Дата: 2026-05-21
Цель: Создать структуру проекта и начальные файлы
Инструмент: Claude

Промпт: Помоги создать структуру проекта для лабораторной работы №13 (вариант 27 — автоматизация тестирования ПО).
Нужно:
1. Создать папки: agents/test-generator/, orchestartor/tests/
2. Создать .gitignore (Go + Python + Docker)
3. Создать .dockerignore
4. Создать README.md с ФИО, группой, вариантом, стеком и структурой проекта
5. Создать docker-compose.yml с NATS 2.10 (порты 4222, 8222, healthcheck)
6. Создать PROMPT_LOG.md
7. Сделать первый коммит: "feat: init project structure and docker-compose with NATS"

Результат: Создана базовая структура проекта, .gitignore, .dockerignore, docker-compose.yml с NATS 2.10, README.md, PROMPT_LOG.md.

Созданные файлы:

.gitignore:
# Go
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out
vendor/

# Python
__pycache__/
*.py[cod]
*$py.class
.Python
env/
venv/
.venv/

# Testing
.pytest_cache/
.coverage
htmlcov/

# Environment
.env
.env.local

# IDE
.vscode/
.idea/
*.swp
*.swo

# Docker
*.log
*.pid

# OS
.DS_Store
Thumbs.db

.dockerignore:
.git
.gitignore
.dockerignore
**/__pycache__
**/*.pyc
**/*.pyo
*.md
.env
.venv
venv/
.pytest_cache/
.coverage
htmlcov/

docker-compose.yml:
version: "3.9"

services:
  nats:
    image: nats:2.10-alpine
    container_name: nats
    ports:
      - "4222:4222"
      - "8222:8222"
    command: ["--http_port", "8222"]
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:8222/healthz"]
      interval: 5s
      timeout: 3s
      retries: 5


---

Задание 2: Определение агентов и их ролей

Промпт №2.1 (описание агентов)

Дата: 2026-05-21
Цель: Описать агентов системы автоматизации тестирования ПО — роли,
входные/выходные данные, бизнес-правила
Инструмент: Claude

Промпт: Для мультиагентной системы автоматизации тестирования ПО (вариант 27)
опиши 4 агента: test-generator, test-runner, coverage-analyzer, report-generator.
Для каждого укажи: роль, входные данные (JSON-поля), выходные данные, бизнес-правила.
Оформить как docs/agents.md.

Результат: Создан файл docs/agents.md с описанием всех 4 агентов.

Созданные файлы:

docs/agents.md:
# Описание агентов — Вариант 27: Автоматизация тестирования ПО

## Агент 1: test-generator (Генерация тестов)

**Роль:** Принимает описание модуля/функции и генерирует набор тест-кейсов.

**Входные данные:**
{
  "id": "uuid",
  "type": "generate",
  "module_name": "string",
  "description": "string",
  "language": "string"
}

**Выходные данные:**
{
  "task_id": "uuid",
  "success": true,
  "test_cases": ["test_case_1", "test_case_2"],
  "count": 3
}

**Бизнес-правила:**
- Если description пустой — вернуть ошибку
- Генерировать не менее 3 тест-кейсов
- Поддерживаемые языки: go, python

## Агент 2: test-runner (Запуск тестов)

**Роль:** Принимает список тест-кейсов и запускает их, возвращая результаты.

**Входные данные:**
{
  "id": "uuid",
  "type": "run",
  "module_name": "string",
  "test_cases": ["string"]
}

**Выходные данные:**
{
  "task_id": "uuid",
  "success": true,
  "passed": 2,
  "failed": 1,
  "results": ["PASS", "PASS", "FAIL"]
}

**Бизнес-правила:**
- Если test_cases пустой — вернуть ошибку
- Таймаут на выполнение одного теста — 30 секунд
- При падении теста продолжать выполнение остальных

## Агент 3: coverage-analyzer (Анализ покрытия)

**Роль:** Анализирует результаты тестов и вычисляет процент покрытия кода.

**Входные данные:**
{
  "id": "uuid",
  "type": "analyze",
  "module_name": "string",
  "passed": 2,
  "failed": 1,
  "total": 3
}

**Выходные данные:**
{
  "task_id": "uuid",
  "success": true,
  "coverage_percent": 75.5,
  "status": "warning"
}

**Бизнес-правила:**
- Покрытие >= 80% — статус ok
- Покрытие 50–79% — статус warning
- Покрытие < 50% — статус critical

## Агент 4: report-generator (Создание отчётов)

**Роль:** Собирает данные от всех агентов и формирует итоговый отчёт.

**Входные данные:**
{
  "id": "uuid",
  "type": "report",
  "module_name": "string",
  "test_count": 3,
  "passed": 2,
  "failed": 1,
  "coverage_percent": 75.5,
  "status": "warning"
}

**Выходные данные:**
{
  "task_id": "uuid",
  "success": true,
  "report": "string"
}

**Бизнес-правила:**
- Отчёт всегда формируется, даже если часть тестов упала
- Включает: модуль, дату, кол-во тестов, покрытие, статус
- Если статус critical — добавить предупреждение в отчёт


---

Задание 3: Разработка прототипа агента на Go

Промпт №3.1 (агент на Go)

Дата: 2026-05-21
Цель: Реализовать агент test-generator на Go, который подписывается на
очередь NATS, принимает JSON-задачи, генерирует тест-кейсы и публикует результат
Инструмент: Claude

Промпт: Создай агент test-generator на Go для мультиагентной системы
автоматизации тестирования ПО. Агент подписывается на топик tasks.generate
в NATS, принимает JSON с полями id, type, module_name, description, language,
генерирует тест-кейсы (простая логика), публикует результат в tasks.completed.
Логирование через стандартный log. Чистый код, без лишних комментариев.

Результат: Создан файл agents/test-generator/main.go

Созданные файлы:

agents/test-generator/main.go:
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"sync/atomic"

	"github.com/nats-io/nats.go"
)

type Task struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	ModuleName  string `json:"module_name"`
	Description string `json:"description"`
	Language    string `json:"language"`
}

type Result struct {
	TaskID    string   `json:"task_id"`
	Success   bool     `json:"success"`
	TestCases []string `json:"test_cases"`
	Count     int      `json:"count"`
	Error     string   `json:"error,omitempty"`
}

var tasksProcessed atomic.Int64

func generateTestCases(task Task) ([]string, error) {
	if strings.TrimSpace(task.Description) == "" {
		return nil, fmt.Errorf("description is empty")
	}

	if task.Language != "go" && task.Language != "python" {
		return nil, fmt.Errorf("unsupported language: %s", task.Language)
	}

	cases := []string{
		fmt.Sprintf("test_%s_success", task.ModuleName),
		fmt.Sprintf("test_%s_empty_input", task.ModuleName),
		fmt.Sprintf("test_%s_invalid_input", task.ModuleName),
	}

	return cases, nil
}

func setupLogger(instanceID string) {
	logFile, err := os.OpenFile(
		fmt.Sprintf("agent-%s.log", instanceID),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		log.Fatalf("[ERROR] failed to open log file: %v", err)
	}
	multi := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(multi)
	log.SetPrefix(fmt.Sprintf("[instance:%s] ", instanceID))
}

func main() {
	instanceID := os.Getenv("INSTANCE_ID")
	if instanceID == "" {
		instanceID = "1"
	}

	setupLogger(instanceID)

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = nats.DefaultURL
	}

	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("[ERROR] failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	log.Printf("[INFO] test-generator connected to NATS at %s", natsURL)

	nc.QueueSubscribe("tasks.generate", "test-generator-group", func(m *nats.Msg) {
		var task Task
		if err := json.Unmarshal(m.Data, &task); err != nil {
			log.Printf("[ERROR] failed to parse task: %v", err)
			return
		}

		log.Printf("[INFO] received task %s for module %s", task.ID, task.ModuleName)

		cases, err := generateTestCases(task)

		var result Result
		if err != nil {
			log.Printf("[ERROR] task %s failed: %v", task.ID, err)
			result = Result{TaskID: task.ID, Success: false, Error: err.Error()}
		} else {
			tasksProcessed.Add(1)
			log.Printf("[INFO] task %s completed: %d test cases generated, total processed: %d",
				task.ID, len(cases), tasksProcessed.Load())
			result = Result{TaskID: task.ID, Success: true, TestCases: cases, Count: len(cases)}
		}

		response, _ := json.Marshal(result)
		nc.Publish("tasks.completed", response)
	})

	log.Printf("[INFO] test-generator listening on tasks.generate (queue group: test-generator-group)")
	select {}
}

agents/test-generator/go.mod:
module github.com/lab13/agents/test-generator

go 1.22

require github.com/nats-io/nats.go v1.52.0

require (
	github.com/klauspost/compress v1.18.5
	github.com/nats-io/nkeys v0.4.15
	github.com/nats-io/nuid v1.0.1
	golang.org/x/crypto v0.49.0
	golang.org/x/sys v0.42.0
)


---

Задание 4: Разработка оркестратора на Python

Промпт №4.1 (оркестратор на Python)

Дата: 2026-05-21
Цель: Создать оркестратор на Python с asyncio и nats-py, который отправляет
задачи агенту, ожидает результаты и обрабатывает таймауты
Инструмент: Claude

Промпт: Создай оркестратор на Python для мультиагентной системы автоматизации
тестирования ПО. Использовать asyncio и nats-py. Оркестратор отправляет задачи
в топик tasks.generate, слушает tasks.completed, сопоставляет результаты по task_id,
обрабатывает таймаут 30 секунд. Чистый код, без лишних комментариев.

Результат: Создан файл orchestartor/orchestrator.py и orchestartor/requirements.txt

Созданные файлы:

orchestartor/requirements.txt:
nats-py==2.7.2
fastapi==0.115.11
uvicorn[standard]==0.34.0
pytest==8.3.4
pytest-asyncio==0.24.0

orchestartor/orchestrator.py:
import asyncio
import json
import logging
import os
import uuid
from typing import Dict, Optional

import nats

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
    handlers=[
        logging.StreamHandler(),
        logging.FileHandler("orchestrator.log"),
    ],
)
logger = logging.getLogger(__name__)

MAX_RETRIES = 3
RETRY_DELAY = 2


class Orchestrator:
    def __init__(self):
        self.nc: Optional[nats.NATS] = None
        self.pending: Dict[str, asyncio.Future] = {}
        self.tasks_sent = 0
        self.tasks_completed = 0

    async def connect(self):
        nats_url = os.getenv("NATS_URL", "nats://localhost:4222")
        self.nc = await nats.connect(nats_url)
        await self.nc.subscribe("tasks.completed", cb=self._on_result)
        logger.info("orchestrator connected to NATS at %s", nats_url)
        asyncio.create_task(self._log_metrics())

    async def _log_metrics(self):
        while True:
            await asyncio.sleep(30)
            logger.info(
                "metrics: tasks_sent=%d tasks_completed=%d pending=%d",
                self.tasks_sent,
                self.tasks_completed,
                len(self.pending),
            )

    async def _on_result(self, msg):
        result = json.loads(msg.data.decode())
        task_id = result.get("task_id")
        if task_id in self.pending:
            self.pending[task_id].set_result(result)
            del self.pending[task_id]
            self.tasks_completed += 1
            logger.info("task %s completed", task_id)

    async def send_task(self, task_type: str, payload: dict, timeout: int = 30) -> dict:
        task_id = str(uuid.uuid4())
        task = {
            "id": task_id,
            "type": task_type,
            **payload,
        }

        future = asyncio.get_running_loop().create_future()
        self.pending[task_id] = future
        self.tasks_sent += 1

        topic = f"tasks.{task_type}"
        await self.nc.publish(topic, json.dumps(task).encode())
        logger.info("task %s sent to %s", task_id, topic)

        try:
            result = await asyncio.wait_for(future, timeout)
            return result
        except asyncio.TimeoutError:
            del self.pending[task_id]
            logger.error("task %s timed out after %ds", task_id, timeout)
            raise TimeoutError(f"task {task_id} timed out after {timeout}s")

    async def send_task_with_retry(
        self, task_type: str, payload: dict, timeout: int = 30
    ) -> dict:
        last_error = None

        for attempt in range(1, MAX_RETRIES + 1):
            try:
                logger.info("attempt %d/%d for task type %s", attempt, MAX_RETRIES, task_type)
                result = await self.send_task(task_type, payload, timeout)
                logger.info("task type %s succeeded on attempt %d", task_type, attempt)
                return result
            except Exception as e:
                last_error = e
                logger.error("attempt %d failed: %s", attempt, e)
                if attempt < MAX_RETRIES:
                    await asyncio.sleep(RETRY_DELAY)

        logger.error("task type %s failed after %d attempts", task_type, MAX_RETRIES)
        raise last_error

    async def close(self):
        if self.nc:
            await self.nc.close()
            logger.info("orchestrator disconnected")


---

Задание 5: Настройка коммуникации через NATS

Промпт №5.1 (настройка NATS)

Дата: 2026-05-21
Цель: Развернуть NATS в Docker и проверить коммуникацию между оркестратором и агентом
Инструмент: Claude

Промпт: Для мультиагентной системы автоматизации тестирования ПО настрой
коммуникацию через NATS. Нужен go.mod с зависимостью nats.go, скрипт проверки
соединения. Агент слушает tasks.generate, оркестратор публикует туда и слушает
tasks.completed.

Результат: go.mod инициализирован, зависимости установлены через go mod tidy,
NATS запущен через docker-compose up -d, проверка http://localhost:8222/healthz
вернула {"status":"ok"}, агент успешно подключился к NATS.

Вывод агента:
[instance:1] 2026/05/22 00:15:21 [INFO] test-generator connected to NATS at nats://127.0.0.1:4222
[instance:1] 2026/05/22 00:15:21 [INFO] test-generator listening on tasks.generate (queue group: test-generator-group)


---

Задание 6: Логирование и мониторинг

Промпт №6.1 (логирование и метрики)

Дата: 2026-05-22
Цель: Добавить логирование в агент (в файл + консоль) и счётчик обработанных задач
Инструмент: Claude

Промпт: Для агента test-generator на Go добавить запись логов в файл agent.log
параллельно с консолью. Добавить счётчик обработанных задач (атомарный счётчик).
В оркестраторе логирование уже есть, добавить вывод метрик (tasks_sent, tasks_completed)
в лог каждые 30 секунд.

Результат: Обновлены agents/test-generator/main.go и orchestartor/orchestrator.py.
Агент пишет логи в консоль и файл agent-{instance_id}.log через io.MultiWriter.
Добавлен атомарный счётчик tasksProcessed (sync/atomic).
Оркестратор выводит метрики каждые 30 секунд.

Пример лога агента (agent-1.log):
[instance:1] 2026/05/22 00:19:33 [INFO] test-generator connected to NATS at nats://127.0.0.1:4222
[instance:1] 2026/05/22 00:19:33 [INFO] test-generator listening on tasks.generate (queue group: test-generator-group)
[instance:1] 2026/05/22 00:20:59 [INFO] received task test-0 for module calculator
[instance:1] 2026/05/22 00:20:59 [INFO] task test-0 completed: 3 test cases generated, total processed: 1

Пример лога оркестратора (orchestrator.log):
2026-05-22 00:45:43,520 [INFO] metrics: tasks_sent=0 tasks_completed=0 pending=0
2026-05-22 00:46:13,537 [INFO] metrics: tasks_sent=1 tasks_completed=1 pending=0


---

Задание 7: Обработка ошибок и таймаутов

Промпт №7.1 (retry и таймауты)

Дата: 2026-05-22
Цель: Добавить в оркестратор механизм повторной отправки задачи при сбое
(retry не более 3 раз) и таймаут ожидания результата
Инструмент: Claude

Промпт: В оркестраторе на Python добавить метод send_task_with_retry который
повторяет отправку задачи до 3 раз при TimeoutError или Exception с задержкой
между попытками. Логировать каждую попытку и финальный результат.

Результат: Обновлён orchestartor/orchestrator.py. Добавлен метод send_task_with_retry
с константами MAX_RETRIES=3 и RETRY_DELAY=2 секунды.

Логика retry из orchestrator.log:
2026-05-22 00:46:03,368 [INFO] attempt 1/3 for task type generate
2026-05-22 00:46:03,369 [INFO] task d62b907f-943d-4a96-b6fe-d37c3576116f sent to tasks.generate
2026-05-22 00:46:03,375 [INFO] task d62b907f-943d-4a96-b6fe-d37c3576116f completed
2026-05-22 00:46:03,376 [INFO] task type generate succeeded on attempt 1


---

Задание 8: Запуск нескольких агентов одного типа

Промпт №8.1 (балансировка нагрузки)

Дата: 2026-05-22
Цель: Запустить 2-3 экземпляра агента test-generator и настроить балансировку
нагрузки через NATS Queue Groups
Инструмент: Claude

Промпт: В агенте test-generator на Go заменить обычный Subscribe на QueueSubscribe
с группой "test-generator-group". Это позволит запустить несколько экземпляров
агента и NATS будет автоматически распределять задачи между ними.

Результат: Обновлён agents/test-generator/main.go — Subscribe заменён на QueueSubscribe.
Добавлен INSTANCE_ID через переменную окружения для различения экземпляров в логах.
Запущены 3 экземпляра агента, отправлено 6 задач — распределились автоматически.

Команды запуска:
$env:INSTANCE_ID="1"; go run main.go
$env:INSTANCE_ID="2"; go run main.go
$env:INSTANCE_ID="3"; go run main.go

Распределение задач между агентами:
agent-1.log:
[instance:1] received task test-0 → completed (total: 1)

agent-2.log:
[instance:2] received task test-1 → completed (total: 1)
[instance:2] received task test-4 → completed (total: 2)

agent-3.log:
[instance:3] received task test-2 → completed (total: 1)
[instance:3] received task test-3 → completed (total: 2)
[instance:3] received task test-5 → completed (total: 3)


---

Задание 9: Создание API для запуска задач

Промпт №9.1 (FastAPI)

Дата: 2026-05-22
Цель: Создать REST API на FastAPI который принимает HTTP запросы,
передаёт задачи оркестратору и возвращает результат
Инструмент: Claude

Промпт: Создай файл orchestartor/api.py на FastAPI. Эндпоинты:
POST /tasks/generate — отправить задачу агенту test-generator,
GET /health — проверка состояния сервиса.
Использовать класс Orchestrator из orchestrator.py.
При старте приложения подключаться к NATS, при остановке — отключаться.
Использовать современный lifespan вместо устаревшего on_event.

Результат: Создан файл orchestartor/api.py

Созданные файлы:

orchestartor/api.py:
import asyncio
import logging
from contextlib import asynccontextmanager

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

from orchestrator import Orchestrator

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
    handlers=[
        logging.StreamHandler(),
        logging.FileHandler("api.log"),
    ],
)
logger = logging.getLogger(__name__)

orchestrator = Orchestrator()


@asynccontextmanager
async def lifespan(app: FastAPI):
    await orchestrator.connect()
    logger.info("API started")
    yield
    await orchestrator.close()
    logger.info("API stopped")


app = FastAPI(title="Test Automation MAS API", lifespan=lifespan)


class GenerateRequest(BaseModel):
    module_name: str
    description: str
    language: str = "go"


class GenerateResponse(BaseModel):
    task_id: str
    success: bool
    test_cases: list[str] = []
    count: int = 0
    error: str = ""


@app.get("/health")
async def health():
    return {
        "status": "ok",
        "tasks_sent": orchestrator.tasks_sent,
        "tasks_completed": orchestrator.tasks_completed,
    }


@app.post("/tasks/generate", response_model=GenerateResponse)
async def generate_tests(request: GenerateRequest):
    try:
        result = await orchestrator.send_task_with_retry(
            task_type="generate",
            payload={
                "module_name": request.module_name,
                "description": request.description,
                "language": request.language,
            },
        )
        return GenerateResponse(
            task_id=result.get("task_id", ""),
            success=result.get("success", False),
            test_cases=result.get("test_cases", []),
            count=result.get("count", 0),
            error=result.get("error", ""),
        )
    except TimeoutError as e:
        logger.error("timeout: %s", e)
        raise HTTPException(status_code=504, detail=str(e))
    except Exception as e:
        logger.error("error: %s", e)
        raise HTTPException(status_code=500, detail=str(e))

Вывод при запуске:
INFO:     Uvicorn running on http://127.0.0.1:8000
INFO:     Waiting for application startup.
2026-05-22 00:45:13,511 [INFO] orchestrator connected to NATS at nats://localhost:4222
2026-05-22 00:45:13,511 [INFO] API started
INFO:     Application startup complete.
2026-05-22 00:46:03,368 [INFO] attempt 1/3 for task type generate
2026-05-22 00:46:03,375 [INFO] task d62b907f-943d-4a96-b6fe-d37c3576116f completed
2026-05-22 00:46:03,376 [INFO] task type generate succeeded on attempt 1
INFO:     127.0.0.1:52446 - "POST /tasks/generate HTTP/1.1" 200 OK


---

Задание 10: Тестирование системы

Промпт №10.1 (тесты)

Дата: 2026-05-22
Цель: Написать модульные тесты для агента на Go и оркестратора на Python
Инструмент: Claude

Промпт: Для агента test-generator на Go написать тесты в main_test.go
используя стандартный пакет testing. Тестировать функцию generateTestCases:
успешная генерация, пустой description, неподдерживаемый язык.
Для оркестратора на Python написать тесты в orchestartor/tests/test_orchestrator.py
используя pytest и unittest.mock для мока NATS.

Результат: Созданы agents/test-generator/main_test.go и orchestartor/tests/test_orchestrator.py

Созданные файлы:

agents/test-generator/main_test.go:
package main

import (
	"testing"
)

func TestGenerateTestCases_Success(t *testing.T) {
	task := Task{
		ID:          "test-1",
		ModuleName:  "calculator",
		Description: "math operations module",
		Language:    "go",
	}

	cases, err := generateTestCases(task)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(cases) < 3 {
		t.Fatalf("expected at least 3 test cases, got %d", len(cases))
	}
}

func TestGenerateTestCases_EmptyDescription(t *testing.T) {
	task := Task{
		ID:          "test-2",
		ModuleName:  "calculator",
		Description: "",
		Language:    "go",
	}

	_, err := generateTestCases(task)

	if err == nil {
		t.Fatal("expected error for empty description, got nil")
	}
	if err.Error() != "description is empty" {
		t.Fatalf("expected 'description is empty', got '%s'", err.Error())
	}
}

func TestGenerateTestCases_UnsupportedLanguage(t *testing.T) {
	task := Task{
		ID:          "test-3",
		ModuleName:  "calculator",
		Description: "math operations",
		Language:    "java",
	}

	_, err := generateTestCases(task)

	if err == nil {
		t.Fatal("expected error for unsupported language, got nil")
	}
}

func TestGenerateTestCases_PythonLanguage(t *testing.T) {
	task := Task{
		ID:          "test-4",
		ModuleName:  "parser",
		Description: "text parser module",
		Language:    "python",
	}

	cases, err := generateTestCases(task)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(cases) < 3 {
		t.Fatalf("expected at least 3 test cases, got %d", len(cases))
	}
}

orchestartor/tests/test_orchestrator.py:
import asyncio
import pytest
from unittest.mock import AsyncMock, MagicMock
from orchestrator import Orchestrator


@pytest.fixture
def orchestrator():
    return Orchestrator()


def test_orchestrator_initial_state(orchestrator):
    assert orchestrator.tasks_sent == 0
    assert orchestrator.tasks_completed == 0
    assert orchestrator.pending == {}


@pytest.mark.asyncio
async def test_send_task_increments_tasks_sent(orchestrator):
    orchestrator.nc = AsyncMock()

    async def fake_publish(topic, data):
        task_id = list(orchestrator.pending.keys())[0]
        orchestrator.pending[task_id].set_result({
            "task_id": task_id,
            "success": True,
            "test_cases": [],
            "count": 0
        })

    orchestrator.nc.publish = fake_publish

    result = await orchestrator.send_task(
        "generate",
        {"module_name": "calc", "description": "test", "language": "go"}
    )

    assert orchestrator.tasks_sent == 1
    assert result["success"] is True


@pytest.mark.asyncio
async def test_on_result_completes_future(orchestrator):
    future = asyncio.get_event_loop().create_future()
    orchestrator.pending["task-123"] = future

    msg = MagicMock()
    msg.data = b'{"task_id": "task-123", "success": true}'

    await orchestrator._on_result(msg)

    assert future.done()
    assert orchestrator.tasks_completed == 1
    assert "task-123" not in orchestrator.pending


@pytest.mark.asyncio
async def test_on_result_ignores_unknown_task(orchestrator):
    msg = MagicMock()
    msg.data = b'{"task_id": "unknown-id", "success": true}'

    await orchestrator._on_result(msg)

    assert orchestrator.tasks_completed == 0


@pytest.mark.asyncio
async def test_send_task_timeout(orchestrator):
    orchestrator.nc = AsyncMock()
    orchestrator.nc.publish = AsyncMock()

    with pytest.raises(TimeoutError):
        await orchestrator.send_task(
            "generate",
            {"module_name": "calc", "description": "test", "language": "go"},
            timeout=0.01,
        )

Вывод тестов Go:
=== RUN   TestGenerateTestCases_Success
--- PASS: TestGenerateTestCases_Success (0.00s)
=== RUN   TestGenerateTestCases_EmptyDescription
--- PASS: TestGenerateTestCases_EmptyDescription (0.00s)
=== RUN   TestGenerateTestCases_UnsupportedLanguage
--- PASS: TestGenerateTestCases_UnsupportedLanguage (0.00s)
=== RUN   TestGenerateTestCases_PythonLanguage
--- PASS: TestGenerateTestCases_PythonLanguage (0.00s)
PASS
ok      github.com/lab13/agents/test-generator  1.813s

Вывод тестов Python:
tests/test_orchestrator.py::test_orchestrator_initial_state PASSED        [ 20%]
tests/test_orchestrator.py::test_send_task_increments_tasks_sent PASSED   [ 40%]
tests/test_orchestrator.py::test_on_result_completes_future PASSED        [ 60%]
tests/test_orchestrator.py::test_on_result_ignores_unknown_task PASSED    [ 80%]
tests/test_orchestrator.py::test_send_task_timeout PASSED                 [100%]
5 passed in 0.63s


---

Задание 11: Документирование архитектуры

Промпт №11.1 (диаграмма архитектуры)

Дата: 2026-05-22
Цель: Создать диаграмму взаимодействия агентов на Mermaid и описание
каждого компонента системы
Инструмент: Claude

Промпт: Для мультиагентной системы автоматизации тестирования ПО создай
диаграмму на Mermaid в файле docs/architecture.md. Показать взаимодействие
между клиентом, FastAPI, оркестратором, NATS и агентами.

Результат: Создан файл docs/architecture.md с диаграммой и описанием компонентов.

Созданные файлы:

docs/architecture.md:
# Архитектура системы — Вариант 27: Автоматизация тестирования ПО

## Диаграмма взаимодействия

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

## Компоненты системы

FastAPI (orchestartor/api.py) — REST API сервис, точка входа для клиентов.
Orchestrator (orchestartor/orchestrator.py) — управляющий компонент, retry, таймауты, метрики.
NATS Broker — брокер сообщений, топики tasks.generate и tasks.completed.
test-generator agent — агент на Go, Queue Group, атомарный счётчик, логи в файл.


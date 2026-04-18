# Task Service

Go сервис для управления задачами с поддержкой периодических задач.

## Быстрый запуск

```bash
docker compose up --build
```

> Если схема БД изменилась (или первый запуск после обновления), пересоздай volume:
> ```bash
> docker compose down -v && docker compose up --build
> ```

## URLs

| Адрес | Что |
|---|---|
| http://localhost:8080 | UI (Task Manager) |
| http://localhost:8080/swagger/ | Swagger UI |
| http://localhost:8080/swagger/openapi.json | OpenAPI spec |

## API

Базовый префикс: `/api/v1`

| Метод | Путь | Описание |
|---|---|---|
| `POST` | `/tasks` | Создать задачу |
| `GET` | `/tasks` | Все задачи (без периода) |
| `GET` | `/tasks?from=YYYY-MM-DD&to=YYYY-MM-DD` | Задачи за период |
| `GET` | `/tasks/{id}` | Получить задачу |
| `PUT` | `/tasks/{id}` | Обновить задачу |
| `DELETE` | `/tasks/{id}` | Удалить задачу |

### GET /tasks без параметров

Возвращает все записи из БД в старом формате — только `{id, title, description, status, created_at, updated_at}`. Обратно совместим со старыми клиентами.

### GET /tasks?from=...&to=...

Возвращает расширенный schedule DTO (`ScheduleTask[]`) за период:
- Разовые задачи (`repeatable=none`) с `deadline` внутри периода
- Repeatable-шаблоны на дату своего `deadline` (`virtual=false`)
- Materialized occurrences с `deadline::date` внутри периода
- Virtual occurrences, вычисленные из шаблонов (не хранятся в БД, `virtual=true`)

Максимальный период — 366 дней. Если передан только один параметр — `400`.

### POST /tasks — создание и материализация

Старый body (обратная совместимость):
```json
{ "title": "Prepare release", "description": "...", "status": "new" }
```

Repeatable задача:
```json
{ "title": "Weekly report", "status": "new", "repeatable": "weekly", "schedule_wday": [2], "deadline": "2026-04-18T10:00:00Z" }
```

Materialized occurrence (через `parent_id`):
```json
{ "parent_id": 42, "title": "Changed title", "status": "done", "deadline": "2026-04-21T10:00:00Z" }
```

Правила для materialized occurrence: parent должен быть repeatable; `deadline` обязателен; дата `deadline` должна совпадать с расписанием parent; уникальность по `parent_id + DATE(deadline)` — повторный запрос обновляет существующую запись.

## Повторяемость (repeatable)

| Значение | Смысл |
|---|---|
| `none` | Разовая задача, `deadline` обязателен |
| `daily` | Каждый день; если `schedule_mday` передан — только указанные дни месяца |
| `weekly` | Выбранные дни недели через `schedule_wday` (обязателен) |
| `monthly` | Выбранные дни месяца через `schedule_mday` (обязателен) |

## Расписание

API и UI принимают человекочитаемые номера:
- `schedule_wday`: массив `1..7`, где `1 = Пн`, `7 = Вс` — например, `[1, 5]` = Пн+Пт
- `schedule_mday`: массив `1..31` — например, `[1, 15]` = 1-е и 15-е числа

Backend конвертирует значения в bitmask через `1 << (day - 1)` перед сохранением.
В БД хранятся только `schedule_wday` и `schedule_mday` как `INT` bitmask.

## Тесты

```bash
go test ./...
```

## Checks

```bash
make ci
make docker-build
make smoke
```

- `make ci` — быстрая локальная проверка: форматирование, тесты, валидация OpenAPI, сборка бинаря.
- `make docker-build` — проверяет, что Dockerfile собирается без ошибок.
- `make smoke` — поднимает полный стек (PostgreSQL + приложение) и проверяет `/swagger/openapi.json` и `/api/v1/tasks`.

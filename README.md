# Task Service

HTTP API для модуля трекера задач медицинской информационной системы.

В исходном проекте уже был реализован базовый CRUD для задач. В рамках тестового задания проект расширен полноценной поддержкой периодических задач через шаблоны, генерацию экземпляров задач, историю изменений и защиту от конкурентных обновлений.

## Что реализовано

Поддержаны все типы периодичности из задания:

- ежедневные: каждый `n`-й день
- ежемесячные: на конкретное число месяца от `1` до `30`
- на конкретные даты
- по четным или нечетным дням месяца

Дополнительно реализованы возможности, которые делают решение ближе к реальному продукту:

- `preview` расписания до сохранения шаблона
- генерация реальных задач по шаблону
- ограничение генерации через `end_date`
- ограничение числа повторений через `max_occurrences`
- отдельный endpoint `pause`
- отдельный endpoint `resume`
- `archive` и `activate` для скрытия шаблона без удаления
- soft delete шаблонов без потери исторической связи задач с шаблоном
- история шаблона: события изменений и все созданные им задачи
- optimistic locking через `version`
- фильтрация, пагинация, сортировка и `total` в списках
- unit-тесты, HTTP smoke-тесты и интеграционные тесты с Postgres

## Идея решения

Периодическая задача в системе представлена не одной задачей, а шаблоном.

Шаблон хранит:

- правило периодичности
- стартовую дату
- ограничения генерации
- начальный статус для новых задач
- состояние паузы
- признак `is_inactive`
- версию `version`

На основе шаблона создаются обычные задачи в таблице `tasks`. У каждой сгенерированной задачи есть:

- дата `scheduled_for`
- ссылка на шаблон в `source_template_id`
- собственный независимый статус

Такой подход позволяет:

- независимо отслеживать выполнение по каждой дате
- не терять историю уже выданных задач
- безопасно менять шаблон без потери завершенной работы
- хранить аудит изменений шаблона отдельно от самих задач

## Почему выбрано именно такое решение

Я сознательно не стал хранить периодическую задачу как одну запись с "виртуальными" повторениями на лету.

Выбранная модель с шаблонами и реальными экземплярами задач лучше подходит под бизнес-сценарий трекера задач, потому что:

- у каждой даты появляется собственная задача с независимым статусом
- изменения шаблона не переписывают уже выполненную работу задним числом
- история происхождения задачи сохраняется через `source_template_id`
- API остается понятным: обычные задачи и правила их генерации разделены
- решение проще расширять дальше: пауза, архивирование, история, optimistic locking и аудит естественно ложатся на модель шаблона
- такая структура лучше отражает реальные потребности персонала, чем вычисление "виртуальных" задач только при чтении

## Как работает жизненный цикл шаблона

### Создание

При создании шаблона:

- валидируются входные данные
- шаблон сохраняется в БД
- в одной транзакции пишется событие в историю
- генерируются задачи на горизонт `365` дней вперед

### Обновление

При обновлении шаблона используется `apply_mode`:

- `all`: пересобрать все будущие задачи
- `new_only`: пересобрать только будущие задачи со статусом `new`
- `none`: обновить только сам шаблон

Задача на текущий день не удаляется и не пересоздается. Это сделано специально, чтобы не потерять уже начатую или завершенную работу.

### Пауза

Поддерживаются два режима:

- бессрочная пауза через `POST /api/v1/task-templates/{id}/pause` без `paused_until`
- пауза до даты через `paused_until`

Во время паузы новые будущие задачи не создаются.

### Возобновление

`POST /api/v1/task-templates/{id}/resume`:

- снимает паузу
- повышает `version`
- пишет событие в историю
- снова догенерирует будущие задачи

### Archive / Activate

`archive` и `activate` работают отдельно от soft delete:

- `archive` скрывает шаблон из обычного списка активных шаблонов
- `activate` возвращает шаблон в активное состояние
- история шаблона и связь задач с ним сохраняются

Важно: `activate` снимает только `is_inactive`. Если шаблон был поставлен на паузу, для полного возврата в работу после этого нужен `resume`.

### Удаление

Удаление шаблона выполнено как soft delete:

- шаблон исчезает из обычного API списка
- будущие задачи удаляются, начиная с завтрашнего дня
- прошлые и сегодняшняя задачи остаются
- у исторических задач сохраняется `source_template_id`
- в истории шаблона сохраняется событие удаления

## История шаблона

Добавлен endpoint:

- `GET /api/v1/task-templates/{id}/history`

Он возвращает:

- сам шаблон
- все задачи, созданные этим шаблоном
- события истории шаблона

Сейчас фиксируются события:

- `created`
- `updated`
- `paused`
- `resumed`
- `archived`
- `activated`
- `deleted`

## Списки, фильтры и сортировка

Все list endpoints возвращают:

```json
{
  "items": [],
  "total": 0
}
```

### `GET /api/v1/tasks`

Поддерживает:

- `status`
- `date_from`
- `date_to`
- `source_template_id`
- `limit`
- `offset`
- `sort_by`
- `sort_order`

Поддерживаемые `sort_by`:

- `scheduled_for`
- `created_at`
- `updated_at`
- `status`
- `id`

### `GET /api/v1/task-templates`

Поддерживает:

- `recurrence`
- `is_paused`
- `completed`
- `is_inactive`
- `include_inactive`
- `limit`
- `offset`
- `sort_by`
- `sort_order`

Поддерживаемые `sort_by`:

- `created_at`
- `updated_at`
- `start_date`
- `title`
- `id`

По умолчанию обычный список шаблонов скрывает `is_inactive=true`.

## Optimistic Locking

Для всех изменений шаблона используется поле `version`.

Это касается:

- `PUT /api/v1/task-templates/{id}`
- `POST /api/v1/task-templates/{id}/pause`
- `POST /api/v1/task-templates/{id}/resume`
- `POST /api/v1/task-templates/{id}/archive`
- `POST /api/v1/task-templates/{id}/activate`
- `DELETE /api/v1/task-templates/{id}?version=...`

Если клиент отправляет устаревшую версию, API возвращает `409 Conflict`.

## API

### Задачи

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

### Шаблоны периодических задач

- `POST /api/v1/task-templates/preview`
- `POST /api/v1/task-templates`
- `GET /api/v1/task-templates`
- `GET /api/v1/task-templates/{id}`
- `GET /api/v1/task-templates/{id}/history`
- `POST /api/v1/task-templates/{id}/pause`
- `POST /api/v1/task-templates/{id}/resume`
- `POST /api/v1/task-templates/{id}/archive`
- `POST /api/v1/task-templates/{id}/activate`
- `PUT /api/v1/task-templates/{id}`
- `DELETE /api/v1/task-templates/{id}?version=...`

## Примеры запросов

### Создание шаблона

```json
{
  "title": "Ежедневный обзвон пациентов",
  "description": "Проверить состояние после выписки",
  "initial_status": "new",
  "start_date": "2026-04-24",
  "max_occurrences": 10,
  "recurrence": {
    "type": "daily",
    "every_n_days": 1
  }
}
```

### Обновление шаблона

```json
{
  "title": "Ежедневный обзвон пациентов",
  "description": "Новая инструкция",
  "initial_status": "new",
  "start_date": "2026-04-24",
  "version": 3,
  "apply_mode": "new_only",
  "recurrence": {
    "type": "daily",
    "every_n_days": 1
  }
}
```

### Пауза шаблона

```json
{
  "version": 4,
  "paused_until": "2026-04-30"
}
```

### Resume / Archive / Activate

```json
{
  "version": 5
}
```

## Структура проекта

```text
cmd/
  api/
    main.go

internal/
  domain/
    task/
      task.go
      errors.go
    tasktemplate/
      template.go
      errors.go

  usecase/
    task/
      ports.go
      service.go
      errors.go
    tasktemplate/
      ports.go
      service.go
      schedule.go
      validation.go
      schedule_test.go
      errors.go

  repository/
    postgres/
      task_repository.go
      task_template_repository.go
      tx.go
      integration_test.go

  infrastructure/
    postgres/
      pool.go

  transport/
    http/
      router.go
      handlers/
        dto.go
        task_handler.go
        task_template_dto.go
        task_template_handler.go
        smoke_test.go
      docs/
        handler.go
        openapi.json

migrations/
  0001_create_tasks.up.sql
  0002_add_recurring_task_templates.up.sql
  0003_add_template_history_and_versioning.up.sql

Dockerfile
docker-compose.yml
README.md
```

## Принятые допущения

Ниже перечислены основные предположения, которые я принял там, где задание не задает поведение буквально.

1. Периодическая задача должна иметь отдельный экземпляр на каждую дату, а не вычисляться только при чтении. Это нужно, чтобы статус выполнения хранился независимо для каждого дня.
2. Генерация выполняется синхронно внутри API, без фонового scheduler. Для тестового задания это делает решение проще, прозрачнее и удобнее для ручной проверки.
3. Горизонт генерации ограничен `365` днями вперед. Это разумный компромисс между простотой реализации и полезностью сценария.
4. Изменение шаблона не должно ломать уже выданную задачу на сегодня. Поэтому пересоздание будущих задач начинается с завтрашней даты.
5. `archive` и soft delete решают разные задачи. `archive` скрывает шаблон из активной работы, но оставляет его как рабочий объект системы, а soft delete означает логическое удаление шаблона.
6. Для защиты от параллельных изменений шаблона используется optimistic locking через `version`, а не pessimistic locking. Для такого API это более простой и уместный способ избежать потери изменений.

## Запуск

Требования:

- Go `1.23+`
- Docker и Docker Compose

Запуск:

```bash
docker compose down -v
docker compose up --build
```

Приложение будет доступно по адресу:

```text
http://localhost:8080
```

## Swagger

- UI: `http://localhost:8080/swagger/`
- OpenAPI JSON: `http://localhost:8080/swagger/openapi.json`

Swagger синхронизирован с текущим API и отражает:

- `pause`
- `history`
- `archive`
- `activate`
- `version`
- `is_inactive`
- `total`
- сортировку

## Проверка

Все тесты:

```bash
go test ./...
```

Покрыты:

- unit-тесты расчета расписаний
- HTTP smoke-тесты
- интеграционные тесты с Postgres
- сценарии soft delete
- `resume`
- `apply_mode`
- фильтрация, пагинация и сортировка
- конфликты версии

Живая проверка через локальный API и Swagger подтвердила:

- создание шаблона
- `pause`
- `history`
- `archive`
- `activate`
- фильтрацию задач по `source_template_id`
- `total` и сортировку в списках

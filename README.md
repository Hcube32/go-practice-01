Практическая работа № 1. Знакомство с Go

Курс «Бэкенд-разработка на языке Go».
Окружение

    Операционная система: Windows 64x.
    Версия Go:  go1.27.3.
    Редактор: Microsoft VS Code.

Выполнено

Выполнены первые четыре практических работы

Запуск первой программы:

Откройте терминал в папке проекта, где находятся main.go и go.mod.

go run .

Проверка сборки и оформления

go fmt ./...
go build ./...

Дополнительные программы

go run .\cmd\average
go run .\cmd\card


Обязательные задания выполнены.

### NEW: Сделана П/Р №5

### NEW: П/Р №6:
Связь projects.id → tasks.project_id: связь вида 1:N. projects.id может содержать много tasks.project_id, но каждая задача относится только к одному проекту. Внешний ключ гарантирует, что нельзя создать задачу для несуществующего проекта.
![проверка того, что у нас 2 проекта и 4 задачи](image.png)

![Результат работы sql/03_select.sql](image-1.png)

![Результат работы sql/04_mutations.sql](image-2.png)

![Результат работы sql/05_verify.sql](image-3.png)

![Результат работы sql/06_assert_constraints.sql](image-4.png)

![Первая ошибка (несущ. проект)](image-5.png)

![Вторая ошибка (Недопустимый приоритет)](image-6.png)

![Третья ошибка (Пустое название проекта )](image-7.png)

![Четвертая ошибка (Удаление проекта, на который ссылаются задачи )](image-8.png)

![Пятая ошибка (Дублирование имени проекта)](image-9.png)

Назначения таблиц:

- `projects` — справочник проектов. Хранит идентификатор (`id`, PK) и уникальное название проекта (`name`). Один проект может содержать много задач (связь 1:N).
- `tasks` — таблица задач проекта. Хранит идентификатор (`id`, PK), ссылку на проект (`project_id`, FK → `projects.id`), заголовок (`title`), статус (`status`), приоритет (`priority`) и время создания (`created_at`). Нельзя создать задачу без существующего проекта или удалить проект, на который есть ссылки.

Инструкция запуска:

1. Требования
- PostgreSQL 16/17+ 
- pgAdmin 4 или утилита psql в терминале VS Code.

2. Создание учебной таблицы:
В терминале VS Code:
createdb -U postgres tasks_lab

### NEW: П/Р №7 сделана:
## Запуск task-db
1. Применить sql-схему из П/Р № 6 к базе `tasks_lab`.
2. Указать DSN:
   `$env:TASKS_DSN = 'host=0.0.0.0 port=5433 user=postgres password=5432 dbname=tasks_lab sslmode=disable`
3. Команды:
   - `go run ./cmd/task-db projects`
   - `go run ./cmd/task-db list`
   - `go run ./cmd/task-db by-project <id>`
   - `go run ./cmd/task-db get <id>`
   - `go run ./cmd/task-db create <projectID> "<title>" <priority>`
   - `go run ./cmd/task-db complete <id>`
   - `go run ./cmd/task-db delete <id>`

### NEW: П/Р №8 сделана:

## Запуск HTTP-сервера

`go run ./cmd/task-http`

### NEW: П/Р Сделана:
## Запуск Gin-сервера
`go run ./cmd/task-gin`

## Таблица маршрутов:

|Метод | Путь | Успех | Ошибки|
|------|------|------|------|
|GET	| /health |	200 {"status":"ok"} | — |
|GET	| /api/v1/tasks | 200 массив всех задач ([], если пусто)| — |
|GET	| /api/v1/tasks?status=new | 200 отфильтрованный массив (new/done)|	400 invalid status |
|GET	| /api/v1/tasks/:id	| 200 одна задача |	400 invalid id, 404 task not found |
|POST	| /api/v1/tasks | 201 созданная задача |	400, 413, 415 |
|любой	| неизвестный путь	| —	|404 {"error":"not found"} |
|неверный | существующий путь | — | 405 {"error":"method not allowed"} |
|GET | /api/v1/tasks?priority=2 | 200 отфильтрованный массив | 400 invalid priority |

Формат ошибок: {"error":"..."}.

## Ошибочные запросы:

# Лишнее поле id:
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/tasks `
  -H "Content-Type: application/json" -d '{"id":10,"title":"X","priority":2}'

# Неверный Content-Type:
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/tasks `
  -H "Content-Type: text/plain" -d '{}'

# Неподдерживаемый метод:
curl.exe -i -X DELETE http://127.0.0.1:8080/api/v1/tasks

# Пустое/пробельное название:
curl.exe -i -X POST http://127.0.0.1:8080/api/v1/tasks `
  -H "Content-Type: application/json" -d '{"title":"   ","priority":2}'

# D не является числом:
curl.exe -i http://127.0.0.1:8080/api/v1/tasks/abc

## Почему после перезапуска задачи исчезают

`Хранилище Store хранит задачи только в оперативной памяти процесса тк Go-срез под защитой sync.RWMutex. Оно не пишет данные ни в PostgreSQL, ни в файл. При остановке или перезапуске процесса память освобождается, Store создаётся заново пустым, поэтому GET /api/v1/tasks снова возвращает []`

### NEW: П/Р №10 сделана:
## Запуск task-api
1. Применить `01_schema.sql` к учебной базе `tasks_lab`.
2. Задать DSN:
   $env:TASKS_DSN = 'host=127.0.0.1 port=5433 user=postgres password=5432 dbname=tasks_lab sslmode=disable
   go run ./cmd/task-api

### Маршруты /api/v1:
|Метод|	Путь|	Успех|	Ошибки|
|-----|-----|-----|-----|
|GET	| /projects |	200, массив проектов |	500 |
|GET	| /tasks |	200, массив задач (с Project) |	— |
|GET	| /tasks?status=...&project_id=...|	200, отфильтрованный массив |	400 |
|GET	| /tasks/:id |	200, задача с Project |	400, 404 |
|POST	| /tasks |	201, задача (status:"new")	| 400, 404, 409, 413, 415 |
|PUT	| /tasks/:id |	200, обновлённая задача	| 400, 404, 413, 415 |
|DELETE	| /tasks/:id |	204, без тела |	400, 404 |

### Почему данные остаются после перезапуска?

`Задачи хранятся в PostgreSQL. Сервер при старте заново подключается к БД, поэтому записи не пропадают (в отличие от cmd/task-gin, где Store в памяти).`




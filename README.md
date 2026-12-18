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
- PostgreSQL 16/17+ (локально или Docker).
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



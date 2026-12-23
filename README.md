# Todo API — учебный REST API с документацией Swagger

Небольшой REST-сервис для управления пользователями и задачами: пять операций над каждой из двух
сущностей, хранение в памяти, без внешних зависимостей и базы данных. Проект оформлен как рабочий:
все эндпоинты описаны Swagger-аннотациями, из кода генерируется `docs/swagger.json`, а интерфейс
Swagger UI открывается локально.

Что можно сделать через API: создать пользователя, получить список и одного пользователя, изменить и
удалить его; то же самое с задачами. Каждая задача привязана к пользователю полем `user_id`.

**Документация API (Swagger UI):** http://localhost:8080/swagger/ — открывается после запуска сервиса.

## Что в репозитории

| Файл | Что внутри |
|---|---|
| `README.md` | этот файл: описание, запуск, контракт API, примеры |
| `SOLUTION.md` | требования задания → результат, что изменено в коде и почему |
| `PROMPTS.md` | промпты к ИИ-ассистенту и разбор того, что пришлось править руками |
| `ASSIGNMENT.md` | текст учебного задания |
| `internal/handlers/`, `internal/models/` | обработчики и модели вместе с аннотациями |
| `docs/swagger.json` | сгенерированная спецификация (пересобирается одной командой) |
| `screenshots/` | снимки Swagger UI |

## Чем проверено

| Проверка | Результат |
|---|---|
| `go build ./...`, `go vet ./...` | без ошибок |
| Эндпоинты в `docs/swagger.json` | 10 из 10, у каждого описание, теги и набор кодов |
| Поля схем с описанием | 11 схем, 0 полей без `description` |
| Повторный `swag init` | спецификация не меняется (воспроизводимо) |
| 15 живых запросов к сервису | коды и тела совпали с описанными: 200, 201, 204, 400, 404 |
| Swagger UI | все операции, схемы и коды видны — см. `screenshots/` |


## Требования

| Что нужно | Версия | Зачем |
|---|---|---|
| Go | 1.21+ (проверено на 1.27.5) | компиляция и запуск сервиса |
| Swaggo CLI (`swag`) | 1.16.2 | генерация `docs/swagger.json` из аннотаций |
| curl или Swagger UI | любая | проверка запросов |

Установка Swaggo CLI:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

Убедитесь, что `$(go env GOPATH)/bin` есть в `PATH`: иначе команда `swag` не найдётся.

## Установка и запуск

```bash
git clone https://gitverse.ru/netology/ai-assist-it.git
cd ai-assist-it

go mod download                                 # подтянуть зависимости
swag init -g main.go -o docs --parseInternal    # сгенерировать docs/swagger.json
go run main.go
```

Что должно произойти после запуска:

```text
2026/12/23 18:28:41 Сервер запущен на http://localhost:8080
2026/12/23 18:28:41 Swagger UI доступен по адресу: http://localhost:8080/swagger/
```

- сервис слушает порт **8080**, базовый путь API — `/api/v1`;
- Swagger UI — http://localhost:8080/swagger/, спецификация — http://localhost:8080/docs/swagger.json;
- данных при старте нет: списки пустые, идентификаторы начинаются с 1;
- состояние живёт в памяти процесса — после остановки сервиса созданные записи пропадают.

Флаг `--parseInternal` обязателен: обработчики и модели лежат в пакетах внутри `internal/`, без него
`swag` их не увидит и спецификация получится пустой.

## Зависимости

Основные (из `go.mod`):

| Модуль | Версия | Роль |
|---|---|---|
| github.com/go-chi/chi/v5 | 5.0.10 | роутер и middleware |
| github.com/swaggo/http-swagger/v2 | 2.0.2 | раздача Swagger UI на `/swagger/` |
| github.com/swaggo/swag | 1.16.2 | парсер аннотаций и генератор спецификации |

Косвенные (`go.sum`): `github.com/KyleBanks/depth`, `github.com/go-openapi/*`, `github.com/mailru/easyjson`,
`github.com/swaggo/files/v2`, `golang.org/x/tools`, `gopkg.in/yaml.v3`.

## Описание API

Базовый URL: `http://localhost:8080/api/v1`. Формат — JSON (`Content-Type: application/json`).
Аутентификации нет.

| Метод | Путь | Назначение | Успех | Ошибки |
|---|---|---|---|---|
| GET | `/users` | список пользователей | 200 | — |
| POST | `/users` | создать пользователя | 201 | 400 |
| GET | `/users/{id}` | пользователь по id | 200 | 400, 404 |
| PUT | `/users/{id}` | изменить пользователя | 200 | 400, 404 |
| DELETE | `/users/{id}` | удалить пользователя | 204 | 400, 404 |
| GET | `/todos` | список задач | 200 | — |
| POST | `/todos` | создать задачу | 201 | 400 |
| GET | `/todos/{id}` | задача по id | 200 | 400, 404 |
| PUT | `/todos/{id}` | изменить задачу | 200 | 400, 404 |
| DELETE | `/todos/{id}` | удалить задачу | 204 | 400, 404 |

Полная интерактивная документация со схемами полей — Swagger UI: http://localhost:8080/swagger/.

**Формат ответа.** Успех — конверт `success` + `data`:

```json
{ "success": true, "data": { "id": 1 } }
```

Ошибка — `error` (машинный код: `bad_request`, `not_found`) + `message` (текст для человека):

```json
{ "error": "not_found", "message": "Пользователь не найден" }
```

Коды: `400` — путь `{id}` не является числом или тело запроса не разбирается как JSON; `404` — записи
с таким `id` нет; `204` — удаление прошло, тело ответа пустое.

Поля запросов:

| Сущность | Поле | Тип | Правила |
|---|---|---|---|
| User | `email` | string | обязательное, email |
| User | `name` | string | обязательное, до 100 символов |
| Todo | `user_id` | int | обязательное |
| Todo | `title` | string | обязательное, до 200 символов |
| Todo | `description` | string | необязательное, до 1000 символов |
| Todo | `done` | bool | по умолчанию `false` |

В `PUT` передаются только изменяемые поля: остальные остаются как были.

## Примеры запросов и ответов

Все ответы ниже — реальные, получены прогоном на локальном сервисе.

**Список пользователей**

```bash
# curl http://localhost:8080/api/v1/users
200 OK
{"success":true,"data":[]}
```

**Создание пользователя**

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email":"ivan.petrov@example.com","name":"Иван Петров"}'

201 Created
{"success":true,"data":{"id":2,"email":"ivan.petrov@example.com","name":"Иван Петров","created_at":"2026-12-23T18:34:34.6300988+03:00"}}
```

**Пользователь по идентификатору**

```bash
# curl http://localhost:8080/api/v1/users/2
200 OK
{"success":true,"data":{"id":2,"email":"ivan.petrov@example.com","name":"Иван Петров","created_at":"2026-12-23T18:34:34.6300988+03:00"}}
```

**Ошибки чтения**

```bash
# curl http://localhost:8080/api/v1/users/999
404 Not Found
{"error":"not_found","message":"Пользователь не найден"}

# curl http://localhost:8080/api/v1/users/abc
400 Bad Request
{"error":"bad_request","message":"Неверный ID"}
```

**Обновление пользователя (меняем только имя)**

```bash
curl -X PUT http://localhost:8080/api/v1/users/2 \
  -H "Content-Type: application/json" \
  -d '{"name":"Иван Петров-Сидоров"}'

200 OK
{"success":true,"data":{"id":2,"email":"ivan.petrov@example.com","name":"Иван Петров-Сидоров","created_at":"2026-12-23T18:34:34.6300988+03:00"}}
```

**Создание задачи**

```bash
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"user_id":2,"title":"Подготовить отчёт","description":"Свести цифры за квартал"}'

201 Created
{"success":true,"data":{"id":2,"user_id":2,"title":"Подготовить отчёт","description":"Свести цифры за квартал","done":false,"created_at":"2026-12-23T18:34:35.0386621+03:00","updated_at":"2026-12-23T18:34:35.0386621+03:00"}}
```

**Обновление задачи (отметить выполненной)**

```bash
curl -X PUT http://localhost:8080/api/v1/todos/2 \
  -H "Content-Type: application/json" \
  -d '{"done":true}'

200 OK
{"success":true,"data":{"id":2,"user_id":2,"title":"Подготовить отчёт","description":"Свести цифры за квартал","done":true,"created_at":"2026-12-23T18:34:35.0386621+03:00","updated_at":"2026-12-23T18:34:35.1254902+03:00"}}
```

**Битый JSON в теле запроса**

```bash
# curl -X POST http://localhost:8080/api/v1/todos -H "Content-Type: application/json" -d '{"user_id":2,'
400 Bad Request
{"error":"bad_request","message":"Невалидный запрос"}
```

**Удаление и повторное чтение**

```bash
# curl -X DELETE http://localhost:8080/api/v1/todos/2
204 No Content

# curl http://localhost:8080/api/v1/todos/2
404 Not Found
{"error":"not_found","message":"Задача не найдена"}
```

## Структура проекта

```text
.
├── main.go                        точка входа, роутер, общая информация для Swagger
├── internal/
│   ├── handlers/
│   │   ├── response.go            общие помощники: JSON-ответ и JSON-ошибка
│   │   ├── user.go                обработчики пользователей + аннотации
│   │   └── todo.go                обработчики задач + аннотации
│   └── models/
│       ├── user.go                User, CreateUserRequest, UpdateUserRequest, ErrorResponse
│       ├── todo.go                Todo, CreateTodoRequest, UpdateTodoRequest
│       └── responses.go           конверты ответа с типизированным полем data
├── docs/                          сгенерировано swag: swagger.json, swagger.yaml, docs.go
├── screenshots/                   снимки Swagger UI и проверок
├── PROMPTS.md                     промпты, с которыми генерировались описания
├── go.mod / go.sum
└── README.md
```

Чек-лист по структуре:

- [x] `main.go` — регистрация маршрутов и общая информация о API (`@title`, `@version`, `@BasePath`);
- [x] в файлах обработчиков аннотации есть у каждой функции (10 из 10);
- [x] модели с docstring'ами: описание у каждого типа и каждого поля;
- [x] конверты ответа с конкретным типом `data` — Swagger показывает реальную схему, а не пустой `object`;
- [x] единый формат ошибки `error`/`message`, и он же описан в спецификации;
- [x] `docs/swagger.json` пересобирается одной командой;
- [x] Swagger UI и спецификация раздаются тем же сервисом на `/swagger/` и `/docs/swagger.json`;
- [x] примеры в README проверены запуском, коды ответов совпадают с описанными.

## Скриншоты

| Файл | Что видно |
|---|---|
| `screenshots/swagger-overview.png` | обзор: описание API, группы `todos` и `users`, все 10 операций |
| `screenshots/swagger-post.png` | раскрытый `POST /users`: тело запроса с примером, ответы 201 и 400 |
| `screenshots/swagger-get-404.png` | раскрытый `GET /users/{id}`: параметр пути и ответы 200, 400, 404 |
| `screenshots/swagger-models.png` | раздел Models: все схемы с описаниями полей |

## Как обновлять документацию

1. Правите обработчик или модель — правите аннотации рядом с кодом.
2. `swag init -g main.go -o docs --parseInternal` — спецификация пересобирается.
3. Изменился контракт (новый эндпоинт, поле, код ответа) — в том же изменении обновите примеры в README.

## Ограничения

- **Данные только в памяти.** Перезапуск сервиса очищает всё; базы данных и миграций в проекте нет.
- **Аутентификации и прав доступа нет.** Любой клиент может читать и удалять записи.
- **Проверка полей не реализована.** Теги `validate` в моделях описывают ограничения для документации,
  но сервер их не проверяет. Ответ `400` приходит только на неразбираемый JSON и на нечисловой `{id}`.
- **`user_id` у задачи не проверяется** на существование пользователя.
- Спецификация в формате **Swagger 2.0** — это формат, который генерирует `swag` 1.16.2.

## Как использовался ИИ

Логика, роутинг и структура проекта — исходные, из репозитория курса. С помощью ИИ-ассистента
подготовлены тексты документации: аннотации к обработчикам, docstring'и к моделям и полям, черновик
README. Промпты и разбор того, что пришлось править руками, — в `PROMPTS.md`.

Что проверялось после генерации, а не принималось на веру:

- каждый эндпоинт есть в `docs/swagger.json` с `summary`, `description`, `tags` и набором кодов;
- у каждого поля каждой схемы есть `description`, у параметров пути — описание и тип;
- типы в аннотациях совпадают с моделями: конверты ответа (`UsersResponse`, `UserResponse`,
  `TodosResponse`, `TodoResponse`) заведены отдельными типами, потому что `SuccessResponse.Data` —
  это `interface{}` и в спецификации превратился бы в пустой `object`;
- каждый пример из README прогнан curl'ом, коды ответов сверены с описанными.

## Лицензия и контакты

Лицензия: MIT (см. `@license.name` в `main.go`).

Автор: Нина Юрченко · https://github.com/NMYurchenko-max

Исходный учебный проект: https://gitverse.ru/netology/ai-assist-it

# url-shortener-api

Backend API для сокращения ссылок.

Сервис позволяет создавать короткие ссылки, выполнять redirect по короткому коду, получать информацию о ссылке, смотреть статистику переходов и деактивировать ссылки.

Проект сделан как небольшой backend-проект для портфолио. В нем используются PostgreSQL для хранения данных, Redis для кэширования и rate limiting, Docker Compose для локального запуска и Swagger/OpenAPI для документации API.

## Возможности

* создание коротких ссылок;
* redirect по короткому коду;
* получение информации о ссылке;
* получение статистики переходов;
* деактивация ссылки без физического удаления из базы;
* Redis-кэш для быстрых redirect-запросов;
* Redis rate limiting для ограничения создания ссылок;
* PostgreSQL для хранения ссылок и статистики;
* Dockerfile и Docker Compose;
* Swagger / OpenAPI документация;
* интеграционные тесты для PostgreSQL и Redis.

## Стек

* Go
* PostgreSQL
* Redis
* Docker
* Docker Compose
* pgx / pgxpool
* go-redis
* REST API
* Swagger / OpenAPI

## Структура проекта

```text
url-shortener-api/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── cache/
│   ├── config/
│   ├── httpapi/
│   └── storage/
├── migrations/
│   └── 001_create_links.sql
├── docs/
│   └── openapi.yaml
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── .env.example
└── README.md
```

## Как устроен проект

Основная сущность проекта — `link`.

Ссылка хранит:

```text
code          короткий код
original_url  оригинальный URL
is_active     активна ли ссылка
click_count   количество переходов
created_at    дата создания
updated_at    дата обновления
```

При создании ссылки сервис генерирует случайный короткий код и сохраняет его вместе с оригинальным URL в PostgreSQL.

При переходе по короткой ссылке сервис:

```text
1. ищет original_url в Redis;
2. если в Redis нет значения, ищет ссылку в PostgreSQL;
3. сохраняет original_url в Redis;
4. увеличивает click_count в PostgreSQL;
5. возвращает HTTP redirect.
```

## Redis cache

Redis используется для кэширования оригинального URL по короткому коду.

Ключ имеет вид:

```text
link:{code}
```

Пример:

```text
link:aB12xZ -> https://example.com/some/very/long/path
```

Это позволяет не ходить в PostgreSQL при каждом redirect-запросе.

## Rate limiting

Для `POST /links` используется rate limiting на Redis.

Один IP может создать ограниченное количество ссылок за временное окно. Если лимит превышен, API возвращает:

```http
429 Too Many Requests
```

Пример ответа:

```json
{
  "error": "rate limit exceeded"
}
```

Если Redis временно недоступен, сервис использует fail-open подход: запрос не блокируется, а ошибка записывается в лог.

## API Endpoints

### Health Check

```http
GET /health
```

Пример ответа:

```json
{
  "status": "ok",
  "app": "url-shortener-api",
  "database": "ok",
  "redis": "ok"
}
```

### Создать короткую ссылку

```http
POST /links
```

Тело запроса:

```json
{
  "url": "https://example.com/some/very/long/path"
}
```

Пример ответа:

```json
{
  "id": "uuid",
  "code": "aB12xZ",
  "original_url": "https://example.com/some/very/long/path",
  "short_url": "http://localhost:8080/aB12xZ",
  "is_active": true,
  "click_count": 0,
  "created_at": "2026-07-04T12:00:00Z",
  "updated_at": "2026-07-04T12:00:00Z"
}
```

### Перейти по короткой ссылке

```http
GET /{code}
```

Пример:

```http
GET /aB12xZ
```

Ответ:

```http
302 Found
Location: https://example.com/some/very/long/path
```

### Получить информацию о ссылке

```http
GET /links/{code}
```

### Получить статистику переходов

```http
GET /links/{code}/stats
```

Пример ответа:

```json
{
  "code": "aB12xZ",
  "is_active": true,
  "click_count": 5,
  "created_at": "2026-07-04T12:00:00Z",
  "updated_at": "2026-07-04T12:05:00Z"
}
```

### Деактивировать ссылку

```http
DELETE /links/{code}
```

После деактивации:

```text
is_active = false
```

Redirect по этому коду больше не работает, но информация и статистика остаются в базе.

## Локальный запуск

Запустить PostgreSQL и Redis:

```bash
docker-compose up -d postgres redis
```

Применить миграции:

```bash
docker exec -i url-shortener-postgres psql -U shortener -d shortener < migrations/001_create_links.sql
```

Запустить API локально:

```bash
go run ./cmd/api
```

Проверить:

```bash
curl http://localhost:8080/health
```

## Запуск через Docker Compose

Собрать и запустить весь проект:

```bash
docker-compose up --build -d
```

Применить миграции:

```bash
docker exec -i url-shortener-postgres psql -U shortener -d shortener < migrations/001_create_links.sql
```

Проверить API:

```bash
curl http://localhost:8080/health
```

Если используется Docker Compose v2, вместо `docker-compose` можно использовать:

```bash
docker compose
```

## Переменные окружения

Пример находится в `.env.example`:

```env
PORT=8080
DATABASE_URL=postgres://shortener:shortener@localhost:5433/shortener?sslmode=disable
REDIS_ADDR=localhost:6380
REDIS_PASS=
```

При запуске внутри Docker Compose используются другие значения:

```env
DATABASE_URL=postgres://shortener:shortener@postgres:5432/shortener?sslmode=disable
REDIS_ADDR=redis:6379
```

## Makefile

В проекте есть `Makefile` с короткими командами для разработки.

```bash
make up          # собрать и запустить проект через Docker Compose
make down        # остановить контейнеры
make logs        # посмотреть логи
make migrate     # применить миграции
make run         # запустить API локально через go run
make test        # запустить все тесты
make fmt         # отформатировать Go-код
make tidy        # обновить go.mod и go.sum
make psql        # открыть psql внутри PostgreSQL-контейнера
make redis-cli   # открыть redis-cli внутри Redis-контейнера
```

Если Docker требует `sudo`, можно передать команду Docker Compose так:

```bash
make DC="sudo docker-compose" up
make DC="sudo docker-compose" down
make DC="sudo docker-compose" logs
```

## Swagger / OpenAPI

API описан в формате OpenAPI 3.1.

Файл спецификации:

```text
docs/openapi.yaml
```

При запуске через Docker Compose поднимается Swagger UI:

```text
http://localhost:8084/?url=/docs/openapi.yaml
```

Swagger UI позволяет посмотреть endpoints, схемы запросов и ответов, а также вручную отправлять запросы к API из браузера.

## Тесты

Перед запуском тестов нужно убедиться, что PostgreSQL и Redis запущены, а миграции применены.

Запустить все тесты:

```bash
go test ./...
```

Или через Makefile:

```bash
make test
```

В проекте есть интеграционные тесты:

```text
internal/storage  -> проверка жизненного цикла ссылки в PostgreSQL
internal/cache    -> проверка Redis rate limiting
```

## Пример сценария

Создать ссылку:

```bash
curl -X POST http://localhost:8080/links \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com/some/very/long/path"
  }'
```

Перейти по короткому коду:

```bash
curl -i http://localhost:8080/aB12xZ
```

Получить информацию о ссылке:

```bash
curl http://localhost:8080/links/aB12xZ
```

Получить статистику:

```bash
curl http://localhost:8080/links/aB12xZ/stats
```

Деактивировать ссылку:

```bash
curl -X DELETE http://localhost:8080/links/aB12xZ
```

После деактивации redirect вернет:

```json
{
  "error": "link not found"
}
```

## Статус проекта

Реализовано:

* REST API;
* PostgreSQL storage;
* Redis cache;
* Redis rate limiting;
* HTTP redirect;
* click analytics;
* link deactivation;
* Dockerfile;
* Docker Compose;
* Makefile;
* Swagger / OpenAPI;
* integration tests.

Возможные улучшения:

* автоматический запуск миграций при старте приложения;
* кастомные short codes;
* срок жизни ссылок;
* JWT-аутентификация;
* user accounts;
* request logging middleware;
* GitHub Actions CI;

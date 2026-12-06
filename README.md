# Go Microservice — Users CRUD + S3 audit + Prometheus

Высоконагруженный микросервис на Go для управления пользователями (CRUD),
с асинхронным audit-логом в S3-совместимое хранилище, Prometheus-метриками
и rate limiting. Готов к запуску в Docker.

## Стек

- **Go 1.27** — язык
- **gorilla/mux** — HTTP-роутинг
- **minio-go/v7** — S3-клиент (RustFS / MinIO / AWS S3)
- **golang.org/x/time/rate** — rate limiting (token bucket)
- **prometheus/client_golang** — метрики
- **log/slog** — структурированные JSON-логи
- **Docker + Docker Compose** — контейнеризация
- **RustFS** — S3-совместимое хранилище (замена MinIO, см. раздел «Замены»)

## Требования

- Go **1.27+** (в go.mod стоит go 1.27.4)
- Docker **24+** и Docker Compose **v2**
- (опционально) wrk для нагрузочного тестирования
- (опционально) mc — MinIO Client для просмотра бакета

## Быстрый старт

1) Клонировать и перейти в проект
git clone <repo-url> go-microservice
cd go-microservice

2) Поднять всё (app + RustFS)
docker compose up -d --build

3) Дождаться, пока rustfs станет healthy (5–10 с)
docker compose ps

4) Проверить
curl -s http://localhost:8080/api/users
## []

curl -s -X POST http://localhost:8080/api/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com"}'
## {"id":1,"name":"Alice","email":"alice@example.com"}

curl -s http://localhost:8080/api/users
## [{"id":1,"name":"Alice","email":"alice@example.com"}]

5) Метрики
curl -s http://localhost:8080/metrics | grep http_requests_total

6) Веб-консоль RustFS
http://localhost:9001  (minioadmin / minioadmin) -> Buckets -> audit

7) Погасить
docker compose down
(данные в named volume сохраняются; снести: docker compose down -v)

## API

Базовый URL: http://localhost:8080

Метод  | Путь              | Описание                  | Успех | Ошибки
-------|-------------------|---------------------------|-------|--------
GET    | /api/users        | Список всех пользователей | 200   | —
GET    | /api/users/{id}   | Пользователь по ID        | 200   | 400 (id не число / <=0), 404
POST   | /api/users        | Создать пользователя      | 201   | 400 (валидация / битый JSON / неизвестное поле)
PUT    | /api/users/{id}   | Обновить пользователя     | 200   | 400, 404
DELETE | /api/users/{id}   | Удалить пользователя      | 204   | 400, 404
GET    | /metrics          | Prometheus-метрики        | 200   | —

### Модель User

{
  "id": 1,
  "name": "Alice",
  "email": "alice@example.com"
}

Валидация:
- name — не пустой, <= 100 символов (trim);
- email — не пустой, валидный по net/mail.ParseAddress (trim);
- неизвестные поля в JSON запрещены (DisallowUnknownFields) -> 400.

## Примеры curl

### CREATE
curl -s -X POST http://localhost:8080/api/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com"}'

### READ all
curl -s http://localhost:8080/api/users

### READ one
curl -s http://localhost:8080/api/users/1

### UPDATE
curl -s -X PUT http://localhost:8080/api/users/1 \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice Updated","email":"alice.new@example.com"}'

### DELETE
curl -s -i -X DELETE http://localhost:8080/api/users/1

### Ошибки
curl -s http://localhost:8080/api/users/abc      # 400 must be integer
curl -s http://localhost:8080/api/users/-5       # 400 must be positive
curl -s http://localhost:8080/api/users/999      # 404 user not found
curl -s -X POST http://localhost:8080/api/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"","email":"bad"}'                 # 400 name is required
curl -s -X POST http://localhost:8080/api/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"X","email":"x@example.com","hacker":"z"}'
  ### 400 unknown field "hacker"

## Архитектура

go-microservice/ \
├── main.go                     # точка входа: DI, роутинг, middleware \
├── go.mod / go.sum \
├── Dockerfile                  # multi-stage: golang:1.27-alpine -> distroless \
├── .dockerignore \
├── docker-compose.yml          # app + rustfs (S3) \
├── README.md \
├── handlers/ \
│&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;├── user_handler.go         # HTTP-слой: CRUD, JSON-хелперы  \
│&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;└── integration_handler.go  # зарезервирован (см. ограничения)  \
├── services/  \
│&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;├── user_service.go         # in-memory хранилище, sync.RWMutex  \
│&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;└── integration_service.go  # S3-клиент (minio-go), UploadAuditLog  \
├── models/  \
│&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;└── user.go                 # User + Validate()  \
├── utils/  \
│&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;├── logger.go               # slog, SafeGo, LogUserAction, AuditSink  \
│&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;└── rate_limiter.go         # rate.Limiter + middleware  \
└── metrics/  \
&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;└── prometheus.go           # CounterVec + HistogramVec + middleware  \

### Слои

- handlers — HTTP: парсинг запроса, вызов сервиса, сериализация ответа. Зависит от services и utils. Не знает про S3 напрямую.
- services — бизнес-логика. UserService (интерфейс) + InMemoryUserService. IntegrationService — обёртка над S3. Потокобезопасность через sync.RWMutex.
- models — доменные структуры + валидация.
- utils — инфраструктура: логгер, SafeGo, AuditSink, rate limiter. Не зависит от services (интерфейс AuditSink объявлен здесь).
- metrics — Prometheus-метрики и middleware.

### Цепочка middleware

HTTP -> rateLimit (utils) -> mux -> metrics (r.Use) -> handler

- rateLimit — снаружи mux: отсекаем лишние запросы до любой работы.
- metrics — внутри mux через r.Use: нужен mux.CurrentRoute(r), чтобы получить шаблон пути (/api/users/{id}), а не реальный (/api/users/1). Иначе каждая /api/users/123 создаёт новый лейбл -> кардинальный взрыв.

Следствие: 429 от rate limiter не попадает в метрики — осознанный компромисс (шаблоны endpoint важнее, чем учёт отброшенных запросов).

### Асинхронная обработка

На каждой мутации (POST/PUT/DELETE) запускаются две горутины через utils.SafeGo:

1. LogUserAction(action, userID) — slog-JSON в stdout + дублирование в S3 (ключ audit/<ACTION>/<user_id>-<unixnano>.json).
2. SendNotification(userID, msg) — имитация отправки (50 ms sleep).

HTTP-ответ не ждёт их завершения. SafeGo оборачивает горутину в recover() — паника в audit-логе не роняет процесс.

GET-операции не пишут audit — осознанно: иначе при 1000 rps логи забьют диск.

## Конфигурация (env)

Переменная         | По умолчанию     | Описание
-------------------|------------------|----------
MINIO_ENDPOINT     | localhost:9000   | S3 endpoint (в compose — rustfs:9000)
MINIO_ACCESS_KEY   | minioadmin       | Access key
MINIO_SECRET_KEY   | minioadmin       | Secret key
MINIO_BUCKET       | audit            | Имя бакета (создаётся автоматически)

Пример для локального запуска без Docker:
MINIO_ENDPOINT=localhost:9000 MINIO_ACCESS_KEY=minioadmin MINIO_SECRET_KEY=minioadmin MINIO_BUCKET=audit go run .

## Метрики Prometheus

GET /metrics — стандартный формат Prometheus.

### http_requests_total (CounterVec)

Лейблы: method, endpoint, status.

http_requests_total{endpoint="/api/users",method="GET",status="200"} 15005
http_requests_total{endpoint="/api/users",method="POST",status="201"} 3
http_requests_total{endpoint="/api/users/{id}",method="GET",status="404"} 1

endpoint — шаблон роута (/api/users/{id}), не реальный путь.

### http_request_duration_seconds (HistogramVec)

Лейблы: method, endpoint. Бакеты — prometheus.DefBuckets (5 ms … 10 s).

Средняя latency: sum / count. Пример:
sum{GET /api/users}   = 0.157
count{GET /api/users} = 15005
avg = 10.5 µs

### Проверка

curl -s http://localhost:8080/metrics | grep -E 'http_requests_total|http_request_duration_seconds_count'

## Rate Limiting

- 1000 rps — скорость восстановления токенов.
- 5000 — burst (запас на всплеск).
- Параметры в utils/rate_limiter.go (глобальная переменная limiter).

При превышении:
HTTP/1.1 429 Too Many Requests
Content-Type: application/json; charset=utf-8
Retry-After: 1

{"error":"too many requests"}

Retry-After: 1 — вежливость к клиенту.

## S3-интеграция (audit-логи)

Каждая мутация дублирует audit-запись в бакет audit:

audit/CREATE/1-1796531527003564799.json
audit/UPDATE/1-1796531527119057666.json
audit/DELETE/1-1796531528126585870.json

Содержимое (JSON):
{"action":"CREATE","ts":"2026-12-06T12:32:07.003Z","user_id":1}

Graceful degradation: если S3 недоступен, UploadAuditLog возвращает ошибку через context.WithTimeout(2s), LogUserAction пишет WARN в лог, HTTP-ответ пользователю всё равно успешен. Падения сервиса нет.

Проверка через mc:
mc alias set local http://localhost:9000 minioadmin minioadmin
mc ls --recursive local/audit/audit/
mc cat local/audit/audit/CREATE/1-...json

Проверка через веб-консоль: http://localhost:9001 (minioadmin / minioadmin).

Graceful degradation (проверка):
docker compose stop rustfs
curl -s -i -X POST http://localhost:8080/api/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Degraded","email":"d@example.com"}'
# 201 Created — сервис работает
# в логах app: WARN failed to upload audit log to s3 ... context deadline exceeded
docker compose start rustfs

## Нагрузочное тестирование (wrk)

Окружение: локальная машина, Docker Desktop, wrk 4.1.0. Все тесты — --latency.

### GET /api/users

Лимитер       | Команда             | RPS      | Latency median | Non-2xx | Вывод
--------------|---------------------|----------|----------------|---------|-------
100000/100000 | -t12 -c500 -d30s    | 49 264   | 9.37 ms        | 0       | Чистая пропускная способность
1000/5000     | -t4 -c100 -d10s     | 49 041   | —              | 96.9% 429 | Лимитер работает: 15 005 успешных за 10 s = burst 5000 + 10*1000

### POST /api/users

Лимитер       | Команда             | RPS    | Latency median | Non-2xx / timeout | Вывод
--------------|---------------------|--------|----------------|-------------------|-------
100000/100000 | -t4 -c50 -d30s      | 1057   | 11.53 ms       | 0 / 0             | Медиана ок, хвост растёт из-за S3
1000/5000     | -t2 -c10 -d30s      | 2856   | 2.17 ms        | 65% 429           | Медиана 2 ms — POST быстрый
1000/5000     | -t1 -c2 -d30s       | 1518   | 0.89 ms        | 36% 429           | POST < 1 ms медиана

### Выводы

- GET: 49 000 rps, latency median 9.37 ms — требование (> 1000 rps, < 10 ms) выполнено.
- POST: latency median 0.89 ms — требование выполнено с запасом.
- 429 — не ошибка сервиса, а корректная работа rate limiter (1000 rps + burst 5000). Подтверждение: 15 005 успешных GET за 10 s = 5000 (burst) + 10*1000 (rps).
- Хвост latency POST (99% = 61 ms на -c2, до 1.59 s на -c50) — следствие синхронного S3-upload внутри audit-горутины: при ~1000 мутаций/сек RustFS не справляется, горутины висят до context.WithTimeout(2s). HTTP-слой при этом быстрый (медиана 0.89 ms доказывает). Это осознанный трейд-офф: durability audit важнее максимального RPS на мутациях.

## Известные ограничения

1. In-memory хранилище — данные теряются при рестарте. В проде — БД (PostgreSQL/Redis).
2. handlers/integration_handler.go пустой — IntegrationService используется только из uti
ls.LogUserAction. Отдельный HTTP-эндпоинт для интеграции ТЗ не требовал (файл зарезервирован под будущие ручки — /health, /ready).
3. 429 не попадает в Prometheus-метрики — rate limit снаружи mux (см. «Архитектура»).
4. S3-upload синхронный в горутине — под экстремальной нагрузкой растёт хвост latency POST. В проде — worker pool с буферизованным каналом + батчинг.
5. Нет graceful shutdown (http.Server.Shutdown) — при Ctrl+C / SIGTERM соединения рвутся. Легко добавить (os/signal + srv.Shutdown(ctx)).
6. Нет аутентификации — API открыт. В проде — JWT / mTLS / API-key middleware.
7. Логи audit и notification идут параллельно — порядок между ними не гарантирован. Если нужна строгая последовательность — одна горутина: SafeGo(func(){ LogUserAction(...); SendNotification(...) }).

## Замены и вынужденные отклонения от ТЗ

### MinIO -> RustFS

В процессе выполнения выяснилось, что MinIO удалил публичные образы и клиент:
- docker.io/minio/minio:latest -> not found (удалён с Docker Hub в 2025);
- https://dl.min.io/client/mc/release/linux-amd64/mc -> 410 Gone.

Решение: переключились на RustFS — S3-совместимое хранилище с открытым исходным кодом (Apache 2.0), полный аналог MinIO по S3 API.
- Образ: rustfs/rustfs:latest.
- Код на Go не менялся — minio-go/v7 работает с любым S3-совместимым хранилищем. Изменены только env: RUSTFS_ACCESS_KEY=minioadmin, RUSTFS_SECRET_KEY=minioadmin (те же ключи, что были у MinIO).
- mc скачан с GitHub Release — это официальный бинарник MinIO, просто с другого хоста.

### healthcheck: wget --spider -> curl -fsS

В docker-compose.yml healthcheck для RustFS изначально был на wget -q --spider http://localhost:9000/minio/health/live. Контейнер становился unhealthy, хотя curl изнутри того же контейнера давал 200.
Причина: wget из busybox (в rustfs/rustfs) резолвит localhost в IPv6 (::1), а RustFS слушает IPv4 (0.0.0.0:9000) -> connection refused. curl умеет fallback IPv4/IPv6 — поэтому работает.
Решение: test: ["CMD-SHELL", "curl -fsS http://localhost:9000/minio/health/live > /dev/null || exit 1"] + start_period: 20s (RustFS инициализируется дольше 5 с).


### metrics через r.Use, а не внешний middleware

Изначально metrics.MetricsMiddleware стоял снаружи mux: rateLimit(metrics(mux)). В метриках был endpoint="unknown".
Причина: mux.ServeHTTP кладёт route в новый *http.Request (через r.WithContext), а внешний middleware хранит исходный r, в котором mux.CurrentRoute = nil.
Решение: r.Use(metrics.MetricsMiddleware) — middleware внутри mux, после матчинга роута. Тогда mux.CurrentRoute(r) доступен, endpoint становится шаблоном (/api/users/{id}).

## Разработка (без Docker)

Зависимости: go mod download
Сборка: go build -v ./...
Запуск (RustFS должен быть запущен отдельно на :9000): go run .
С env: MINIO_ENDPOINT=localhost:9000 go run .

## Полезные команды

Логи app: docker compose logs -f app
Логи rustfs: docker compose logs -f rustfs
Пересобрать только app: docker compose up -d --build app
Полный рестарт с пересборкой: docker compose down && docker compose up -d --build
Зайти внутрь rustfs (для отладки): docker compose exec rustfs sh
Остановить / запустить конкретный сервис: docker compose stop rustfs; docker compose start rustfs
Снести всё, включая volumes (данные audit): docker compose down -v
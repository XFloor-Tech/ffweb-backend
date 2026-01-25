# Структура проекта FFWeb Backend

Проект построен по принципам **Clean Architecture (Чистая/Луковая архитектура)**.

## Архитектура

```
┌─────────────────────────────────────────────┐
│          Delivery Layer (HTTP)              │
│         Handlers, Router, Middleware        │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│           Use Case Layer                    │
│      Business Logic, Services               │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│         Repository Layer                    │
│        Interfaces for Data Access           │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│       Infrastructure Layer                  │
│   Database, Storage, FFmpeg, EventBus       │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│            Domain Layer                     │
│      Entities, Domain Models                │
└─────────────────────────────────────────────┘
```

## Структура директорий

```
ffweb-backend/
├── cmd/                          # Точки входа
│   └── api/
│       └── main.go              # Главный файл приложения
│
├── internal/                     # Приватный код приложения
│   ├── domain/                  # Доменные модели (Entities)
│   │   ├── task.go             # Модель задачи конвертации
│   │   ├── chunk.go            # Модель чанка файла
│   │   └── event.go            # События прогресса
│   │
│   ├── repository/              # Интерфейсы репозиториев
│   │   ├── task_repository.go
│   │   └── chunk_repository.go
│   │
│   ├── usecase/                 # Бизнес-логика (Use Cases)
│   │   ├── conversion/         # Логика конвертации
│   │   │   ├── service.go
│   │   │   ├── interfaces.go
│   │   │   └── errors.go
│   │   ├── cleanup/            # Очистка старых файлов и задач
│   │   │   └── service.go
│   │   └── upload/             # Логика загрузки
│   │       └── service.go
│   │
│   ├── infrastructure/          # Внешние зависимости
│   │   ├── database/           # PostgreSQL реализация
│   │   │   ├── connection.go
│   │   │   ├── postgres_task_repository.go
│   │   │   └── postgres_chunk_repository.go
│   │   ├── storage/            # Файловое хранилище
│   │   │   └── local_storage.go
│   │   ├── eventbus/           # Event Bus для SSE
│   │   │   └── memory_eventbus.go
│   │   └── ffmpeg/             # FFmpeg конвертер
│   │       └── converter.go
│   │
│   └── delivery/                # Слой доставки
│       └── http/               # HTTP handlers
│           ├── handler/
│           │   ├── upload_handler.go
│           │   ├── task_handler.go
│           │   ├── sse_handler.go
│           │   └── download_handler.go
│           ├── middleware/
│           │   ├── cors.go
│           │   └── error_handler.go
│           └── router.go
│
├── pkg/                         # Публичные утилиты
│   ├── config/                 # Конфигурация
│   │   └── config.go
│   └── logger/                 # Логирование
│       └── logger.go
│
├── uploads/                     # Загруженные файлы
├── outputs/                     # Готовые файлы
├── tmp/                        # Временные файлы
│
├── .env.example                # Пример конфигурации
├── .gitignore
├── docker-compose.yml          # Production stack (backend + PostgreSQL)
├── docker-compose.dev.yml      # PostgreSQL для разработки (+ adminer)
├── go.mod
├── Makefile                    # Утилиты для разработки
└── README.md
```

## Слои архитектуры

### 1. Domain Layer (`internal/domain/`)

- **Назначение**: Содержит бизнес-модели и правила
- **Зависимости**: Нет зависимостей от других слоев
- **Файлы**:
  - `task.go` - Модель задачи конвертации
  - `chunk.go` - Модель чанка файла
  - `event.go` - События прогресса

### 2. Repository Layer (`internal/repository/`)

- **Назначение**: Определяет интерфейсы для доступа к данным
- **Зависимости**: Domain Layer
- **Файлы**:
  - `task_repository.go` - Интерфейс для работы с задачами
  - `chunk_repository.go` - Интерфейс для работы с чанками

### 3. Use Case Layer (`internal/usecase/`)

- **Назначение**: Содержит бизнес-логику приложения
- **Зависимости**: Domain Layer, Repository Layer
- **Модули**:
  - `conversion/` - Логика конвертации файлов
  - `cleanup/` - Очистка старых задач и файлов
  - `upload/` - Логика загрузки файлов

### 4. Infrastructure Layer (`internal/infrastructure/`)

- **Назначение**: Реализация внешних зависимостей
- **Зависимости**: Domain Layer, Repository Layer
- **Модули**:
  - `database/` - PostgreSQL реализация репозиториев
  - `storage/` - Локальное файловое хранилище
  - `eventbus/` - In-memory Event Bus для SSE
  - `ffmpeg/` - FFmpeg конвертер

### 5. Delivery Layer (`internal/delivery/`)

- **Назначение**: HTTP API для взаимодействия с клиентами
- **Зависимости**: Use Case Layer
- **Компоненты**:
  - `handler/` - HTTP обработчики запросов
  - `middleware/` - Промежуточное ПО (CORS, ошибки)
  - `router.go` - Настройка маршрутов

## API Эндпоинты

### Загрузка файлов

- `POST /api/upload` - Загрузить файл целиком
- `POST /api/upload/chunk/initiate` - Инициировать чанкованную загрузку
- `POST /api/upload/chunk` - Загрузить чанк файла
- `POST /api/upload/chunk/complete` - Завершить чанкованную загрузку

### Управление задачами

- `GET /api/task/:id` - Получить статус задачи
- `DELETE /api/task/:id` - Отменить задачу

### События и скачивание

- `GET /api/events/:id` - SSE поток прогресса задачи
- `GET /api/download/:id` - Скачать готовый файл

### Служебные

- `GET /health` - Health check

## Технологии

- **Go 1.23+**
- **Gin** - HTTP веб-фреймворк
- **GORM** - ORM для работы с БД
- **PostgreSQL** - База данных
- **FFmpeg** - Конвертация медиа-файлов

## Запуск

1. Установите зависимости:

```bash
make deps
```

2. Запустите PostgreSQL:

```bash
make docker-up
```

3. Создайте `.env` файл:

```bash
cp .env.example .env
```

4. Запустите приложение:

```bash
make run
```

## Принципы Clean Architecture

1. **Независимость от фреймворков** - Бизнес-логика не зависит от Gin или GORM
2. **Тестируемость** - Каждый слой можно тестировать изолированно
3. **Независимость от UI** - Можно легко добавить gRPC или GraphQL
4. **Независимость от БД** - Можно заменить PostgreSQL на другую БД
5. **Независимость от внешних сервисов** - FFmpeg можно заменить на другой конвертер

## Dependency Flow

```
main.go → creates Infrastructure → injects into Use Cases → injects into Handlers
```

Все зависимости идут от внешних слоев к внутренним (к Domain).

# ffweb-backend

Backend service for **FFWeb** — a web-based media converter powered by FFmpeg.

This service is responsible for handling media conversion requests and executing FFmpeg jobs.

FFWeb Frontend: https://github.com/XFloor-Tech/ffweb-frontend

---

## FFmpeg Usage

This project uses FFmpeg as an **external dependency**.

FFmpeg is executed directly via the CLI from Go (`exec.CommandContext`).
FFmpeg must be installed and available in the runtime environment.

This project does not bundle, modify, or link against FFmpeg libraries.

---

## Быстрый старт

### Требования

- Go 1.23+
- PostgreSQL 15+
- FFmpeg
- Make (опционально)

### Установка

1. Клонируйте репозиторий:

```bash
git clone https://github.com/XFloor-Tech/ffweb-backend.git
cd ffweb-backend
```

2. Установите зависимости:

```bash
make deps
# или
go mod download
```

3. Запустите PostgreSQL (через Docker):

```bash
make docker-dev
# или
docker-compose -f docker-compose.dev.yml up -d
```

4. Создайте файл конфигурации:

```bash
cp .env.example .env
```

5. Отредактируйте `.env` при необходимости

6. Запустите приложение:

```bash
make run
# или
go run cmd/api/main.go
```

Сервер будет доступен по адресу `http://localhost:8080`

## Основные открытые таски

[TODO.md](TODO.md)

## 📡 API Эндпоинты

[API_EXAMPLES.md](API_EXAMPLES.md)

## 🛠️ Разработка

### Makefile команды

```bash
make help          # Показать все доступные команды
make run           # Запустить приложение
make build         # Собрать бинарник
make test          # Запустить тесты
make clean         # Очистить бинарники и кеш
make deps          # Установить зависимости
make docker-dev    # Запустить PostgreSQL (dev)
make docker-dev-down # Остановить dev окружение
make docker-prod   # Запустить production stack
make docker-down   # Остановить все Docker контейнеры
make fmt           # Форматировать код
```

### Структура конфигурации

Конфигурация загружается из переменных окружения или `.env` файла:

```env
# Server
SERVER_HOST=0.0.0.0
SERVER_PORT=8080

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=ffweb
DB_PASSWORD=ffweb_password
DB_NAME=ffweb_db
DB_SSLMODE=disable

# Storage
UPLOAD_DIR=./uploads
OUTPUT_DIR=./outputs
MAX_UPLOAD_SIZE=2147483648  # 2GB
CHUNK_SIZE=10485760         # 10MB

# FFmpeg
FFMPEG_PATH=/usr/bin/ffmpeg
FFMPEG_THREADS=4

# App
ENV=development
LOG_LEVEL=debug

# Cleanup
CLEANUP_INTERVAL=1h
CLEANUP_INCOMPLETE_AFTER=24h
CLEANUP_COMPLETED_AFTER=168h
```

---

### Структура проекта:

Подробнее в [STRUCTURE.md](STRUCTURE.md)

---

## License

MIT License

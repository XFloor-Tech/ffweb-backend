# Многоступенчатая сборка для оптимизации размера образа
FROM golang:1.24-alpine AS builder

# Устанавливаем необходимые инструменты для сборки
RUN apk add --no-cache git make

# Устанавливаем рабочую директорию
WORKDIR /build

# Копируем go.mod и go.sum для кеширования зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" -o ffweb-backend ./cmd/api

# Финальный образ
FROM alpine:3.19

# Устанавливаем FFmpeg и необходимые зависимости
RUN apk add --no-cache \
    ffmpeg \
    ca-certificates \
    tzdata

# Создаем непривилегированного пользователя
RUN addgroup -g 1000 ffweb && \
    adduser -D -u 1000 -G ffweb ffweb

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем бинарник из builder stage
COPY --from=builder /build/ffweb-backend .

# Создаем директории для файлов
RUN mkdir -p /app/uploads /app/outputs && \
    chown -R ffweb:ffweb /app

# Переключаемся на непривилегированного пользователя
USER ffweb

# Открываем порт
EXPOSE 8080

# Проверка здоровья
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Запускаем приложение
CMD ["./ffweb-backend"]

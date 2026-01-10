.PHONY: help run build test clean deps docker-up docker-down docker-logs docker-build docker-dev docker-prod

help: ## Показать помощь
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Локальная разработка
run: ## Запустить приложение локально
	go run cmd/api/main.go

build: ## Собрать приложение
	go build -o bin/ffweb-backend cmd/api/main.go

test: ## Запустить тесты
	go test -v ./...

clean: ## Очистить бинарники и кеш
	rm -rf bin/
	rm -f ffweb-backend
	go clean

deps: ## Установить зависимости
	go mod download
	go mod tidy

lint: ## Запустить линтер
	golangci-lint run

fmt: ## Форматировать код
	go fmt ./...

# Docker команды для разработки
docker-dev: ## Запустить только PostgreSQL для разработки
	docker-compose -f docker-compose.dev.yml up -d

docker-dev-down: ## Остановить dev окружение
	docker-compose -f docker-compose.dev.yml down

# Docker команды для production
docker-build: ## Собрать Docker образ
	docker-compose build

docker-up: docker-prod ## Запустить все сервисы (backend + postgres)

docker-prod: ## Запустить production stack
	docker-compose up -d

docker-down: ## Остановить все Docker контейнеры
	docker-compose down

docker-restart: ## Перезапустить все сервисы
	docker-compose restart

docker-logs: ## Показать логи всех сервисов
	docker-compose logs -f

docker-logs-backend: ## Показать логи backend
	docker-compose logs -f backend

docker-logs-postgres: ## Показать логи postgres
	docker-compose logs -f postgres

docker-ps: ## Показать статус контейнеров
	docker-compose ps

docker-clean: ## Удалить контейнеры и volumes (⚠️ УДАЛИТ ДАННЫЕ!)
	docker-compose down -v
	docker system prune -f

# Backup и восстановление
docker-backup-db: ## Создать backup базы данных
	docker exec ffweb-postgres pg_dump -U ffweb ffweb_db > backup_$$(date +%Y%m%d_%H%M%S).sql
	@echo "Backup создан: backup_$$(date +%Y%m%d_%H%M%S).sql"

docker-restore-db: ## Восстановить базу данных (использование: make docker-restore-db FILE=backup.sql)
	@if [ -z "$(FILE)" ]; then \
		echo "Ошибка: Укажите файл backup. Использование: make docker-restore-db FILE=backup.sql"; \
		exit 1; \
	fi
	docker exec -i ffweb-postgres psql -U ffweb -d ffweb_db < $(FILE)

# Утилиты
docker-shell-backend: ## Открыть shell в backend контейнере
	docker exec -it ffweb-backend sh

docker-shell-postgres: ## Открыть psql в postgres контейнере
	docker exec -it ffweb-postgres psql -U ffweb -d ffweb_db

docker-health: ## Проверить health check
	@curl -s http://localhost:8080/health | grep -q "ok" && echo "✅ Backend здоров" || echo "❌ Backend не отвечает"

# Полное развертывание
deploy: docker-build docker-prod docker-health ## Полное развертывание (build + up + health check)
	@echo "✅ Развертывание завершено!"
	@echo "Backend: http://localhost:8080"
	@echo "Health: http://localhost:8080/health"
# Docker команды для разработки
docker-dev: ## Запустить только PostgreSQL для разработки
	docker-compose -f docker-compose.dev.yml up -d

docker-dev-down: ## Остановить dev окружение
	docker-compose -f docker-compose.dev.yml down

# Docker команды для production
docker-build: ## Собрать Docker образ
	docker-compose build

docker-up: ## Запустить все сервисы (backend + postgres)
	docker-compose up -d

docker-down: ## Остановить все Docker контейнеры
	docker-compose down

docker-logs: ## Показать логи всех сервисов
	docker-compose logs -f

docker-ps: ## Показать статус контейнеров
	docker-compose ps

docker-clean: ## Удалить контейнеры и volumes
	docker-compose down -v

docker-health: ## Проверить health check
	@curl -s http://localhost:8080/health || echo "Backend не отвечает"

deploy: docker-build docker-up ## Полное развертывание
	@echo "✅ Развертывание завершено!"
	@echo "Backend: http://localhost:8080"

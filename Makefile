.PHONY: help run build test clean migrate-up migrate-down docker-up docker-down swag

help: ## Показать помощь
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

run: ## Запустить приложение
	go run cmd/api/main.go

build: ## Собрать приложение
	go build -o bin/ffweb-api cmd/api/main.go

test: ## Запустить тесты
	go test -v ./...

clean: ## Очистить бинарники и кеш
	rm -rf bin/
	go clean

deps: ## Установить зависимости
	go mod download
	go mod tidy

migrate-up: ## Применить миграции
	go run cmd/migrate/main.go up

migrate-down: ## Откатить миграции
	go run cmd/migrate/main.go down

docker-up: ## Запустить PostgreSQL в Docker
	docker-compose up -d

docker-down: ## Остановить Docker контейнеры
	docker-compose down

lint: ## Запустить линтер
	golangci-lint run

fmt: ## Форматировать код
	go fmt ./...

swag: ## Сгенерировать Swagger документацию
	swag init -g cmd/api/main.go -o docs


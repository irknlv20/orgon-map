.PHONY: help build run docker-up docker-down docker-logs test clean

help: ## Показать эту справку
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Собрать приложение
	go build -o orgon-map .

run: ## Запустить локально
	go run .

docker-up: ## Запустить в Docker
	docker-compose up -d

docker-down: ## Остановить Docker
	docker-compose down

docker-logs: ## Показать логи Docker
	docker-compose logs -f app

docker-rebuild: ## Пересобрать и запустить
	docker-compose up -d --build

test-api: ## Тестировать API (требует bash и jq)
	bash test_api.sh

clean: ## Очистить билды
	rm -f orgon-map orgon-map.exe
	docker-compose down -v

db-shell: ## Подключиться к БД
	docker exec -it orgon-map-db psql -U postgres -d orgon_map

db-stats: ## Показать статистику БД
	docker exec -it orgon-map-db psql -U postgres -d orgon_map -c "SELECT COUNT(*) as total, COUNT(*) FILTER (WHERE active = true) as active, COUNT(*) FILTER (WHERE manual_added = true) as manual FROM peers;"

install-deps: ## Установить зависимости
	go mod download

fmt: ## Форматировать код
	go fmt ./...

lint: ## Проверить код
	go vet ./...


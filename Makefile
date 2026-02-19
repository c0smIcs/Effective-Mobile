APP_NAME = effective_mobile
DOCKER_COMPOSE = docker-compose.yml

.PHONY: build run stop clean test lint help

help:
	@echo "Доступные команды:"
	@echo "  make build   - Собрать проект и базу через Docker Compose"
	@echo "  make run     - Запустить проект в фоне"
	@echo "  make stop    - Остановить контейнеры"
	@echo "  make restart - Пересобрать и перезапустить"
	@echo "  make logs    - Посмотреть логи приложения"
	@echo "  make clean   - Удалить образы и данные БД (полная очистка)"

build:
	docker-compose -f $(DOCKER_COMPOSE) build

run:
	docker-compose -f $(DOCKER_COMPOSE) up -d
	@echo "Сервис запущен на http://localhost:8080"

stop:
	docker-compose -f $(DOCKER_COMPOSE) down

restart: stop build run

logs:
	docker-compose -f $(DOCKER_COMPOSE) logs -f app

clean:
	docker-compose -f $(DOCKER_COMPOSE) down -v
	@echo "Очистка завершена."

local-run:
	go run cmd/app/main.go
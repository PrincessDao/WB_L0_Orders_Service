.PHONY: test unit load clean help

unit:
	@echo "Запуск unit тестов..."
	go test -v -timeout=30s ./cmd/tests/ -run "TestCache"
	@echo "Unit тесты завершены"

load:
	@echo "Запуск нагрузочных тестов..."
	go test -v -timeout=60s ./cmd/tests/ -run "TestLoad"
	@echo "Нагрузочные тесты завершены"

test: unit load
	@echo "Все тесты завершены"

clean:
	@echo "Очистка кэша тестов..."
	go clean -testcache
	@echo "Очистка завершена"

help:
	@echo "Доступные команды:"
	@echo "  make run         - Запуск сервиса"
	@echo "  make unit        - Запуск unit тестов"
	@echo "  make load        - Запуск нагрузочных тестов"
	@echo "  make test        - Запуск всех тестов"
	@echo "  make clean       - Очистка кэша тестов"

run:
	docker-compose up --build -d
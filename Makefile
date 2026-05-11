.PHONY: up down collector brain

# Поднять RabbitMQ
up:
	docker-compose -f deploy/docker-compose.yml up -d

# Остановить RabbitMQ
down:
	docker-compose -f deploy/docker-compose.yml down

# Запуск Go-коллектора
collector:
	go run ./cmd/collector/main.go

# Запуск Python-brain
brain:
	./python-brain/.venv/bin/python python-brain/main.py
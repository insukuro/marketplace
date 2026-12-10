.PHONY: help proto up down logs test cover build migrate seed kafka-topics

help:
	@echo "make proto         — генерация gRPC-кода"
	@echo "make up            — поднять всё в docker"
	@echo "make down          — остановить"
	@echo "make logs          — логи всех сервисов"
	@echo "make test          — тесты"
	@echo "make verify        — тесты с race detector, сценарий с PostgreSQL и Kafka, порог покрытия"
	@echo "make cover         — покрытие"
	@echo "make build         — локальная сборка"
	@echo "make seed          — залить тестовые товары"

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
	       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
	       api/proto/inventory.proto

up:
	docker compose up --build -d

down:
	docker compose down -v

logs:
	docker compose logs -f --tail=100

build:
	go build ./...

test:
	go test ./... -count=1

cover: verify
	go tool cover -html=cover.out -o cover.html
	@echo "open cover.html"

seed:
	docker compose exec -T postgres psql -U app -d inventory < migrations/inventory/003_seed.up.sql

kafka-topics:
	docker compose exec kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --list

kafka-consume:
	docker compose exec kafka /opt/kafka/bin/kafka-console-consumer.sh \
	  --bootstrap-server localhost:9092 --topic order.created --from-beginning
.PHONY: verify
verify:
	bash scripts/verify.sh

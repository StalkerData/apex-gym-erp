.PHONY: up down reset-db sqlc test-race lint test-db

up:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d

down:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml down

reset-db:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml down -v
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d

sqlc:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml run --rm backend sqlc generate

test-race:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml run --rm backend go test -v -race ./...

lint:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml run --rm backend golangci-lint run

test-db:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml exec -T postgres psql -U postgres -d apex_gym < tests/db/test_integridad_y_fechas.sql

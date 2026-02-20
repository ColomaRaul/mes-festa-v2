.PHONY: up stop down migrate-up migrate-down migrate-create

# Load environment variables from .env
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# Default values if not in .env
DB_USER ?= mesfesta
DB_PASSWORD ?= mesfesta_password
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_NAME ?= mesfesta_db
DB_SSLMODE ?= disable

DB_URL=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

up:
	docker-compose up -d

stop:
	docker-compose stop

down:
	docker-compose down

migrate-up:
	docker run --rm -v $(shell pwd)/migrations:/migrations --network host migrate/migrate -path=/migrations/ -database "$(DB_URL)" up

migrate-down:
	docker run --rm -v $(shell pwd)/migrations:/migrations --network host migrate/migrate -path=/migrations/ -database "$(DB_URL)" down 1

migrate-create:
	@read -p "Enter migration name: " name; \
	docker run --rm -v $(shell pwd)/migrations:/migrations migrate/migrate -path=/migrations/ create -ext sql -dir /migrations/ $$name
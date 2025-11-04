include .env
export

COMPOSE_FILE=docker-compose.yml
DOCKER_COMPOSE=docker-compose

PG_URL=postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

#Docker-Compose
.PHONY: build up down stop restart clean

build:
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) build

up:
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) up -d

down:
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) down

stop:
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) stop

restart:
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) down
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) up -d

clean:
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) down -v

# Migrations
.PHONY: migrate-up migrate-down migrate-create migrate-force migrate-version

migrate-up:
	migrate -path ./backend/migrations -database "$(PG_URL)" up

migrate-down:
	migrate -oath ./backend/migrations -database "$(PG_URL)" down 1

migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir ./backend/migrations -seq $$name

migrate-force:
	@read -p "Enter version number: " version; \
	migrate -path ./backend/migrations -database "$(DB_URL)" force $$version

migrate-version:
	migrate -path ./backend/migrations -database "$(DB_URL)" version
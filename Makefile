CONFIG_FILE := config.json
BIN_NAME := ha-logger
BIN_PATH := ./bin

DB_DATA := ./.data
DB_HOST := $(shell jq -r '.persistence.host' $(CONFIG_FILE))
DB_PORT := $(shell jq -r '.persistence.port' $(CONFIG_FILE))
DB_USER := $(shell jq -r '.persistence.username' $(CONFIG_FILE))
DB_PASS := $(shell jq -r '.persistence.password' $(CONFIG_FILE))
DB_NAME := $(shell jq -r '.persistence.dbname' $(CONFIG_FILE))

.PHONY: build run clean db-up db-down db-make db-psql

build:
	go build -o $(BIN_PATH)/$(BIN_NAME) ./cmd/ha-logger/main.go

run: build
	$(BIN_PATH)/$(BIN_NAME)

clean:
	rm -rf $(BIN_PATH)

db-up:
	DB_PASS=$(DB_PASS) \
	DB_PORT=$(DB_PORT) \
	docker compose up -d timescaledb

db-down:
	DB_PASS=$(DB_PASS) \
	DB_PORT=$(DB_PORT) \
	docker compose stop timescaledb

db-logs:
	DB_PASS=$(DB_PASS) \
	DB_PORT=$(DB_PORT) \
	docker compose logs -f timescaledb

db-ps:
	DB_PASS=$(DB_PASS) \
	DB_PORT=$(DB_PORT) \
	docker compose ps timescaledb

db-create:
	docker exec \
	  -e PGPASSWORD="$(DB_PASS)" \
	  -it timescaledb psql \
	  -U $(DB_USER) \
	  -d postgres \
	  -c "CREATE DATABASE $(DB_NAME);"

db-psql:
	docker exec \
	  -e PGPASSWORD="$(DB_PASS)" \
	  -it timescaledb psql \
	  -U $(DB_USER) \
	  -d $(DB_NAME)

SHELL := /bin/bash

##@ Build command

.PHONY: build

build: bin/cli ## Build binary

bin/cli: cmd
	go build -o bin/cli ./cmd

##@ Migrations

DOCKER_MIGRATION_IMAGE?=migrate/migrate
MIGRATIONS_PATH?=$(shell pwd)/migrations
DOCKER_MIGRATE_CMD=docker run --rm -v $(MIGRATIONS_PATH):/migrations --network host $(DOCKER_MIGRATION_IMAGE)

DB_USER?=postgres
DB_PASSWORD?=postgres
DB_NAME?=policy_document_service
DB_PORT?=5432
DB_URL?=postgres://${DB_USER}:${DB_PASSWORD}@localhost:${DB_PORT}/${DB_NAME}?sslmode=disable

.SILENT: create-migration migrate migrate-down
.PHONY: create-migration migrate migrate-down

create-migration: ## Create migrations files
	$(DOCKER_MIGRATE_CMD) create -ext sql -dir /migrations $(NAME)

migrate: ## Run migrations
	$(DOCKER_MIGRATE_CMD) -database $(DB_URL) -path /migrations up

COUNT?=1
migrate-down: ## Run migration down
	$(DOCKER_MIGRATE_CMD) -database $(DB_URL) -path /migrations down $(COUNT)

##@ Misc

run: ## Run server with Go Run command
	go run cmd/*.go

run-worker: ## Run worker with Go Run command
	go run cmd/*.go worker

test: ## Run all tests (Unit + Integration)
	go test -v ./...

test-short: ## Run only unit tests
	go test -v -short ./...

generate-mocks: ## Generate mocks for unit tests
	mkdir -p internal/application/mocks
	mockgen -destination=internal/application/mocks/mock_repository.go -package=mocks github.com/yannamsellem/policy-document-service/internal/domain PolicyRepository
	mockgen -destination=internal/application/mocks/mock_eventbus.go -package=mocks github.com/yannamsellem/policy-document-service/internal/application EventBus
	mockgen -destination=internal/application/mocks/mock_eventconsumer.go -package=mocks github.com/yannamsellem/policy-document-service/internal/application EventConsumer
	mkdir -p internal/interface/http/middleware/mocks
	mockgen -destination=internal/interface/http/middleware/mocks/mock_store.go -package=mocks github.com/yannamsellem/policy-document-service/internal/interface/http/middleware IdempotencyStore

.PHONY: clean
clean: ## Clean bin folder
	@rm -rf bin

##@ Helpers

COLOR:=\\033[36m
NOCOLOR:=\\033[0m

.PHONY: help

help:  ## Display this help
	@awk \
		-v "col=${COLOR}" -v "nocol=${NOCOLOR}" \
		' \
			BEGIN { \
				FS = ":.*##" ; \
				printf "\nUsage:\n  make %s<target>%s\n", col, nocol \
			} \
			/^[a-zA-Z_-]+:.*?##/ { \
				printf "  %s%-20s%s %s\n", col, $$1, nocol, $$2 \
			} \
			/^##@/ { \
				printf "\n%s%s%s\n", col, substr($$0, 5), nocol \
			} \
		' $(MAKEFILE_LIST)

.PHONY: build up down migrate migrate-up migrate-down clean logs help install-migrate db-up app-up

# Force make to use bash instead of default sh
SHELL := /bin/bash

# Load environment variables from .env file
include .env
export

# Variables
DB_URL = mysql://$(MYSQL_USER):$(MYSQL_PASSWORD)@tcp($(MYSQL_HOST):$(MYSQL_PORT))/$(MYSQL_DATABASE)
MIGRATIONS = ./internal/db-migrations/mysql
# Default target
help: ## Show this help message
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install-migrate: ## Install go-migrate dependencies
	go mod tidy

install-mockgen:
	go install go.uber.org/mock/mockgen@latest

db-up: ## Start MySQL container
	@echo "Starting MySQL container..."
	@docker rm -f url-shortener-mysql || true
	@docker run -d \
		--name url-shortener-mysql \
		-e MYSQL_ROOT_PASSWORD=$(MYSQL_ROOT_PASSWORD) \
		-e MYSQL_DATABASE=$(MYSQL_DATABASE) \
		-e MYSQL_USER=$(MYSQL_USER) \
		-e MYSQL_PASSWORD=$(MYSQL_PASSWORD) \
		-p $(MYSQL_PORT):3306 \
		mysql:8.0 \
		--default-authentication-plugin=mysql_native_password
	@echo "Waiting for MySQL to be ready..."
	@for i in {1..30}; do \
		if docker exec url-shortener-mysql mysqladmin ping -h"localhost" --silent 2>/dev/null; then \
			echo "MySQL is ready!"; \
			break; \
		fi; \
		echo "Waiting for MySQL... (attempt $$i/30)"; \
		sleep 3; \
		if [ $$i -eq 30 ]; then \
			echo "MySQL failed to start after 90 seconds"; \
			exit 1; \
		fi; \
	done

app-up: ## Start app locally on the machine
	go build -o url-shortner ./cmd/server/ && set -a && source .env && ./url-shortner && set +a
	
up: db-up migrate-up app-up ## Start MySQL container, apply the migrations and then start the app container

migrate-up: install-migrate ## Run database migrations (up)
	@echo "Ensuring MySQL is ready for migrations..."
	@for i in {1..20}; do \
		if docker exec url-shortener-mysql mysql -uroot -p$(MYSQL_ROOT_PASSWORD) -e "SELECT 1" >/dev/null 2>&1; then \
			echo "MySQL connection verified!"; \
			break; \
		fi; \
		echo "Waiting for MySQL connection... (attempt $$i/20)"; \
		sleep 2; \
		if [ $$i -eq 20 ]; then \
			echo "MySQL connection failed after 40 seconds"; \
			exit 1; \
		fi; \
	done
	@echo "Creating database and user permissions..."
	@docker exec url-shortener-mysql mysql -uroot -p$(MYSQL_ROOT_PASSWORD) -e "CREATE DATABASE IF NOT EXISTS $(MYSQL_DATABASE); CREATE USER IF NOT EXISTS '$(MYSQL_USER)'@'%' IDENTIFIED BY '$(MYSQL_PASSWORD)'; GRANT ALL PRIVILEGES ON $(MYSQL_DATABASE).* TO '$(MYSQL_USER)'@'%'; FLUSH PRIVILEGES;" 2>/dev/null || true
	@echo "Waiting additional 3 seconds for database setup..."
	@sleep 3
	@echo "Running migrations..."
	@for i in {1..5}; do \
		if go run -tags mysql github.com/golang-migrate/migrate/v4/cmd/migrate@latest -path $(MIGRATIONS) -database "$(DB_URL)" up; then \
			echo "Migrations completed successfully!"; \
			break; \
		fi; \
		echo "Migration attempt $$i failed, retrying in 3 seconds..."; \
		sleep 3; \
		if [ $$i -eq 5 ]; then \
			echo "Migrations failed after 5 attempts"; \
			exit 1; \
		fi; \
	done

migrate-down: install-migrate ## Rollback database migrations (down)
	go run -tags mysql github.com/golang-migrate/migrate/v4/cmd/migrate@latest -path $(MIGRATIONS) -database "$(DB_URL)" down

migrate-create: install-migrate ## Create a new migration file (usage: make migrate-create NAME=migration_name)
	go run -tags mysql github.com/golang-migrate/migrate/v4/cmd/migrate@latest create -ext sql -dir $(MIGRATIONS) -seq $(NAME)

test: ## Run unit tests
	go test -race -v ./... -count=1 

gen-mocks:  ## generate mocks using mockgen
	@which mockgen >/dev/null 2>&1 || (echo "mockgen not found, please install it using 'go install go.uber.org/mock/mockgen@latest'" && exit 1)
	@echo "Generating mocks using mockgen..."
	@mkdir -p internal/mocks
	@rm -rf internal/mocks/*.go
	@mockgen -source=internal/store/store.go -destination=internal/mocks/store_mock.go -package=mocks
	@mockgen -source=internal/service/url_service.go -destination=internal/mocks/url_service_mock.go -package=mocks

.DEFAULT_GOAL := help

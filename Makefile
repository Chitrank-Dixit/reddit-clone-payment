.PHONY: all build run test clean docker-build docker-run migrate-up migrate-down

APP_NAME=reddit-payments
DOCKER_IMAGE=reddit-payments-service

all: build

build:
	go build -o bin/$(APP_NAME) cmd/api/main.go

run:
	go run cmd/api/main.go

test:
	go test -v ./...

clean:
	rm -rf bin

docker-build:
	docker build -t $(DOCKER_IMAGE) .

docker-run:
	docker-compose up --build

docker-test:
	docker-compose run --rm test

migrate-up:
	@echo "Running migrations up..."
	# Add migration command here (e.g., using golang-migrate)

migrate-down:
	@echo "Running migrations down..."
	# Add migration command here

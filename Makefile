.PHONY: build test run fmt lint compose-up compose-down

APP_NAME := netpulse
BUILD_DIR := dist

build:
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/netpulse

test:
	go test ./...

run:
	go run ./cmd/netpulse

fmt:
	go fmt ./...

lint:
	golangci-lint run

compose-up:
	docker compose up -d

compose-down:
	docker compose down

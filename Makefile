# Makefile for Wails Project

# Variables
APP_NAME := wails-app
WAILS_CMD := $(HOME)/go/bin/wails

# Default target
.PHONY: all
all: build

# Development
.PHONY: dev
dev:
	$(WAILS_CMD) dev

# Build
.PHONY: build
build:
	$(WAILS_CMD) build

# Install dependencies
.PHONY: install
install:
	go mod tidy
	cd frontend && npm install

# Clean build artifacts
.PHONY: clean
clean:
	rm -rf build/bin
	rm -rf frontend/dist

# Run tests
.PHONY: test
test:
	go test ./...

# Lint (requires golangci-lint installed)
.PHONY: lint
lint:
	golangci-lint run

# Help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  dev      - Run the application in development mode"
	@echo "  build    - Build the application for production"
	@echo "  install  - Install Go and npm dependencies"
	@echo "  clean    - Remove build artifacts"
	@echo "  test     - Run Go tests"
	@echo "  lint     - Run linters"

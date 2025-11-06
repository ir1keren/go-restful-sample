# Makefile compatible with both GNU Make and nmake
# Detect which make is being used
!IF "$(MAKEDIR)" != ""
# nmake detected
RM=del /Q
RMDIR=rmdir /S /Q
MKDIR=if not exist "bin" mkdir bin
SEP=\\
BINARY_EXT=.exe
NULL=nul
WHICH=where
!ELSE
# GNU make detected
RM=rm -f
RMDIR=rm -rf
MKDIR=mkdir -p bin
SEP=/
BINARY_EXT=
NULL=/dev/null
WHICH=which
!ENDIF

# Variables
BINARY_NAME=server
DOCKER_IMAGE=restful-api
PODMAN_IMAGE=restful-api
MAIN_PATH=.$(SEP)cmd$(SEP)server

.PHONY: help build run test lint clean docker docker-run podman podman-run deps vet all fmt test-coverage integration-test bench

help:
	@echo Available targets:
	@echo   help           - Display this help screen
	@echo   deps           - Download dependencies
	@echo   build          - Build the binary
	@echo   run            - Run the application
	@echo   test           - Run tests
	@echo   test-coverage  - Run tests with coverage report
	@echo   vet            - Run go vet
	@echo   lint           - Run golangci-lint
	@echo   fmt            - Format code
	@echo   clean          - Clean build artifacts
	@echo   docker         - Build Docker image
	@echo   docker-run     - Run Docker container
	@echo   podman         - Build Podman image
	@echo   podman-run     - Run Podman container
	@echo   integration-test - Run integration tests
	@echo   bench          - Run benchmarks
	@echo   all            - Run all checks and build

deps:
	@echo Downloading dependencies...
	go mod download
	go mod tidy

build:
	@echo Building $(BINARY_NAME)...
	$(MKDIR)
	go build -o bin$(SEP)$(BINARY_NAME)$(BINARY_EXT) $(MAIN_PATH)

run:
	@echo Running application...
	go run $(MAIN_PATH)

test:
	@echo Running tests...
	go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -func coverage.out

test-coverage:
	@echo Running tests with coverage...
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo Coverage report generated: coverage.html

vet:
	@echo Running go vet...
	go vet ./...

!IF "$(MAKEDIR)" != ""
# nmake version
lint:
	@echo Running linter...
	@where golangci-lint >$(NULL) 2>&1 || (echo golangci-lint not installed. Install from https://golangci-lint.run/usage/install/ && exit 1)
	golangci-lint run --timeout=5m

fmt:
	@echo Formatting code...
	go fmt ./...

clean:
	@echo Cleaning...
	@if exist bin $(RMDIR) bin
	@if exist coverage.out $(RM) coverage.out
	@if exist coverage.html $(RM) coverage.html
!ELSE
# GNU make version
lint:
	@echo Running linter...
	@$(WHICH) golangci-lint > $(NULL) || (echo "golangci-lint not installed. Install from https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run --timeout=5m

fmt:
	@echo Formatting code...
	go fmt ./...

clean:
	@echo Cleaning...
	$(RMDIR) bin
	$(RM) coverage.out coverage.html
!ENDIF

docker:
	@echo Building Docker image...
	docker build -t $(DOCKER_IMAGE):latest .

docker-run:
	@echo Running Docker container...
	docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE):latest

podman:
	@echo Building Podman image...
	podman build -t $(PODMAN_IMAGE):latest -f Podmanfile .

podman-run:
	@echo Running Podman container...
	podman run -p 8080:8080 --env-file .env $(PODMAN_IMAGE):latest

integration-test:
	@echo Running integration tests...
	go test -v -tags=integration ./tests/...

bench:
	@echo Running benchmarks...
	go test -bench=. -benchmem ./...

all: clean deps vet lint test build

!IF "$(MAKEDIR)" == ""
.DEFAULT_GOAL := help
!ENDIF

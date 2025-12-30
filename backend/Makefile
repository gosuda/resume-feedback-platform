.PHONY: all build test lint fmt vet run migrate clean

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOFMT=gofmt
GOVET=$(GOCMD) vet
GOLINT=golangci-lint

# Binary name
BINARY_NAME=rfp-server

all: lint test build

build:
	$(GOBUILD) -o bin/$(BINARY_NAME) ./cmd/server

run:
	$(GOCMD) run ./cmd/server

test:
	$(GOTEST) -v ./...

test-coverage:
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

test-contract:
	$(GOTEST) -v ./tests/contract/...

test-integration:
	$(GOTEST) -v ./tests/integration/...

lint: fmt vet
	@if command -v $(GOLINT) > /dev/null; then \
		$(GOLINT) run ./...; \
	else \
		echo "golangci-lint not installed, skipping lint"; \
	fi

fmt:
	$(GOFMT) -s -w .

vet:
	$(GOVET) ./...

migrate-up:
	$(GOCMD) run ./cmd/migrate up

migrate-down:
	$(GOCMD) run ./cmd/migrate down

migrate-status:
	$(GOCMD) run ./cmd/migrate status

clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

deps:
	$(GOCMD) mod download
	$(GOCMD) mod tidy

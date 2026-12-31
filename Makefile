.DEFAULT_GOAL := help

# --- constants (evaluated once at parse time) ---
MODULE     := github.com/fearfactor3/dagger-tutorial
BINARY     := api
CMD        := ./cmd/api
OUT        := bin/$(BINARY)

# --- overrideable defaults ---
IMAGE_REPO ?= ghcr.io/fearfactor3/dagger-tutorial
PORT       ?= 8080

# --- derived from git (evaluated once) ---
VERSION    := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
IMAGE_TAG  ?= $(VERSION)

LDFLAGS := -s -w \
	-X main.version=$(VERSION) \
	-X main.gitCommit=$(GIT_COMMIT) \
	-X main.buildTime=$(BUILD_TIME)

# --- platform detection ---
UNAME_S := $(shell uname -s)
ifeq ($(UNAME_S),Darwin)
    OPEN := open
else
    OPEN := xdg-open
endif

.PHONY: all build test test-watch lint vet fmt tidy run clean \
        docker-build docker-run docker-stop pipeline coverage \
        pre-commit pre-commit-install help

all: lint test build ## lint, test, and build (default)

## Build

build: ## Compile binary to bin/api
	@mkdir -p bin
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -trimpath -o $(OUT) $(CMD)

## Test

test: ## Run tests with race detector and coverage
	go test -race -count=1 -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | tail -1

test-watch: ## Re-run tests on file changes (requires entr)
	find . -name '*.go' | entr -c go test -race ./...

coverage: test ## Open HTML coverage report in browser
	go tool cover -html=coverage.out -o coverage.html
	$(OPEN) coverage.html

## Code quality

lint: ## Run golangci-lint
	golangci-lint run ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format all Go source files
	gofmt -w -s .

tidy: ## Tidy and verify go.mod
	go mod tidy
	go mod verify

## Run

run: build ## Build then start server on :$(PORT)
	PORT=$(PORT) ./$(OUT)

## Docker

docker-build: ## Build Docker image tagged $(IMAGE_REPO):$(IMAGE_TAG)
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg BUILD_TIME=$(BUILD_TIME) \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) \
		-t $(IMAGE_REPO):$(IMAGE_TAG) \
		-t $(IMAGE_REPO):latest \
		.

docker-run: docker-build ## Build and run the Docker image on :$(PORT)
	docker run --rm -p $(PORT):8080 --name $(BINARY) $(IMAGE_REPO):$(IMAGE_TAG)

docker-stop: ## Stop the running container
	-docker stop $(BINARY)
	-docker rm $(BINARY)

## CI

pre-commit-install: ## Install pre-commit hooks into .git/hooks
	pre-commit install --install-hooks

pre-commit: ## Run all pre-commit hooks against staged files
	pre-commit run --all-files

pipeline: ## Run the full Dagger pipeline locally
	@# REGISTRY* reach the pipeline from the environment; naming them here would print the password.
	IMAGE_TAG=$(IMAGE_TAG) GIT_COMMIT=$(GIT_COMMIT) BUILD_TIME=$(BUILD_TIME) \
		go run ./ci

## Housekeeping

clean: ## Remove bin/, coverage files
	rm -rf bin/ coverage.out coverage.html /tmp/dagger-tutorial.tar

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

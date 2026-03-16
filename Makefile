# Makefile for avdm — Headless AVD Manager
#
# Targets:
#   make build        Build the avdm binary
#   make test         Run all tests
#   make test-cover   Run tests with coverage report
#   make lint         Run golangci-lint
#   make fmt          Format all Go source files
#   make vet          Run go vet
#   make check        Run fmt, vet, lint, and test (pre-commit gate)
#   make clean        Remove build artifacts
#   make install      Install avdm to $GOPATH/bin
#   make release      Build release binaries for all platforms

BINARY      := avdm
MODULE      := github.com/koechian/headless-avd-manager
CMD         := ./cmd/avdm

# Version is read from the latest git tag; falls back to "dev".
VERSION     := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT      := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE        := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

LDFLAGS     := -ldflags "-X $(MODULE)/internal/version.Version=$(VERSION) \
                          -X $(MODULE)/internal/version.Commit=$(COMMIT) \
                          -X $(MODULE)/internal/version.Date=$(DATE)"

# Go tool flags
GOFLAGS     := -trimpath
TEST_FLAGS  := -race -count=1
COVER_OUT   := coverage.out

.PHONY: all build test test-cover lint fmt vet check clean install release

all: check build

## build: Compile the avdm binary into ./bin/
build:
	@mkdir -p bin
	go build $(GOFLAGS) $(LDFLAGS) -o bin/$(BINARY) $(CMD)
	@echo "Built: bin/$(BINARY) ($(VERSION))"

## test: Run all unit tests
test:
	go test $(TEST_FLAGS) ./...

## test-cover: Run tests and generate an HTML coverage report
test-cover:
	go test $(TEST_FLAGS) -coverprofile=$(COVER_OUT) ./...
	go tool cover -html=$(COVER_OUT) -o coverage.html
	@echo "Coverage report: coverage.html"

## lint: Run golangci-lint (must be installed)
lint:
	golangci-lint run ./...

## fmt: Format all Go source files
fmt:
	gofmt -w -s .
	goimports -w . 2>/dev/null || true

## vet: Run go vet on all packages
vet:
	go vet ./...

## check: Full pre-commit quality gate (fmt check, vet, lint, test)
check: vet lint test
	@echo "All checks passed."

## clean: Remove build artifacts
clean:
	rm -rf bin/ dist/ $(COVER_OUT) coverage.html

## install: Install avdm to $GOPATH/bin
install:
	go install $(GOFLAGS) $(LDFLAGS) $(CMD)

## release: Cross-compile release binaries for macOS and Linux
release:
	@mkdir -p dist
	GOOS=darwin  GOARCH=amd64 go build $(GOFLAGS) $(LDFLAGS) -o dist/$(BINARY)-$(VERSION)-darwin-amd64  $(CMD)
	GOOS=darwin  GOARCH=arm64 go build $(GOFLAGS) $(LDFLAGS) -o dist/$(BINARY)-$(VERSION)-darwin-arm64  $(CMD)
	GOOS=linux   GOARCH=amd64 go build $(GOFLAGS) $(LDFLAGS) -o dist/$(BINARY)-$(VERSION)-linux-amd64   $(CMD)
	GOOS=linux   GOARCH=arm64 go build $(GOFLAGS) $(LDFLAGS) -o dist/$(BINARY)-$(VERSION)-linux-arm64   $(CMD)
	@echo "Release binaries in dist/"

## help: List all available make targets with descriptions
help:
	@grep -E '^##' Makefile | sed 's/## /  /'

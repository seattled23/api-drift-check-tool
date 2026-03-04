
APP_NAME := api-drift-check
LDFLAGS := -s -w

.PHONY: build install test fmt vet lint tidy check release clean

# version vars (can be overridden by env)
VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "")
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

build:
	go build -ldflags "$(LDFLAGS) -X 'cmd.Version=$(VERSION)' -X 'cmd.Commit=$(COMMIT)' -X 'cmd.Date=$(DATE)'" -o bin/$(APP_NAME) ./cmd/api-drift-check

install:
	go install -ldflags "$(LDFLAGS) -X 'cmd.Version=$(VERSION)' -X 'cmd.Commit=$(COMMIT)' -X 'cmd.Date=$(DATE)'" ./cmd/api-drift-check

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

# lint: installs golangci-lint locally to ./bin if missing, then runs it
lint:
	@echo "Note: 'make lint' will download golangci-lint into ./bin if needed"
	@if [ ! -x "$(PWD)/bin/golangci-lint" ]; then \
	  echo "Installing golangci-lint..."; \
	  curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(PWD)/bin v1.59.0; \
	fi
	PATH=$(PWD)/bin:$$PATH $(PWD)/bin/golangci-lint run ./...

tidy:
	go mod tidy

check: fmt vet test lint

release:
	@goreleaser release --rm-dist

clean:
	rm -rf bin/ dist/ .cache/
	rm -rf bin/

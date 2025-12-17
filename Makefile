.PHONY: build build-cli test lint fmt clean docker run help keygen packs demo

BINARY_NAME=fynx-server
CLI_NAME=fynx
VERSION?=0.1.0
DOCKER_IMAGE=fynx-server
GO_FILES=$(shell find . -type f -name '*.go')

help:
	@echo "Fynx - Deterministic Content Classifier"
	@echo ""
	@echo "Usage:"
	@echo "  make build      Build server and CLI"
	@echo "  make test       Run tests"
	@echo "  make lint       Run linter"
	@echo "  make fmt        Format code"
	@echo "  make docker     Build Docker image"
	@echo "  make run        Run server locally"
	@echo "  make demo       Run full demo (keygen + packs + server)"
	@echo "  make keygen     Generate signing keys"
	@echo "  make packs      Compile example packs"
	@echo "  make clean      Clean build artifacts"

build: build-server build-cli

build-server:
	CGO_ENABLED=0 go build -ldflags="-s -w -X main.version=$(VERSION)" -o bin/$(BINARY_NAME) ./cmd/fynx-server

build-cli:
	CGO_ENABLED=0 go build -ldflags="-s -w -X main.version=$(VERSION)" -o bin/$(CLI_NAME) ./cmd/fynx

test:
	go test -v -race -cover ./...

test-short:
	go test -short ./...

bench:
	go test -bench=. -benchmem ./internal/engine/

lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

fmt:
	gofmt -s -w $(GO_FILES)
	goimports -w $(GO_FILES) 2>/dev/null || true

docker:
	docker build -t $(DOCKER_IMAGE):$(VERSION) -t $(DOCKER_IMAGE):latest .

run: build-server
	FYNX_PACKS_DIR=./packs ./bin/$(BINARY_NAME)

keygen: build-cli
	@mkdir -p keys
	@if [ ! -f keys/fynx.key ]; then \
		./bin/$(CLI_NAME) keygen --out keys/fynx; \
	else \
		echo "Keys already exist in keys/"; \
	fi

packs: build-cli keygen
	@mkdir -p packs
	./bin/$(CLI_NAME) pack build examples/packs/spam.yaml -o packs/spam --key keys/fynx.key
	./bin/$(CLI_NAME) pack build examples/packs/abuse.yaml -o packs/abuse --key keys/fynx.key
	./bin/$(CLI_NAME) pack build examples/packs/quality.yaml -o packs/quality --key keys/fynx.key
	@echo "Compiled packs to packs/"

demo: build packs
	@echo ""
	@echo "Starting Fynx server with example packs..."
	@echo "Test with: curl -X POST http://localhost:8080/classify -d '{\"text\": \"Buy now! Limited offer!\"}'"
	@echo ""
	FYNX_PACKS_DIR=./packs FYNX_PUBLIC_KEY=./keys/fynx.pub ./bin/$(BINARY_NAME)

clean:
	rm -rf bin/
	rm -rf packs/*.json packs/*.sig
	rm -rf keys/
	go clean -cache

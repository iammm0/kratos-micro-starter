GOPATH:=$(shell go env GOPATH)
VERSION=$(shell git describe --tags --always 2>/dev/null || echo "dev")

API_PROTO_FILES=$(shell find api -name "*.proto")
INTERNAL_PROTO_FILES=$(shell find app -path "*/internal/conf/*.proto")

.PHONY: init
# Install protoc plugins and tools
init:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http/v2@latest
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-errors/v2@latest
	go install github.com/google/wire/cmd/wire@latest
	go install github.com/go-kratos/kratos/cmd/kratos/v2@latest

.PHONY: api
# Generate API proto code (pb, grpc, http, errors)
api:
	protoc --proto_path=./api \
	       --proto_path=./third_party \
	       --go_out=paths=source_relative:./api \
	       --go-http_out=paths=source_relative:./api \
	       --go-grpc_out=paths=source_relative:./api \
	       --go-errors_out=paths=source_relative:./api \
	       $(API_PROTO_FILES)

.PHONY: conf
# Generate internal config proto code
conf:
	protoc --proto_path=. \
	       --proto_path=./third_party \
	       --go_out=paths=source_relative:. \
	       $(INTERNAL_PROTO_FILES)

.PHONY: generate
generate:
	go generate ./...

.PHONY: wire
# Generate wire dependency injection
wire:
	cd app/user/cmd/server && wire
	cd app/order/cmd/server && wire

.PHONY: build
# Build all services
build:
	mkdir -p bin/
	go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/user ./app/user/cmd/server
	go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/order ./app/order/cmd/server

.PHONY: run-user
# Run user service
run-user:
	go run ./app/user/cmd/server -conf ./app/user/configs/

.PHONY: run-order
# Run order service
run-order:
	go run ./app/order/cmd/server -conf ./app/order/configs/

.PHONY: docker
# Build docker images
docker:
	docker build -f app/user/Dockerfile -t user-service:$(VERSION) .
	docker build -f app/order/Dockerfile -t order-service:$(VERSION) .

.PHONY: all
# Generate all code, wire, and build
all: api conf wire build

.PHONY: clean
# Clean build artifacts
clean:
	rm -rf bin/

.PHONY: help
# Show available commands
help:
	@echo ""
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  init       Install protoc plugins and tools"
	@echo "  api        Generate API proto code (pb, grpc, http, errors)"
	@echo "  conf       Generate config proto code"
	@echo "  wire       Generate wire dependency injection code"
	@echo "  build      Build all services"
	@echo "  run-user   Run user service locally"
	@echo "  run-order  Run order service locally"
	@echo "  docker     Build Docker images"
	@echo "  all        Generate all code and build"
	@echo "  clean      Clean build artifacts"
	@echo "  help       Show this help message"
	@echo ""

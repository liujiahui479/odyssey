.PHONY: build lint test mock fmt proto

all: build

# Go module
GO_MOD := $(shell go list -m)

# Git version
GIT_VERSION := $(shell git describe --tags --always --dirty)

# Build datetime
BUILD_DATETIME := $(shell date -Iseconds)

VERSION_PACKAGE := $(GO_MOD)/pkg/version

X_FLAGS := -X $(VERSION_PACKAGE).version=$(GIT_VERSION)
X_FLAGS += -X $(VERSION_PACKAGE).date=$(BUILD_DATETIME)

LDFLAGS := -ldflags "$(X_FLAGS)"

build:
	go build -buildvcs=false $(LDFLAGS) -o bin/ $(GO_MOD)/cmd/...

lint:
	golangci-lint run

test:
	go test -coverprofile=coverage.out ./pkg/...

mock:
	mockgen -package mocks -destination mocks/Cmdable.go github.com/go-redis/redis/v8 Cmdable

fmt:
	gofmt -w . && goimports -w ./pkg ./cmd

# Generate proto manually, only used to test new proto, must use CI package to release package.
proto:
	protoc --go_out=. --go-grpc_out=. proto/grpc/zplus-odysseus/main.proto

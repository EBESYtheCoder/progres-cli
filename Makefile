.PHONY: build run install test demo clean

BINARY  = progres
GOBIN   ?= $(shell go env GOPATH)/bin
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BUILD_FLAGS = -trimpath -ldflags="-s -w -X main.version=$(VERSION)"

build:
	go build $(BUILD_FLAGS) -o $(BINARY) ./cmd/progres

run:
	go run ./cmd/progres

install:
	go build $(BUILD_FLAGS) -o $(GOBIN)/$(BINARY) ./cmd/progres
	@echo "Installed to $(GOBIN)/$(BINARY)"
	@echo "Make sure $(GOBIN) is in your PATH"

test:
	go vet ./...
	go test ./...

demo:
	go run ./demo/server

clean:
	rm -f $(BINARY) *.pdf

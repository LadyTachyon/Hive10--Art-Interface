BINARY_NAME := art-interface
GO := go

.PHONY: all run build test test-verbose fmt vet clean

all: fmt vet test build

run:
	$(GO) run server.go

build:
	$(GO) build -o $(BINARY_NAME) .

test:
	$(GO) test ./...

test-verbose:
	$(GO) test -v ./...

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

clean:
	rm -f $(BINARY_NAME)
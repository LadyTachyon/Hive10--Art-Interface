BINARY_NAME := art-interface
GO := go

.PHONY: all build test check clean

all: check test build

build:
	$(GO) build -o $(BINARY_NAME) .

test:
	$(GO) test ./...

check:
	$(GO) fmt ./...
	$(GO) vet ./...

clean:
	rm -f $(BINARY_NAME)
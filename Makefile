GO ?= go
PRODUCT_DIR := product
BINARY_DIR := $(CURDIR)/bin
AIOSCTL := $(BINARY_DIR)/aiosctl

.PHONY: help test vet build run fmt clean

help:
	@echo "AIOS development commands"
	@echo "  make test   Run product tests"
	@echo "  make vet    Run Go static analysis"
	@echo "  make build  Build aiosctl into bin/"
	@echo "  make run    Run aiosctl version without building"
	@echo "  make fmt    Format product Go code"
	@echo "  make clean  Remove local build output"

test:
	cd $(PRODUCT_DIR) && $(GO) test ./...

vet:
	cd $(PRODUCT_DIR) && $(GO) vet ./...

build:
	mkdir -p $(BINARY_DIR)
	cd $(PRODUCT_DIR) && $(GO) build -o $(AIOSCTL) ./cmd/aiosctl

run:
	cd $(PRODUCT_DIR) && $(GO) run ./cmd/aiosctl version

fmt:
	cd $(PRODUCT_DIR) && $(GO) fmt ./...

clean:
	rm -f $(AIOSCTL)

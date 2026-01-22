.PHONY: help build

BINARY_NAME := lang-detector-service
BIN_DIR := bin
GO ?= go
# Size optimizations via Go toolchain only
GOFLAGS ?= -trimpath -buildvcs=false
LDFLAGS ?= -s -w -buildid=
CGO_ENABLED ?= 0


build: ## Build size-optimized binary into $(BIN_DIR)/$(BINARY_NAME)
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=$(CGO_ENABLED) $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY_NAME) ./cmd

help: ## Show available commands
	@echo "Available commands:"
	@awk 'BEGIN {FS = ":.*## *"} /^[a-zA-Z0-9_.-]+:.*##/ { printf "  %-22s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)




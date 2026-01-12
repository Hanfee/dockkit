# Makefile for dockkit CLI tool

APP_NAME := dockkit
APP_NAME_ARM := dockkit-arm64
BUILD_DIR := bin
GOFILES := $(shell find . -type f -name '*.go')
VERSION := $(shell git describe --tags --always 2>/dev/null || echo "dev")

.PHONY: all build build-arm64 clean install install-arm64

all: build build-arm64 build-linux

build:
	@echo "=> Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@GO111MODULE=on CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME) main.go
	@echo "=> Build complete: $(BUILD_DIR)/$(APP_NAME)"

build-arm64:
	@echo "=> Building $(APP_NAME_ARM)..."
	@mkdir -p $(BUILD_DIR)
	@GO111MODULE=on CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME_ARM) main.go
	@echo "=> Build complete: $(BUILD_DIR)/$(APP_NAME_ARM)"
build-linux:
	@echo "=> Building $(APP_NAME) for linux/amd64..."
	@mkdir -p $(BUILD_DIR)
	@GO111MODULE=on CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME)-linux main.go
	@echo "=> Build complete: $(BUILD_DIR)/$(APP_NAME)-linux"
install:
	@echo "=> Installing to /usr/local/bin/$(APP_NAME)"
	@install -m 755 $(BUILD_DIR)/$(APP_NAME) /usr/local/bin/$(APP_NAME)

install-arm64:
	@echo "=> Installing to /usr/local/bin/$(APP_NAME_ARM)"
	@install -m 755 $(BUILD_DIR)/$(APP_NAME_ARM) /usr/local/bin/$(APP_NAME_ARM)

clean:
	@echo "=> Cleaning..."
	@rm -rf $(BUILD_DIR)

# Makefile для Finance Tracker

# Переменные
BINARY_NAME=finance-tracker
GO_FILES=$(shell find . -type f -name '*.go' -not -path "./vendor/*")

.PHONY: all build run clean dev test deps

# Основная цель
all: build

# Сборка проекта
build:
	@echo "🔨 Building..."
	go build -o finance-tracker-by-Nozdrin ./cmd/app

# Запуск
run:
	@echo "🚀 Starting server..."
	go run ./cmd/app

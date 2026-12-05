# Переменные
GO     ?= go
BINARY  = bin/hw1

.PHONY: all build run test cover vet fmt lint clean

## all: сборка и тесты (цель по умолчанию)
all: build test

## build: собрать бинарник в bin/
build:
	mkdir -p bin
	$(GO) build -o $(BINARY) .

## run: запустить приложение
run:
	$(GO) run .

## test: запустить все тесты
test:
	$(GO) test ./... -count=1

## cover: отчёт о покрытии кода тестами
cover:
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out -o coverage.html

## vet: статический анализ
vet:
	$(GO) vet ./...

## fmt: отформатировать исходники
fmt:
	gofmt -w .

## lint: запустить golangci-lint (если установлен)
lint:
	golangci-lint run

## clean: удалить артефакты
clean:
	rm -rf bin coverage.out coverage.html orders.db

.PHONY: build run tidy

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server -config config.yaml

tidy:
	go mod tidy

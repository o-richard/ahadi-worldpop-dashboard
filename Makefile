SHELL := /usr/bin/env bash

.PHONY: pipeline serve templ styles scripts assets test lint docker-build

pipeline:
	go run ./cmd/ahadi pipeline

serve:
	go run ./cmd/ahadi serve

templ:
	go tool templ generate

styles:
	cd frontend/development && deno task build:css

scripts:
	cd frontend/development && deno task build:js

assets: templ styles scripts

test:
	go test ./...

lint:
	golangci-lint run ./...

docker-build:
	docker build -t ahadi .

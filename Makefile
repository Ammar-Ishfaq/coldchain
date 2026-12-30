-include .env
export
COLDCHAIN_API_KEY ?= demo-key

.PHONY: web server demo simulate test

web:
	cd web/dashboard && npm ci && npm run build

server:
	go build -o coldchain ./backend/cmd/coldchain

# Server with built-in MQTT broker and demo data. Then run `make simulate`.
demo: web server
	./coldchain --addr 127.0.0.1:8080 --embedded-broker 127.0.0.1:1883 --seed-demo --db demo.db --offline-after 20s --door-grace 10s

simulate:
	go run ./simulator

test:
	go vet ./... && go test -race ./...
	cd web/dashboard && npm run build
	cd flutter/coldchain_app && flutter analyze && flutter test

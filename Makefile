# Build pipeline: the frontend compiles into cmd/potf-server/static, which the
# Go binary embeds — `make build` produces one self-contained potf-server.

.PHONY: all build ui server test test-go test-web run dev clean

all: build

## build: full production build — UI first, then the embedding server binary
build: ui server

## ui: compile the React frontend into cmd/potf-server/static
ui:
	cd web && npm ci && npm run build

## server: compile potf-server (embeds whatever is in cmd/potf-server/static)
server:
	go build -o bin/potf-server ./cmd/potf-server

## test: run Go and web unit checks
test: test-go test-web

test-go:
	go vet ./...
	go test ./...

test-web:
	cd web && npm ci && npm test && npm run typecheck

## run: build then serve (honors PORT if set)
run: build
	./bin/potf-server

## dev: hot-reload frontend on :5173 proxying /api to a server on :8080.
## Run `go run ./cmd/potf-server` in another terminal.
dev:
	cd web && npm install && npm run dev

clean:
	rm -rf bin web/node_modules cmd/potf-server/static/assets

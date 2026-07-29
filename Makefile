# Build pipeline: the frontend compiles into internal/ui/dist, which the Go
# binary embeds — `make build` produces one self-contained potf-server.

.PHONY: all build ui server test test-go test-web run dev clean

all: build

## build: full production build — UI first, then the embedding server binary
build: ui server

## ui: compile the React frontend into internal/ui/dist
ui:
	cd web && npm ci && npm run build
	@touch internal/ui/dist/.gitkeep  # vite empties the dir; keep the committed placeholder

## server: compile potf-server (embeds whatever is in internal/ui/dist)
server:
	go build -o bin/potf-server ./cmd/potf-server

## test: run everything CI runs
test: test-go test-web

test-go:
	go vet ./...
	go test ./...

test-web:
	cd web && npm ci && npm run lint && npx tsc -b

## run: build then serve on :8080
run: build
	./bin/potf-server

## dev: hot-reload frontend on :5173 proxying /api to a server on :8080.
## Run `go run ./cmd/potf-server` in another terminal.
dev:
	cd web && npm install && npm run dev

clean:
	rm -rf bin web/node_modules internal/ui/dist
	mkdir -p internal/ui/dist && touch internal/ui/dist/.gitkeep

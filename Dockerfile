# Mirrors `make build`: compile the React UI, embed it into the Go binary,
# ship the single static binary on a distroless base.

# --- Stage 1: frontend -> internal/ui/dist ---
FROM node:22-alpine AS ui
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
# vite.config.ts writes the build to ../internal/ui/dist (the Go embed dir)
RUN npm run build

# --- Stage 2: Go binary embedding the UI ---
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
COPY --from=ui /src/internal/ui/dist ./internal/ui/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /potf-server ./cmd/potf-server

# --- Stage 3: runtime ---
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /potf-server /potf-server
EXPOSE 8080
# Listens on $PORT when the platform sets it (Render, Railway, Cloud Run, ...),
# :8080 otherwise.
ENTRYPOINT ["/potf-server"]

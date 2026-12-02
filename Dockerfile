# Build the Vite/React explorer, then embed it in the Go server binary.
FROM node:22-bookworm AS frontend
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26.2-bookworm AS backend
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
COPY --from=frontend /src/cmd/potf-server/static ./cmd/potf-server/static
RUN CGO_ENABLED=0 GOOS=linux go build -tags netgo -ldflags '-s -w' -o /out/potf-server ./cmd/potf-server

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /
COPY --from=backend /out/potf-server /potf-server
ENV PORT=8080
EXPOSE 8080
USER nonroot:nonroot
# Listens on 0.0.0.0:$PORT when PORT is set (Render injects PORT).
ENTRYPOINT ["/potf-server"]

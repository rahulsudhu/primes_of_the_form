# potf web UI

React + Vite + TypeScript frontend for the potf server. It is a single page:
an input for `n`, and the classification result rendered from
`GET /api/v1/classify?n=…` — the headline congruence, the class group with
its ASCII topographs, and the algorithm's step-by-step narration.

- `npm run dev` — dev server on :5173, proxying `/api` to `localhost:8080`
  (start the backend with `go run ./cmd/potf-server`)
- `npm run build` — type-checks and emits into `../internal/ui/dist`, the
  directory the Go binary embeds
- `npm run lint` — oxlint

See the repository README for the full-stack picture.

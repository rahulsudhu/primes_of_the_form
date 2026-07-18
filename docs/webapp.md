# Turning potf into a web app — steps and results

This documents how the CLI became a web app: a Go web server exposing a small
JSON API, a React + Vite frontend, and the delivery wiring that ships both as
one binary. Each section records what was done, why, and how it was verified.

## Design decisions up front

- **One binary.** The Vite build output is embedded into the Go binary with
  `go:embed`. Deploying the app is copying one file; there is no runtime
  coupling between a static-file host and an API host, no CORS, no version
  skew between UI and API.
- **The server wraps `qf.Run`, it does not fork it.** The CLI's engine already
  separates computation (`qf.Run` returning a `Result`) from presentation
  (`cmd/potf` printing). The web server reuses `qf.Run` unchanged and adds a
  JSON presentation. The step-by-step narration comes through the existing
  `StepLogger` hook; the ASCII topographs through the existing `Render`
  methods. Zero changes to the `qf` package were needed.
- **Minimal surface.** Two endpoints (`/api/v1/classify`, `/api/v1/healthz`),
  one page, no client-side router, no state library, no CSS framework, no
  runtime dependencies beyond React itself. The Go server uses only the
  standard library.

## Step 1 — baseline

`go test ./...` on the starting commit had one failing test:
`TestRenderRiverShort` expected the substring `"period 4"` while `Render`
emits `"period: 4"`. Fixed the expectation (commit
`fix render test expectation to match 'period:' output`); the suite has been
green since.

While probing the engine's latency envelope for the web tier:

| input | time |
|---|---|
| `n = 1848` | ~10 ms |
| `n = 999999999` (definite) | ~0.3 s |
| `n = -999999937` (indefinite) | minutes — killed |

The last row is the important discovery: indefinite forms (`n < 0`) walk one
full river period, whose length is governed by the fundamental Pell solution
and can be astronomically long. A web server cannot let one request pin a CPU
for minutes, which motivated the compute budget below.

## Step 2 — Go server (`internal/server`, `cmd/potf-server`)

- `GET /api/v1/classify?n=…&maxClasses=…` runs `qf.Run` and returns the full
  result as JSON: the headline congruence (modulus, residues, exact count as
  a decimal string since it can exceed int64), exactness, the class group
  with per-class genus/symmetry/ASCII topograph, the special primes with
  witnesses, and the six-step narration.
- **Error taxonomy:** malformed input (`n=abc`, bad `maxClasses`) → 400;
  well-formed but unclassifiable input (`n=0`, `−n` a perfect square,
  `|n| > 2^40`) → 422 with the math explanation as the message; over-budget
  computation → 504 pointing at the CLI. All errors are `{"error": "…"}`;
  unknown `/api/*` paths get a JSON 404 rather than falling through to HTML.
- **Compute budget:** each classification runs in a goroutine with a deadline
  (default 10 s, `-compute-budget` flag). `qf.Run` is pure CPU with no
  cancellation points, so on timeout the goroutine is abandoned to finish in
  the background — a deliberate, documented trade-off that keeps the `qf`
  package untouched.
- **Bounded responses:** `maxClasses` is clamped to a hard cap of 4096 so no
  request can ask for a gigabyte of residues; the exact count is always
  reported even when enumeration is skipped.
- **SPA serving:** the embedded `dist/` is served on `/`; unknown paths fall
  back to `index.html`. If the frontend was never built, `/` returns a
  plain-text hint (`run make ui …`) instead of an empty 404 — the API works
  regardless.
- **Operational hygiene:** structured access logs (`log/slog`), graceful
  shutdown on SIGINT/SIGTERM draining in-flight requests, read-header/write
  timeouts sized relative to the compute budget, and a `healthz` probe.

Verified by 9 handler tests (`internal/server/server_test.go`) covering the
paper's exact example (n = 5 → p ≡ 1, 9 mod 20), the necessary-only example
(n = 14), the indefinite path (n = −5, river render), every 4xx case, the
enumeration cap, the 504 budget path, 405s, and the frontend-not-built
fallback.

## Step 3 — frontend (`web/`)

Scaffolded with `npm create vite@latest web -- --template react-ts`
(React 19, Vite 8, TypeScript 6, oxlint), then reduced to four source files:

- `src/api.ts` — the `ClassifyResponse` types mirrored from Go and one
  `fetch` wrapper that surfaces the server's `error` string.
- `src/App.tsx` — the whole UI: an input for `n`, example chips (5, 1, 14,
  −5, 1848), and the result: headline congruence with an exact/necessary
  badge, special primes, class cards with the ASCII topographs in `<pre>`,
  and the algorithm narration as an ordered list.
- `src/index.css` — hand-written CSS, serif type for the math text and
  monospace for topographs, light/dark via `prefers-color-scheme`.
- `src/main.tsx` — mount point.

Fundamentals kept honest:

- In-flight requests are aborted (`AbortController`) when a new one starts,
  so a slow old response can never overwrite a newer result.
- The URL tracks the query (`/?n=14` via `history.replaceState`), so results
  are shareable and reload-safe.
- Errors from every tier (400/422/504/network) render as the server's own
  message; the loading state disables the submit button.
- No dependency was added beyond the scaffold; the production JS bundle is
  ~195 kB (~62 kB gzipped), almost entirely React itself.

## Step 4 — delivery wiring

- `web/vite.config.ts` points the build at `../internal/ui/dist` (the embed
  directory) and proxies `/api` to `localhost:8080` in dev, so `npm run dev`
  gives hot reload against a real backend with no CORS configuration.
- `internal/ui/dist/.gitkeep` is committed so `go build ./...` works from a
  fresh clone before the frontend was ever built.
- `Makefile`: `make build` (UI → embed → binary), `make test` (vet, go test,
  oxlint, tsc), `make run`, `make dev`, `make clean`.
- `.github/workflows/ci.yml`: three jobs — `go` (vet + test), `web` (lint +
  typecheck + build), and `integration`, which builds the real binary, boots
  it, and curls `healthz`, `classify?n=5` (asserting `"modulus":20` and
  `"exact":true`), and `/` (asserting HTML). The smoke test exercises the
  actual deliverable, not just the parts.

## Results

- `go vet ./...` and `go test ./...` pass (qf suite + 9 server tests);
  `npm run lint`, `tsc -b`, and `npm run build` pass.
- `make build` produces a single ~9.5 MB `bin/potf-server`.
- Manual end-to-end against the running binary:
  - `classify?n=5` → `p ≡ 1, 9 (mod 20)`, exact, `5 = f(0, 1)` — matches the
    paper and the CLI.
  - `classify?n=-5` → `p ≡ 1, 4 (mod 5)`, river topograph with period 8.
  - `n=0` → 422, `n=abc` → 400, `/api/v1/nope` → JSON 404.
  - `classify?n=-999999937` → 504 after exactly the 10 s budget, with a
    pointer to the CLI.
- Browser screenshots of the served UI (light mode, n = 5 and n = −5) are in
  the pull request description.

## Running it

```console
$ make run                      # build UI + server, serve on :8080
$ ./bin/potf-server -addr :9000 -compute-budget 30s   # tuned
$ curl 'localhost:8080/api/v1/classify?n=5'           # API directly
```

For development: `go run ./cmd/potf-server` in one terminal, `make dev` in
another, and open `http://localhost:5173`.

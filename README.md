# primes of the form x² + n·y²

A Go implementation of the prime-representation algorithm (Algorithm 39, Section 10) from
[*Quadratic Forms*](https://math.berkeley.edu/~tb65536/QuadraticForms.pdf), built on
Conway's topograph.

Given any nonzero integer `n` (with `−n` not a perfect square), the tool computes a
modulus `m` and residues `d₁, …, d_l` such that

> if an odd prime `p ∤ Δ` is represented by `x² + n·y²`, then `p mod m ∈ {d₁, …, d_l}`.

When the genus map is injective — equivalently, when every primitive topograph of
discriminant `Δ = −4n` has reflectional symmetry (Corollary 38) — the condition is **exact**:
those congruence classes contain *precisely* the represented odd primes `p ∤ Δ`. Otherwise
the tool reports them as **necessary only**. The special primes (`2` and `p | Δ`) are checked
individually by searching the topograph of the form itself.

Negative `n` works too and classifies `x² − |n|·y²` via periodic rivers.

## Interactive web explorer

The repository also includes **Topograph Atlas**, a responsive web application
that displays every algorithm step and lets you pan, zoom, select, and inspect
the regions and edges of wells, periodic rivers, and factorable lake
topographs. Exact residue classifications are green, necessary-only results are
amber, and square-discriminant lake cases are explicitly marked not applicable.

Build the TypeScript application into the Go binary's embedded assets, then
start the local HTTP server:

```console
$ cd web
$ npm install
$ npm run build
$ cd ..
$ go run ./cmd/potf-server
```

Open <http://127.0.0.1:8080>. During frontend development, run the Go server
and `npm run dev` in separate terminals; Vite proxies `/api` to port 8080.
`make build` / `make run` produce the same embedded binary.

### Deploy on Render

This repo includes a multi-stage `Dockerfile` and `render.yaml`. Create a Web
Service from the Blueprint (or point Render at the Dockerfile). The container
listens on `0.0.0.0:$PORT` and exposes `GET /api/v1/health` for health checks.

The development server intentionally uses HTTP. For internet deployment,
terminate HTTPS at a maintained reverse proxy or load balancer, redirect HTTP
to HTTPS, enable HSTS, and require TLS 1.3. The API handler is transport-neutral,
so this does not change application routes or response formats.

### JSON API

`POST /api/v1/analyze` accepts an integer and bounded rendering options:

```console
$ curl -s http://127.0.0.1:8080/api/v1/analyze \
    -H 'Content-Type: application/json' \
    -d '{"n":-5,"maxClasses":512,"graphDepth":3}'
```

The versioned response contains the input form and discriminant, all ordered
algorithm steps, every form class and genus signature, special-prime witnesses,
local character constraints, CRT output, and a final status:

- `exact`: the listed residues are necessary and sufficient;
- `necessary_only`: the residues select the genus but not a unique form class;
- `not_applicable`: the square-discriminant form factors and has lakes.

Counts and graph vector coordinates are decimal strings to remain exact in
JavaScript. Congruence residue enumeration is capped while the exact count is
always returned. API errors use a stable `{ "error": { "code", "message",
"details" } }` envelope. `GET /api/v1/health` is available for health checks.

### Graph format

Each class carries a bounded, deterministic graph patch with normalized
`nodes`, `edges`, and feature ID lists. A node is a topograph region and
contains its stable lax-vector ID, exact vector coordinates, represented value,
sign, depth, tags, and an initial position. An edge contains source/target IDs,
the polar bilinear label, and semantic tags such as `river` or `shore`.
`features` references well regions, ordered river edges, lake regions, shores,
and frontier regions without duplicating objects. Increase `graphDepth` from 1
through 8 to explore a larger finite patch of the infinite topograph.

## Usage

```console
$ go run ./cmd/potf 5
...
  p ≡ 1, 9  (mod 20)

  EXACT: the genus map is injective ...

$ go run ./cmd/potf 14        # x²+14y², the paper's necessary-only example
$ go run ./cmd/potf -- -5     # x²−5y² (indefinite, river topograph)
$ go run ./cmd/potf 1848      # the largest known idoneal number
```

Flags: `-quiet` (result only), `-no-topo` (skip drawings),
`-max-classes N` (cap on enumerated residues; the exact count `l` is always printed).

The CLI narrates all six algorithm steps and draws the relevant topograph features:

```
  class 1: x² + 5y²   genus (+1 +1)   [principal; reflection-symmetric]
                1
        \ 2           2 /
    6   o———————0———————o   6
        / 10         10 \
                5

  class 1: x² - 5y²   (river, Δ = 20)
     +bank               1                       4    |   5    |  4
     river  >——(-4)————(-2)—————(0)———  ···  ———(2)——————(0)—————(-2)——> (repeats)
     -bank      -1   |  -4   |  -5                       -1

      segments of one period:
           #       a       h       b
           1       1      -4      -1
           2       1      -2      -4
           3       1       0      -5
           ⋮       ⋮       ⋮       ⋮
           6       4       2      -1
           7       5       0      -1
           8       4      -2      -1
```

River drawings show the first and last three segments of the period; the full
`(a, h, b)` data accompanies them as a table (also elided for long periods).

## How it works (Algorithm 39)

1. **Discriminant.** `Δ = −4n`; reject perfect squares (those topographs have lakes and
   the form factors).
2. **Classification** (Algorithm 15). For `Δ < 0`, enumerate *wells*: solutions of
   `ab = (−Δ + h²)/4` with `a, b ≥ h ≥ 0`, deduplicated by the canonical cyclic order of
   the three values around the well (mirror wells are distinct classes). For `Δ > 0`,
   enumerate *river segments* `a(−b) = (Δ − h²)/4` and follow each river downstream until
   its period closes; each periodic river is one class. Only primitive forms enter `C(Δ)`.
3. **Reflectional symmetry.** A double well is always symmetric; a simple well is symmetric
   iff two of its three values coincide; a river is symmetric iff the mirror segment
   generates the same cycle. Cross-checked against the counting identity
   `#ambiguous = 2^(μ−1) = #genera`, and genus injectivity is decided by `H(Δ) = 2^(μ−1)`.
4. **Special primes.** `2` and each `p | Δ` are searched on the topograph of `f`: values
   strictly grow away from the well / the river's positive bank (climbing lemma), so a
   pruned flood over the finite band of regions with values `≤ p` is an *exact*
   membership test and returns a witness vector.
5. **Genus of `f`.** The principal form represents `1`, so its signature is `(+1, …, +1)`.
6. **Congruences by CRT.** Each character contributes a local constraint — `χ₋₁` mod 4,
   `χ₂`/`χ₋₂` mod 8, `χ_p` the quadratic (non-)residues mod `p` generated by squaring —
   and the locals are glued by the Chinese Remainder Theorem. No sweep over all residues
   mod `m` ever happens; work is proportional to the output size, and above `-max-classes`
   only the exact count `l` is reported.

## Layout

| file | contents |
|---|---|
| `qf/arith.go` | isqrt, Miller–Rabin, Pollard rho, divisors, Legendre, CRT |
| `qf/form.go` | the `Form` type (`ax² + hxy + by²`) |
| `qf/wells.go` | well enumeration and canonical keys (`Δ < 0`) |
| `qf/rivers.go` | river segments, river following, cycle canonicalization (`Δ > 0`) |
| `qf/classify.go` | unified class list with genus signatures |
| `qf/characters.go` | genus characters `χ₋₁, χ₂, χ₋₂, χ_p`; μ; conductor |
| `qf/congruence.go` | local constraints + CRT combination |
| `qf/topograph.go` | topograph value search (well descent, river band walk) |
| `qf/topograph_graph.go` | normalized bounded graph patches for wells, rivers, and lakes |
| `qf/analysis.go` | structured algorithm trace and lake factorization details |
| `qf/render.go` | ASCII topographs |
| `qf/algorithm.go` | the Algorithm 39 orchestrator |
| `cmd/potf` | CLI |
| `internal/api` | versioned JSON response and HTTP handlers |
| `cmd/potf-server` | HTTP server with embedded production frontend |
| `web` | React, TypeScript, Vite, and Cytoscape.js explorer |

## Testing

```console
$ go test ./...
$ cd web && npm test && npm run typecheck && npm run build
$ npm run test:e2e
```

The suite checks every step against the paper: the worked examples (Δ = ±20, ±32, −56,
−188, 221), the genus tables of Examples 28/29, and the *complete* Section 11 tables —
class numbers for all −300 ≤ Δ ≤ −3 and primitive-segment counts plus class numbers for
all 5 ≤ Δ ≤ 329. The topograph search is validated against brute force, and the final
congruences against literature results (Cox; Fermat's `p = x²+y²`; `x²+10y²`, `x²+13y²`,
`x²+21y²`, `x²+22y²`, `x²+30y²`, …) as well as empirical two-sided checks over all primes
up to 200 000 for the idoneal cases `n = 462` and `n = 1848`.

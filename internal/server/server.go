// Package server exposes the qf classification over HTTP: a small JSON API
// under /api/v1 plus the embedded single-page frontend on every other path.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"potf/internal/ui"
	"potf/qf"
)

// Options tunes the server. The zero value is usable: defaults are applied
// in New.
type Options struct {
	// ComputeBudget bounds each classification. Positive-definite cases run
	// in milliseconds, but indefinite topographs (negative n) can have Pell-
	// sized river periods taking minutes; those requests fail fast instead
	// of pinning a CPU. Default 10s.
	ComputeBudget time.Duration
	// MaxClasses caps the residues enumerated per request (the exact count
	// is always reported). Default 512, hard cap 4096 to bound response
	// size; 0 in a request means "server default", not unlimited.
	MaxClasses int64
	Log        *slog.Logger
}

const maxClassesHardCap = 4096

type server struct {
	opts Options
}

// New returns the potf web app handler: /api/v1/* JSON endpoints and the
// embedded frontend for everything else.
func New(opts Options) http.Handler {
	if opts.ComputeBudget <= 0 {
		opts.ComputeBudget = 10 * time.Second
	}
	if opts.MaxClasses <= 0 || opts.MaxClasses > maxClassesHardCap {
		opts.MaxClasses = 512
	}
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	s := &server{opts: opts}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/healthz", getOnly(s.handleHealthz))
	mux.HandleFunc("/api/v1/classify", getOnly(s.handleClassify))
	// Unknown /api/ paths get a JSON 404 rather than falling through to the
	// SPA (which would return HTML to an API client).
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "unknown API path %s", r.URL.Path)
	})
	mux.Handle("/", spaHandler())
	return withAccessLog(opts.Log, mux)
}

func getOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeError(w, http.StatusMethodNotAllowed, "method %s not allowed", r.Method)
			return
		}
		h(w, r)
	}
}

func (s *server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// apiError is the uniform error body: {"error": "..."}.
func writeError(w http.ResponseWriter, status int, format string, args ...any) {
	writeJSON(w, status, map[string]string{"error": fmt.Sprintf(format, args...)})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// ClassJSON is one equivalence class with its topograph drawing.
type ClassJSON struct {
	Form      string `json:"form"`
	Genus     string `json:"genus"`
	Ambiguous bool   `json:"ambiguous"`
	Principal bool   `json:"principal"`
	Topograph string `json:"topograph"`
}

// SpecialPrimeJSON is the fate of p = 2 or p | Δ.
type SpecialPrimeJSON struct {
	P           int64  `json:"p"`
	Represented bool   `json:"represented"`
	Witness     string `json:"witness,omitempty"`
}

// ClassifyResponse is the full JSON result for GET /api/v1/classify.
type ClassifyResponse struct {
	N            int64  `json:"n"`
	Form         string `json:"form"`
	Discriminant int64  `json:"discriminant"`

	Steps []string `json:"steps"`

	ClassNumber int      `json:"classNumber"`
	Genera      int      `json:"genera"`
	Mu          int      `json:"mu"`
	Characters  []string `json:"characters"`
	Classes     []ClassJSON `json:"classes"`

	SpecialPrimes []SpecialPrimeJSON `json:"specialPrimes"`

	Modulus  int64   `json:"modulus"`
	Residues []int64 `json:"residues"` // nil when count exceeded the cap
	Count    string  `json:"count"`    // exact count l, as a decimal string (can exceed int64)
	Exact    bool    `json:"exact"`
}

func (s *server) handleClassify(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	n, err := strconv.ParseInt(strings.TrimSpace(q.Get("n")), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid n %q: want a nonzero integer", q.Get("n"))
		return
	}

	maxClasses := s.opts.MaxClasses
	if raw := q.Get("maxClasses"); raw != "" {
		mc, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || mc < 0 {
			writeError(w, http.StatusBadRequest, "invalid maxClasses %q: want a non-negative integer", raw)
			return
		}
		if mc == 0 || mc > maxClassesHardCap {
			mc = maxClassesHardCap
		}
		maxClasses = mc
	}

	resp, err := classify(r.Context(), n, maxClasses, s.opts.ComputeBudget)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusGatewayTimeout,
			"classification of n = %d exceeded the %s compute budget (indefinite forms can have huge river periods); try the CLI: go run ./cmd/potf -- %d", n, s.opts.ComputeBudget, n)
	case err != nil:
		// Math-level rejections (n = 0, −n a perfect square, |n| too large)
		// are client errors: the input is well-formed but not classifiable.
		writeError(w, http.StatusUnprocessableEntity, "%v", err)
	default:
		writeJSON(w, http.StatusOK, resp)
	}
}

// classify runs qf.Run under a deadline. The computation is pure CPU with no
// cancellation points, so on timeout the goroutine is abandoned to finish in
// the background while the request returns immediately.
func classify(ctx context.Context, n, maxClasses int64, budget time.Duration) (*ClassifyResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()

	type outcome struct {
		resp *ClassifyResponse
		err  error
	}
	ch := make(chan outcome, 1)
	go func() {
		var steps []string
		logf := func(format string, args ...any) {
			steps = append(steps, fmt.Sprintf(format, args...))
		}
		result, err := qf.Run(n, qf.Options{MaxClasses: maxClasses, Log: logf})
		if err != nil {
			ch <- outcome{nil, err}
			return
		}
		ch <- outcome{buildResponse(result, steps), nil}
	}()

	select {
	case out := <-ch:
		return out.resp, out.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func buildResponse(r *qf.Result, steps []string) *ClassifyResponse {
	cl := r.Classification
	resp := &ClassifyResponse{
		N:            r.N,
		Form:         r.Form.String(),
		Discriminant: r.D,
		Steps:        steps,
		ClassNumber:  cl.H(),
		Genera:       cl.Chars.NumGenera(),
		Mu:           cl.Chars.Mu,
		Characters:   cl.Chars.Labels(),
		Modulus:      r.Modulus,
		Residues:     r.Classes,
		Count:        r.Count.String(),
		Exact:        r.Exact,
	}
	for _, c := range cl.Classes {
		var drawing string
		if c.Well != nil {
			drawing = c.Well.Render()
		} else {
			drawing = c.Cycle.Render()
		}
		resp.Classes = append(resp.Classes, ClassJSON{
			Form:      c.Rep.String(),
			Genus:     qf.SignatureString(c.Genus),
			Ambiguous: c.Ambiguous,
			Principal: c.Principal,
			Topograph: strings.TrimRight(drawing, "\n"),
		})
	}
	for _, sp := range r.SpecialPrimes {
		j := SpecialPrimeJSON{P: sp.P, Represented: sp.Represented}
		if sp.Represented {
			j.Witness = sp.Witness.String()
		}
		resp.SpecialPrimes = append(resp.SpecialPrimes, j)
	}
	return resp
}

// spaHandler serves the embedded Vite build. Unknown extensionless paths
// fall back to index.html (client-side routing); when the frontend has not
// been built, / serves a plain-text hint instead of a 404.
func spaHandler() http.Handler {
	dist, err := fs.Sub(ui.Dist, "dist")
	if err != nil {
		panic(err) // embed guarantees dist exists
	}
	fileServer := http.FileServerFS(dist)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(dist, path); err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}
		index, err := fs.ReadFile(dist, "index.html")
		if err != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			http.Error(w, "frontend not built: run `make ui` (or `npm run build` in web/) and rebuild the server;\nthe JSON API is live at /api/v1/classify?n=5", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(index)
	})
}

func withAccessLog(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Info("http", "method", r.Method, "path", r.URL.RequestURI(), "status", rec.status, "duration", time.Since(start).Round(time.Microsecond))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

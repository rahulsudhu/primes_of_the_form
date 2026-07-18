package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T, opts Options) *httptest.Server {
	t.Helper()
	if opts.Log == nil {
		opts.Log = slog.New(slog.DiscardHandler)
	}
	ts := httptest.NewServer(New(opts))
	t.Cleanup(ts.Close)
	return ts
}

func get(t *testing.T, ts *httptest.Server, path string) (int, []byte) {
	t.Helper()
	resp, err := http.Get(ts.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp.StatusCode, body
}

func TestHealthz(t *testing.T) {
	ts := newTestServer(t, Options{})
	status, body := get(t, ts, "/api/v1/healthz")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", status, body)
	}
}

// n = 5 is the paper's flagship exact example: p ≡ 1, 9 (mod 20).
func TestClassifyExact(t *testing.T) {
	ts := newTestServer(t, Options{})
	status, body := get(t, ts, "/api/v1/classify?n=5")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", status, body)
	}
	var r ClassifyResponse
	if err := json.Unmarshal(body, &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if r.Modulus != 20 || !r.Exact {
		t.Errorf("modulus = %d exact = %v, want 20 true", r.Modulus, r.Exact)
	}
	if want := []int64{1, 9}; len(r.Residues) != 2 || r.Residues[0] != want[0] || r.Residues[1] != want[1] {
		t.Errorf("residues = %v, want %v", r.Residues, want)
	}
	if r.ClassNumber != 2 || r.Genera != 2 {
		t.Errorf("classNumber = %d genera = %d, want 2 2", r.ClassNumber, r.Genera)
	}
	if len(r.Steps) != 7 { // 6 algorithm steps; step 4 emits one line each for p = 2 and p = 5
		t.Errorf("got %d narration steps, want 7: %q", len(r.Steps), r.Steps)
	}
	if len(r.Classes) != 2 || !r.Classes[0].Principal {
		t.Fatalf("classes = %+v, want 2 with principal first", r.Classes)
	}
	if !strings.Contains(r.Classes[0].Topograph, "well") {
		t.Errorf("definite class should render a well:\n%s", r.Classes[0].Topograph)
	}
	// p = 5 divides Δ and is represented: 5 = f(0, 1).
	found := false
	for _, sp := range r.SpecialPrimes {
		if sp.P == 5 {
			found = true
			if !sp.Represented || sp.Witness != "(0, 1)" {
				t.Errorf("special prime 5 = %+v, want represented with witness (0, 1)", sp)
			}
		}
	}
	if !found {
		t.Errorf("special primes %+v missing p = 5", r.SpecialPrimes)
	}
}

// n = 14 is the paper's necessary-only example (h(−56) = 4 > 2 genera).
func TestClassifyNecessaryOnly(t *testing.T) {
	ts := newTestServer(t, Options{})
	status, body := get(t, ts, "/api/v1/classify?n=14")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", status, body)
	}
	var r ClassifyResponse
	if err := json.Unmarshal(body, &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if r.Exact {
		t.Error("n = 14 should be necessary-only")
	}
	if r.ClassNumber != 4 || r.Genera != 2 {
		t.Errorf("classNumber = %d genera = %d, want 4 2", r.ClassNumber, r.Genera)
	}
}

// Negative n exercises the indefinite (river) path.
func TestClassifyIndefinite(t *testing.T) {
	ts := newTestServer(t, Options{})
	status, body := get(t, ts, "/api/v1/classify?n=-5")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", status, body)
	}
	var r ClassifyResponse
	if err := json.Unmarshal(body, &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if r.Discriminant != 20 {
		t.Errorf("discriminant = %d, want 20", r.Discriminant)
	}
	if len(r.Classes) == 0 || !strings.Contains(r.Classes[0].Topograph, "river") {
		t.Fatalf("indefinite class should render a river: %+v", r.Classes)
	}
}

func TestClassifyBadInput(t *testing.T) {
	ts := newTestServer(t, Options{})
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/api/v1/classify", http.StatusBadRequest},              // missing n
		{"/api/v1/classify?n=abc", http.StatusBadRequest},        // not an integer
		{"/api/v1/classify?n=5&maxClasses=x", http.StatusBadRequest},
		{"/api/v1/classify?n=0", http.StatusUnprocessableEntity}, // degenerate
		{"/api/v1/classify?n=-9", http.StatusUnprocessableEntity}, // Δ = 36 square: factors
		{"/api/v1/classify?n=9999999999999", http.StatusUnprocessableEntity}, // > 2^40
	} {
		status, body := get(t, ts, tc.path)
		if status != tc.want {
			t.Errorf("GET %s: status = %d, want %d; body: %s", tc.path, status, tc.want, body)
		}
		var e map[string]string
		if err := json.Unmarshal(body, &e); err != nil || e["error"] == "" {
			t.Errorf("GET %s: error body not {\"error\": ...}: %s", tc.path, body)
		}
	}
}

// maxClasses=1 forces the enumeration cap: residues omitted, count exact.
func TestClassifyMaxClassesCap(t *testing.T) {
	ts := newTestServer(t, Options{})
	status, body := get(t, ts, "/api/v1/classify?n=5&maxClasses=1")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", status, body)
	}
	var r ClassifyResponse
	if err := json.Unmarshal(body, &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if r.Residues != nil {
		t.Errorf("residues = %v, want nil above cap", r.Residues)
	}
	if r.Count != "2" {
		t.Errorf("count = %q, want exact \"2\" even when capped", r.Count)
	}
}

// A vanishingly small budget must produce 504, not a hung request.
func TestClassifyComputeBudget(t *testing.T) {
	ts := newTestServer(t, Options{ComputeBudget: time.Nanosecond})
	status, body := get(t, ts, "/api/v1/classify?n=5")
	if status != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want 504; body: %s", status, body)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	ts := newTestServer(t, Options{})
	resp, err := http.Post(ts.URL+"/api/v1/classify?n=5", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST status = %d, want 405", resp.StatusCode)
	}
}

// Without a built frontend the root path explains itself instead of 404ing
// with an empty body.
func TestRootWithoutFrontendBuild(t *testing.T) {
	ts := newTestServer(t, Options{})
	status, body := get(t, ts, "/")
	if status == http.StatusOK {
		// A built dist/ is embedded; the SPA fallback must serve HTML.
		if !strings.Contains(string(body), "<!doctype html") && !strings.Contains(string(body), "<!DOCTYPE html") {
			t.Errorf("expected index.html, got: %.100s", body)
		}
		return
	}
	if status != http.StatusNotFound || !strings.Contains(string(body), "frontend not built") {
		t.Errorf("status = %d body = %.100s, want a helpful 404", status, body)
	}
}

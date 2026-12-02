package api

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func analyze(t *testing.T, body string) (*httptest.ResponseRecorder, AnalyzeResponse) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/analyze", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	NewHandler(nil).ServeHTTP(recorder, request)
	var response AnalyzeResponse
	if recorder.Code == http.StatusOK {
		if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
			t.Fatalf("decode response: %v", err)
		}
	}
	return recorder, response
}

func TestAnalyzeContracts(t *testing.T) {
	tests := []struct {
		body   string
		status string
		kind   string
	}{
		{`{"n":5}`, "exact", "well"},
		{`{"n":14}`, "necessary_only", "well"},
		{`{"n":-5}`, "exact", "river"},
		{`{"n":-4}`, "not_applicable", "lake"},
	}
	for _, tt := range tests {
		recorder, response := analyze(t, tt.body)
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: status %d: %s", tt.body, recorder.Code, recorder.Body.String())
		}
		if string(response.Congruence.Status) != tt.status || response.TopologyKind != tt.kind {
			t.Errorf("%s: got status=%s kind=%s", tt.body, response.Congruence.Status, response.TopologyKind)
		}
		if tt.kind == "lake" {
			if response.Lake == nil || response.LakeGraph == nil || len(response.LakeGraph.Features.LakeNodes) == 0 {
				t.Errorf("%s: incomplete lake response", tt.body)
			}
		} else if len(response.Classes) == 0 || response.Classes[0].Graph == nil {
			t.Errorf("%s: classes or graph missing", tt.body)
		}
	}
}

func TestAnalyzeCapAndValidation(t *testing.T) {
	recorder, response := analyze(t, `{"n":14,"maxClasses":1,"graphDepth":2}`)
	if recorder.Code != http.StatusOK || response.Congruence.Enumerated || response.Congruence.Count == "" {
		t.Fatalf("cap response: %d %#v", recorder.Code, response.Congruence)
	}
	for _, body := range []string{`{}`, `{"n":5,"graphDepth":99}`, `{"n":"five"}`, `{"n":5,"unknown":true}`} {
		recorder, _ := analyze(t, body)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("%s: got status %d", body, recorder.Code)
		}
	}
}

func TestHealthAndStaticServing(t *testing.T) {
	assets := fstest.MapFS{
		"index.html":    {Data: []byte("<h1>Explorer</h1>")},
		"assets/app.js": {Data: []byte("console.log('ok')")},
	}
	var _ fs.FS = assets
	handler := NewHandler(assets)
	for _, path := range []string{"/", "/some/client/route"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		body, _ := io.ReadAll(recorder.Result().Body)
		if recorder.Code != http.StatusOK || !strings.Contains(string(body), "Explorer") {
			t.Errorf("%s: status=%d body=%s", path, recorder.Code, body)
		}
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if recorder.Code != http.StatusOK || recorder.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("health or security headers missing")
	}
}

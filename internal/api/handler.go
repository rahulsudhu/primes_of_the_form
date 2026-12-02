package api

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"potf/qf"
)

const (
	defaultMaxClasses = int64(512)
	maxAPIClasses     = int64(20_000)
)

type analyzeRequest struct {
	N          *int64 `json:"n"`
	MaxClasses *int64 `json:"maxClasses,omitempty"`
	GraphDepth *int   `json:"graphDepth,omitempty"`
}

type errorResponse struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// NewHandler creates the API and optional single-page application handler.
// If assets is nil, non-API routes return 404.
func NewHandler(assets fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/health", healthHandler)
	mux.HandleFunc("/api/v1/analyze", analyzeHandler)
	if assets != nil {
		mux.Handle("/", spaHandler(assets))
	}
	return securityHeaders(mux)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use GET for this endpoint.", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "apiVersion": APIVersion})
}

func analyzeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST for this endpoint.", nil)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request analyzeRequest
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON.", map[string]any{"cause": err.Error()})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body must contain one JSON object.", nil)
		return
	}
	if request.N == nil {
		writeError(w, http.StatusBadRequest, "invalid_input", "Field n is required.", map[string]any{"field": "n"})
		return
	}
	maxClasses := defaultMaxClasses
	if request.MaxClasses != nil {
		maxClasses = *request.MaxClasses
	}
	if maxClasses < 1 || maxClasses > maxAPIClasses {
		writeError(w, http.StatusBadRequest, "invalid_input", "maxClasses is outside the allowed range.", map[string]any{"field": "maxClasses", "minimum": 1, "maximum": maxAPIClasses})
		return
	}
	graphDepth := qf.DefaultGraphDepth
	if request.GraphDepth != nil {
		graphDepth = *request.GraphDepth
	}
	if graphDepth < 1 || graphDepth > qf.MaxGraphDepth {
		writeError(w, http.StatusBadRequest, "invalid_input", "graphDepth is outside the allowed range.", map[string]any{"field": "graphDepth", "minimum": 1, "maximum": qf.MaxGraphDepth})
		return
	}
	response, err := buildAnalyzeResponse(*request.N, maxClasses, graphDepth)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "analysis_failed", err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func spaHandler(assets fs.FS) http.Handler {
	files := http.FileServerFS(assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Static resources support GET and HEAD.", nil)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "." || name == "" {
			name = "index.html"
		}
		if _, err := fs.Stat(assets, name); err != nil {
			name = "index.html"
		}
		if name == "index.html" {
			content, err := fs.ReadFile(assets, name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			_, _ = w.Write(content)
			return
		}
		cloned := r.Clone(r.Context())
		cloned.URL.Path = "/" + name
		files.ServeHTTP(w, cloned)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'")
		next.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, status int, code, message string, details map[string]any) {
	writeJSON(w, status, errorResponse{Error: apiError{Code: code, Message: message, Details: details}})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

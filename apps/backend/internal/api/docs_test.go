package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestDocsRoutes(t *testing.T) {
	r := chi.NewRouter()
	mountDocs(r)

	tests := []struct {
		path        string
		contentType string
		body        string
	}{
		{path: "/openapi.yaml", contentType: "application/yaml", body: "openapi: 3.1.0"},
		{path: "/docs/", contentType: "text/html", body: "BackupForge Orchestrator API"},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, tt.path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("%s: expected status 200, got %d", tt.path, rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); !strings.Contains(got, tt.contentType) {
			t.Fatalf("%s: expected content type containing %q, got %q", tt.path, tt.contentType, got)
		}
		if !strings.Contains(rec.Body.String(), tt.body) {
			t.Fatalf("%s: expected body to contain %q", tt.path, tt.body)
		}
	}
}

func TestNewRouterMountsDocsWithoutPanic(t *testing.T) {
	r := NewRouter(&Server{})
	req := httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

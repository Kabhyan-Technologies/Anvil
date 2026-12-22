package http_test

import (
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driving/http"
)

func TestMiddlewareSuite(t *testing.T) {
	r := http.NewRouter("", http.SecurityHeaders(), http.RequestID(), http.CORS("https://app.example.com"))
	r.RegisterHealth("anvil")

	// Normal GET
	req := httptest.NewRequest(stdhttp.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	r.Handler().ServeHTTP(rec, req)

	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing X-Content-Type-Options header")
	}
	if rec.Header().Get("X-Request-Id") == "" {
		t.Fatalf("missing generated X-Request-Id header")
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://app.example.com" {
		t.Fatalf("missing CORS header")
	}

	// Preflight OPTIONS
	optReq := httptest.NewRequest(stdhttp.MethodOptions, "/health", nil)
	optRec := httptest.NewRecorder()
	r.Handler().ServeHTTP(optRec, optReq)
	if optRec.Code != stdhttp.StatusNoContent {
		t.Fatalf("expected 204 for OPTIONS, got %d", optRec.Code)
	}
}

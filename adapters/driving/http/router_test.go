package http_test

import (
	"encoding/json"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driving/http"
	anvilerrors "github.com/Kabhyan-Technologies/Anvil/core/errors"
)

func TestRouterBasePathAndHealth(t *testing.T) {
	r := http.NewRouter("/myapp")
	r.RegisterHealth("anvil-demo")

	req := httptest.NewRequest(stdhttp.MethodGet, "/myapp/health", nil)
	rec := httptest.NewRecorder()
	r.Handler().ServeHTTP(rec, req)

	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if body["status"] != "ok" || body["service"] != "anvil-demo" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestWriteErrorMapsStatusCodes(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"validation", anvilerrors.Validation("bad input"), stdhttp.StatusUnprocessableEntity},
		{"not_found", anvilerrors.NotFound("missing"), stdhttp.StatusNotFound},
		{"unauthorized", anvilerrors.Unauthorized("no auth"), stdhttp.StatusUnauthorized},
		{"forbidden", anvilerrors.Forbidden("denied"), stdhttp.StatusForbidden},
		{"conflict", anvilerrors.Conflict("exists"), stdhttp.StatusConflict},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			http.WriteError(rec, tc.err)
			if rec.Code != tc.want {
				t.Fatalf("expected %d, got %d", tc.want, rec.Code)
			}
		})
	}
}

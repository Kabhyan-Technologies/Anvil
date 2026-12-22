package http_test

import (
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driving/http"
)

func TestViewRenderer(t *testing.T) {
	memFS := fstest.MapFS{
		"home.html": &fstest.MapFile{
			Data: []byte(`<h1>Hello, {{.Name}}</h1>`),
		},
	}
	views, err := http.NewViewRenderer(memFS, "*.html")
	if err != nil {
		t.Fatalf("NewViewRenderer failed: %v", err)
	}

	rec := httptest.NewRecorder()
	if err := views.Render(rec, stdhttp.StatusOK, "home.html", map[string]string{"Name": "Anvil"}); err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if rec.Code != stdhttp.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("expected text/html content type, got %q", ct)
	}
	if rec.Body.String() != "<h1>Hello, Anvil</h1>" {
		t.Fatalf("unexpected body: %q", rec.Body.String())
	}
}

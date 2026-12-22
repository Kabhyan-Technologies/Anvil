// Package http provides Project Anvil's primary HTTP driving adapter.
//
// The same Router/Handler runs across three hosting modes with zero
// changes to application or domain code:
//   - Standalone HTTP server (VPS, Docker, Kubernetes)
//   - CGI executable (Shared Hosting / Apache .htaccess)
//   - FastCGI process (Shared Hosting / persistent worker)
package http

import (
	"encoding/json"
	"net/http"
	"strings"

	anvilerrors "github.com/Kabhyan-Technologies/Anvil/core/errors"
)

// Middleware wraps an http.Handler with cross-cutting HTTP behavior.
type Middleware func(next http.Handler) http.Handler

// Router is a thin wrapper over Go's standard net/http.ServeMux with
// base-path stripping (for shared-hosting subdirectories) and middleware.
type Router struct {
	mux         *http.ServeMux
	basePath    string
	middlewares []Middleware
}

// NewRouter creates a new Router. basePath may be empty or e.g. "/myapp".
func NewRouter(basePath string, middlewares ...Middleware) *Router {
	if basePath != "" {
		if !strings.HasPrefix(basePath, "/") {
			basePath = "/" + basePath
		}
		basePath = strings.TrimRight(basePath, "/")
	}
	return &Router{
		mux:         http.NewServeMux(),
		basePath:    basePath,
		middlewares: append([]Middleware(nil), middlewares...),
	}
}

// Use appends global HTTP middleware executed on every request.
func (r *Router) Use(middlewares ...Middleware) {
	r.middlewares = append(r.middlewares, middlewares...)
}

// Handle registers a handler for a Go 1.22+ route pattern (e.g. "GET /items/{id}").
func (r *Router) Handle(pattern string, handler http.Handler) {
	r.mux.Handle(pattern, handler)
}

// HandleFunc registers a handler function for a route pattern.
func (r *Router) HandleFunc(pattern string, fn http.HandlerFunc) {
	r.mux.HandleFunc(pattern, fn)
}

// RegisterHealth registers a lightweight JSON health probe endpoint at GET /health.
func (r *Router) RegisterHealth(serviceName string) {
	r.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{
			"status":  "ok",
			"service": serviceName,
		})
	})
}

// Handler returns the composed http.Handler ready for HTTP, CGI, or FastCGI.
func (r *Router) Handler() http.Handler {
	var h http.Handler = r.mux
	for i := len(r.middlewares) - 1; i >= 0; i-- {
		h = r.middlewares[i](h)
	}
	if r.basePath != "" {
		h = http.StripPrefix(r.basePath, h)
	}
	return h
}

// WriteJSON writes a JSON response with the given status code.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// DecodeJSON strictly decodes a JSON request body into dst.
func DecodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return anvilerrors.Validation("invalid JSON request body")
	}
	return nil
}

// WriteError maps a typed core/errors.Error to the matching HTTP status code
// and writes a structured JSON error payload.
func WriteError(w http.ResponseWriter, err error) {
	if ae, ok := anvilerrors.AsError(err); ok {
		WriteJSON(w, statusFromKind(ae.Kind), map[string]any{
			"error": map[string]any{
				"kind":    ae.Kind,
				"message": ae.Message,
				"fields":  ae.Fields,
			},
		})
		return
	}

	WriteJSON(w, http.StatusInternalServerError, map[string]any{
		"error": map[string]any{
			"kind":    anvilerrors.KindInternal,
			"message": "internal server error",
		},
	})
}

func statusFromKind(kind anvilerrors.Kind) int {
	switch kind {
	case anvilerrors.KindValidation:
		return http.StatusUnprocessableEntity
	case anvilerrors.KindNotFound:
		return http.StatusNotFound
	case anvilerrors.KindUnauthorized:
		return http.StatusUnauthorized
	case anvilerrors.KindForbidden:
		return http.StatusForbidden
	case anvilerrors.KindConflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

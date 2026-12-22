package http

import (
	"fmt"
	"html/template"
	"io/fs"
	stdhttp "net/http"
)

// ViewRenderer renders server-side HTML templates using Go's html/template.
// Supports embed.FS so templates compile directly into a single portable
// binary for Shared Hosting or VPS deployments.
type ViewRenderer struct {
	templates *template.Template
}

// NewViewRenderer parses all matching templates from fsys (e.g. "views/*.html").
func NewViewRenderer(fsys fs.FS, patterns ...string) (*ViewRenderer, error) {
	tmpl, err := template.ParseFS(fsys, patterns...)
	if err != nil {
		return nil, fmt.Errorf("views: parse templates: %w", err)
	}
	return &ViewRenderer{templates: tmpl}, nil
}

// Render executes the named template and writes an HTML response.
func (v *ViewRenderer) Render(w stdhttp.ResponseWriter, status int, name string, data any) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	return v.templates.ExecuteTemplate(w, name, data)
}

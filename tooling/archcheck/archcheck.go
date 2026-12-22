// Package archcheck parses Go source files using the standard library AST
// and enforces Hexagonal Architecture dependency boundaries.
package archcheck

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
)

// Violation describes a single architectural boundary violation.
type Violation struct {
	File       string
	Line       int
	Layer      string
	ImportPath string
	Rule       string
	Suggestion string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s:%d [%s] forbidden import %q — %s (Fix: %s)",
		v.File, v.Line, v.Layer, v.ImportPath, v.Rule, v.Suggestion)
}

// CheckDir recursively scans root for Go files and returns all boundary violations.
func CheckDir(root string) ([]Violation, error) {
	var violations []Violation
	fset := token.NewFileSet()

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "vendor" || name == "dist" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		layer := detectLayer(path)
		if layer == "" {
			return nil
		}

		file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return fmt.Errorf("parse %s: %w", path, parseErr)
		}

		for _, imp := range file.Imports {
			importPath, unquoteErr := strconv.Unquote(imp.Path.Value)
			if unquoteErr != nil {
				continue
			}
			if v, bad := checkImport(layer, importPath); bad {
				pos := fset.Position(imp.Pos())
				v.File = path
				v.Line = pos.Line
				violations = append(violations, v)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return violations, nil
}

func detectLayer(path string) string {
	norm := "/" + strings.ToLower(filepath.ToSlash(path))
	switch {
	case strings.Contains(norm, "/domain/"):
		return "domain"
	case strings.Contains(norm, "/application/"):
		return "application"
	default:
		return ""
	}
}

func checkImport(layer, importPath string) (Violation, bool) {
	if layer == "domain" {
		if strings.Contains(importPath, "/application") {
			return Violation{
				Layer:      layer,
				ImportPath: importPath,
				Rule:       "Domain must not depend on Application",
				Suggestion: "Move shared types or Port interfaces into Domain",
			}, true
		}
		if strings.Contains(importPath, "/infrastructure") || strings.Contains(importPath, "/adapters/") {
			return Violation{
				Layer:      layer,
				ImportPath: importPath,
				Rule:       "Domain must not depend on Infrastructure or concrete Adapters",
				Suggestion: "Define a Port interface in Domain and implement it in Infrastructure",
			}, true
		}
		if isInfraStdlib(importPath) {
			return Violation{
				Layer:      layer,
				ImportPath: importPath,
				Rule:       "Domain must stay transport- and storage-agnostic",
				Suggestion: "Keep HTTP, SQL, CGI, and OS I/O inside Infrastructure adapters",
			}, true
		}
	}

	if layer == "application" {
		if strings.Contains(importPath, "/infrastructure") || strings.Contains(importPath, "/adapters/") {
			return Violation{
				Layer:      layer,
				ImportPath: importPath,
				Rule:       "Application must not import Infrastructure or concrete Adapters",
				Suggestion: "Inject a Port interface from Domain or ports/ instead",
			}, true
		}
	}

	return Violation{}, false
}

func isInfraStdlib(importPath string) bool {
	switch importPath {
	case "net/http", "net/http/cgi", "net/http/fcgi", "database/sql":
		return true
	}
	return strings.HasPrefix(importPath, "net/http/") || strings.HasPrefix(importPath, "database/sql/")
}

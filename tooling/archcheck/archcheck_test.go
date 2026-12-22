package archcheck_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kabhyan-Technologies/Anvil/tooling/archcheck"
)

func TestCheckDirDetectsViolations(t *testing.T) {
	dir := t.TempDir()
	domainDir := filepath.Join(dir, "internal", "domain")
	if err := os.MkdirAll(domainDir, 0o755); err != nil {
		t.Fatal(err)
	}
	badFile := filepath.Join(domainDir, "bad.go")
	src := `package domain
import "net/http"
var _ = http.StatusOK
`
	if err := os.WriteFile(badFile, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	violations, err := archcheck.CheckDir(dir)
	if err != nil {
		t.Fatalf("CheckDir failed: %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %+v", len(violations), violations)
	}
}

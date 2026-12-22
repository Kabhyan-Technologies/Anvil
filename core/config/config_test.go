package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kabhyan-Technologies/Anvil/core/config"
)

func TestLoadFromDotEnvAndValidate(t *testing.T) {
	dir := t.TempDir()
	envFile := filepath.Join(dir, ".env")
	content := `
# Sample config
APP_NAME=anvil-test
APP_ENV=production
APP_RUNTIME=cgi
APP_BASE_PATH=myapp/
LOG_FORMAT=json
`
	if err := os.WriteFile(envFile, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	keys := []string{"APP_NAME", "APP_ENV", "APP_RUNTIME", "APP_BASE_PATH", "LOG_FORMAT", "APP_DEBUG"}
	for _, k := range keys {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}

	cfg, err := config.Load(envFile)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.AppName != "anvil-test" {
		t.Fatalf("expected APP_NAME=anvil-test, got %q", cfg.AppName)
	}
	if cfg.Runtime != config.RuntimeCGI {
		t.Fatalf("expected runtime cgi, got %q", cfg.Runtime)
	}
	if cfg.BasePath != "/myapp" {
		t.Fatalf("expected normalized base path /myapp, got %q", cfg.BasePath)
	}
	if cfg.Debug {
		t.Fatalf("expected Debug=false in production")
	}
}

func TestValidateRejectsInvalidRuntime(t *testing.T) {
	cfg := config.Defaults()
	cfg.Runtime = "unknown"
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected error for invalid runtime")
	}
}

// Package config provides typed, validated application configuration
// loaded from an optional .env file and environment variables.
//
// Configuration is intentionally kept out of global Domain state: load it
// once at startup in your bootstrap layer and inject only the values each
// adapter or service needs.
package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Runtime identifies the driving adapter mode used to serve requests.
type Runtime string

const (
	RuntimeHTTP Runtime = "http" // Standalone server (VPS, Docker, K8s)
	RuntimeCGI  Runtime = "cgi"  // Shared hosting CGI mode
	RuntimeFCGI Runtime = "fcgi" // Shared hosting FastCGI mode
	RuntimeCLI  Runtime = "cli"  // CLI / cron execution mode
)

// Config holds the core framework settings.
type Config struct {
	AppName         string
	Env             string
	Debug           bool
	Runtime         Runtime
	Host            string
	Port            int
	BasePath        string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	LogLevel        string
	LogFormat       string // "text" or "json"
}

// Defaults returns sensible development defaults.
func Defaults() Config {
	return Config{
		AppName:         "anvil-app",
		Env:             "development",
		Debug:           true,
		Runtime:         RuntimeHTTP,
		Host:            "0.0.0.0",
		Port:            8080,
		BasePath:        "",
		ReadTimeout:     15 * time.Second,
		WriteTimeout:    15 * time.Second,
		ShutdownTimeout: 10 * time.Second,
		LogLevel:        "info",
		LogFormat:       "text",
	}
}

// Load reads an optional .env file (if present), applies environment variable
// overrides on top of Defaults(), and validates the resulting configuration.
func Load(envFiles ...string) (Config, error) {
	for _, path := range envFiles {
		if err := loadDotEnv(path); err != nil {
			return Config{}, fmt.Errorf("config: load %s: %w", path, err)
		}
	}

	cfg := Defaults()
	cfg.AppName = getString("APP_NAME", cfg.AppName)
	cfg.Env = getString("APP_ENV", cfg.Env)
	cfg.Debug = getBool("APP_DEBUG", cfg.Env != "production")
	cfg.Runtime = Runtime(strings.ToLower(getString("APP_RUNTIME", string(cfg.Runtime))))
	cfg.Host = getString("APP_HOST", cfg.Host)
	cfg.Port = getInt("APP_PORT", cfg.Port)
	cfg.BasePath = normalizeBasePath(getString("APP_BASE_PATH", cfg.BasePath))
	cfg.ReadTimeout = getDuration("APP_READ_TIMEOUT", cfg.ReadTimeout)
	cfg.WriteTimeout = getDuration("APP_WRITE_TIMEOUT", cfg.WriteTimeout)
	cfg.ShutdownTimeout = getDuration("APP_SHUTDOWN_TIMEOUT", cfg.ShutdownTimeout)
	cfg.LogLevel = strings.ToLower(getString("LOG_LEVEL", cfg.LogLevel))
	cfg.LogFormat = strings.ToLower(getString("LOG_FORMAT", cfg.LogFormat))

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Address returns host:port for standalone HTTP listening.
func (c Config) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// Validate checks core config invariants and fails fast with clear messages.
func (c Config) Validate() error {
	if strings.TrimSpace(c.AppName) == "" {
		return fmt.Errorf("config: APP_NAME cannot be empty")
	}
	switch c.Runtime {
	case RuntimeHTTP, RuntimeCGI, RuntimeFCGI, RuntimeCLI:
	default:
		return fmt.Errorf("config: invalid APP_RUNTIME %q (expected http, cgi, fcgi, or cli)", c.Runtime)
	}
	if c.Runtime == RuntimeHTTP && (c.Port < 1 || c.Port > 65535) {
		return fmt.Errorf("config: invalid APP_PORT %d (must be 1..65535)", c.Port)
	}
	switch c.LogFormat {
	case "text", "json":
	default:
		return fmt.Errorf("config: invalid LOG_FORMAT %q (expected text or json)", c.LogFormat)
	}
	return nil
}

func normalizeBasePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || p == "/" {
		return ""
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return strings.TrimRight(p, "/")
}

// loadDotEnv parses KEY=VALUE lines without overwriting already-set env vars.
// Missing files are ignored so production deployments can use real env vars.
func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("line %d: expected KEY=VALUE", lineNo)
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)

		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, val); err != nil {
				return fmt.Errorf("line %d: set %s: %w", lineNo, key, err)
			}
		}
	}
	return scanner.Err()
}

func getString(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.ParseBool(strings.TrimSpace(v)); err == nil {
			return parsed
		}
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return parsed
		}
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok {
		if parsed, err := time.ParseDuration(strings.TrimSpace(v)); err == nil {
			return parsed
		}
	}
	return fallback
}

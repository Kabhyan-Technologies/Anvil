// Command anvil is the developer CLI for Project Anvil.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/Kabhyan-Technologies/Anvil/tooling/archcheck"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	var err error
	switch cmd {
	case "new":
		err = cmdNew(args)
	case "arch:check":
		err = cmdArchCheck(args)
	case "make:module":
		err = cmdMakeModule(args)
	case "make:resource":
		err = cmdMakeResource(args)
	case "build":
		err = cmdBuild(args)
	case "serve":
		err = cmdServe(args)
	case "test":
		err = runPassthrough("go", "test", "./...")
	case "help", "-h", "--help":
		printHelp()
	default:
		err = fmt.Errorf("unknown command %q (run 'anvil help' for usage)", cmd)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "anvil error: %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println(`Project Anvil CLI — Hexagonal Architecture Web Framework

Usage:
  anvil <command> [arguments]

Commands:
  new <app-name> [--template=minimal|modular]
                                          Scaffold a new Project Anvil application
  arch:check [dir]                        Verify Hexagonal layer boundary rules
  make:module <Name>                      Scaffold a Tier 3 bounded-context module
  make:resource <Name>                    Scaffold a Tier 1 Entity + Port + Use Case
  build --target=shared|vps|docker        Cross-compile static binary + deploy bundle
        [--arch=amd64|arm64] [--pkg=.]
  serve [pkg]                             Run the app locally (default: ./examples/minimal)
  test                                    Run Go tests across the workspace
  help                                    Show this help message`)
}

func cmdNew(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: anvil new <app-name> [--template=minimal|modular]")
	}
	name := strings.TrimSpace(args[0])
	template := "minimal"
	for _, a := range args[1:] {
		if strings.HasPrefix(a, "--template=") {
			template = strings.TrimPrefix(a, "--template=")
		}
	}
	if template != "minimal" && template != "modular" {
		return fmt.Errorf("unsupported --template=%q (expected minimal or modular)", template)
	}
	if _, err := os.Stat(name); err == nil {
		return fmt.Errorf("directory %q already exists", name)
	}

	var dirs []string
	if template == "modular" {
		dirs = []string{
			filepath.Join(name, "bootstrap"),
			filepath.Join(name, "config"),
			filepath.Join(name, "modules", "shared", "domain"),
			filepath.Join(name, "modules", "example", "domain", "entity"),
			filepath.Join(name, "modules", "example", "domain", "port"),
			filepath.Join(name, "modules", "example", "application", "command"),
			filepath.Join(name, "modules", "example", "application", "query"),
			filepath.Join(name, "modules", "example", "infrastructure", "driving"),
			filepath.Join(name, "modules", "example", "infrastructure", "driven"),
			filepath.Join(name, "tests"),
		}
	} else {
		dirs = []string{
			filepath.Join(name, "internal", "domain"),
			filepath.Join(name, "internal", "application"),
			filepath.Join(name, "internal", "infrastructure"),
			filepath.Join(name, "public"),
		}
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}

	goMod := fmt.Sprintf(`module %s

go 1.23

require github.com/Kabhyan-Technologies/Anvil v0.1.0
`, name)
	if err := os.WriteFile(filepath.Join(name, "go.mod"), []byte(goMod), 0o644); err != nil {
		return err
	}
	envFile := fmt.Sprintf("APP_NAME=%s\nAPP_ENV=development\nAPP_RUNTIME=http\nAPP_PORT=8080\nAPP_BASE_PATH=\nLOG_FORMAT=text\nLOG_LEVEL=info\n", name)
	if err := os.WriteFile(filepath.Join(name, ".env.example"), []byte(envFile), 0o644); err != nil {
		return err
	}
	mainSrc := `package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driven/memory"
	"github.com/Kabhyan-Technologies/Anvil/adapters/driving/http"
	"github.com/Kabhyan-Technologies/Anvil/core/app"
	"github.com/Kabhyan-Technologies/Anvil/core/config"
)

func main() {
	cfg, err := config.Load(".env")
	if err != nil {
		fmt.Fprintf(os.Stderr, "startup error: %v\n", err)
		os.Exit(1)
	}

	logger := memory.NewSlogLogger(cfg.LogFormat, cfg.LogLevel)
	a := app.New(cfg, logger)

	router := http.NewRouter(cfg.BasePath)
	router.RegisterHealth(cfg.AppName)

	// Same Router runs in standalone HTTP (VPS/Docker), CGI, or FastCGI (Shared Hosting).
	a.UseRunner(http.NewServer(cfg, logger, router))

	if err := a.Run(context.Background()); err != nil {
		logger.Error("application stopped with error", "error", err)
		os.Exit(1)
	}
}
`
	if err := os.WriteFile(filepath.Join(name, "main.go"), []byte(mainSrc), 0o644); err != nil {
		return err
	}

	fmt.Printf("Created new Project Anvil (%s) app at ./%s\n", template, name)
	fmt.Printf("Next steps:\n  cd %s\n  go run .\n", name)
	return nil
}

func cmdArchCheck(args []string) error {
	target := "."
	if len(args) > 0 {
		target = args[0]
	}

	violations, err := archcheck.CheckDir(target)
	if err != nil {
		return err
	}
	if len(violations) == 0 {
		fmt.Printf("OK: no architecture boundary violations found in %s\n", target)
		return nil
	}

	fmt.Printf("Found %d architecture boundary violation(s):\n\n", len(violations))
	for _, v := range violations {
		fmt.Printf("  - %s\n", v.String())
	}
	return fmt.Errorf("architecture check failed (%d violation(s))", len(violations))
}

func cmdMakeModule(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: anvil make:module <Name>")
	}
	name := strings.ToLower(strings.TrimSpace(args[0]))
	base := filepath.Join("modules", name)
	dirs := []string{
		filepath.Join(base, "domain", "entity"),
		filepath.Join(base, "domain", "port"),
		filepath.Join(base, "application", "command"),
		filepath.Join(base, "application", "query"),
		filepath.Join(base, "infrastructure", "driving"),
		filepath.Join(base, "infrastructure", "driven"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	fmt.Printf("Created module skeleton at %s\n", base)
	return nil
}

func cmdMakeResource(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: anvil make:resource <Name>")
	}
	typeName := toPascal(args[0])
	fileName := strings.ToLower(args[0])

	domainDir := filepath.Join("internal", "domain")
	appDir := filepath.Join("internal", "application")
	if err := os.MkdirAll(domainDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return err
	}

	domainFile := filepath.Join(domainDir, fileName+".go")
	domainSrc := fmt.Sprintf(`package domain

import "context"

// %s is a domain entity.
type %s struct {
	ID string
}

// %sRepository is the driven port for %s persistence.
type %sRepository interface {
	Save(ctx context.Context, entity %s) error
	FindByID(ctx context.Context, id string) (%s, error)
}
`, typeName, typeName, typeName, typeName, typeName, typeName, typeName)

	if err := writeIfMissing(domainFile, domainSrc); err != nil {
		return err
	}

	appFile := filepath.Join(appDir, fileName+"_usecases.go")
	appSrc := fmt.Sprintf(`package application

// TODO: Add Create%sCommand, Get%sQuery, and handlers injected with domain.%sRepository.
`, typeName, typeName, typeName)

	if err := writeIfMissing(appFile, appSrc); err != nil {
		return err
	}

	fmt.Printf("Created resource %s:\n  - %s\n  - %s\n", typeName, domainFile, appFile)
	return nil
}

func cmdBuild(args []string) error {
	target := "vps"
	arch := "amd64"
	pkg := "./examples/minimal"

	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--target="):
			target = strings.TrimPrefix(a, "--target=")
		case strings.HasPrefix(a, "--arch="):
			arch = strings.TrimPrefix(a, "--arch=")
		case strings.HasPrefix(a, "--pkg="):
			pkg = strings.TrimPrefix(a, "--pkg=")
		}
	}

	outDir := filepath.Join("dist", target)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	binName := "app"
	if target == "shared" {
		binName = "app.cgi"
	}
	binPath := filepath.Join(outDir, binName)

	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", binPath, pkg)
	cmd.Env = append(os.Environ(),
		"CGO_ENABLED=0",
		"GOOS=linux",
		"GOARCH="+arch,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go build failed: %w", err)
	}

	switch target {
	case "shared":
		if err := os.WriteFile(filepath.Join(outDir, ".htaccess"), []byte(htaccessTemplate), 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(outDir, ".env.example"), []byte(sharedEnvTemplate), 0o644); err != nil {
			return err
		}
		fmt.Printf("Built shared-hosting bundle at %s\n", outDir)
		fmt.Println("Next steps: upload contents, run 'chmod +x app.cgi', and rename .env.example to .env.")
	case "vps":
		if err := os.WriteFile(filepath.Join(outDir, "app.service"), []byte(systemdTemplate), 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(outDir, "Caddyfile"), []byte(caddyTemplate), 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(outDir, ".env.example"), []byte(vpsEnvTemplate), 0o644); err != nil {
			return err
		}
		fmt.Printf("Built VPS bundle at %s\n", outDir)
	case "docker":
		if err := os.WriteFile(filepath.Join(outDir, "Dockerfile"), []byte(dockerfileTemplate), 0o644); err != nil {
			return err
		}
		fmt.Printf("Built Docker bundle at %s\n", outDir)
	default:
		return fmt.Errorf("unsupported --target=%q (expected shared, vps, or docker)", target)
	}
	return nil
}

func cmdServe(args []string) error {
	pkg := "./examples/minimal"
	if len(args) > 0 {
		pkg = args[0]
	}
	return runPassthrough("go", "run", pkg)
}

func runPassthrough(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func writeIfMissing(path, content string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("file already exists: %s", path)
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func toPascal(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-' || unicode.IsSpace(r)
	})
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		r := []rune(p)
		r[0] = unicode.ToUpper(r[0])
		b.WriteString(string(r))
	}
	return b.String()
}

const htaccessTemplate = `Options +ExecCGI
AddHandler cgi-script .cgi

RewriteEngine On
RewriteCond %{REQUEST_FILENAME} !-f
RewriteCond %{REQUEST_FILENAME} !-d
RewriteRule ^(.*)$ app.cgi/$1 [QSA,L]
`

const sharedEnvTemplate = `APP_ENV=production
APP_RUNTIME=cgi
APP_BASE_PATH=
LOG_FORMAT=json
LOG_LEVEL=info
`

const vpsEnvTemplate = `APP_ENV=production
APP_RUNTIME=http
APP_HOST=127.0.0.1
APP_PORT=8080
LOG_FORMAT=json
LOG_LEVEL=info
`

const systemdTemplate = `[Unit]
Description=Project Anvil Application
After=network.target

[Service]
Type=simple
WorkingDirectory=/var/www/app
ExecStart=/var/www/app/app
EnvironmentFile=/var/www/app/.env
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
`

const caddyTemplate = `example.com {
	reverse_proxy 127.0.0.1:8080
}
`

const dockerfileTemplate = `FROM scratch
COPY app /app
EXPOSE 8080
ENV APP_ENV=production APP_RUNTIME=http APP_PORT=8080 LOG_FORMAT=json
ENTRYPOINT ["/app"]
`

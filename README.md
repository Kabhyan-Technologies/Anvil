# Project Anvil

[![CI](https://github.com/Kabhyan-Technologies/Anvil/actions/workflows/ci.yml/badge.svg)](https://github.com/Kabhyan-Technologies/Anvil/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](./LICENSE)

A fast, zero-dependency **Hexagonal Architecture (Ports & Adapters)** web framework written in Go — combining **strict architectural boundaries**, **Laravel-like developer experience**, **simple-to-enterprise scalability**, and **deploy-anywhere portability** from **Shared Hosting** to **VPS, Docker, and Kubernetes**.

> **Status:** Early Active Development (Temporary working name: **Project Anvil**). See [PDR.md](./PDR.md) for the full design and roadmap.

---

## Why Project Anvil?

- **Strict Boundaries, Zero Magic:** Business logic (`domain/` & `application/`) never imports HTTP, SQL, or framework adapters. Verified automatically by `anvil arch:check`.
- **Simple → Complex Without Rewrites:** Start with a flat **Tier 1** vertical slice (`examples/minimal`) and scale up to a **Tier 3** bounded-context modular monolith (`examples/modular`) on the exact same kernel.
- **Deploy Anywhere (Same Code):** One compiled Go binary (`CGO_ENABLED=0`) runs as:
  - **Shared Hosting (CGI / FastCGI)** via `APP_RUNTIME=cgi|fcgi` + generated `.htaccess`
  - **VPS / Dedicated Server** via `APP_RUNTIME=http` + `systemd` / `Caddyfile`
  - **Docker / Kubernetes** via a minimal `FROM scratch` container
- **Zero External Dependencies in Core:** Built entirely on the Go standard library (`net/http`, `net/http/cgi`, `net/http/fcgi`, `html/template`, `database/sql`, `go/ast`, `log/slog`).

---

## Installation

### 1. Install the `anvil` CLI globally (like `laravel new`)
```bash
go install github.com/Kabhyan-Technologies/Anvil/cmd/anvil@latest
anvil new my-app --template=minimal
```

### 2. Zero-install scaffolder (like `composer create-project`)
```bash
go run github.com/Kabhyan-Technologies/Anvil/cmd/anvil@latest new my-app --template=minimal
```

### 3. Add as a library to an existing Go project
```bash
go get github.com/Kabhyan-Technologies/Anvil@latest
```

### 4. Prebuilt Binaries
Download `anvil` for **Linux**, **macOS**, or **Windows** from [GitHub Releases](https://github.com/Kabhyan-Technologies/Anvil/releases) once a `v*` tag is published.

### 5. Clone and run directly
```bash
git clone https://github.com/Kabhyan-Technologies/Anvil.git
cd Anvil
go test ./...
```

---

## Quickstart

```bash
# Run all tests
go test -v ./...

# Check Hexagonal Architecture boundary rules
go run ./cmd/anvil arch:check .

# Run the Tier 1 minimal example (REST API)
go run ./examples/minimal

# Run the Tier 3 modular monolith example (Users + Orders modules)
go run ./examples/modular
```

Try the minimal example:

```bash
curl http://localhost:8080/health
curl -X POST http://localhost:8080/items -H "Content-Type: application/json" -d '{"name":"First Item"}'
curl http://localhost:8080/items
```

---

## The `anvil` CLI

```bash
# Project & Architecture
anvil new my-app --template=minimal|modular
anvil arch:check [dir]
anvil serve [pkg]
anvil test

# Scaffolding
anvil make:module Billing
anvil make:resource Invoice

# Cross-Compile & Generate Deployment Bundles
anvil build --target=shared --arch=amd64 --pkg=./examples/minimal   # dist/shared/ (app.cgi + .htaccess)
anvil build --target=vps    --arch=amd64 --pkg=./examples/minimal   # dist/vps/    (app + app.service + Caddyfile)
anvil build --target=docker --arch=amd64 --pkg=./examples/minimal   # dist/docker/ (app + Dockerfile)
```

---

## Repository Structure

```text
anvil/
├── core/                  # Kernel: app, bus, config, errors, events, migrate
├── ports/                 # Standard port interfaces: Logger, Clock, Cache, TxManager, Queue
├── adapters/
│   ├── driving/http/      # Multi-mode HTTP/CGI/FastCGI router, middleware & SSR views
│   └── driven/
│       ├── memory/        # In-memory fakes (Cache, Clock, Logger)
│       ├── queue/         # SyncQueue & cron-safe SQLQueue (WorkOnce)
│       └── sql/           # Portable DSN builder (SQLite/MySQL/Postgres) & TxManager
├── cmd/
│   └── anvil/             # The `anvil` CLI (`go install .../cmd/anvil@latest`)
├── tooling/
│   └── archcheck/         # Static Go AST architecture boundary linter
├── examples/
│   ├── minimal/           # Tier 1 vertical slice example
│   └── modular/           # Tier 3 bounded-context modular monolith example
├── .github/workflows/     # GitHub Actions CI (build, test, arch:check)
├── PDR.md                 # Product Design & Requirements Document
└── LICENSE                # MIT License
```

---

## License

Licensed under the [MIT License](./LICENSE) © 2026 [Kabhyan Technologies](https://github.com/Kabhyan-Technologies).

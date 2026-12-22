# Project Design & Requirements Document (PDR)

> **Status:** Draft v0.1  
> **Working Title (Temporary):** *Project Anvil* (CLI: `anvil`)  
> **Primary Language:** Go (1.23+)  
> **Core Promise:** *Strict Hexagonal boundaries, Laravel-grade developer experience, simple-to-enterprise scalability, and deploy-anywhere portability — from shared hosting to VPS and Kubernetes.*

---

## 1. Temporary Name Suggestions

Here are short, memorable working name candidates until the final brand is locked in:

| Candidate | Vibe / Meaning | CLI Command | Pros |
| :--- | :--- | :--- | :--- |
| **Hexa** | Direct nod to Hexagonal Architecture | `hexa` | Short, clean, obvious purpose |
| **Portline** | Ports & Adapters, clean data pipelines | `portline` | Distinct, strong technical feel |
| **Prism** | One core, many faces/adapters (HTTP, CLI, CGI, VPS) | `prism` | Memorable metaphor for adapters |
| **Hive** | Honeycomb = hexagons; modular & scalable | `hive` | Warm, brandable, fits modular monoliths |
| **Vektor** | Fast, structured, modern compiled framework | `vektor` | Performance-oriented feel |
| **Cortex** | Central domain core surrounded by adapters | `cortex` | Emphasizes core isolation |
| **Anvil** | Forged, sturdy, single-binary reliability | `anvil` | Great for a Go-based framework |
| **HexaForge** | Hexagonal + building/scaffolding CLI | `hex` | Explicitly signals Laravel-like DX |

For this PDR, **Project Anvil** is the selected temporary working name and **`anvil`** is used as the CLI command.

---

## 2. Vision, Goals & Non-Goals

### 2.1 Vision
Build an open-source, high-performance **Hexagonal Architecture (Ports & Adapters) web framework** that gives developers the productivity and joy of Laravel while enforcing clean, framework-agnostic business logic and deploying anywhere as a single portable artifact.

### 2.2 Goals
1. **Simple-to-Complex Scalability:** Productive for a 2-endpoint API or small site on day one, yet structured enough to power large multi-module enterprise systems without rewrites.
2. **Framework-Agnostic Domain Core:** Business logic (`Domain/` and `Application/`) never depends on HTTP, SQL drivers, ORMs, or hosting environments.
3. **High Performance & Low Footprint:** Fast compiled execution, minimal memory usage, and fast build times via Go.
4. **Laravel-Like Developer Experience:** Zero-guesswork CLI scaffolding (`make:module`, `make:usecase`, `make:adapter`, `serve`, `build`, `arch:check`), sensible defaults, clear error messages.
5. **Deploy Anywhere:** Applications built with the framework must deploy cleanly to **Shared Hosting (CGI/FastCGI)**, **VPS (systemd + Nginx/Caddy)**, **Docker/Kubernetes**, and **Serverless** — without rewriting application code.
6. **Enforced Architecture Boundaries:** Built-in static AST linter (`anvil arch:check`) prevents architectural decay automatically in dev and CI.

### 2.3 Non-Goals (for v1.0)
- Competing with frontend JS SPA frameworks (React/Vue/Svelte) — users can serve any frontend or server-rendered templates.
- Runtime reflection "magic" containers that hide missing dependencies until production.
- Supporting every niche cloud service in core — third-party adapters belong in separate packages/ecosystem.

---

## 3. Target Audience & Progressive Complexity Tiers

To avoid the #1 failure mode of Hexagonal frameworks (*too much boilerplate for simple apps*), the framework supports **three progressive tiers** on the same underlying architecture:

| Tier | Typical Project | Hosting | Structure | Boundary Enforcement |
| :--- | :--- | :--- | :--- | :--- |
| **Tier 1 — Minimal** | Personal sites, MVPs, small CRUD APIs, client websites | Shared Hosting or small VPS | Flat `internal/domain`, `internal/app`, `internal/infra` | Warnings (`warn`) |
| **Tier 2 — Structured** | Growing SaaS, production REST/SSR web apps | VPS / PaaS / Docker | Explicit DTOs, Command/Query split, swappable adapters, automated tests | Enforced (`error`) |
| **Tier 3 — Modular Enterprise** | High-traffic platforms, multi-team apps, event-driven systems | Docker / K8s / Multi-node Cloud | Bounded-context `modules/<context>/...`, Transactional Outbox, async workers | Strict (`error --strict`) |

A developer can start at **Tier 1** and promote a project to **Tier 2 / Tier 3** incrementally using CLI commands (`anvil promote:modular`) without rewriting business logic.

---

## 4. Technology Choice & Rationale

### Primary Language: **Go**
- **Performance:** Compiled native machine code, tiny memory footprint (~10–30 MB idle vs hundreds of MB in typical runtimes), fast cold starts, native goroutine concurrency.
- **Structure:** Implicit interfaces are a natural, zero-coupling match for Ports & Adapters; strict package boundaries prevent circular dependencies by design.
- **Availability & Deployment:** Cross-compiles from any machine (`Windows`, `macOS`, `Linux`) into a single self-contained binary (`GOOS=linux GOARCH=amd64`), requiring **zero runtime installation** on the target server.
- **Built-in Tooling:** Standard library includes `net/http`, `net/http/cgi`, `net/http/fcgi`, `embed`, `go/ast`, and `testing` — directly powering our HTTP, Shared Hosting, Static Asset, and Architecture Guard layers.

---

## 5. Universal Deployment Architecture (Shared Hosting → VPS → Cloud)

In Hexagonal Architecture, **the hosting environment is just a Driving Adapter** — the Domain and Application layers never know or care where the app is running.

```mermaid
flowchart LR
    subgraph Driving["Driving Adapters (Inbound)"]
        CGI["CGI / FastCGI Adapter\n(Shared Hosting / Apache)"]
        HTTP["Standalone HTTP Adapter\n(VPS / Docker / K8s)"]
        CLI["CLI Adapter\n(Cron / Commands)"]
        Q_IN["Queue Consumer Adapter\n(VPS / Workers)"]
    end

    subgraph Core["Hexagonal Core (100% Portable)"]
        BUS["Command / Query Bus\n+ Middleware"]
        APP["Application Layer\n(Use Cases & DTOs)"]
        DOM["Domain Layer\n(Entities, Rules, Ports)"]
    end

    subgraph Driven["Driven Adapters (Outbound)"]
        SQLITE["SQLite Adapter\n(Shared Hosting / Dev)"]
        MYSQL["MySQL / MariaDB Adapter\n(Shared Hosting / VPS)"]
        PG["PostgreSQL Adapter\n(VPS / Cloud)"]
        CACHE["File / DB / Redis Cache"]
        QUEUE["DB / Sync / Broker Queue"]
        FS["Local Disk / S3 Storage"]
        MAIL["Log / SMTP / API Mailer"]
    end

    CGI --> BUS
    HTTP --> BUS
    CLI --> BUS
    Q_IN --> BUS
    BUS --> APP --> DOM
    DOM --> SQLITE
    DOM --> MYSQL
    DOM --> PG
    DOM --> CACHE
    DOM --> QUEUE
    DOM --> FS
    DOM --> MAIL
```

### 5.1 Supported Deployment Modes

| Target Environment | Runtime Mode | How It Works | Output of `anvil build` |
| :--- | :--- | :--- | :--- |
| **Shared Hosting (cPanel / Apache)** | `cgi` or `fcgi` | Compiled Linux binary executed via `.htaccess` + `mod_cgi`/`mod_fcgid` (no open port or root access required) | `dist/shared/` containing binary, `.htaccess`, `public/` static assets, `.env.example` |
| **VPS / Dedicated Server** | `http` (standalone) | Persistent binary managed by `systemd`, optionally behind Nginx/Caddy for TLS | `dist/vps/` containing binary, `app.service`, `Caddyfile`/`nginx.conf` sample |
| **Containers / Kubernetes** | `http` (standalone) | Minimal scratch/distroless image with health probes & graceful shutdown | `Dockerfile` + static binary (`CGO_ENABLED=0`) |
| **Serverless (Future)** | `lambda` / `cloudrun` | Function handler adapter wrapping the same HTTP/Bus pipeline | Cloud-ready bundle |

### 5.2 Shared Hosting Reality Checks & Mitigations
Shared hosting imposes real technical limits. The framework must handle them **out of the box**:

| Shared Hosting Constraint | Framework Mitigation |
| :--- | :--- |
| **No persistent daemons / open ports** | First-class **CGI/FastCGI Driving Adapter** enabled via config (`APP_RUNTIME=cgi\|fcgi\|http`). |
| **No root access / cannot install runtimes** | Single static Linux binary (`CGO_ENABLED=0`); no Go/Node/PHP runtime needed on host. |
| **Usually only MySQL/MariaDB or SQLite (no Postgres)** | **SQLite** (pure-Go driver, no CGO) and **MySQL/MariaDB** are Tier-1 driven adapters alongside PostgreSQL. |
| **No Redis / RabbitMQ / background workers** | Provide **File/DB Cache**, **Sync & DB-backed Queue** adapters, plus a **Cron-triggered CLI command** (`./app queue:work --once`) that runs safely on cPanel Cron. |
| **Cold start on plain CGI** | Fast Go binary startup + lazy initialization (only connect DB/services required by the request) + recommend `fcgi` whenever the host supports it. |
| **File permission / OS arch mismatch** | `anvil build --target=shared --arch=amd64\|arm64` produces a ready-to-upload zip and prints clear `chmod +x` & `.htaccess` setup instructions. |
| **Subdirectory deployments** | Configurable `APP_BASE_PATH` so routes and asset URLs work cleanly even if hosted at `example.com/myapp/`. |

> **Honest Note:** On ultra-locked shared hosts that block *all* executable binaries (PHP-only hosts with CGI disabled), no compiled Go binary can execute directly. For those hosts, our docs should clearly state the requirement (*"Shared hosting must permit CGI/FastCGI or custom binary execution"*).

---

## 6. Monorepo Structure

```text
hex-framework/
├── core/                  # Pure kernel: App lifecycle, Config, Typed Errors, Bus, Events
├── ports/                 # Standard built-in Port interfaces (DB, Tx, Cache, Queue, Mail, Storage, Logger, Clock)
├── adapters/
│   ├── driving/
│   │   ├── http/          # Standalone HTTP router & middleware adapter
│   │   ├── cgi/           # Shared hosting CGI / FastCGI adapter
│   │   └── cli/           # CLI command & cron runner adapter
│   └── driven/
│       ├── memory/        # In-memory fakes for fast unit/integration testing
│       ├── sqlite/        # Pure-Go SQLite adapter (zero CGO)
│       ├── mysql/         # MySQL / MariaDB adapter
│       ├── postgres/      # PostgreSQL adapter
│       ├── cache/         # Memory, File, DB, and (later) Redis adapters
│       ├── queue/         # Sync, DB-backed (cron-safe), and (later) broker adapters
│       ├── storage/       # Local disk & S3-compatible adapters
│       ├── mailer/        # Log & SMTP adapters
│       └── logger/        # Structured JSON / text logger
├── tooling/
│   ├── cli/               # The `anvil` CLI binary (new, serve, make:*, build, migrate, test)
│   └── archcheck/         # Static AST architecture boundary linter
├── templates/
│   ├── minimal/           # Tier 1 project skeleton
│   └── modular/           # Tier 3 project skeleton
├── examples/              # End-to-end sample apps (also used for CI verification)
└── PDR.md
```

---

## 7. Core Framework Components

1. **Application Kernel (`core/app`)**
   - Bootstraps config, registered providers/adapters, middleware, and graceful shutdown.
   - Single entry point that delegates execution to the active Driving Adapter (`http`, `cgi`, `fcgi`, or `cli`).
2. **Configuration & Environment (`core/config`)**
   - Typed configuration structs loaded from `.env` + environment variables + defaults.
   - Validated at startup/build time (fail fast with clear field-level messages).
   - Never accessed globally inside Domain code — injected via constructors.
3. **Command / Query Bus (`core/bus`)**
   - Uniform dispatch pipeline for all Driving Adapters (HTTP, CGI, CLI, Queue).
   - Supports composable middleware: **Logging, Recovery, Validation, Auth, Transactions, Rate Limiting, Tracing**.
4. **Typed Error Model (`core/errors`)**
   - Domain-safe error categories (`NotFound`, `Validation`, `Unauthorized`, `Forbidden`, `Conflict`, `Internal`).
   - Driving Adapters automatically map these to proper HTTP status codes / JSON responses / CLI exit codes.
5. **Port & Adapter Wiring**
   - Explicit compile-time wiring in `bootstrap/ports.go` (no hidden runtime magic).
   - Environment-aware bindings (e.g., `dev`/`test` use `memory` or `sqlite`; `prod` uses `mysql`/`postgres` + `smtp`).
   - Missing adapter bindings fail **at compile time**, not in production.
6. **Architecture Boundary Linter (`tooling/archcheck`)**
   - Parses Go AST imports (`go/parser`) and enforces rules:
     - `Domain` cannot import `Application`, `Infrastructure`, HTTP, or SQL drivers.
     - `Application` can import `Domain` and `Ports`, never concrete `Infrastructure` adapters.
     - Cross-module imports in Tier 3 must go through public module `Ports` or `Events`.
   - Outputs human-readable violations + suggested fixes.

---

## 8. Functional & Non-Functional Requirements

### 8.1 Functional Requirements
- Create new projects from templates (`minimal` and `modular`).
- Scaffold modules, entities, ports, use cases, DTOs, adapters, and routes via CLI.
- Switch runtime mode (`http`, `cgi`, `fcgi`, `cli`) via config/flags without editing business logic.
- Switch database/cache/queue/storage/mail adapters via config/provider wiring.
- Run database migrations up/down/status via CLI.
- Serve static files and support optional server-side HTML templates (Go `html/template`) with CSRF & session support.
- Cross-compile ready-to-deploy bundles for **shared hosting** and **VPS/Docker**.
- Validate architecture boundaries via CLI and CI exit codes.

### 8.2 Non-Functional Requirements
- **Performance:** Low idle memory (< 25 MB typical standalone), fast HTTP routing, zero reflection on hot request paths.
- **Portability:** Default builds use `CGO_ENABLED=0` for maximum cross-OS/architecture portability.
- **Reliability:** Graceful shutdown on `SIGTERM`/`SIGINT`, panic recovery middleware, structured request tracing IDs.
- **Security:** Secure defaults (CORS, CSRF helpers for SSR, prepared SQL statements, security headers, strict secret handling — never commit `.env`).
- **Testability:** Every built-in Port ships with an In-Memory/Fake adapter so Use Case tests run in milliseconds with zero external services.
- **Minimal Dependencies:** Keep `core/` and `ports/` near zero external dependencies.

---

## 9. Developer Experience (CLI Specification)

```bash
# Project Lifecycle
anvil new my-app --template=minimal|modular
anvil serve                        # Local dev server (with optional hot reload)
anvil test                         # Runs unit, integration, and architecture tests
anvil arch:check [--strict]        # Verifies Hexagonal boundary rules

# Scaffolding (Laravel-inspired)
anvil make:module Billing          # Creates Domain / Application / Infrastructure module
anvil make:resource Post           # Tier 1 fast vertical slice
anvil make:entity Invoice          # Entity + Value Objects + Repository Port
anvil make:usecase CreateInvoice   # Command/Query + Handler + DTOs + Unit test stub
anvil make:adapter InvoiceRepo --driver=mysql|postgres|sqlite|memory
anvil make:controller Invoice      # HTTP/CGI Driving Adapter endpoint
anvil make:command ProcessQueue    # CLI / Cron Driving Adapter command

# Database & Operations
anvil migrate up|down|status
anvil queue:work [--once]          # `--once` designed for Shared Hosting Cron jobs

# Build & Universal Deployment
anvil build --target=shared --arch=amd64   # Outputs binary + .htaccess + public/ zip
anvil build --target=vps    --arch=amd64   # Outputs binary + systemd unit + proxy sample
anvil build --target=docker                # Outputs Dockerfile + static binary
```

---

## 10. Phased Implementation Roadmap

### Phase 1 — Core Kernel & Vertical Slice (MVP)
- Initialize Go workspace/monorepo (`go.work`).
- Build `core/` (App lifecycle, Config, Typed Errors, Command/Query Bus + middleware).
- Build `ports/` (Logger, DB/Tx, Cache, Clock).
- Build `adapters/driving/http` and `adapters/driven/memory`.
- Build one complete working vertical slice in `examples/` (`HealthCheck` + `Item` CRUD).

### Phase 2 — Universal Deployment & Persistence
- Build `adapters/driving/cgi` (both CGI and FastCGI modes + `APP_BASE_PATH` support).
- Build `adapters/driven/sqlite` (pure-Go) and `adapters/driven/mysql`.
- Build `adapters/driven/postgres` and `adapters/driven/logger`.
- Build migration runner + `adapters/driven/queue` (`sync` and `db` cron-safe modes).
- Test deploying the *exact same example app* in standalone HTTP mode and CGI mode.

### Phase 3 — Architecture Guard & `anvil` CLI
- Build `tooling/archcheck` AST boundary linter.
- Build `tooling/cli` (`new`, `serve`, `make:*`, `build`, `migrate`, `arch:check`, `queue:work`).
- Create `templates/minimal` and `templates/modular`.

### Phase 4 — Web Batteries & Ecosystem
- SSR template adapter, sessions, CSRF, file upload/storage (`local` + `s3`), SMTP mailer.
- Auth & Authorization ports + starter JWT/Session adapters.
- Documentation site covering **Simple API → Shared Hosting → VPS → Modular Enterprise**.
- Plugin/adapter package guidelines for community contributors.

---

## 11. Risks, Trade-offs & Mitigations

| Risk | Impact | Mitigation |
| :--- | :--- | :--- |
| **Too much boilerplate scares beginners** | Low adoption | Offer Tier 1 `minimal` template + `make:resource` single-command scaffolding. |
| **Shared hosts blocking CGI/binaries** | Cannot run Go binary on ultra-cheap PHP-only plans | Explicitly document hosting requirements; recommend affordable CGI-enabled hosts or entry-level VPS. |
| **No runtime magic DI feels verbose** | Slower dev feel vs Laravel | Auto-scaffold clean explicit wiring in `bootstrap/ports.go` via `make:adapter`. |
| **Leaky standard Port interfaces** | Hard to use DB-specific features | Keep core Port interfaces minimal; let complex adapters expose custom query methods in module-level Ports. |
| **Scope creep (trying to copy all of Laravel in v1)** | Project stalls | Stay laser-focused on Phase 1–3 core value before adding optional ecosystem adapters. |

---

## 12. Open Decisions to Confirm

1. **Temporary Project Name:** **Project Anvil** (`anvil`) — *Confirmed*.
2. **Primary Web Focus for v1:** JSON REST API first, or JSON API + Server-Side HTML Templates (SSR) together from the start?
3. **Database Priority:** Build `sqlite` + `mysql` first (for Shared Hosting + easiest local dev), then `postgres` right after?
4. **Go Module Path:** What import path should we use in `go.mod` (e.g., `github.com/<your-org>/<project-name>`)?

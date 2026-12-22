// Package app provides the Application Kernel that binds configuration,
// logging, the use-case bus, and a driving adapter runner into one lifecycle.
package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Kabhyan-Technologies/Anvil/core/bus"
	"github.com/Kabhyan-Technologies/Anvil/core/config"
	"github.com/Kabhyan-Technologies/Anvil/ports"
)

// Runner is implemented by any top-level driving adapter
// (Standalone HTTP, CGI, FastCGI, CLI).
type Runner interface {
	Name() string
	Run(ctx context.Context) error
}

// App is the composed Project Anvil application container.
type App struct {
	Config config.Config
	Logger ports.Logger
	Bus    *bus.Bus
	runner Runner
}

// New constructs a new App with Recovery and Logging middleware pre-wired
// onto the Command/Query Bus.
func New(cfg config.Config, log ports.Logger) *App {
	b := bus.New(
		bus.Recovery(log),
		bus.Logging(log),
	)
	return &App{
		Config: cfg,
		Logger: log,
		Bus:    b,
	}
}

// UseRunner attaches the active driving adapter (HTTP, CGI, FastCGI, CLI).
func (a *App) UseRunner(r Runner) {
	a.runner = r
}

// Run starts the attached Runner and waits for graceful shutdown on
// SIGINT or SIGTERM.
func (a *App) Run(parent context.Context) error {
	if a.runner == nil {
		return fmt.Errorf("app: no runner attached (call UseRunner before Run)")
	}
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()

	if a.Logger != nil {
		a.Logger.Info("starting application",
			"app", a.Config.AppName,
			"env", a.Config.Env,
			"runtime", string(a.Config.Runtime),
			"runner", a.runner.Name(),
		)
	}
	return a.runner.Run(ctx)
}

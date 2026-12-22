// Command modular demonstrates a Tier 3 Modular Monolith built with
// Project Anvil — isolated bounded-context modules sharing one Kernel,
// Bus, and multi-mode HTTP/CGI/FastCGI adapter.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driven/memory"
	"github.com/Kabhyan-Technologies/Anvil/adapters/driving/http"
	"github.com/Kabhyan-Technologies/Anvil/core/app"
	"github.com/Kabhyan-Technologies/Anvil/core/config"
	orders "github.com/Kabhyan-Technologies/Anvil/examples/modular/modules/orders/infrastructure"
	users "github.com/Kabhyan-Technologies/Anvil/examples/modular/modules/users/infrastructure"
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

	// Compose independent bounded-context modules.
	users.RegisterModule(a.Bus, router)
	orders.RegisterModule(a.Bus, router)

	// Same app runs as Standalone HTTP (VPS/Docker), CGI, or FastCGI (Shared Hosting).
	a.UseRunner(http.NewServer(cfg, logger, router))

	if err := a.Run(context.Background()); err != nil {
		logger.Error("application stopped with error", "error", err)
		os.Exit(1)
	}
}

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driven/memory"
	"github.com/Kabhyan-Technologies/Anvil/adapters/driving/http"
	"github.com/Kabhyan-Technologies/Anvil/core/app"
	"github.com/Kabhyan-Technologies/Anvil/core/bus"
	"github.com/Kabhyan-Technologies/Anvil/core/config"
	"github.com/Kabhyan-Technologies/Anvil/examples/minimal/internal/application"
	"github.com/Kabhyan-Technologies/Anvil/examples/minimal/internal/infrastructure"
)

func main() {
	// 1. Load typed configuration from optional .env + environment variables.
	cfg, err := config.Load(".env")
	if err != nil {
		fmt.Fprintf(os.Stderr, "startup error: %v\n", err)
		os.Exit(1)
	}

	// 2. Wire driven adapters (swap here for SQLite/MySQL/Postgres/SMTP).
	logger := memory.NewSlogLogger(cfg.LogFormat, cfg.LogLevel)
	clock := memory.SystemClock{}
	itemRepo := infrastructure.NewMemoryItemRepository()

	// 3. Create the Application Kernel and register use cases on the Bus.
	a := app.New(cfg, logger)
	handlers := application.NewItemHandlers(itemRepo, clock)
	bus.Register(a.Bus, handlers.CreateItem)
	bus.Register(a.Bus, handlers.GetItem)
	bus.Register(a.Bus, handlers.ListItems)

	// 4. Wire driving adapter (same Router runs in http, cgi, or fcgi mode).
	router := http.NewRouter(cfg.BasePath)
	router.RegisterHealth(cfg.AppName)
	infrastructure.NewItemController(a.Bus).RegisterRoutes(router)

	a.UseRunner(http.NewServer(cfg, logger, router))

	// 5. Run with graceful shutdown.
	if err := a.Run(context.Background()); err != nil {
		logger.Error("application stopped with error", "error", err)
		os.Exit(1)
	}
}

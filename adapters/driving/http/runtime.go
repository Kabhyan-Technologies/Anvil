package http

import (
	"context"
	"errors"
	"fmt"
	stdhttp "net/http"
	"net/http/cgi"
	"net/http/fcgi"

	"github.com/Kabhyan-Technologies/Anvil/core/config"
	"github.com/Kabhyan-Technologies/Anvil/ports"
)

// Server adapts a Router to the active hosting runtime (http, cgi, or fcgi)
// and implements core/app.Runner.
type Server struct {
	cfg    config.Config
	log    ports.Logger
	router *Router
}

// NewServer creates a multi-mode Server driving adapter.
func NewServer(cfg config.Config, log ports.Logger, router *Router) *Server {
	return &Server{
		cfg:    cfg,
		log:    log,
		router: router,
	}
}

// Name reports the active runtime adapter name.
func (s *Server) Name() string {
	return "http/" + string(s.cfg.Runtime)
}

// Run executes the application using the runtime configured by APP_RUNTIME.
func (s *Server) Run(ctx context.Context) error {
	handler := s.router.Handler()

	switch s.cfg.Runtime {
	case config.RuntimeCGI:
		return cgi.Serve(handler)
	case config.RuntimeFCGI:
		return fcgi.Serve(nil, handler)
	case config.RuntimeHTTP:
		return s.runStandalone(ctx, handler)
	default:
		return fmt.Errorf("http adapter: unsupported runtime %q (expected http, cgi, or fcgi)", s.cfg.Runtime)
	}
}

func (s *Server) runStandalone(ctx context.Context, handler stdhttp.Handler) error {
	srv := &stdhttp.Server{
		Addr:         s.cfg.Address(),
		Handler:      handler,
		ReadTimeout:  s.cfg.ReadTimeout,
		WriteTimeout: s.cfg.WriteTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		if s.log != nil {
			s.log.Info("listening for HTTP requests",
				"addr", srv.Addr,
				"base_path", s.cfg.BasePath,
			)
		}
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, stdhttp.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownTimeout)
		defer cancel()
		if s.log != nil {
			s.log.Info("shutting down HTTP server gracefully")
		}
		return srv.Shutdown(shutdownCtx)
	}
}

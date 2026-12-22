package bus

import (
	"context"
	"fmt"
	"time"

	anvilerrors "github.com/Kabhyan-Technologies/Anvil/core/errors"
	"github.com/Kabhyan-Technologies/Anvil/ports"
)

// Recovery catches panics inside use-case handlers and converts them into
// typed internal errors so the process stays healthy.
func Recovery(log ports.Logger) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, req any) (res any, err error) {
			defer func() {
				if r := recover(); r != nil {
					if log != nil {
						log.Error("use case panic recovered",
							"request_type", fmt.Sprintf("%T", req),
							"panic", fmt.Sprintf("%v", r),
						)
					}
					err = anvilerrors.Internal("internal server error", fmt.Errorf("panic: %v", r))
				}
			}()
			return next(ctx, req)
		}
	}
}

// Logging records execution duration and outcome for every dispatched use case.
func Logging(log ports.Logger) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, req any) (any, error) {
			start := time.Now()
			res, err := next(ctx, req)
			duration := time.Since(start)

			if log != nil {
				fields := []any{
					"use_case", fmt.Sprintf("%T", req),
					"duration_ms", duration.Milliseconds(),
				}
				if err != nil {
					fields = append(fields, "error_kind", anvilerrors.KindOf(err), "error", err.Error())
					log.Warn("use case failed", fields...)
				} else {
					log.Info("use case succeeded", fields...)
				}
			}
			return res, err
		}
	}
}

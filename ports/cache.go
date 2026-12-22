package ports

import (
	"context"
	"time"
)

// Cache defines a minimal key-value caching port implemented by
// memory, file, database, or Redis adapters.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

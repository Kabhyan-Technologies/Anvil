// Package queue provides built-in queue adapters for Project Anvil.
package queue

import (
	"context"
	"fmt"
	"sync"

	"github.com/Kabhyan-Technologies/Anvil/ports"
)

// SyncQueue executes jobs immediately in-process — ideal for unit tests,
// Tier 1 minimal apps, and shared hosting without background daemons.
type SyncQueue struct {
	mu       sync.RWMutex
	handlers map[string]ports.JobHandler
}

// NewSyncQueue creates a new synchronous queue adapter.
func NewSyncQueue() *SyncQueue {
	return &SyncQueue{
		handlers: make(map[string]ports.JobHandler),
	}
}

// Handle registers a handler for jobs with the given name.
func (q *SyncQueue) Handle(name string, fn ports.JobHandler) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.handlers[name] = fn
}

// Enqueue executes the registered handler synchronously.
func (q *SyncQueue) Enqueue(ctx context.Context, job ports.Job) error {
	q.mu.RLock()
	fn, ok := q.handlers[job.Name]
	q.mu.RUnlock()
	if !ok {
		return fmt.Errorf("queue: no handler registered for job %q", job.Name)
	}
	return fn(ctx, job)
}

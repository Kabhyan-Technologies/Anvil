package ports

import "context"

// Job represents a unit of background work suitable for sync, database
// (shared-hosting cron-safe), or message-broker queues.
type Job struct {
	Name    string
	Payload []byte
}

// Queue dispatches asynchronous or deferred jobs.
type Queue interface {
	Enqueue(ctx context.Context, job Job) error
}

// JobHandler processes a dequeued job.
type JobHandler func(ctx context.Context, job Job) error

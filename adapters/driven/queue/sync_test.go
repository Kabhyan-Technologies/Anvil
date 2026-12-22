package queue_test

import (
	"context"
	"testing"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driven/queue"
	"github.com/Kabhyan-Technologies/Anvil/ports"
)

func TestSyncQueueExecutesJob(t *testing.T) {
	q := queue.NewSyncQueue()
	var got string

	q.Handle("send_welcome", func(_ context.Context, job ports.Job) error {
		got = string(job.Payload)
		return nil
	})

	if err := q.Enqueue(context.Background(), ports.Job{
		Name:    "send_welcome",
		Payload: []byte("user@example.com"),
	}); err != nil {
		t.Fatalf("Enqueue failed: %v", err)
	}
	if got != "user@example.com" {
		t.Fatalf("expected payload user@example.com, got %q", got)
	}
}

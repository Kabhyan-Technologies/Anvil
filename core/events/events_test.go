package events_test

import (
	"context"
	"testing"

	"github.com/Kabhyan-Technologies/Anvil/core/events"
)

type UserRegistered struct {
	UserID string
}

func TestPublishNotifiesAllSubscribers(t *testing.T) {
	d := events.New()
	var seen []string

	events.Subscribe(d, func(_ context.Context, e UserRegistered) error {
		seen = append(seen, "audit:"+e.UserID)
		return nil
	})
	events.Subscribe(d, func(_ context.Context, e UserRegistered) error {
		seen = append(seen, "email:"+e.UserID)
		return nil
	})

	if err := events.Publish(d, context.Background(), UserRegistered{UserID: "u-1"}); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}
	if len(seen) != 2 || seen[0] != "audit:u-1" || seen[1] != "email:u-1" {
		t.Fatalf("unexpected subscriber calls: %+v", seen)
	}
}

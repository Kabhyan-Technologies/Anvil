package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driven/memory"
	"github.com/Kabhyan-Technologies/Anvil/core/bus"
	anvilerrors "github.com/Kabhyan-Technologies/Anvil/core/errors"
	"github.com/Kabhyan-Technologies/Anvil/examples/minimal/internal/application"
	"github.com/Kabhyan-Technologies/Anvil/examples/minimal/internal/domain"
	"github.com/Kabhyan-Technologies/Anvil/examples/minimal/internal/infrastructure"
)

func setupTestBus() (*bus.Bus, *memory.RecordingLogger) {
	log := memory.NewRecordingLogger()
	clock := memory.NewFixedClock(time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC))
	repo := infrastructure.NewMemoryItemRepository()
	handlers := application.NewItemHandlers(repo, clock)

	b := bus.New(bus.Recovery(log), bus.Logging(log))
	bus.Register(b, handlers.CreateItem)
	bus.Register(b, handlers.GetItem)
	bus.Register(b, handlers.ListItems)
	return b, log
}

func TestItemLifecycle(t *testing.T) {
	ctx := context.Background()
	b, log := setupTestBus()

	// Create item
	created, err := bus.Dispatch[application.CreateItemCommand, domain.Item](
		b, ctx, application.CreateItemCommand{Name: "Anvil Core"},
	)
	if err != nil {
		t.Fatalf("CreateItem failed: %v", err)
	}
	if created.ID != "item-1" || created.Name != "Anvil Core" {
		t.Fatalf("unexpected created item: %+v", created)
	}

	// Get item
	fetched, err := bus.Dispatch[application.GetItemQuery, domain.Item](
		b, ctx, application.GetItemQuery{ID: created.ID},
	)
	if err != nil {
		t.Fatalf("GetItem failed: %v", err)
	}
	if fetched != created {
		t.Fatalf("expected %+v, got %+v", created, fetched)
	}

	// Validation error on blank name
	_, err = bus.Dispatch[application.CreateItemCommand, domain.Item](
		b, ctx, application.CreateItemCommand{Name: "   "},
	)
	if anvilerrors.KindOf(err) != anvilerrors.KindValidation {
		t.Fatalf("expected validation error, got %v", err)
	}

	// NotFound error on missing item
	_, err = bus.Dispatch[application.GetItemQuery, domain.Item](
		b, ctx, application.GetItemQuery{ID: "missing"},
	)
	if anvilerrors.KindOf(err) != anvilerrors.KindNotFound {
		t.Fatalf("expected not_found error, got %v", err)
	}

	if len(log.Entries()) == 0 {
		t.Fatalf("expected logging middleware to record entries")
	}
}

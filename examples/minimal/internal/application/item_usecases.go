// Package application implements use cases (Commands and Queries) that
// orchestrate domain entities and driven ports.
package application

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/Kabhyan-Technologies/Anvil/examples/minimal/internal/domain"
	"github.com/Kabhyan-Technologies/Anvil/ports"
)

// CreateItemCommand creates a new item.
type CreateItemCommand struct {
	Name string
}

// GetItemQuery retrieves a single item by ID.
type GetItemQuery struct {
	ID string
}

// ListItemsQuery retrieves all items.
type ListItemsQuery struct{}

// ItemHandlers groups the use-case handlers for the Item vertical slice.
type ItemHandlers struct {
	repo  domain.ItemRepository
	clock ports.Clock
	seq   atomic.Int64
}

// NewItemHandlers injects the required driven ports.
func NewItemHandlers(repo domain.ItemRepository, clock ports.Clock) *ItemHandlers {
	return &ItemHandlers{
		repo:  repo,
		clock: clock,
	}
}

func (h *ItemHandlers) CreateItem(ctx context.Context, cmd CreateItemCommand) (domain.Item, error) {
	id := fmt.Sprintf("item-%d", h.seq.Add(1))
	item, err := domain.NewItem(id, cmd.Name, h.clock.Now())
	if err != nil {
		return domain.Item{}, err
	}
	if err := h.repo.Save(ctx, item); err != nil {
		return domain.Item{}, err
	}
	return item, nil
}

func (h *ItemHandlers) GetItem(ctx context.Context, q GetItemQuery) (domain.Item, error) {
	return h.repo.FindByID(ctx, q.ID)
}

func (h *ItemHandlers) ListItems(ctx context.Context, _ ListItemsQuery) ([]domain.Item, error) {
	return h.repo.List(ctx)
}

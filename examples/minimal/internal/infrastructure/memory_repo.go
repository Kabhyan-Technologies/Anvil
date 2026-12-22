package infrastructure

import (
	"context"
	"fmt"
	"sync"

	anvilerrors "github.com/Kabhyan-Technologies/Anvil/core/errors"
	"github.com/Kabhyan-Technologies/Anvil/examples/minimal/internal/domain"
)

// MemoryItemRepository is an in-memory driven adapter implementing
// domain.ItemRepository. Replace with a SQLite/MySQL/Postgres adapter
// in production with zero changes to Domain or Application code.
type MemoryItemRepository struct {
	mu    sync.RWMutex
	order []string
	items map[string]domain.Item
}

// NewMemoryItemRepository creates an empty in-memory repository.
func NewMemoryItemRepository() *MemoryItemRepository {
	return &MemoryItemRepository{
		items: make(map[string]domain.Item),
	}
}

func (r *MemoryItemRepository) Save(_ context.Context, item domain.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.items[item.ID]; !exists {
		r.order = append(r.order, item.ID)
	}
	r.items[item.ID] = item
	return nil
}

func (r *MemoryItemRepository) FindByID(_ context.Context, id string) (domain.Item, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[id]
	if !ok {
		return domain.Item{}, anvilerrors.NotFound(fmt.Sprintf("item %q not found", id))
	}
	return item, nil
}

func (r *MemoryItemRepository) List(_ context.Context) ([]domain.Item, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Item, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.items[id])
	}
	return out, nil
}

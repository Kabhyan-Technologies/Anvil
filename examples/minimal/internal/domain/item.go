// Package domain contains pure business entities, invariants, and port
// interfaces. It has zero imports from HTTP, SQL, or framework adapters.
package domain

import (
	"context"
	"strings"
	"time"

	anvilerrors "github.com/Kabhyan-Technologies/Anvil/core/errors"
)

// Item is a sample domain entity.
type Item struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// NewItem enforces domain invariants when constructing an Item.
func NewItem(id, name string, createdAt time.Time) (Item, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return Item{}, anvilerrors.Validation("item name is required",
			anvilerrors.FieldError{Field: "name", Message: "cannot be empty"},
		)
	}
	if len(trimmed) > 120 {
		return Item{}, anvilerrors.Validation("item name is too long",
			anvilerrors.FieldError{Field: "name", Message: "maximum length is 120 characters"},
		)
	}
	return Item{
		ID:        id,
		Name:      trimmed,
		CreatedAt: createdAt.UTC(),
	}, nil
}

// ItemRepository is the driven Port for persisting and querying items.
type ItemRepository interface {
	Save(ctx context.Context, item Item) error
	FindByID(ctx context.Context, id string) (Item, error)
	List(ctx context.Context) ([]Item, error)
}

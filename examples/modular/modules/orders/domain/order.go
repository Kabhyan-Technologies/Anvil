package domain

import (
	"context"
	"strings"

	anvilerrors "github.com/Kabhyan-Technologies/Anvil/core/errors"
)

// Order is the aggregate root for the Orders bounded context.
type Order struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	Total  int64  `json:"total_cents"`
}

// NewOrder enforces order invariants.
func NewOrder(id, userID string, totalCents int64) (Order, error) {
	if strings.TrimSpace(userID) == "" {
		return Order{}, anvilerrors.Validation("user_id is required")
	}
	if totalCents <= 0 {
		return Order{}, anvilerrors.Validation("total_cents must be positive")
	}
	return Order{ID: id, UserID: userID, Total: totalCents}, nil
}

// OrderRepository is the driven port for order persistence.
type OrderRepository interface {
	Save(ctx context.Context, order Order) error
	FindByID(ctx context.Context, id string) (Order, error)
}

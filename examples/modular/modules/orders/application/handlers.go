package application

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/Kabhyan-Technologies/Anvil/examples/modular/modules/orders/domain"
)

// PlaceOrderCommand places a new order.
type PlaceOrderCommand struct {
	UserID     string
	TotalCents int64
}

// GetOrderQuery fetches an order by ID.
type GetOrderQuery struct {
	ID string
}

// Handlers groups Orders module use cases.
type Handlers struct {
	repo domain.OrderRepository
	seq  atomic.Int64
}

func NewHandlers(repo domain.OrderRepository) *Handlers {
	return &Handlers{repo: repo}
}

func (h *Handlers) PlaceOrder(ctx context.Context, cmd PlaceOrderCommand) (domain.Order, error) {
	o, err := domain.NewOrder(fmt.Sprintf("order-%d", h.seq.Add(1)), cmd.UserID, cmd.TotalCents)
	if err != nil {
		return domain.Order{}, err
	}
	if err := h.repo.Save(ctx, o); err != nil {
		return domain.Order{}, err
	}
	return o, nil
}

func (h *Handlers) GetOrder(ctx context.Context, q GetOrderQuery) (domain.Order, error) {
	return h.repo.FindByID(ctx, q.ID)
}

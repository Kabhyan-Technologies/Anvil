package infrastructure

import (
	"context"
	"fmt"
	stdhttp "net/http"
	"sync"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driving/http"
	"github.com/Kabhyan-Technologies/Anvil/core/bus"
	anvilerrors "github.com/Kabhyan-Technologies/Anvil/core/errors"
	"github.com/Kabhyan-Technologies/Anvil/examples/modular/modules/orders/application"
	"github.com/Kabhyan-Technologies/Anvil/examples/modular/modules/orders/domain"
)

// MemoryOrderRepo is an in-memory driven adapter for Orders.
type MemoryOrderRepo struct {
	mu     sync.RWMutex
	orders map[string]domain.Order
}

func NewMemoryOrderRepo() *MemoryOrderRepo {
	return &MemoryOrderRepo{orders: make(map[string]domain.Order)}
}

func (r *MemoryOrderRepo) Save(_ context.Context, o domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[o.ID] = o
	return nil
}

func (r *MemoryOrderRepo) FindByID(_ context.Context, id string) (domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.orders[id]
	if !ok {
		return domain.Order{}, anvilerrors.NotFound(fmt.Sprintf("order %q not found", id))
	}
	return o, nil
}

// RegisterModule wires the Orders bounded context into the app Bus and Router.
func RegisterModule(b *bus.Bus, router *http.Router) {
	repo := NewMemoryOrderRepo()
	h := application.NewHandlers(repo)
	bus.Register(b, h.PlaceOrder)
	bus.Register(b, h.GetOrder)

	router.HandleFunc("POST /orders", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		var body struct {
			UserID     string `json:"user_id"`
			TotalCents int64  `json:"total_cents"`
		}
		if err := http.DecodeJSON(r, &body); err != nil {
			http.WriteError(w, err)
			return
		}
		o, err := bus.Dispatch[application.PlaceOrderCommand, domain.Order](
			b, r.Context(), application.PlaceOrderCommand{
				UserID:     body.UserID,
				TotalCents: body.TotalCents,
			},
		)
		if err != nil {
			http.WriteError(w, err)
			return
		}
		http.WriteJSON(w, stdhttp.StatusCreated, o)
	})

	router.HandleFunc("GET /orders/{id}", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		o, err := bus.Dispatch[application.GetOrderQuery, domain.Order](
			b, r.Context(), application.GetOrderQuery{ID: r.PathValue("id")},
		)
		if err != nil {
			http.WriteError(w, err)
			return
		}
		http.WriteJSON(w, stdhttp.StatusOK, o)
	})
}

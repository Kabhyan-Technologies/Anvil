package application

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/Kabhyan-Technologies/Anvil/examples/modular/modules/users/domain"
)

// RegisterUserCommand creates a new user.
type RegisterUserCommand struct {
	Email string
}

// GetUserQuery fetches a user by ID.
type GetUserQuery struct {
	ID string
}

// Handlers groups Users module use cases.
type Handlers struct {
	repo domain.UserRepository
	seq  atomic.Int64
}

func NewHandlers(repo domain.UserRepository) *Handlers {
	return &Handlers{repo: repo}
}

func (h *Handlers) RegisterUser(ctx context.Context, cmd RegisterUserCommand) (domain.User, error) {
	u, err := domain.NewUser(fmt.Sprintf("user-%d", h.seq.Add(1)), cmd.Email)
	if err != nil {
		return domain.User{}, err
	}
	if err := h.repo.Save(ctx, u); err != nil {
		return domain.User{}, err
	}
	return u, nil
}

func (h *Handlers) GetUser(ctx context.Context, q GetUserQuery) (domain.User, error) {
	return h.repo.FindByID(ctx, q.ID)
}

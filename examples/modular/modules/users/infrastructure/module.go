package infrastructure

import (
	"context"
	"fmt"
	stdhttp "net/http"
	"sync"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driving/http"
	"github.com/Kabhyan-Technologies/Anvil/core/bus"
	anvilerrors "github.com/Kabhyan-Technologies/Anvil/core/errors"
	"github.com/Kabhyan-Technologies/Anvil/examples/modular/modules/users/application"
	"github.com/Kabhyan-Technologies/Anvil/examples/modular/modules/users/domain"
)

// MemoryUserRepo is an in-memory driven adapter for Users.
type MemoryUserRepo struct {
	mu    sync.RWMutex
	users map[string]domain.User
}

func NewMemoryUserRepo() *MemoryUserRepo {
	return &MemoryUserRepo{users: make(map[string]domain.User)}
}

func (r *MemoryUserRepo) Save(_ context.Context, u domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[u.ID] = u
	return nil
}

func (r *MemoryUserRepo) FindByID(_ context.Context, id string) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.users[id]
	if !ok {
		return domain.User{}, anvilerrors.NotFound(fmt.Sprintf("user %q not found", id))
	}
	return u, nil
}

// RegisterModule wires the Users bounded context into the app Bus and Router.
func RegisterModule(b *bus.Bus, router *http.Router) {
	repo := NewMemoryUserRepo()
	h := application.NewHandlers(repo)
	bus.Register(b, h.RegisterUser)
	bus.Register(b, h.GetUser)

	router.HandleFunc("POST /users", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		var body struct {
			Email string `json:"email"`
		}
		if err := http.DecodeJSON(r, &body); err != nil {
			http.WriteError(w, err)
			return
		}
		u, err := bus.Dispatch[application.RegisterUserCommand, domain.User](
			b, r.Context(), application.RegisterUserCommand{Email: body.Email},
		)
		if err != nil {
			http.WriteError(w, err)
			return
		}
		http.WriteJSON(w, stdhttp.StatusCreated, u)
	})

	router.HandleFunc("GET /users/{id}", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		u, err := bus.Dispatch[application.GetUserQuery, domain.User](
			b, r.Context(), application.GetUserQuery{ID: r.PathValue("id")},
		)
		if err != nil {
			http.WriteError(w, err)
			return
		}
		http.WriteJSON(w, stdhttp.StatusOK, u)
	})
}

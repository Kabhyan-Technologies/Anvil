package infrastructure

import (
	stdhttp "net/http"

	"github.com/Kabhyan-Technologies/Anvil/adapters/driving/http"
	"github.com/Kabhyan-Technologies/Anvil/core/bus"
	"github.com/Kabhyan-Technologies/Anvil/examples/minimal/internal/application"
	"github.com/Kabhyan-Technologies/Anvil/examples/minimal/internal/domain"
)

// ItemController is a thin HTTP driving adapter that translates HTTP requests
// into Bus Commands and Queries.
type ItemController struct {
	bus *bus.Bus
}

// NewItemController constructs an ItemController bound to the use-case Bus.
func NewItemController(b *bus.Bus) *ItemController {
	return &ItemController{bus: b}
}

// RegisterRoutes mounts the item endpoints on the Router.
func (c *ItemController) RegisterRoutes(r *http.Router) {
	r.HandleFunc("POST /items", c.create)
	r.HandleFunc("GET /items", c.list)
	r.HandleFunc("GET /items/{id}", c.get)
}

func (c *ItemController) create(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := http.DecodeJSON(r, &body); err != nil {
		http.WriteError(w, err)
		return
	}
	item, err := bus.Dispatch[application.CreateItemCommand, domain.Item](
		c.bus,
		r.Context(),
		application.CreateItemCommand{Name: body.Name},
	)
	if err != nil {
		http.WriteError(w, err)
		return
	}
	http.WriteJSON(w, stdhttp.StatusCreated, item)
}

func (c *ItemController) get(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id := r.PathValue("id")
	item, err := bus.Dispatch[application.GetItemQuery, domain.Item](
		c.bus,
		r.Context(),
		application.GetItemQuery{ID: id},
	)
	if err != nil {
		http.WriteError(w, err)
		return
	}
	http.WriteJSON(w, stdhttp.StatusOK, item)
}

func (c *ItemController) list(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	items, err := bus.Dispatch[application.ListItemsQuery, []domain.Item](
		c.bus,
		r.Context(),
		application.ListItemsQuery{},
	)
	if err != nil {
		http.WriteError(w, err)
		return
	}
	http.WriteJSON(w, stdhttp.StatusOK, items)
}

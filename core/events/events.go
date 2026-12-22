// Package events provides a lightweight, type-safe in-process Domain Event
// dispatcher so bounded-context modules can react to each other's events
// without creating direct module-to-module coupling.
package events

import (
	"context"
	"reflect"
	"sync"
)

// Handler reacts to a published domain event.
type Handler func(ctx context.Context, event any) error

// Dispatcher publishes domain events to all subscribed handlers.
type Dispatcher struct {
	mu       sync.RWMutex
	handlers map[reflect.Type][]Handler
}

// New creates an empty event Dispatcher.
func New() *Dispatcher {
	return &Dispatcher{
		handlers: make(map[reflect.Type][]Handler),
	}
}

// Subscribe registers a strongly-typed listener for events of type E.
func Subscribe[E any](d *Dispatcher, fn func(context.Context, E) error) {
	var zero E
	t := reflect.TypeOf(zero)
	if t == nil {
		panic("events: cannot subscribe to nil interface event type")
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	d.handlers[t] = append(d.handlers[t], func(ctx context.Context, raw any) error {
		return fn(ctx, raw.(E))
	})
}

// Publish dispatches event to all subscribers registered for its concrete type.
// Stops and returns the first error encountered.
func Publish[E any](d *Dispatcher, ctx context.Context, event E) error {
	t := reflect.TypeOf(event)

	d.mu.RLock()
	subs := append([]Handler(nil), d.handlers[t]...)
	d.mu.RUnlock()

	for _, fn := range subs {
		if err := fn(ctx, event); err != nil {
			return err
		}
	}
	return nil
}

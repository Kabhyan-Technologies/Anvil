// Package bus provides a type-safe, zero-reflection Command/Query Bus
// with composable middleware.
//
// Driving adapters (HTTP, CGI, CLI, Queue workers) all dispatch use cases
// through the same Bus, guaranteeing consistent logging, recovery, validation,
// authorization, and transaction behavior everywhere.
package bus

import (
	"context"
	"fmt"
	"reflect"
	"sync"
)

// Handler handles a request of any registered type and returns a response or error.
type Handler func(ctx context.Context, req any) (any, error)

// Middleware wraps a Handler with cross-cutting behavior.
type Middleware func(next Handler) Handler

// Bus dispatches typed commands and queries to their registered handlers
// through a composable middleware chain.
type Bus struct {
	mu          sync.RWMutex
	handlers    map[reflect.Type]Handler
	middlewares []Middleware
}

// New creates an empty Bus with optional global middlewares executed in order.
func New(middlewares ...Middleware) *Bus {
	return &Bus{
		handlers:    make(map[reflect.Type]Handler),
		middlewares: append([]Middleware(nil), middlewares...),
	}
}

// Use appends global middleware to the Bus. Call before serving requests.
func (b *Bus) Use(middlewares ...Middleware) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.middlewares = append(b.middlewares, middlewares...)
}

// Register binds a strongly-typed handler function for request type Req.
// Panics if a handler is already registered for Req so miswiring fails fast.
func Register[Req any, Res any](b *Bus, fn func(context.Context, Req) (Res, error)) {
	var zero Req
	reqType := reflect.TypeOf(zero)
	if reqType == nil {
		panic("bus: cannot register nil interface request type")
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	if _, exists := b.handlers[reqType]; exists {
		panic(fmt.Sprintf("bus: handler already registered for %s", reqType.String()))
	}

	b.handlers[reqType] = func(ctx context.Context, raw any) (any, error) {
		req, ok := raw.(Req)
		if !ok {
			return nil, fmt.Errorf("bus: expected request type %s, got %T", reqType.String(), raw)
		}
		return fn(ctx, req)
	}
}

// Dispatch invokes the registered handler for req through the middleware chain.
func Dispatch[Req any, Res any](b *Bus, ctx context.Context, req Req) (Res, error) {
	var zero Res
	reqType := reflect.TypeOf(req)

	b.mu.RLock()
	h, ok := b.handlers[reqType]
	mws := append([]Middleware(nil), b.middlewares...)
	b.mu.RUnlock()

	if !ok {
		return zero, fmt.Errorf("bus: no handler registered for %s", reqType.String())
	}

	// Build chain from last to first so middlewares run in registration order.
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}

	out, err := h(ctx, req)
	if err != nil {
		return zero, err
	}
	if out == nil {
		return zero, nil
	}
	res, ok := out.(Res)
	if !ok {
		return zero, fmt.Errorf("bus: handler for %s returned %T, expected %T", reqType.String(), out, zero)
	}
	return res, nil
}

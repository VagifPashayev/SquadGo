// Package events provides a type-safe, in-process publish/subscribe event bus.
//
// Subscribers register typed handlers via [Subscribe]; publishers emit any value
// via [Publish]. The bus dispatches synchronously within Publish, so handlers
// must not block for long or Publish will stall the event loop.
package events

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
)

type handlerFunc func(context.Context, any) error

// Bus is an in-process event dispatcher keyed by Go type.
// Zero value is not usable; create with [New].
type Bus struct {
	mu       sync.RWMutex
	handlers map[reflect.Type][]handlerFunc
}

// New returns a new empty Bus.
func New() *Bus {
	return &Bus{
		handlers: make(map[reflect.Type][]handlerFunc),
	}
}

// Subscribe registers a typed handler for events of type T.
// The handler is called synchronously inside every [Publish] call that emits a T.
// Multiple handlers for the same T are all called in registration order.
func Subscribe[T any](bus *Bus, handler func(context.Context, T) error) {
	eventType := reflect.TypeFor[T]()

	bus.mu.Lock()
	defer bus.mu.Unlock()

	bus.handlers[eventType] = append(bus.handlers[eventType], func(ctx context.Context, event any) error {
		typed, ok := event.(T)
		if !ok {
			return fmt.Errorf("event type mismatch: expected %v, got %T", eventType, event)
		}
		return handler(ctx, typed)
	})
}

// Publish dispatches event to all handlers registered for its concrete type.
// Errors from individual handlers are collected and joined; all handlers are
// called regardless of earlier errors.
func Publish(ctx context.Context, bus *Bus, event any) error {
	if event == nil {
		return errors.New("event is nil")
	}

	eventType := reflect.TypeOf(event)

	bus.mu.RLock()
	handlers := append([]handlerFunc(nil), bus.handlers[eventType]...)
	bus.mu.RUnlock()

	var errs []error
	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

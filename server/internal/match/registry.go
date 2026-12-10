package match

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// MessageHandler processes the body of a protocol message for one room.
type MessageHandler func(context.Context, *Room, json.RawMessage) (json.RawMessage, error)

// Registry maps protocol message types to handlers independently of the command loop.
type Registry struct {
	mu       sync.RWMutex
	handlers map[string]MessageHandler
}

func NewRegistry() *Registry {
	return &Registry{handlers: make(map[string]MessageHandler)}
}

func (registry *Registry) Register(messageType string, handler MessageHandler) error {
	messageType = strings.TrimSpace(messageType)
	if messageType == "" {
		return fmt.Errorf("el tipo del mensaje no puede estar vacío")
	}
	if handler == nil {
		return fmt.Errorf("el manejador no puede ser nil")
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if _, exists := registry.handlers[messageType]; exists {
		return fmt.Errorf("ya existe un manejador para %q", messageType)
	}
	registry.handlers[messageType] = handler
	return nil
}

func (registry *Registry) Dispatch(ctx context.Context, room *Room, envelope Envelope) (json.RawMessage, error) {
	registry.mu.RLock()
	handler := registry.handlers[envelope.Type]
	registry.mu.RUnlock()
	if handler == nil {
		return nil, fmt.Errorf("tipo de mensaje no registrado: %q", envelope.Type)
	}
	return handler(ctx, room, envelope.Body)
}

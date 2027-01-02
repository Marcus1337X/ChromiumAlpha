// Package timeout defines the shared deadline for browser operations.
package timeout

import (
	"context"
	"time"
)

// Default applies per operation, excluding user pauses and intentional delays.
const Default = 30 * time.Second

const NodeDefault = 15 * time.Second

type limitKey struct{}

// WithLimit scopes the timeout to a single operation, never to the live tab.
func WithLimit(ctx context.Context, d time.Duration) context.Context {
	if ctx == nil {
		return nil
	}
	return context.WithValue(ctx, limitKey{}, d)
}

func Limit(ctx context.Context) time.Duration {
	if d, ok := ctx.Value(limitKey{}).(time.Duration); ok {
		return d
	}
	return Default
}

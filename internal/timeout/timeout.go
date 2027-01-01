// Package timeout defines the shared deadline for browser operations.
package timeout

import "time"

// Default applies per operation, excluding user pauses and intentional delays.
const Default = 30 * time.Second

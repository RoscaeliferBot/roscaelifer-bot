// Package safe protects gateway listeners from panics.
package safe

import (
	"log/slog"
	"runtime/debug"
)

// EventHandler wraps a gateway event listener to recover from panics and log errors.
func EventHandler[E any](logger *slog.Logger, name string, fn func(e E) error) func(e E) {
	return func(e E) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("gateway event panicked",
					slog.String("event", name),
					slog.Any("panic", r),
					slog.String("stack", string(debug.Stack())),
				)
			}
		}()

		if err := fn(e); err != nil {
			logger.Error("gateway event failed",
				slog.String("event", name),
				slog.Any("error", err),
			)
		}
	}
}

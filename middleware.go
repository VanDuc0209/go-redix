package redix

import "context"

// CommandInfo holds metadata about a Redis command being executed.
// It is passed through the middleware chain for inspection and modification.
type CommandInfo struct {
	// Ctx is the context for the command execution.
	Ctx context.Context

	// Cmd is the Redis command name (e.g., "GET", "SET").
	Cmd string

	// Args contains all command arguments including the command name.
	Args []interface{}

	// IsRead indicates whether this is a read-only command.
	IsRead bool
}

// Result holds the outcome of a Redis command execution.
type Result struct {
	// Val is the result value (nil if error occurred).
	Val interface{}

	// Err is the error from command execution (nil on success).
	Err error
}

// Handler is a function that executes a Redis command and returns a result.
type Handler func(info *CommandInfo) *Result

// Middleware is a function that wraps a Handler to add behavior before/after
// command execution. Middlewares are composed in a chain.
//
// Example:
//
//	func LoggingMiddleware(next redix.Handler) redix.Handler {
//	    return func(info *redix.CommandInfo) *redix.Result {
//	        start := time.Now()
//	        result := next(info)
//	        log.Printf("cmd=%s duration=%v err=%v", info.Cmd, time.Since(start), result.Err)
//	        return result
//	    }
//	}
type Middleware func(next Handler) Handler

// Chain composes multiple middlewares into a single Middleware.
// Middlewares are applied in the order provided: the first middleware
// in the list is the outermost wrapper.
//
// Example: Chain(logging, metrics, retry) produces:
//
//	logging → metrics → retry → actual handler
func Chain(middlewares ...Middleware) Middleware {
	return func(next Handler) Handler {
		// Apply in reverse order so the first middleware is outermost.
		for i := len(middlewares) - 1; i >= 0; i-- {
			next = middlewares[i](next)
		}
		return next
	}
}

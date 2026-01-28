package server

import "context"

// Module is implemented by every plugin.
// Setup is called once during [Server.Run], before the event loop starts.
// Plugins use Setup to subscribe to events and register commands.
type Module interface {
	// Name returns a human-readable plugin name used in logs.
	Name() string

	// Setup initialises the plugin against the given server.
	// Returning a non-nil error aborts server startup.
	Setup(ctx context.Context, srv *Server) error
}

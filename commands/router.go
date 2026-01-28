// Package commands provides a chat command router for Squad servers.
//
// Commands are triggered by chat messages that begin with the configured prefix
// (default "!"). The Router dispatches the message to the matching Command handler.
package commands

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/VagifPashayev/squadgo/model"
)

// Host is the interface that the Server exposes to command handlers.
// Plugins receive a Host via [Context.Host].
type Host interface {
	ID() string
	ForceTeamChange(ctx context.Context, steamID string) error
	KickPlayer(ctx context.Context, steamID, reason string) error
	BanPlayer(ctx context.Context, steamID, duration, reason string) error
	EndMatch(ctx context.Context) error
	WarnPlayer(ctx context.Context, steamID, message string) error
	Broadcast(ctx context.Context, message string) error
	LookupPlayer(steamID string) (model.Player, bool)
	Snapshot() model.ServerSnapshot
	Logger() *slog.Logger
	Now() time.Time
}

// Command is a single chat command that can be registered with the Router.
type Command interface {
	// Name returns a human-readable label used in logs and metrics.
	Name() string

	// Aliases returns the command words (without prefix) that trigger this command.
	// At least one alias is required. Matching is case-insensitive.
	Aliases() []string

	// Handle processes the command. The context is the server's run context.
	Handle(context.Context, Context) error
}

// Context is passed to every Command handler.
type Context struct {
	Command string            // The exact alias that matched (lowercase, without prefix)
	Host    Host              // The server that dispatched this command
	Message model.ChatMessage // The original chat message
	Args    string            // Everything after the command word, trimmed
}

// Router dispatches chat messages to registered commands.
type Router struct {
	prefix  string
	host    Host
	entries map[string]Command
}

// NewRouter creates a router with the given command prefix and host.
// If prefix is empty, "!" is used.
func NewRouter(prefix string, host Host) *Router {
	if prefix == "" {
		prefix = "!"
	}
	return &Router{prefix: prefix, host: host, entries: make(map[string]Command)}
}

// Register adds a command to the router.
// Returns an error if the command is nil, has no aliases, or an alias is already taken.
func (r *Router) Register(command Command) error {
	if command == nil {
		return fmt.Errorf("command is nil")
	}
	aliases := command.Aliases()
	if len(aliases) == 0 {
		return fmt.Errorf("command %q has no aliases", command.Name())
	}
	for _, alias := range aliases {
		key := strings.ToLower(strings.TrimSpace(alias))
		if key == "" {
			return fmt.Errorf("command %q has an empty alias", command.Name())
		}
		if existing, exists := r.entries[key]; exists {
			return fmt.Errorf("alias %q already registered by %q", key, existing.Name())
		}
		r.entries[key] = command
	}
	return nil
}

// Dispatch tries to parse a command from the message and call the matching handler.
// Returns nil if the message is not a command or if no matching command is registered.
func (r *Router) Dispatch(ctx context.Context, message model.ChatMessage) error {
	name, args, ok := Parse(r.prefix, message.Text)
	if !ok {
		return nil
	}
	command, exists := r.entries[name]
	if !exists {
		r.host.Logger().Debug("unknown chat command", "command", name)
		return nil
	}
	startedAt := time.Now()
	err := command.Handle(ctx, Context{Command: name, Host: r.host, Message: message, Args: args})
	r.host.Logger().Debug("command handled", "command", command.Name(), "duration", time.Since(startedAt), "error", err)
	return err
}

// Parse splits a prefixed chat string into (name, args, ok).
// Returns ok=false if the text does not start with the prefix or is empty.
func Parse(prefix, text string) (name string, args string, ok bool) {
	clean := strings.TrimSpace(text)
	if clean == "" || !strings.HasPrefix(clean, prefix) {
		return "", "", false
	}
	rest := strings.TrimSpace(strings.TrimPrefix(clean, prefix))
	if rest == "" {
		return "", "", false
	}
	parts := strings.Fields(rest)
	if len(parts) == 0 {
		return "", "", false
	}
	name = strings.ToLower(parts[0])
	if len(parts) > 1 {
		args = strings.Join(parts[1:], " ")
	}
	return name, args, true
}

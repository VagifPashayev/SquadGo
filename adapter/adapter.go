package adapter

import "context"

// ConnectionState reports the current connection status of an adapter.
type ConnectionState struct {
	Connected bool
}

// ServerAdapter is the interface that every game server backend must implement.
// The Squad adapter is the reference implementation; other games can be added by
// satisfying this interface.
type ServerAdapter interface {
	// Events returns a channel that delivers all raw events emitted by the server.
	// The channel is written by background goroutines started inside Events();
	// callers must consume it continuously to avoid dropping events.
	Events(ctx context.Context) (<-chan any, error)

	// ConnectionState reports whether the adapter currently has an active RCON connection.
	ConnectionState() ConnectionState

	// ForceTeamChange moves the player identified by steamID to the opposite team.
	ForceTeamChange(ctx context.Context, steamID string) error

	// DisbandSquad removes the squad identified by (teamID, squadID).
	DisbandSquad(ctx context.Context, teamID, squadID string) error

	// KickPlayer removes the player identified by steamID from the server.
	KickPlayer(ctx context.Context, steamID, reason string) error

	// BanPlayer bans the player identified by steamID for duration (e.g. "0" = permanent, "1d" = one day).
	BanPlayer(ctx context.Context, steamID, duration, reason string) error

	// EndMatch ends the current match immediately.
	EndMatch(ctx context.Context) error

	// WarnPlayer sends a private warning message to the player identified by steamID.
	WarnPlayer(ctx context.Context, steamID, message string) error

	// Broadcast sends a server-wide broadcast message visible to all players.
	Broadcast(ctx context.Context, message string) error
}

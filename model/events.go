package model

import "time"

// The following events are derived by the Server runtime from comparing
// successive PlayersSnapshot and SquadsSnapshot polls.

// PlayersUpdated is published on every players poll, carrying the current roster.
type PlayersUpdated struct {
	Players    []Player
	CapturedAt time.Time
}

// PlayerConnected is published when a player appears in a new snapshot but was
// absent from the previous one.
type PlayerConnected struct {
	Player     Player
	CapturedAt time.Time
}

// PlayerDisconnected is published when a player was present in the previous
// snapshot but is absent from the new one.
type PlayerDisconnected struct {
	Player     Player
	CapturedAt time.Time
}

// PlayerTeamChanged is published when a player's TeamID differs between polls.
type PlayerTeamChanged struct {
	Player     Player
	OldTeamID  string
	NewTeamID  string
	CapturedAt time.Time
}

// PlayerSquadChanged is published when a player's SquadID differs between polls.
type PlayerSquadChanged struct {
	Player     Player
	OldSquadID string
	NewSquadID string
	CapturedAt time.Time
}

// PlayerRoleChanged is published when a player's Role differs between polls.
type PlayerRoleChanged struct {
	Player     Player
	OldRole    string
	NewRole    string
	CapturedAt time.Time
}

// PlayerLeaderChanged is published when a player's IsLeader flag differs between polls.
type PlayerLeaderChanged struct {
	Player     Player
	OldRole    string
	NewRole    string
	OldLeader  bool
	NewLeader  bool
	CapturedAt time.Time
}

// SquadCreated is published when a new squad appears in a SquadsSnapshot that
// was not present in the previous snapshot.
type SquadCreated struct {
	Squad      Squad
	CapturedAt time.Time
}

// NewGame is published by the Server runtime when it detects that the layer in
// ShowServerInfo has changed between polls, indicating a new round has started.
type NewGame struct {
	ServerInfo ServerInfo
	CapturedAt time.Time
}

// Package model defines all data structures shared across SquadGo packages.
package model

import "time"

// Player represents a single player as returned by the RCON ListPlayers command.
type Player struct {
	PlayerID         string // In-game numeric ID (changes every session)
	EOSID            string // Epic Online Services ID (stable)
	SteamID          string // Steam64 ID (stable)
	IP               string // IP address (populated from log events)
	PlayerController string // Unreal Engine controller path
	Name             string // Current display name
	TeamID           string // "1" or "2"
	SquadID          string // Squad number within the team, empty if unassigned
	Role             string // Current role/kit classname
	IsLeader         bool   // Whether the player is a squad leader
	Possess          string // Currently possessed pawn classname (from log)
}

// Squad represents a single squad as returned by the RCON ListSquads command.
type Squad struct {
	SquadID        string
	SquadName      string
	Size           string
	Locked         string
	CreatorName    string
	CreatorEOSID   string
	CreatorSteamID string
	TeamID         string
	TeamName       string
}

// ChatMessage is a chat line received from the RCON live stream.
type ChatMessage struct {
	SteamID string    // Sender Steam64 ID
	Name    string    // Sender display name
	Channel string    // "ChatAll", "ChatTeam", "ChatSquad", "ChatAdmin"
	Text    string    // Message body
	SentAt  time.Time // Wall-clock time of receipt
}

// PlayersSnapshot is emitted on every successful ListPlayers RCON poll.
type PlayersSnapshot struct {
	Players    []Player
	CapturedAt time.Time
}

// SquadsSnapshot is emitted on every successful ListSquads RCON poll.
type SquadsSnapshot struct {
	Squads     []Squad
	CapturedAt time.Time
}

// CurrentMap is emitted on every successful ShowCurrentMap RCON poll.
type CurrentMap struct {
	Level      string
	Layer      string
	CapturedAt time.Time
}

// NextMap is emitted on every successful ShowNextMap RCON poll.
type NextMap struct {
	Level      string
	Layer      string
	CapturedAt time.Time
}

// ServerInfo is emitted on every successful ShowServerInfo RCON poll.
type ServerInfo struct {
	ServerName       string
	MaxPlayers       int
	PublicQueueLimit int
	ReserveSlots     int
	PlayerCount      int
	A2SPlayerCount   int
	PublicQueue      int
	ReserveQueue     int
	CurrentLayer     string
	NextLayer        string
	TeamOne          string
	TeamTwo          string
	MatchTimeout     int
	MatchStartTime   int
	GameVersion      string
	CapturedAt       time.Time
}

// ServerSnapshot is an atomic read of all live server state.
// Returned by [server.Server.Snapshot].
type ServerSnapshot struct {
	Players        []Player
	Squads         []Squad
	CurrentMap     CurrentMap
	NextMap        NextMap
	ServerInfo     ServerInfo
	ServerTickRate ServerTickRate
	MatchState     MatchStateChanged
	FactionVote    FactionVoteWillStart
}

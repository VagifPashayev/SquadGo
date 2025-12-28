package model

import "time"

// The following types are parsed from Squad dedicated server log lines.
// Each carries the Raw log line and a ChainID (the Unreal frame counter) that
// can correlate multiple log entries to the same engine tick.

// AdminBroadcast is emitted when an admin issues a broadcast command.
type AdminBroadcast struct {
	Raw        string
	ChainID    string
	Message    string
	From       string
	CapturedAt time.Time
}

// LogNewGame is emitted when the world brings up a new map.
type LogNewGame struct {
	Raw            string
	ChainID        string
	DLC            string
	MapClassname   string
	LayerClassname string
	CapturedAt     time.Time
}

// MatchStateChanged is emitted on every game state transition
// (e.g. WaitingToStart → InProgress → WaitingPostMatch).
type MatchStateChanged struct {
	Raw        string
	ChainID    string
	FromState  string
	ToState    string
	CapturedAt time.Time
}

// FactionVoteWillStart is emitted when the server announces an upcoming faction vote.
type FactionVoteWillStart struct {
	Raw         string
	ChainID     string
	StartsInSec int
	CapturedAt  time.Time
}

// PlayerDamaged is emitted when any player takes damage.
type PlayerDamaged struct {
	Raw                string
	ChainID            string
	VictimName         string
	Damage             float64
	AttackerName       string
	AttackerEOSID      string
	AttackerSteamID    string
	AttackerController string
	Weapon             string
	CapturedAt         time.Time
}

// PlayerWounded is emitted when a player is downed (incapacitated).
type PlayerWounded struct {
	Raw                      string
	ChainID                  string
	VictimName               string
	Damage                   float64
	AttackerPlayerController string
	AttackerEOSID            string
	AttackerSteamID          string
	Weapon                   string
	CapturedAt               time.Time
}

// PlayerDied is emitted when a player is killed (final death, not down).
type PlayerDied struct {
	Raw                      string
	ChainID                  string
	VictimName               string
	Damage                   float64
	AttackerPlayerController string
	AttackerEOSID            string
	AttackerSteamID          string
	Weapon                   string
	CapturedAt               time.Time
}

// PlayerRevived is emitted when a medic revives a downed player.
type PlayerRevived struct {
	Raw            string
	ChainID        string
	ReviverName    string
	ReviverEOSID   string
	ReviverSteamID string
	VictimName     string
	VictimEOSID    string
	VictimSteamID  string
	CapturedAt     time.Time
}

// PlayerPossessed is emitted when a player controller takes control of a pawn.
type PlayerPossessed struct {
	Raw              string
	ChainID          string
	Name             string
	EOSID            string
	SteamID          string
	PossessClassname string
	Pawn             string
	CapturedAt       time.Time
}

// PlayerUnpossessed is emitted when a player controller releases its pawn.
type PlayerUnpossessed struct {
	Raw        string
	ChainID    string
	Name       string
	EOSID      string
	SteamID    string
	CapturedAt time.Time
}

// PlayerSuicide is emitted when a player kills themselves.
type PlayerSuicide struct {
	Raw        string
	ChainID    string
	Name       string
	CapturedAt time.Time
}

// RoundEnded is emitted when match state transitions from InProgress to WaitingPostMatch.
type RoundEnded struct {
	Raw        string
	ChainID    string
	CapturedAt time.Time
}

// RoundTickets is emitted at end-of-round reporting final ticket counts.
type RoundTickets struct {
	Raw        string
	ChainID    string
	Team       int
	Subfaction string
	Faction    string
	Action     string
	Tickets    int
	Layer      string
	Level      string
	CapturedAt time.Time
}

// RoundWinner is emitted when the game determines the winning team.
type RoundWinner struct {
	Raw        string
	ChainID    string
	Winner     string
	Layer      string
	CapturedAt time.Time
}

// LogSquadCreated is emitted from the log when a player creates a squad.
// Complements the poll-derived [SquadCreated] event with extra identity fields.
type LogSquadCreated struct {
	Raw        string
	ChainID    string
	Name       string
	EOSID      string
	SteamID    string
	SquadID    string
	SquadName  string
	TeamName   string
	CapturedAt time.Time
}

// VehicleDamaged is emitted when a vehicle takes damage.
type VehicleDamaged struct {
	Raw             string
	ChainID         string
	VictimVehicle   string
	Damage          float64
	AttackerVehicle string
	AttackerName    string
	AttackerEOSID   string
	AttackerSteamID string
	HealthRemaining string
	CapturedAt      time.Time
}

// DeployableDamaged is emitted when a deployable (FOB, HAB, etc.) takes damage.
type DeployableDamaged struct {
	Raw             string
	ChainID         string
	Deployable      string
	Damage          float64
	Weapon          string
	PlayerName      string
	DamageType      string
	HealthRemaining string
	CapturedAt      time.Time
}

// ExplosiveDamaged is emitted when an explosion deals area damage.
type ExplosiveDamaged struct {
	Raw               string
	ChainID           string
	HitActor          string
	DamageCauser      string
	DamageInstigator  string
	ExplosionLocation string
	CapturedAt        time.Time
}

// ServerTickRate is emitted periodically with the server's current TPS.
type ServerTickRate struct {
	Raw        string
	ChainID    string
	TickRate   float64
	CapturedAt time.Time
}

// SatConfigHook is emitted when the SAT anti-cheat system flags a player.
type SatConfigHook struct {
	Raw        string
	ChainID    string
	PlayerName string
	CheatType  string
	CapturedAt time.Time
}

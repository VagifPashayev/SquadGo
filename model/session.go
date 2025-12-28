package model

import "time"

// PlayerSessionOpened is emitted from the Squad log when a player completes
// the login handshake. It carries the IP address and PlayerController path that
// RCON ListPlayers does not expose directly.
type PlayerSessionOpened struct {
	Raw              string
	ChainID          string
	SteamID          string
	EOSID            string
	PlayerController string
	IP               string
	CapturedAt       time.Time
}

// PlayerSessionClosed is emitted from the Squad log when a player's network
// connection is torn down. It can be used to detect disconnects earlier than
// the next ListPlayers poll.
type PlayerSessionClosed struct {
	Raw              string
	ChainID          string
	EOSID            string
	PlayerController string
	IP               string
	CapturedAt       time.Time
}

// Package game provides utilities for computing derived events from server state changes.
package game

import (
	"time"

	"github.com/VagifPashayev/squadgo/model"
)

// PlayerEvents compares two consecutive player rosters and returns a slice of
// derived events: [model.PlayerConnected], [model.PlayerDisconnected],
// [model.PlayerTeamChanged], [model.PlayerSquadChanged],
// [model.PlayerRoleChanged], and [model.PlayerLeaderChanged].
func PlayerEvents(before, after []model.Player, capturedAt time.Time) []any {
	beforeByID := make(map[string]model.Player, len(before))
	for _, p := range before {
		beforeByID[p.SteamID] = p
	}

	afterByID := make(map[string]model.Player, len(after))
	events := make([]any, 0)

	for _, p := range after {
		afterByID[p.SteamID] = p
		prev, exists := beforeByID[p.SteamID]
		if !exists {
			events = append(events, model.PlayerConnected{Player: p, CapturedAt: capturedAt})
			continue
		}
		if p.TeamID != prev.TeamID {
			events = append(events, model.PlayerTeamChanged{Player: p, OldTeamID: prev.TeamID, NewTeamID: p.TeamID, CapturedAt: capturedAt})
		}
		if p.SquadID != prev.SquadID {
			events = append(events, model.PlayerSquadChanged{Player: p, OldSquadID: prev.SquadID, NewSquadID: p.SquadID, CapturedAt: capturedAt})
		}
		if p.Role != prev.Role {
			events = append(events, model.PlayerRoleChanged{Player: p, OldRole: prev.Role, NewRole: p.Role, CapturedAt: capturedAt})
		}
		if p.IsLeader != prev.IsLeader {
			events = append(events, model.PlayerLeaderChanged{Player: p, OldRole: prev.Role, NewRole: p.Role, OldLeader: prev.IsLeader, NewLeader: p.IsLeader, CapturedAt: capturedAt})
		}
	}

	for _, p := range before {
		if _, exists := afterByID[p.SteamID]; !exists {
			events = append(events, model.PlayerDisconnected{Player: p, CapturedAt: capturedAt})
		}
	}

	return events
}

// SquadEvents compares two squad rosters and returns [model.SquadCreated] events
// for squads that appear in after but not in before.
func SquadEvents(before, after []model.Squad, capturedAt time.Time) []any {
	beforeByKey := make(map[string]model.Squad, len(before))
	for _, s := range before {
		beforeByKey[squadKey(s)] = s
	}

	events := make([]any, 0)
	for _, s := range after {
		if _, exists := beforeByKey[squadKey(s)]; !exists {
			events = append(events, model.SquadCreated{Squad: s, CapturedAt: capturedAt})
		}
	}
	return events
}

func squadKey(s model.Squad) string {
	return s.TeamID + ":" + s.SquadID
}

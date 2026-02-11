// Package teamkillwarn is an example SquadGo plugin that automatically warns
// players who team-kill by checking whether the attacker and victim belong to
// the same team at the time of the kill event.
//
// This plugin requires log tailing (LogFilePath must be set in adapter Options)
// because team-kill events come from SquadGame.log, not RCON.
package teamkillwarn

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/VagifPashayev/squadgo/events"
	"github.com/VagifPashayev/squadgo/model"
	"github.com/VagifPashayev/squadgo/server"
)

// Config holds the plugin configuration.
type Config struct {
	// WarnMessage is sent to the team-killer. Use %s for the victim's name.
	WarnMessage string
}

// Plugin warns players who commit team kills.
type Plugin struct {
	cfg    Config
	logger *slog.Logger
}

// New creates a team-kill warn plugin.
func New(cfg Config, logger *slog.Logger) *Plugin {
	if cfg.WarnMessage == "" {
		cfg.WarnMessage = "You team-killed %s. Please be careful!"
	}
	return &Plugin{cfg: cfg, logger: logger}
}

func (p *Plugin) Name() string { return "teamkillwarn" }

func (p *Plugin) Setup(_ context.Context, srv *server.Server) error {
	events.Subscribe(srv.Bus(), func(ctx context.Context, e model.PlayerDied) error {
		// PlayerDied carries the attacker's SteamID and the victim's name.
		// We use the live state to check team membership.
		if e.AttackerSteamID == "" {
			return nil
		}

		snapshot := srv.Snapshot()

		var attackerTeam, victimTeam string
		for _, p := range snapshot.Players {
			if p.SteamID == e.AttackerSteamID {
				attackerTeam = p.TeamID
			}
			if p.Name == e.VictimName {
				victimTeam = p.TeamID
			}
		}

		if attackerTeam == "" || victimTeam == "" || attackerTeam != victimTeam {
			return nil // not a team kill, or players not found in snapshot
		}

		msg := fmt.Sprintf(p.cfg.WarnMessage, e.VictimName)
		p.logger.Info("team kill detected",
			"attacker_steam_id", e.AttackerSteamID,
			"victim_name", e.VictimName,
			"weapon", e.Weapon,
		)
		return srv.WarnPlayer(ctx, e.AttackerSteamID, msg)
	})
	return nil
}

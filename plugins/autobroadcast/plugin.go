// Package autobroadcast is an example SquadGo plugin that sends periodic
// broadcast messages to all players on a configurable interval.
package autobroadcast

import (
	"context"
	"log/slog"
	"time"

	"github.com/VagifPashayev/squadgo/server"
)

// Config holds the plugin configuration.
type Config struct {
	// Interval between broadcasts. Default: 5 minutes.
	Interval time.Duration

	// Messages are sent in round-robin order.
	Messages []string
}

// Plugin sends rotating broadcast messages on a timer.
type Plugin struct {
	cfg    Config
	logger *slog.Logger
}

// New creates an auto-broadcast plugin.
func New(cfg Config, logger *slog.Logger) *Plugin {
	if cfg.Interval <= 0 {
		cfg.Interval = 5 * time.Minute
	}
	return &Plugin{cfg: cfg, logger: logger}
}

func (p *Plugin) Name() string { return "autobroadcast" }

func (p *Plugin) Setup(ctx context.Context, srv *server.Server) error {
	if len(p.cfg.Messages) == 0 {
		p.logger.Warn("autobroadcast: no messages configured, plugin is a no-op")
		return nil
	}

	go p.run(ctx, srv)
	return nil
}

func (p *Plugin) run(ctx context.Context, srv *server.Server) {
	ticker := time.NewTicker(p.cfg.Interval)
	defer ticker.Stop()

	index := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			msg := p.cfg.Messages[index%len(p.cfg.Messages)]
			index++
			if err := srv.Broadcast(ctx, msg); err != nil {
				p.logger.Warn("autobroadcast: failed to send broadcast", "error", err)
			}
		}
	}
}

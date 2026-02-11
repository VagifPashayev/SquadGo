// Package chatlogger is an example SquadGo plugin that logs every chat message
// to the server's structured logger.
package chatlogger

import (
	"context"
	"log/slog"

	"github.com/VagifPashayev/squadgo/events"
	"github.com/VagifPashayev/squadgo/model"
	"github.com/VagifPashayev/squadgo/server"
)

// Plugin logs all chat messages.
type Plugin struct {
	logger *slog.Logger
}

// New creates a chat logger plugin.
func New(logger *slog.Logger) *Plugin {
	return &Plugin{logger: logger}
}

func (p *Plugin) Name() string { return "chatlogger" }

func (p *Plugin) Setup(_ context.Context, srv *server.Server) error {
	events.Subscribe(srv.Bus(), func(ctx context.Context, msg model.ChatMessage) error {
		p.logger.Info("chat",
			"channel", msg.Channel,
			"steam_id", msg.SteamID,
			"name", msg.Name,
			"text", msg.Text,
		)
		return nil
	})
	return nil
}

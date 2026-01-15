// Package squad implements a [adapter.ServerAdapter] for Squad dedicated servers.
//
// It connects via Source RCON for commands and live chat, polls standard RCON
// commands (ListPlayers, ListSquads, ShowCurrentMap, ShowNextMap, ShowServerInfo)
// on configurable intervals, and optionally tails SquadGame.log for detailed
// combat and session events that RCON does not expose.
package squad

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/VagifPashayev/squadgo/adapter"
)

// Adapter is the Squad RCON + log adapter. Create with [New].
type Adapter struct {
	logger    *slog.Logger
	options   resolvedOptions
	events    chan any
	client    *client
	startOnce sync.Once
	startErr  error
}

// New creates a Squad adapter from the given options.
// Returns an error if the options are invalid (missing host, port, or password).
func New(opts Options, logger *slog.Logger) (adapter.ServerAdapter, error) {
	resolved, err := opts.resolve()
	if err != nil {
		return nil, fmt.Errorf("squad adapter options: %w", err)
	}

	events := make(chan any, 128)
	a := &Adapter{
		logger:  logger.With("adapter", "squad"),
		options: resolved,
		events:  events,
	}
	a.client = newClient(resolved, a.logger, a.emit)
	return a, nil
}

// Events starts the RCON client and (if LogFilePath is set) the log tailer,
// then returns the event channel. Calling Events more than once returns the
// same channel; background goroutines are started exactly once.
func (a *Adapter) Events(ctx context.Context) (<-chan any, error) {
	a.startOnce.Do(func() {
		go func() {
			if err := a.client.run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				a.logger.Error("squad rcon client stopped", "error", err)
			}
		}()

		if a.options.logFilePath != "" {
			go func() {
				tailer := newLogTailer(
					a.options.logFilePath,
					a.options.logPollInterval,
					a.logger.With("stream", "logs"),
					a.emit,
				)
				if err := tailer.run(ctx); err != nil && !errors.Is(err, context.Canceled) {
					a.logger.Warn("squad log tailer stopped", "error", err)
				}
			}()
		}

		go a.poll(ctx, a.options.playersPollInterval, "players", func(ctx context.Context) (any, error) {
			return a.client.listPlayers(ctx)
		})
		go a.poll(ctx, a.options.squadsPollInterval, "squads", func(ctx context.Context) (any, error) {
			return a.client.listSquads(ctx)
		})
		go a.poll(ctx, a.options.mapsPollInterval, "current_map", func(ctx context.Context) (any, error) {
			return a.client.currentMap(ctx)
		})
		go a.poll(ctx, a.options.mapsPollInterval, "next_map", func(ctx context.Context) (any, error) {
			return a.client.nextMap(ctx)
		})
		go a.poll(ctx, a.options.serverInfoPollInterval, "server_info", func(ctx context.Context) (any, error) {
			return a.client.serverInfo(ctx)
		})
	})

	return a.events, a.startErr
}

// ConnectionState reports whether the RCON connection is currently active.
func (a *Adapter) ConnectionState() adapter.ConnectionState {
	return adapter.ConnectionState{Connected: a.client.connected()}
}

func (a *Adapter) ForceTeamChange(ctx context.Context, steamID string) error {
	_, err := a.client.execute(ctx, fmt.Sprintf("AdminForceTeamChange %s", steamID))
	return err
}

func (a *Adapter) DisbandSquad(ctx context.Context, teamID, squadID string) error {
	_, err := a.client.execute(ctx, fmt.Sprintf("AdminDisbandSquad %s %s", teamID, squadID))
	return err
}

func (a *Adapter) KickPlayer(ctx context.Context, steamID, reason string) error {
	_, err := a.client.execute(ctx, fmt.Sprintf("AdminKick %s %s", steamID, reason))
	return err
}

func (a *Adapter) BanPlayer(ctx context.Context, steamID, duration, reason string) error {
	_, err := a.client.execute(ctx, fmt.Sprintf("AdminBan %s %s %s", steamID, duration, reason))
	return err
}

func (a *Adapter) EndMatch(ctx context.Context) error {
	_, err := a.client.execute(ctx, "AdminEndMatch")
	return err
}

func (a *Adapter) WarnPlayer(ctx context.Context, steamID, message string) error {
	_, err := a.client.execute(ctx, fmt.Sprintf("AdminWarn %s %s", steamID, message))
	return err
}

func (a *Adapter) Broadcast(ctx context.Context, message string) error {
	_, err := a.client.execute(ctx, fmt.Sprintf("AdminBroadcast %s", message))
	return err
}

func (a *Adapter) emit(event any) {
	select {
	case a.events <- event:
	default:
		a.logger.Warn("dropping event: channel full")
	}
}

func (a *Adapter) poll(ctx context.Context, interval time.Duration, name string, fetch func(context.Context) (any, error)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if event, err := fetch(ctx); err == nil {
			a.emit(event)
		} else if ctx.Err() == nil {
			a.logger.Debug("poll failed", "poller", name, "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

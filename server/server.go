// Package server provides the Squad server runtime.
//
// A Server connects an [adapter.ServerAdapter] to a set of [Module] plugins via
// a type-safe [events.Bus]. It maintains a live state snapshot of players,
// squads, maps, and server info, and routes chat commands through a
// [commands.Router].
//
// Basic usage:
//
//	adpt, _ := squad.New(squad.Options{Host: "...", Port: 21114, Password: "..."}, logger)
//	srv := server.New("server-1", "My Server", "!", adpt, logger)
//	srv.AddPlugin(myplugin.New())
//	srv.Run(ctx)
package server

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/VagifPashayev/squadgo/adapter"
	"github.com/VagifPashayev/squadgo/commands"
	"github.com/VagifPashayev/squadgo/events"
	"github.com/VagifPashayev/squadgo/game"
	"github.com/VagifPashayev/squadgo/model"
	"github.com/VagifPashayev/squadgo/state"
)

// Server is the core runtime. Create with [New].
type Server struct {
	id      string
	name    string
	logger  *slog.Logger
	adapter adapter.ServerAdapter
	state   *state.Store
	bus     *events.Bus
	router  *commands.Router
	modules []Module
	now     func() time.Time

	playersInitialized bool
	squadsInitialized  bool

	// lastLayer tracks the layer reported by ShowServerInfo to detect new rounds.
	lastLayer string
}

// New creates a Server.
//
//   - id: unique identifier for this server instance (used in logs)
//   - name: human-readable display name
//   - commandPrefix: prefix character for chat commands, e.g. "!" (empty → "!")
//   - srv: a configured ServerAdapter (e.g. from squad.New)
//   - logger: structured logger
func New(id, name, commandPrefix string, srv adapter.ServerAdapter, logger *slog.Logger) *Server {
	s := &Server{
		id:      id,
		name:    name,
		logger:  logger.With("server_id", id, "server_name", name),
		adapter: srv,
		state:   state.New(),
		bus:     events.New(),
		now:     time.Now,
	}
	s.router = commands.NewRouter(commandPrefix, s)
	return s
}

// AddPlugin registers a plugin to be set up on Run.
func (s *Server) AddPlugin(m Module) {
	if m != nil {
		s.modules = append(s.modules, m)
	}
}

// Bus returns the server's event bus.
// Plugins use this inside Setup to subscribe to events.
func (s *Server) Bus() *events.Bus {
	return s.bus
}

// Router returns the command router.
// Plugins use this inside Setup to register chat commands.
func (s *Server) Router() *commands.Router {
	return s.router
}

// Run starts the server: sets up all plugins, connects the adapter,
// and dispatches events until ctx is cancelled.
func (s *Server) Run(ctx context.Context) error {
	s.logger.Info("setting up plugins", "count", len(s.modules))
	for _, m := range s.modules {
		s.logger.Info("setting up plugin", "plugin", m.Name())
		if err := m.Setup(ctx, s); err != nil {
			return err
		}
	}

	stream, err := s.adapter.Events(ctx)
	if err != nil {
		return err
	}

	s.logger.Info("server runtime started")

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case event, ok := <-stream:
			if !ok {
				s.logger.Info("event stream closed")
				return nil
			}
			if err := s.handleEvent(ctx, event); err != nil {
				s.logger.Error("event handling error", "type", typeName(event), "error", err)
			}
		}
	}
}

// --- commands.Host implementation ---

func (s *Server) ID() string        { return s.id }
func (s *Server) Name() string      { return s.name }
func (s *Server) Logger() *slog.Logger { return s.logger }
func (s *Server) Now() time.Time    { return s.now() }

func (s *Server) ForceTeamChange(ctx context.Context, steamID string) error {
	return s.adapter.ForceTeamChange(ctx, steamID)
}
func (s *Server) DisbandSquad(ctx context.Context, teamID, squadID string) error {
	return s.adapter.DisbandSquad(ctx, teamID, squadID)
}
func (s *Server) KickPlayer(ctx context.Context, steamID, reason string) error {
	return s.adapter.KickPlayer(ctx, steamID, reason)
}
func (s *Server) BanPlayer(ctx context.Context, steamID, duration, reason string) error {
	return s.adapter.BanPlayer(ctx, steamID, duration, reason)
}
func (s *Server) EndMatch(ctx context.Context) error { return s.adapter.EndMatch(ctx) }
func (s *Server) WarnPlayer(ctx context.Context, steamID, message string) error {
	return s.adapter.WarnPlayer(ctx, steamID, message)
}
func (s *Server) Broadcast(ctx context.Context, message string) error {
	return s.adapter.Broadcast(ctx, message)
}
func (s *Server) LookupPlayer(steamID string) (model.Player, bool) {
	return s.state.Player(steamID)
}
func (s *Server) Snapshot() model.ServerSnapshot { return s.state.Snapshot() }
func (s *Server) ConnectionState() adapter.ConnectionState {
	return s.adapter.ConnectionState()
}

// --- internal event dispatch ---

func (s *Server) handleEvent(ctx context.Context, event any) error {
	var errs []error

	switch typed := event.(type) {

	case model.PlayersSnapshot:
		previous := s.state.Players()
		s.state.ReplacePlayers(typed.Players)
		current := s.state.Players()

		errs = append(errs, events.Publish(ctx, s.bus, model.PlayersUpdated{Players: current, CapturedAt: typed.CapturedAt}))
		errs = append(errs, events.Publish(ctx, s.bus, typed))

		if s.playersInitialized {
			for _, e := range game.PlayerEvents(previous, current, typed.CapturedAt) {
				errs = append(errs, events.Publish(ctx, s.bus, e))
			}
		} else {
			s.playersInitialized = true
		}

	case model.SquadsSnapshot:
		previous := s.state.Squads()
		s.state.ReplaceSquads(typed.Squads)
		errs = append(errs, events.Publish(ctx, s.bus, typed))
		if s.squadsInitialized {
			for _, e := range game.SquadEvents(previous, typed.Squads, typed.CapturedAt) {
				errs = append(errs, events.Publish(ctx, s.bus, e))
			}
		} else {
			s.squadsInitialized = true
		}

	case model.CurrentMap:
		s.state.SetCurrentMap(typed)
		errs = append(errs, events.Publish(ctx, s.bus, typed))

	case model.NextMap:
		s.state.SetNextMap(typed)
		errs = append(errs, events.Publish(ctx, s.bus, typed))

	case model.ServerInfo:
		s.state.SetServerInfo(typed)
		errs = append(errs, events.Publish(ctx, s.bus, typed))
		// Detect new game by layer change.
		if s.lastLayer != "" && typed.CurrentLayer != "" && typed.CurrentLayer != s.lastLayer {
			errs = append(errs, events.Publish(ctx, s.bus, model.NewGame{ServerInfo: typed, CapturedAt: typed.CapturedAt}))
		}
		if typed.CurrentLayer != "" {
			s.lastLayer = typed.CurrentLayer
		}

	case model.MatchStateChanged:
		s.state.SetMatchState(typed)
		errs = append(errs, events.Publish(ctx, s.bus, typed))
		// Derive RoundEnded from state transition.
		if isWaitingPostMatch(typed) {
			errs = append(errs, events.Publish(ctx, s.bus, model.RoundEnded{Raw: typed.Raw, ChainID: typed.ChainID, CapturedAt: typed.CapturedAt}))
		}

	case model.FactionVoteWillStart:
		s.state.SetFactionVote(typed)
		errs = append(errs, events.Publish(ctx, s.bus, typed))

	case model.ServerTickRate:
		s.state.SetServerTickRate(typed)
		errs = append(errs, events.Publish(ctx, s.bus, typed))

	case model.PlayerSessionOpened:
		s.state.ObservePlayerSessionOpened(typed)
		errs = append(errs, events.Publish(ctx, s.bus, typed))

	case model.PlayerSessionClosed:
		s.state.ObservePlayerSessionClosed(typed)
		errs = append(errs, events.Publish(ctx, s.bus, typed))

	case model.PlayerPossessed:
		s.state.ObservePlayerPossessed(typed)
		errs = append(errs, events.Publish(ctx, s.bus, typed))

	case model.PlayerUnpossessed:
		s.state.ObservePlayerUnpossessed(typed)
		errs = append(errs, events.Publish(ctx, s.bus, typed))

	case model.ChatMessage:
		errs = append(errs, events.Publish(ctx, s.bus, typed))
		// Automatically route chat messages to command handlers.
		errs = append(errs, s.router.Dispatch(ctx, typed))

	default:
		errs = append(errs, events.Publish(ctx, s.bus, event))
	}

	return errors.Join(errs...)
}

func isWaitingPostMatch(e model.MatchStateChanged) bool {
	return strings.EqualFold(strings.TrimSpace(e.FromState), "InProgress") &&
		strings.EqualFold(strings.TrimSpace(e.ToState), "WaitingPostMatch")
}

func typeName(event any) string {
	switch event.(type) {
	case model.ChatMessage:
		return "ChatMessage"
	case model.PlayersSnapshot:
		return "PlayersSnapshot"
	case model.SquadsSnapshot:
		return "SquadsSnapshot"
	case model.CurrentMap:
		return "CurrentMap"
	case model.NextMap:
		return "NextMap"
	case model.ServerInfo:
		return "ServerInfo"
	case model.PlayersUpdated:
		return "PlayersUpdated"
	case model.PlayerConnected:
		return "PlayerConnected"
	case model.PlayerDisconnected:
		return "PlayerDisconnected"
	case model.PlayerTeamChanged:
		return "PlayerTeamChanged"
	case model.PlayerSquadChanged:
		return "PlayerSquadChanged"
	case model.PlayerRoleChanged:
		return "PlayerRoleChanged"
	case model.PlayerLeaderChanged:
		return "PlayerLeaderChanged"
	case model.PlayerSessionOpened:
		return "PlayerSessionOpened"
	case model.PlayerSessionClosed:
		return "PlayerSessionClosed"
	case model.AdminBroadcast:
		return "AdminBroadcast"
	case model.LogNewGame:
		return "LogNewGame"
	case model.MatchStateChanged:
		return "MatchStateChanged"
	case model.PlayerDamaged:
		return "PlayerDamaged"
	case model.PlayerWounded:
		return "PlayerWounded"
	case model.PlayerDied:
		return "PlayerDied"
	case model.PlayerRevived:
		return "PlayerRevived"
	case model.PlayerSuicide:
		return "PlayerSuicide"
	case model.RoundEnded:
		return "RoundEnded"
	case model.RoundTickets:
		return "RoundTickets"
	case model.RoundWinner:
		return "RoundWinner"
	case model.VehicleDamaged:
		return "VehicleDamaged"
	case model.DeployableDamaged:
		return "DeployableDamaged"
	case model.ServerTickRate:
		return "ServerTickRate"
	default:
		return "Unknown"
	}
}

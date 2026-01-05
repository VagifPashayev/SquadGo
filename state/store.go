// Package state provides a thread-safe store for live Squad server state.
package state

import (
	"cmp"
	"slices"
	"strings"
	"sync"

	"github.com/VagifPashayev/squadgo/model"
)

// Store holds the current state of a Squad server: players, squads, maps, and
// server info. All methods are safe for concurrent use.
type Store struct {
	mu                    sync.RWMutex
	players               map[string]model.Player
	squads                map[string]model.Squad
	sessionsBySteamID     map[string]playerSession
	possessBySteamID      map[string]string
	steamIDByEOSID        map[string]string
	steamIDByControllerID map[string]string
	currentMap            model.CurrentMap
	nextMap               model.NextMap
	serverInfo            model.ServerInfo
	serverTickRate        model.ServerTickRate
	matchState            model.MatchStateChanged
	factionVote           model.FactionVoteWillStart
}

type playerSession struct {
	SteamID          string
	EOSID            string
	PlayerController string
	IP               string
}

// New returns an empty, ready-to-use Store.
func New() *Store {
	return &Store{
		players:               make(map[string]model.Player),
		squads:                make(map[string]model.Squad),
		sessionsBySteamID:     make(map[string]playerSession),
		possessBySteamID:      make(map[string]string),
		steamIDByEOSID:        make(map[string]string),
		steamIDByControllerID: make(map[string]string),
	}
}

// ReplacePlayers atomically replaces the entire player roster.
// Session metadata (IP, PlayerController) gathered from log events is merged in.
func (s *Store) ReplacePlayers(players []model.Player) {
	next := make(map[string]model.Player, len(players))
	s.mu.RLock()
	for _, p := range players {
		p = s.mergeSession(p)
		next[p.SteamID] = p
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	s.players = next
}

// Player returns the player with the given SteamID, or false if not online.
func (s *Store) Player(steamID string) (model.Player, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.players[steamID]
	return p, ok
}

// Players returns a sorted slice of all currently online players.
func (s *Store) Players() []model.Player {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Player, 0, len(s.players))
	for _, p := range s.players {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b model.Player) int {
		if r := cmp.Compare(a.TeamID, b.TeamID); r != 0 {
			return r
		}
		if r := cmp.Compare(a.SquadID, b.SquadID); r != 0 {
			return r
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return out
}

// ReplaceSquads atomically replaces the squad roster.
func (s *Store) ReplaceSquads(squads []model.Squad) {
	next := make(map[string]model.Squad, len(squads))
	for _, sq := range squads {
		next[sq.TeamID+":"+sq.SquadID] = sq
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.squads = next
}

// Squads returns a sorted slice of all current squads.
func (s *Store) Squads() []model.Squad {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Squad, 0, len(s.squads))
	for _, sq := range s.squads {
		out = append(out, sq)
	}
	slices.SortFunc(out, func(a, b model.Squad) int {
		if r := cmp.Compare(a.TeamID, b.TeamID); r != 0 {
			return r
		}
		return cmp.Compare(a.SquadID, b.SquadID)
	})
	return out
}

func (s *Store) SetCurrentMap(m model.CurrentMap) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.currentMap = m
}

func (s *Store) CurrentMap() model.CurrentMap {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentMap
}

func (s *Store) SetNextMap(m model.NextMap) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextMap = m
}

func (s *Store) NextMap() model.NextMap {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.nextMap
}

func (s *Store) SetServerInfo(info model.ServerInfo) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.serverInfo = info
}

func (s *Store) ServerInfo() model.ServerInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.serverInfo
}

func (s *Store) SetServerTickRate(tr model.ServerTickRate) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.serverTickRate = tr
}

func (s *Store) SetMatchState(ms model.MatchStateChanged) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.matchState = ms
}

func (s *Store) MatchState() model.MatchStateChanged {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.matchState
}

func (s *Store) SetFactionVote(fv model.FactionVoteWillStart) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.factionVote = fv
}

// Snapshot returns an atomic read of all server state.
func (s *Store) Snapshot() model.ServerSnapshot {
	return model.ServerSnapshot{
		Players:        s.Players(),
		Squads:         s.Squads(),
		CurrentMap:     s.CurrentMap(),
		NextMap:        s.NextMap(),
		ServerInfo:     s.ServerInfo(),
		ServerTickRate: s.serverTickRate,
		MatchState:     s.MatchState(),
		FactionVote:    s.factionVote,
	}
}

// ObservePlayerSessionOpened stores session metadata (IP, PlayerController)
// emitted from the Squad log so it can be merged into future player snapshots.
func (s *Store) ObservePlayerSessionOpened(e model.PlayerSessionOpened) {
	meta := playerSession{SteamID: e.SteamID, EOSID: e.EOSID, PlayerController: e.PlayerController, IP: e.IP}
	s.mu.Lock()
	defer s.mu.Unlock()
	if meta.SteamID != "" {
		s.sessionsBySteamID[meta.SteamID] = meta
	}
	if meta.EOSID != "" && meta.SteamID != "" {
		s.steamIDByEOSID[meta.EOSID] = meta.SteamID
	}
	if meta.PlayerController != "" && meta.SteamID != "" {
		s.steamIDByControllerID[meta.PlayerController] = meta.SteamID
	}
	if meta.SteamID == "" {
		return
	}
	if p, ok := s.players[meta.SteamID]; ok {
		s.players[meta.SteamID] = applySession(p, meta)
	}
}

// ObservePlayerSessionClosed cleans up session metadata when a player disconnects.
func (s *Store) ObservePlayerSessionClosed(e model.PlayerSessionClosed) {
	s.mu.Lock()
	defer s.mu.Unlock()
	steamID := ""
	if e.PlayerController != "" {
		steamID = s.steamIDByControllerID[e.PlayerController]
	}
	if steamID == "" && e.EOSID != "" {
		steamID = s.steamIDByEOSID[e.EOSID]
	}
	if steamID == "" {
		return
	}
	if meta, ok := s.sessionsBySteamID[steamID]; ok {
		if meta.EOSID != "" {
			delete(s.steamIDByEOSID, meta.EOSID)
		}
		if meta.PlayerController != "" {
			delete(s.steamIDByControllerID, meta.PlayerController)
		}
		delete(s.sessionsBySteamID, steamID)
		delete(s.possessBySteamID, steamID)
	}
}

// ObservePlayerPossessed updates the Possess field for the player who took control of a pawn.
func (s *Store) ObservePlayerPossessed(e model.PlayerPossessed) {
	s.mu.Lock()
	defer s.mu.Unlock()
	steamID := strings.TrimSpace(e.SteamID)
	if steamID == "" && e.EOSID != "" {
		steamID = s.steamIDByEOSID[e.EOSID]
	}
	if steamID == "" {
		return
	}
	s.possessBySteamID[steamID] = e.PossessClassname
	if p, ok := s.players[steamID]; ok {
		p.Possess = e.PossessClassname
		s.players[steamID] = p
	}
}

// ObservePlayerUnpossessed clears the Possess field when a player releases their pawn.
func (s *Store) ObservePlayerUnpossessed(e model.PlayerUnpossessed) {
	s.mu.Lock()
	defer s.mu.Unlock()
	steamID := strings.TrimSpace(e.SteamID)
	if steamID == "" && e.EOSID != "" {
		steamID = s.steamIDByEOSID[e.EOSID]
	}
	if steamID == "" {
		return
	}
	delete(s.possessBySteamID, steamID)
	if p, ok := s.players[steamID]; ok {
		p.Possess = ""
		s.players[steamID] = p
	}
}

func (s *Store) mergeSession(p model.Player) model.Player {
	if p.SteamID != "" {
		if meta, ok := s.sessionsBySteamID[p.SteamID]; ok {
			p = applySession(p, meta)
		}
	}
	if p.EOSID != "" {
		if steamID := s.steamIDByEOSID[p.EOSID]; steamID != "" {
			if meta, ok := s.sessionsBySteamID[steamID]; ok {
				p = applySession(p, meta)
			}
		}
	}
	if p.SteamID != "" {
		if possess, ok := s.possessBySteamID[p.SteamID]; ok && p.Possess == "" {
			p.Possess = possess
		}
	}
	return p
}

func applySession(p model.Player, meta playerSession) model.Player {
	if p.IP == "" {
		p.IP = meta.IP
	}
	if p.PlayerController == "" {
		p.PlayerController = meta.PlayerController
	}
	return p
}

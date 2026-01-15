package squad

import (
	"fmt"
	"net"
	"time"
)

// Options configures a Squad RCON adapter.
// All duration fields accept Go duration strings (e.g. "15s", "2m", "1h").
type Options struct {
	// Host is the RCON server address (required).
	Host string `json:"host"`

	// Port is the RCON port, typically 21114 (required).
	Port int `json:"port"`

	// Password is the RCON password (required).
	Password string `json:"password"`

	// LocalAddress is the optional local IP to bind the outgoing TCP connection to.
	// Useful on multi-homed hosts. Leave empty to let the OS pick.
	LocalAddress string `json:"local_address,omitempty"`

	// LogFilePath is the absolute path to SquadGame.log on the server machine.
	// When set, the adapter tails the file and emits log-derived events.
	// Leave empty to disable log tailing (RCON-only mode).
	LogFilePath string `json:"log_file_path,omitempty"`

	// LogPollInterval controls how often the log tailer reads new lines. Default: 1s.
	LogPollInterval string `json:"log_poll_interval,omitempty"`

	// PingInterval controls how often a keepalive PING is sent over RCON. Default: 2m.
	PingInterval string `json:"ping_interval,omitempty"`

	// ReconnectDelay is the wait time between RCON reconnect attempts. Default: 10s.
	ReconnectDelay string `json:"reconnect_delay,omitempty"`

	// PlayersPollInterval controls how often ListPlayers is called. Default: 15s.
	PlayersPollInterval string `json:"players_poll_interval,omitempty"`

	// SquadsPollInterval controls how often ListSquads is called. Default: 15s.
	SquadsPollInterval string `json:"squads_poll_interval,omitempty"`

	// MapsPollInterval controls how often ShowCurrentMap/ShowNextMap are called. Default: 30s.
	MapsPollInterval string `json:"maps_poll_interval,omitempty"`

	// ServerInfoPollInterval controls how often ShowServerInfo is called. Default: 15s.
	ServerInfoPollInterval string `json:"server_info_poll_interval,omitempty"`
}

type resolvedOptions struct {
	localAddress           string
	host                   string
	port                   int
	password               string
	logFilePath            string
	logPollInterval        time.Duration
	pingInterval           time.Duration
	reconnectDelay         time.Duration
	playersPollInterval    time.Duration
	squadsPollInterval     time.Duration
	mapsPollInterval       time.Duration
	serverInfoPollInterval time.Duration
}

func (o Options) resolve() (resolvedOptions, error) {
	if o.Host == "" {
		return resolvedOptions{}, fmt.Errorf("host is required")
	}
	if o.Port <= 0 {
		return resolvedOptions{}, fmt.Errorf("port must be > 0")
	}
	if o.Password == "" {
		return resolvedOptions{}, fmt.Errorf("password is required")
	}
	if o.LocalAddress != "" && net.ParseIP(o.LocalAddress) == nil {
		return resolvedOptions{}, fmt.Errorf("local_address %q is not a valid IP", o.LocalAddress)
	}

	parseDur := func(s string, fallback time.Duration, name string) (time.Duration, error) {
		if s == "" {
			return fallback, nil
		}
		d, err := time.ParseDuration(s)
		if err != nil {
			return 0, fmt.Errorf("parse %s: %w", name, err)
		}
		return d, nil
	}

	logPoll, err := parseDur(o.LogPollInterval, time.Second, "log_poll_interval")
	if err != nil {
		return resolvedOptions{}, err
	}
	ping, err := parseDur(o.PingInterval, 2*time.Minute, "ping_interval")
	if err != nil {
		return resolvedOptions{}, err
	}
	reconnect, err := parseDur(o.ReconnectDelay, 10*time.Second, "reconnect_delay")
	if err != nil {
		return resolvedOptions{}, err
	}
	players, err := parseDur(o.PlayersPollInterval, 15*time.Second, "players_poll_interval")
	if err != nil {
		return resolvedOptions{}, err
	}
	squads, err := parseDur(o.SquadsPollInterval, 15*time.Second, "squads_poll_interval")
	if err != nil {
		return resolvedOptions{}, err
	}
	maps, err := parseDur(o.MapsPollInterval, 30*time.Second, "maps_poll_interval")
	if err != nil {
		return resolvedOptions{}, err
	}
	serverInfo, err := parseDur(o.ServerInfoPollInterval, 15*time.Second, "server_info_poll_interval")
	if err != nil {
		return resolvedOptions{}, err
	}

	return resolvedOptions{
		localAddress:           o.LocalAddress,
		host:                   o.Host,
		port:                   o.Port,
		password:               o.Password,
		logFilePath:            o.LogFilePath,
		logPollInterval:        logPoll,
		pingInterval:           ping,
		reconnectDelay:         reconnect,
		playersPollInterval:    players,
		squadsPollInterval:     squads,
		mapsPollInterval:       maps,
		serverInfoPollInterval: serverInfo,
	}, nil
}

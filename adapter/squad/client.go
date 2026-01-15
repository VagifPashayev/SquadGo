package squad

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/VagifPashayev/squadgo/model"
)

type pendingCommand struct {
	done chan struct{}
	body string
	err  error
}

type connectionState struct {
	conn      net.Conn
	pendingMu sync.Mutex
	pending   *pendingCommand
}

func (c *connectionState) setPending(p *pendingCommand) {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	c.pending = p
}

func (c *connectionState) appendResponse(body string) {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	if c.pending != nil {
		c.pending.body += body
	}
}

func (c *connectionState) finishPending(err error) {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	if c.pending == nil {
		return
	}
	c.pending.err = err
	close(c.pending.done)
	c.pending = nil
}

type client struct {
	options   resolvedOptions
	logger    *slog.Logger
	now       func() time.Time
	emit      func(any)
	commandMu sync.Mutex
	stateMu   sync.RWMutex
	state     *connectionState
	commandID atomic.Int32
}

func newClient(opts resolvedOptions, logger *slog.Logger, emit func(any)) *client {
	return &client{options: opts, logger: logger, now: time.Now, emit: emit}
}

func (c *client) run(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := c.connectAndServe(ctx); err != nil && !errors.Is(err, context.Canceled) {
			c.logger.Warn("squad adapter disconnected", "error", err)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(c.options.reconnectDelay):
		}
	}
}

func (c *client) connectAndServe(ctx context.Context) error {
	dialer := net.Dialer{}
	if c.options.localAddress != "" {
		dialer.LocalAddr = &net.TCPAddr{IP: net.ParseIP(c.options.localAddress)}
	}
	address := fmt.Sprintf("%s:%d", c.options.host, c.options.port)
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("dial rcon: %w", err)
	}
	c.logger.Info("connected to squad rcon", "address", address)

	state := &connectionState{conn: conn}
	authOK := make(chan error, 1)
	readErr := make(chan error, 1)

	go func() { readErr <- c.readLoop(ctx, state, authOK) }()

	if _, err := conn.Write(encodePacket(serverDataAuth, authPacketID, c.options.password)); err != nil {
		_ = conn.Close()
		return fmt.Errorf("write auth packet: %w", err)
	}

	select {
	case <-ctx.Done():
		_ = conn.Close()
		return ctx.Err()
	case err := <-authOK:
		if err != nil {
			_ = conn.Close()
			return err
		}
	case err := <-readErr:
		_ = conn.Close()
		return err
	}

	c.setState(state)
	defer c.clearState(state)

	pingTicker := time.NewTicker(c.options.pingInterval)
	defer pingTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			_ = conn.Close()
			return ctx.Err()
		case err := <-readErr:
			_ = conn.Close()
			return err
		case <-pingTicker.C:
			if _, err := c.executeOn(ctx, state, "PING_CONNECTION"); err != nil {
				_ = conn.Close()
				return err
			}
		}
	}
}

func (c *client) readLoop(ctx context.Context, state *connectionState, authOK chan<- error) error {
	buffer := make([]byte, 0, 8192)
	authResolved := false

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		rest, packets, err := readFrom(state.conn, buffer)
		if err != nil {
			if !authResolved {
				authOK <- err
			}
			state.finishPending(err)
			return err
		}
		buffer = rest

		for _, pkt := range packets {
			switch pkt.kind {
			case serverDataCommand:
				if pkt.id == authPacketID && !authResolved {
					authResolved = true
					authOK <- nil
					continue
				}
				if pkt.id == -1 && !authResolved {
					authResolved = true
					authOK <- errors.New("rcon auth failed")
					return errors.New("rcon auth failed")
				}
			case serverDataServer:
				if event, ok := parseChatMessage(pkt.body, c.now()); ok {
					c.emit(event)
				}
			case serverDataResponse:
				if pkt.body == "\x01" {
					state.finishPending(nil)
					continue
				}
				state.appendResponse(pkt.body)
			}
		}
	}
}

func (c *client) execute(ctx context.Context, command string) (string, error) {
	state, err := c.waitForState(ctx)
	if err != nil {
		return "", err
	}
	return c.executeOn(ctx, state, command)
}

func (c *client) executeOn(ctx context.Context, state *connectionState, command string) (string, error) {
	c.commandMu.Lock()
	defer c.commandMu.Unlock()

	pending := &pendingCommand{done: make(chan struct{})}
	state.setPending(pending)
	id := c.nextCommandID()

	if _, err := state.conn.Write(encodePacket(serverDataCommand, id, command)); err != nil {
		state.finishPending(err)
		return "", err
	}
	if _, err := state.conn.Write(encodePacket(serverDataCommand, emptyPacketID, "")); err != nil {
		state.finishPending(err)
		return "", err
	}

	select {
	case <-ctx.Done():
		state.finishPending(ctx.Err())
		return "", ctx.Err()
	case <-pending.done:
		return pending.body, pending.err
	}
}

func (c *client) nextCommandID() int32 {
	next := c.commandID.Add(1)
	if next <= 80 {
		return next
	}
	c.commandID.Store(1)
	return 1
}

func (c *client) waitForState(ctx context.Context) (*connectionState, error) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		c.stateMu.RLock()
		state := c.state
		c.stateMu.RUnlock()
		if state != nil {
			return state, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

func (c *client) setState(state *connectionState) {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	c.state = state
}

func (c *client) clearState(state *connectionState) {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	if c.state == state {
		c.state = nil
	}
	state.finishPending(io.EOF)
}

func (c *client) connected() bool {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.state != nil
}

func (c *client) listPlayers(ctx context.Context) (model.PlayersSnapshot, error) {
	body, err := c.execute(ctx, "ListPlayers")
	if err != nil {
		return model.PlayersSnapshot{}, err
	}
	return parsePlayersSnapshot(body, c.now()), nil
}

func (c *client) listSquads(ctx context.Context) (model.SquadsSnapshot, error) {
	body, err := c.execute(ctx, "ListSquads")
	if err != nil {
		return model.SquadsSnapshot{}, err
	}
	return parseSquadsSnapshot(body, c.now()), nil
}

func (c *client) currentMap(ctx context.Context) (model.CurrentMap, error) {
	body, err := c.execute(ctx, "ShowCurrentMap")
	if err != nil {
		return model.CurrentMap{}, err
	}
	return parseCurrentMap(body, c.now()), nil
}

func (c *client) nextMap(ctx context.Context) (model.NextMap, error) {
	body, err := c.execute(ctx, "ShowNextMap")
	if err != nil {
		return model.NextMap{}, err
	}
	return parseNextMap(body, c.now()), nil
}

func (c *client) serverInfo(ctx context.Context) (model.ServerInfo, error) {
	body, err := c.execute(ctx, "ShowServerInfo")
	if err != nil {
		return model.ServerInfo{}, err
	}
	return parseServerInfo(body, c.now())
}

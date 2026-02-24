// Command squadgo demonstrates how to run SquadGo with one or more Squad servers.
//
// Single-server usage:
//
//	go run ./cmd/squadgo
//
// Multi-server usage is shown in runMultiServer below. Uncomment the call in main
// to switch to multi-server mode.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/VagifPashayev/squadgo/adapter/squad"
	"github.com/VagifPashayev/squadgo/plugins/autobroadcast"
	"github.com/VagifPashayev/squadgo/plugins/chatlogger"
	"github.com/VagifPashayev/squadgo/plugins/teamkillwarn"
	"github.com/VagifPashayev/squadgo/server"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Uncomment one of the two examples below:
	runSingleServer(ctx, logger)
	// runMultiServer(ctx, logger)
}

// -----------------------------------------------------------------------
// Example 1 — single server
// -----------------------------------------------------------------------

func runSingleServer(ctx context.Context, logger *slog.Logger) {
	adpt, err := squad.New(squad.Options{
		Host:     "game.example.com",
		Port:     21114,
		Password: "rcon-password",

		// Remove or leave empty if you don't have log access.
		LogFilePath: "/path/to/SquadGame.log",
	}, logger)
	if err != nil {
		logger.Error("failed to create adapter", "error", err)
		os.Exit(1)
	}

	srv := server.New("server-1", "My Squad Server", "!", adpt, logger)

	// Register plugins.
	srv.AddPlugin(chatlogger.New(logger))
	srv.AddPlugin(autobroadcast.New(autobroadcast.Config{
		Interval: 5 * time.Minute,
		Messages: []string{
			"Welcome to the server!",
			"Please follow the rules.",
			"Join our Discord: discord.gg/example",
		},
	}, logger))
	srv.AddPlugin(teamkillwarn.New(teamkillwarn.Config{
		WarnMessage: "You team-killed %s. Watch your fire!",
	}, logger))

	logger.Info("starting single-server mode")
	if err := srv.Run(ctx); err != nil && err != context.Canceled {
		logger.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

// -----------------------------------------------------------------------
// Example 2 — multiple servers
//
// Each server runs in its own goroutine. They share a context so that
// a single Ctrl-C gracefully shuts down all of them.
// -----------------------------------------------------------------------

type serverConfig struct {
	id          string
	name        string
	host        string
	port        int
	password    string
	logFilePath string
}

func runMultiServer(ctx context.Context, logger *slog.Logger) {
	configs := []serverConfig{
		{
			id:          "us-east-1",
			name:        "US East #1",
			host:        "us-east.example.com",
			port:        21114,
			password:    "rcon-password-1",
			logFilePath: "/srv/squad1/SquadGame.log",
		},
		{
			id:          "eu-west-1",
			name:        "EU West #1",
			host:        "eu-west.example.com",
			port:        21114,
			password:    "rcon-password-2",
			logFilePath: "/srv/squad2/SquadGame.log",
		},
		{
			id:          "ap-1",
			name:        "Asia Pacific #1",
			host:        "ap.example.com",
			port:        21114,
			password:    "rcon-password-3",
			logFilePath: "", // no log file — log-based events will not fire
		},
	}

	var wg sync.WaitGroup
	for _, cfg := range configs {
		cfg := cfg // capture loop variable
		wg.Add(1)
		go func() {
			defer wg.Done()
			runServer(ctx, cfg, logger)
		}()
	}

	wg.Wait()
	logger.Info("all servers shut down")
}

func runServer(ctx context.Context, cfg serverConfig, baseLogger *slog.Logger) {
	logger := baseLogger.With("server_id", cfg.id)

	adpt, err := squad.New(squad.Options{
		Host:        cfg.host,
		Port:        cfg.port,
		Password:    cfg.password,
		LogFilePath: cfg.logFilePath,
	}, logger)
	if err != nil {
		logger.Error("failed to create adapter", "error", err)
		return
	}

	srv := server.New(cfg.id, cfg.name, "!", adpt, logger)

	srv.AddPlugin(chatlogger.New(logger))
	srv.AddPlugin(autobroadcast.New(autobroadcast.Config{
		Interval: 5 * time.Minute,
		Messages: []string{
			"Welcome to " + cfg.name + "!",
			"Please follow the rules.",
		},
	}, logger))
	srv.AddPlugin(teamkillwarn.New(teamkillwarn.Config{}, logger))

	logger.Info("starting server")
	if err := srv.Run(ctx); err != nil && err != context.Canceled {
		logger.Error("server exited with error", "error", err)
	}
}

package squad

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"
)

// logTailer follows a Squad log file and emits parsed events.
// It handles log rotation by detecting when the file shrinks.
type logTailer struct {
	path         string
	pollInterval time.Duration
	logger       *slog.Logger
	emit         func(any)
}

func newLogTailer(path string, pollInterval time.Duration, logger *slog.Logger, emit func(any)) *logTailer {
	return &logTailer{
		path:         strings.TrimSpace(path),
		pollInterval: pollInterval,
		logger:       logger,
		emit:         emit,
	}
}

func (t *logTailer) run(ctx context.Context) error {
	if t.path == "" {
		return nil
	}
	if t.pollInterval <= 0 {
		t.pollInterval = time.Second
	}

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if err := t.follow(ctx); err != nil && !errors.Is(err, context.Canceled) && ctx.Err() == nil {
			t.logger.Warn("log tailer cycle ended", "path", t.path, "error", err)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(t.pollInterval):
		}
	}
}

func (t *logTailer) follow(ctx context.Context) error {
	file, err := os.Open(t.path)
	if err != nil {
		return err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}

	// Seek to end so we only read new lines, not the full history on startup.
	offset := info.Size()
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return err
	}

	reader := bufio.NewReader(file)
	t.logger.Info("log tailer attached", "path", t.path)

	for {
		line, err := reader.ReadString('\n')
		if err == nil {
			offset += int64(len(line))
			t.handleLine(line)
			continue
		}
		if !errors.Is(err, io.EOF) {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(t.pollInterval):
		}

		// Detect rotation / truncation.
		currentInfo, statErr := os.Stat(t.path)
		if statErr != nil {
			return statErr
		}
		if currentInfo.Size() < offset {
			t.logger.Info("log file rotated or truncated; reopening", "path", t.path)
			return nil
		}
	}
}

func (t *logTailer) handleLine(line string) {
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return
	}
	if event := parseLogLine(line); event != nil {
		t.emit(event)
	}
}

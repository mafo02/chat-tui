package main

import (
	"context"
	"fmt"
	"os"
	"time"

	bubbletea "charm.land/bubbletea/v2"
	"github.com/mafo02/chat-tui/internal/application/ports"
	"github.com/mafo02/chat-tui/internal/config"
	"github.com/mafo02/chat-tui/internal/logging"
	"github.com/mafo02/chat-tui/internal/persistence/sqlite"
	"github.com/mafo02/chat-tui/internal/tui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "chat-tui:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.EnsureDataDir(); err != nil {
		return err
	}
	logger, err := logging.New(cfg.LogLevel, os.Stderr)
	if err != nil {
		return err
	}
	storeConfig := sqlite.DefaultConfig(cfg.DatabasePath)
	store, err := sqlite.Open(context.Background(), storeConfig)
	if err != nil {
		return err
	}
	defer store.Close()
	var recovery ports.Recovery = store
	recovered, err := recovery.RecoverStaleStreaming(context.Background(), time.Now().UTC())
	if err != nil {
		return err
	}
	if recovered > 0 {
		logger.Info("recovered interrupted messages", "count", recovered)
	}
	logger.Info("starting", "provider", cfg.ProviderID)
	program := bubbletea.NewProgram(tui.NewBootstrapModel())
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("run terminal UI: %w", err)
	}
	return nil
}

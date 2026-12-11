package main

import (
	"fmt"
	"os"

	bubbletea "charm.land/bubbletea/v2"
	"github.com/mafo02/chat-tui/internal/config"
	"github.com/mafo02/chat-tui/internal/logging"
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
	logger.Info("starting", "provider", cfg.ProviderID)
	program := bubbletea.NewProgram(tui.NewBootstrapModel())
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("run terminal UI: %w", err)
	}
	return nil
}

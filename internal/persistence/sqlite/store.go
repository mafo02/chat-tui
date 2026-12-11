package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/mafo02/chat-tui/internal/application/ports"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

var memoryDatabaseSequence atomic.Uint64

const (
	defaultBusyTimeout = 5 * time.Second
	defaultMaxConns    = 4
	timestampLayout    = "2006-01-02T15:04:05.000000000Z07:00"
)

type Config struct {
	Path         string
	BusyTimeout  time.Duration
	MaxOpenConns int
	EnableWAL    bool
}

func DefaultConfig(path string) Config {
	return Config{
		Path:         path,
		BusyTimeout:  defaultBusyTimeout,
		MaxOpenConns: defaultMaxConns,
		EnableWAL:    true,
	}
}

type Store struct {
	db *sql.DB
}

var _ ports.UnitOfWork = (*Store)(nil)
var _ ports.Recovery = (*Store)(nil)

func Open(ctx context.Context, cfg Config) (*Store, error) {
	if strings.TrimSpace(cfg.Path) == "" {
		return nil, errors.New("open SQLite store: database path is required")
	}
	if err := ensurePathIsFile(cfg.Path); err != nil {
		return nil, err
	}
	if cfg.BusyTimeout == 0 {
		cfg.BusyTimeout = defaultBusyTimeout
	}
	if cfg.BusyTimeout < 0 {
		return nil, errors.New("open SQLite store: busy timeout cannot be negative")
	}
	if cfg.MaxOpenConns == 0 {
		cfg.MaxOpenConns = defaultMaxConns
	}
	if cfg.MaxOpenConns < 1 {
		return nil, errors.New("open SQLite store: max open connections must be positive")
	}

	dsn, inMemory, err := dataSourceName(cfg.Path, cfg.BusyTimeout, cfg.EnableWAL)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxOpenConns)

	store := &Store{db: db}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connect to SQLite database: %w", err)
	}
	if cfg.EnableWAL && !inMemory {
		var journalMode string
		if err := db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("read SQLite journal mode: %w", err)
		}
		if !strings.EqualFold(journalMode, "wal") {
			_ = db.Close()
			return nil, fmt.Errorf("SQLite journal mode is %q, want WAL", journalMode)
		}
	}
	if err := store.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func dataSourceName(path string, busyTimeout time.Duration, wal bool) (string, bool, error) {
	if path == ":memory:" {
		name := fmt.Sprintf("chat-tui-memory-%d", memoryDatabaseSequence.Add(1))
		q := url.Values{}
		q.Set("mode", "memory")
		q.Set("cache", "shared")
		q.Set("_foreign_keys", "on")
		q.Set("_busy_timeout", fmt.Sprint(busyTimeout.Milliseconds()))
		return "file:" + name + "?" + q.Encode(), true, nil
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", false, fmt.Errorf("resolve SQLite path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0o700); err != nil {
		return "", false, fmt.Errorf("create SQLite parent directory: %w", err)
	}
	fileURL := url.URL{Scheme: "file", Path: absPath}
	query := fileURL.Query()
	query.Set("_foreign_keys", "on")
	query.Set("_busy_timeout", fmt.Sprint(busyTimeout.Milliseconds()))
	if wal {
		query.Set("_journal_mode", "WAL")
	}
	fileURL.RawQuery = query.Encode()
	return fileURL.String(), false, nil
}

func (s *Store) migrate(ctx context.Context) error {
	migrations, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("load embedded migrations: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, s.db, migrations)
	if err != nil {
		return fmt.Errorf("configure SQLite migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply SQLite migrations: %w", err)
	}
	return nil
}

func (s *Store) Close() error {
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("close SQLite database: %w", err)
	}
	return nil
}

func (s *Store) WithinTransaction(ctx context.Context, fn func(ports.Transaction) error) error {
	return s.withTransaction(ctx, func(tx transaction) error { return fn(tx) })
}

func (s *Store) withTransaction(ctx context.Context, fn func(transaction) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin SQLite transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := fn(newTransaction(tx)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit SQLite transaction: %w", err)
	}
	return nil
}

func (s *Store) RecoverStaleStreaming(ctx context.Context, now time.Time) (int, error) {
	recovered := 0
	err := s.withTransaction(ctx, func(tx transaction) error {
		repo := tx.messages
		messages, err := repo.listStreaming(ctx)
		if err != nil {
			return err
		}
		for i := range messages {
			if err := messages[i].MarkInterrupted(now); err != nil {
				return err
			}
			if err := tx.Messages().Update(ctx, messages[i]); err != nil {
				return err
			}
			recovered++
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("recover stale SQLite messages: %w", err)
	}
	return recovered, nil
}

func formatTimestamp(value time.Time) string {
	return value.UTC().Format(timestampLayout)
}

func parseTimestamp(value string) (time.Time, error) {
	parsed, err := time.Parse(timestampLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse timestamp %q: %w", value, err)
	}
	return parsed.UTC(), nil
}

func ensurePathIsFile(path string) error {
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return fmt.Errorf("SQLite database path %q is a directory", path)
	}
	return nil
}

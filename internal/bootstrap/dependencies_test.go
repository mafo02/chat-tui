package bootstrap_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

// TestM1DependencyPins checks that the locked non-UI dependencies can be
// initialized together without network access or credentials.
func TestM1DependencyPins(t *testing.T) {
	_ = openai.NewClient(option.WithAPIKey("bootstrap-test-key"))
	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatalf("select SQLite migration dialect: %v", err)
	}

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open pure-Go SQLite driver: %v", err)
	}
	defer db.Close()
	if err := db.PingContext(context.Background()); err != nil {
		t.Fatalf("ping pure-Go SQLite driver: %v", err)
	}
}

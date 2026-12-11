package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/mafo02/chat-tui/internal/application/ports"
	"github.com/mafo02/chat-tui/internal/domain/conversation"
)

func openTestStore(t *testing.T, path string) *Store {
	t.Helper()
	store, err := Open(context.Background(), DefaultConfig(path))
	if err != nil {
		t.Fatalf("open test store: %v", err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close test store: %v", err)
		}
	})
	return store
}

func testConversation(t *testing.T, id string, createdAt time.Time) conversation.Conversation {
	t.Helper()
	item, err := conversation.NewConversation(conversation.ID(id), "openai", "model-test", createdAt)
	if err != nil {
		t.Fatal(err)
	}
	return item
}

func TestOpenMigratesOnlyM1TablesAndIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "chat.sqlite")
	store := openTestStore(t, path)
	rows, err := store.db.Query(`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	want := []string{"conversations", "goose_db_version", "messages"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("tables = %v, want %v", names, want)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store = openTestStore(t, path)
	if err := store.db.PingContext(context.Background()); err != nil {
		t.Fatalf("reopen migrated database: %v", err)
	}
}

func TestSQLiteConnectionConfigurationAppliesToEveryConnection(t *testing.T) {
	store := openTestStore(t, filepath.Join(t.TempDir(), "chat.sqlite"))
	ctx := context.Background()
	connections := make([]interface{ Close() error }, 0, defaultMaxConns)
	for i := 0; i < defaultMaxConns; i++ {
		conn, err := store.db.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		connections = append(connections, conn)
		var foreignKeys int
		if err := conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
			t.Fatal(err)
		}
		if foreignKeys != 1 {
			t.Fatalf("connection %d foreign_keys = %d, want 1", i, foreignKeys)
		}
	}
	for _, conn := range connections {
		if err := conn.Close(); err != nil {
			t.Fatal(err)
		}
	}
	var busyTimeout int
	if err := store.db.QueryRow("PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
		t.Fatal(err)
	}
	if busyTimeout != int(defaultBusyTimeout.Milliseconds()) {
		t.Fatalf("busy_timeout = %dms", busyTimeout)
	}
	var journalMode string
	if err := store.db.QueryRow("PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatal(err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal_mode = %q, want wal", journalMode)
	}
}

func TestTransactionRollsBackConversationAndMessageTogether(t *testing.T) {
	store := openTestStore(t, filepath.Join(t.TempDir(), "chat.sqlite"))
	ctx := context.Background()
	marker := errors.New("test rollback")
	item := testConversation(t, "conversation-rollback", time.Now().UTC())
	user, err := conversation.NewUserMessage("message-rollback", item.ID, 1, "hello", item.CreatedAt)
	if err != nil {
		t.Fatal(err)
	}
	err = store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		if err := tx.Conversations().Create(ctx, item); err != nil {
			return err
		}
		if err := tx.Messages().Create(ctx, user); err != nil {
			return err
		}
		return marker
	})
	if !errors.Is(err, marker) {
		t.Fatalf("transaction error = %v, want marker", err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		if _, err := tx.Conversations().Get(ctx, item.ID); !errors.Is(err, ports.ErrNotFound) {
			return errors.New("conversation unexpectedly survived rollback")
		}
		if _, err := tx.Messages().Get(ctx, user.ID); !errors.Is(err, ports.ErrNotFound) {
			return errors.New("message unexpectedly survived rollback")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestRepositoriesPersistChronologicalMessagesAndActivity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chat.sqlite")
	store := openTestStore(t, path)
	ctx := context.Background()
	start := time.Now().UTC().Truncate(time.Second)
	item := testConversation(t, "conversation-1", start)
	user, err := conversation.NewUserMessage("message-1", item.ID, 1, "hello", start.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	assistant, err := conversation.NewAssistantMessage("message-2", item.ID, 2, start.Add(2*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		if err := tx.Conversations().Create(ctx, item); err != nil {
			return err
		}
		if err := tx.Messages().Create(ctx, user); err != nil {
			return err
		}
		return tx.Messages().Create(ctx, assistant)
	}); err != nil {
		t.Fatal(err)
	}

	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		got, err := tx.Conversations().Get(ctx, item.ID)
		if err != nil {
			return err
		}
		if !got.LastActivityAt.Equal(assistant.CreatedAt) || !got.UpdatedAt.Equal(assistant.CreatedAt) {
			return errors.New("conversation activity timestamp did not follow message creation")
		}
		next, err := tx.Messages().NextSequence(ctx, item.ID)
		if err != nil {
			return err
		}
		if next != 3 {
			return errors.New("next sequence is not monotonic")
		}
		messages, err := tx.Messages().ListByConversation(ctx, item.ID)
		if err != nil {
			return err
		}
		if len(messages) != 2 || messages[0].ID != user.ID || messages[1].ID != assistant.ID {
			return errors.New("messages were not returned in sequence order")
		}
		gotUser, err := tx.Messages().Get(ctx, user.ID)
		if err != nil {
			return err
		}
		gotUser.Content = "changed user content"
		if err := tx.Messages().Update(ctx, gotUser); !errors.Is(err, conversation.ErrImmutableMessage) {
			return errors.New("user message update was not rejected")
		}
		if err := got.Rename("Renamed locally", assistant.UpdatedAt.Add(time.Second)); err != nil {
			return err
		}
		if err := tx.Conversations().Update(ctx, got); err != nil {
			return err
		}
		listed, err := tx.Conversations().List(ctx)
		if err != nil {
			return err
		}
		if len(listed) != 1 || listed[0].Title != "Renamed locally" {
			return errors.New("conversation listing or update failed")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store = openTestStore(t, path)
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		messages, err := tx.Messages().ListByConversation(ctx, item.ID)
		if err != nil {
			return err
		}
		if len(messages) != 2 || messages[0].Content != "hello" || messages[1].Status != conversation.StatusStreaming {
			return errors.New("reopened database did not preserve messages")
		}
		got, err := tx.Conversations().Get(ctx, item.ID)
		if err != nil {
			return err
		}
		if got.Title != "Renamed locally" {
			return errors.New("reopened database did not preserve conversation update")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestConversationListOrdersByLastActivity(t *testing.T) {
	store := openTestStore(t, filepath.Join(t.TempDir(), "chat.sqlite"))
	ctx := context.Background()
	start := time.Now().UTC().Truncate(time.Second)
	older := testConversation(t, "conversation-a", start)
	newer := testConversation(t, "conversation-b", start.Add(time.Second))
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		if err := tx.Conversations().Create(ctx, older); err != nil {
			return err
		}
		return tx.Conversations().Create(ctx, newer)
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		messages, err := tx.Conversations().List(ctx)
		if err != nil {
			return err
		}
		if len(messages) != 2 || messages[0].ID != newer.ID || messages[1].ID != older.ID {
			return errors.New("conversation list is not ordered by recent activity")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	activity := start.Add(2 * time.Second)
	message, err := conversation.NewUserMessage("message-a", older.ID, 1, "recent activity", activity)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		return tx.Messages().Create(ctx, message)
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		messages, err := tx.Conversations().List(ctx)
		if err != nil {
			return err
		}
		if len(messages) != 2 || messages[0].ID != older.ID {
			return errors.New("new message did not move its conversation to the top")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestMessageUpdateIsTransactionalAndCannotDiscardPartialContent(t *testing.T) {
	store := openTestStore(t, filepath.Join(t.TempDir(), "chat.sqlite"))
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	item := testConversation(t, "conversation-1", now)
	assistant, err := conversation.NewAssistantMessage("message-1", item.ID, 1, now.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		if err := tx.Conversations().Create(ctx, item); err != nil {
			return err
		}
		return tx.Messages().Create(ctx, assistant)
	}); err != nil {
		t.Fatal(err)
	}

	if err := assistant.CheckpointContent("partial", now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		return tx.Messages().Update(ctx, assistant)
	}); err != nil {
		t.Fatal(err)
	}
	assistant.Content = "part"
	if err := assistant.MarkCompleted("response-1", now.Add(3*time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		return tx.Messages().Update(ctx, assistant)
	}); !errors.Is(err, ports.ErrConflict) {
		t.Fatalf("truncating persisted update error = %v, want conflict", err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		got, err := tx.Messages().Get(ctx, assistant.ID)
		if err != nil {
			return err
		}
		if got.Content != "partial" || got.Status != conversation.StatusStreaming {
			return errors.New("failed update changed persisted partial response")
		}
		if err := got.MarkCompleted("response-1", now.Add(4*time.Second)); err != nil {
			return err
		}
		if err := tx.Messages().Update(ctx, got); err != nil {
			return err
		}
		completed, err := tx.Messages().Get(ctx, assistant.ID)
		if err != nil {
			return err
		}
		if completed.Status != conversation.StatusCompleted || completed.Content != "partial" || completed.ProviderResponseID != "response-1" {
			return errors.New("assistant completion did not persist terminal status and metadata")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestStartupRecoveryPreservesPartialAssistantOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chat.sqlite")
	store := openTestStore(t, path)
	ctx := context.Background()
	start := time.Now().UTC().Truncate(time.Second)
	item := testConversation(t, "conversation-1", start)
	user, err := conversation.NewUserMessage("user-1", item.ID, 1, "hello", start.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	assistant, err := conversation.NewAssistantMessage("assistant-1", item.ID, 2, start.Add(2*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if err := assistant.CheckpointContent("partial output", start.Add(3*time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		if err := tx.Conversations().Create(ctx, item); err != nil {
			return err
		}
		if err := tx.Messages().Create(ctx, user); err != nil {
			return err
		}
		return tx.Messages().Create(ctx, assistant)
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		return tx.Messages().Update(ctx, assistant)
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	store = openTestStore(t, path)
	recoveryTime := start.Add(4 * time.Second)
	recovered, err := store.RecoverStaleStreaming(ctx, recoveryTime)
	if err != nil {
		t.Fatal(err)
	}
	if recovered != 1 {
		t.Fatalf("recovered = %d, want 1", recovered)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		got, err := tx.Messages().Get(ctx, assistant.ID)
		if err != nil {
			return err
		}
		if got.Status != conversation.StatusInterrupted || got.Content != "partial output" || got.ErrorCode != "interrupted" {
			return errors.New("recovery did not preserve and reconcile partial assistant message")
		}
		gotConversation, err := tx.Conversations().Get(ctx, item.ID)
		if err != nil {
			return err
		}
		if !gotConversation.LastActivityAt.Equal(recoveryTime) {
			return errors.New("recovery did not advance conversation activity time")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if recovered, err := store.RecoverStaleStreaming(ctx, recoveryTime.Add(time.Second)); err != nil || recovered != 0 {
		t.Fatalf("second recovery = %d, %v; want 0, nil", recovered, err)
	}
}

func TestForeignKeyAndSequenceConstraints(t *testing.T) {
	store := openTestStore(t, filepath.Join(t.TempDir(), "chat.sqlite"))
	ctx := context.Background()
	now := time.Now().UTC()
	message, err := conversation.NewUserMessage("message-1", "missing-conversation", 1, "hello", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		return tx.Messages().Create(ctx, message)
	}); err == nil {
		t.Fatal("foreign-key constraint allowed an orphan message")
	}

	item := testConversation(t, "conversation-1", now)
	validMessage, err := conversation.NewUserMessage("message-1", item.ID, 1, "hello", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.WithinTransaction(ctx, func(tx ports.Transaction) error {
		if err := tx.Conversations().Create(ctx, item); err != nil {
			return err
		}
		if err := tx.Messages().Create(ctx, validMessage); err != nil {
			return err
		}
		duplicate, err := conversation.NewUserMessage("message-2", item.ID, 1, "again", now.Add(time.Second))
		if err != nil {
			return err
		}
		return tx.Messages().Create(ctx, duplicate)
	}); err == nil {
		t.Fatal("unique conversation sequence constraint was not enforced")
	}
}

func TestRepositoryReturnsNotFoundForMissingConversationMessages(t *testing.T) {
	store := openTestStore(t, filepath.Join(t.TempDir(), "chat.sqlite"))
	if err := store.WithinTransaction(context.Background(), func(tx ports.Transaction) error {
		if _, err := tx.Conversations().Get(context.Background(), "missing"); !errors.Is(err, ports.ErrNotFound) {
			return errors.New("missing conversation did not return repository not-found")
		}
		if _, err := tx.Messages().ListByConversation(context.Background(), "missing"); !errors.Is(err, ports.ErrNotFound) {
			return errors.New("missing conversation message list did not return repository not-found")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mafo02/chat-tui/internal/application/ports"
	"github.com/mafo02/chat-tui/internal/domain/conversation"
)

type transaction struct {
	tx            *sql.Tx
	conversations conversationRepository
	messages      messageRepository
}

func newTransaction(tx *sql.Tx) transaction {
	return transaction{
		tx:            tx,
		conversations: conversationRepository{tx: tx},
		messages:      messageRepository{tx: tx},
	}
}

func (t transaction) Conversations() ports.ConversationRepository { return t.conversations }
func (t transaction) Messages() ports.MessageRepository           { return t.messages }

type conversationRepository struct{ tx *sql.Tx }

func (r conversationRepository) Create(ctx context.Context, item conversation.Conversation) error {
	if err := item.Validate(); err != nil {
		return err
	}
	_, err := r.tx.ExecContext(ctx, `
		INSERT INTO conversations (id, title, provider_id, model_id, created_at, updated_at, last_activity_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, item.ID, item.Title, item.ProviderID, item.ModelID,
		formatTimestamp(item.CreatedAt), formatTimestamp(item.UpdatedAt), formatTimestamp(item.LastActivityAt))
	if err != nil {
		return fmt.Errorf("create conversation: %w", err)
	}
	return nil
}

func (r conversationRepository) Get(ctx context.Context, id conversation.ID) (conversation.Conversation, error) {
	item, err := scanConversation(r.tx.QueryRowContext(ctx, `
		SELECT id, title, provider_id, model_id, created_at, updated_at, last_activity_at
		FROM conversations WHERE id = ?
	`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return conversation.Conversation{}, ports.ErrNotFound
	}
	if err != nil {
		return conversation.Conversation{}, fmt.Errorf("get conversation: %w", err)
	}
	return item, nil
}

func (r conversationRepository) List(ctx context.Context) ([]conversation.Conversation, error) {
	rows, err := r.tx.QueryContext(ctx, `
		SELECT id, title, provider_id, model_id, created_at, updated_at, last_activity_at
		FROM conversations ORDER BY last_activity_at DESC, id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}
	defer rows.Close()

	items := make([]conversation.Conversation, 0)
	for rows.Next() {
		item, err := scanConversation(rows)
		if err != nil {
			return nil, fmt.Errorf("read conversation: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate conversations: %w", err)
	}
	return items, nil
}

func (r conversationRepository) Update(ctx context.Context, item conversation.Conversation) error {
	if err := item.Validate(); err != nil {
		return err
	}
	result, err := r.tx.ExecContext(ctx, `
		UPDATE conversations
		SET title = ?, provider_id = ?, model_id = ?, updated_at = ?, last_activity_at = ?
		WHERE id = ?
	`, item.Title, item.ProviderID, item.ModelID, formatTimestamp(item.UpdatedAt),
		formatTimestamp(item.LastActivityAt), item.ID)
	if err != nil {
		return fmt.Errorf("update conversation: %w", err)
	}
	return requireOneRow(result, "update conversation")
}

type messageRepository struct{ tx *sql.Tx }

func (r messageRepository) Create(ctx context.Context, item conversation.Message) error {
	if err := item.Validate(); err != nil {
		return err
	}
	if item.Role == conversation.RoleAssistant && item.Status != conversation.StatusStreaming {
		return fmt.Errorf("%w: new assistant messages must be streaming", ports.ErrConflict)
	}
	_, err := r.tx.ExecContext(ctx, `
		INSERT INTO messages (
			id, conversation_id, sequence, role, content, status,
			provider_response_id, error_code, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, item.ID, item.ConversationID, item.Sequence, item.Role, item.Content, item.Status,
		item.ProviderResponseID, item.ErrorCode, formatTimestamp(item.CreatedAt), formatTimestamp(item.UpdatedAt))
	if err != nil {
		return fmt.Errorf("create message: %w", err)
	}
	if err := touchConversation(ctx, r.tx, item.ConversationID, item.UpdatedAt); err != nil {
		return fmt.Errorf("update conversation activity after message creation: %w", err)
	}
	return nil
}

func (r messageRepository) Get(ctx context.Context, id conversation.ID) (conversation.Message, error) {
	item, err := scanMessage(r.tx.QueryRowContext(ctx, `
		SELECT id, conversation_id, sequence, role, content, status,
		       provider_response_id, error_code, created_at, updated_at
		FROM messages WHERE id = ?
	`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return conversation.Message{}, ports.ErrNotFound
	}
	if err != nil {
		return conversation.Message{}, fmt.Errorf("get message: %w", err)
	}
	return item, nil
}

func (r messageRepository) ListByConversation(ctx context.Context, conversationID conversation.ID) ([]conversation.Message, error) {
	if _, err := (conversationRepository{tx: r.tx}).Get(ctx, conversationID); err != nil {
		return nil, err
	}
	rows, err := r.tx.QueryContext(ctx, `
		SELECT id, conversation_id, sequence, role, content, status,
		       provider_response_id, error_code, created_at, updated_at
		FROM messages WHERE conversation_id = ? ORDER BY sequence ASC
	`, conversationID)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()

	items := make([]conversation.Message, 0)
	for rows.Next() {
		item, err := scanMessage(rows)
		if err != nil {
			return nil, fmt.Errorf("read message: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}
	return items, nil
}

func (r messageRepository) NextSequence(ctx context.Context, conversationID conversation.ID) (int64, error) {
	if _, err := (conversationRepository{tx: r.tx}).Get(ctx, conversationID); err != nil {
		return 0, err
	}
	var sequence int64
	if err := r.tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(sequence), 0) + 1 FROM messages WHERE conversation_id = ?
	`, conversationID).Scan(&sequence); err != nil {
		return 0, fmt.Errorf("get next message sequence: %w", err)
	}
	return sequence, nil
}

func (r messageRepository) Update(ctx context.Context, item conversation.Message) error {
	if err := item.Validate(); err != nil {
		return err
	}
	if item.Role == conversation.RoleUser {
		return conversation.ErrImmutableMessage
	}
	result, err := r.tx.ExecContext(ctx, `
		UPDATE messages
		SET content = ?, status = ?, provider_response_id = ?, error_code = ?, updated_at = ?
		WHERE id = ? AND conversation_id = ? AND role = 'assistant' AND status = 'streaming'
		  AND substr(?, 1, length(content)) = content AND updated_at <= ?
	`, item.Content, item.Status, item.ProviderResponseID, item.ErrorCode,
		formatTimestamp(item.UpdatedAt), item.ID, item.ConversationID, item.Content, formatTimestamp(item.UpdatedAt))
	if err != nil {
		return fmt.Errorf("update assistant message: %w", err)
	}
	if err := requireAssistantUpdate(ctx, result, r.tx, item.ID); err != nil {
		return err
	}
	if err := touchConversation(ctx, r.tx, item.ConversationID, item.UpdatedAt); err != nil {
		return fmt.Errorf("update conversation activity after assistant update: %w", err)
	}
	return nil
}

func (r messageRepository) listStreaming(ctx context.Context) ([]conversation.Message, error) {
	rows, err := r.tx.QueryContext(ctx, `
		SELECT id, conversation_id, sequence, role, content, status,
		       provider_response_id, error_code, created_at, updated_at
		FROM messages WHERE role = 'assistant' AND status = 'streaming'
		ORDER BY conversation_id, sequence
	`)
	if err != nil {
		return nil, fmt.Errorf("list streaming messages: %w", err)
	}
	defer rows.Close()

	items := make([]conversation.Message, 0)
	for rows.Next() {
		item, err := scanMessage(rows)
		if err != nil {
			return nil, fmt.Errorf("read streaming message: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate streaming messages: %w", err)
	}
	return items, nil
}

type scanner interface{ Scan(...any) error }

func scanConversation(row scanner) (conversation.Conversation, error) {
	var item conversation.Conversation
	var id, createdAt, updatedAt, lastActivityAt string
	if err := row.Scan(&id, &item.Title, &item.ProviderID, &item.ModelID, &createdAt, &updatedAt, &lastActivityAt); err != nil {
		return conversation.Conversation{}, err
	}
	item.ID = conversation.ID(id)
	var err error
	if item.CreatedAt, err = parseTimestamp(createdAt); err != nil {
		return conversation.Conversation{}, err
	}
	if item.UpdatedAt, err = parseTimestamp(updatedAt); err != nil {
		return conversation.Conversation{}, err
	}
	if item.LastActivityAt, err = parseTimestamp(lastActivityAt); err != nil {
		return conversation.Conversation{}, err
	}
	if err := item.Validate(); err != nil {
		return conversation.Conversation{}, fmt.Errorf("invalid stored conversation: %w", err)
	}
	return item, nil
}

func scanMessage(row scanner) (conversation.Message, error) {
	var item conversation.Message
	var id, conversationID, role, status, createdAt, updatedAt string
	if err := row.Scan(&id, &conversationID, &item.Sequence, &role, &item.Content, &status,
		&item.ProviderResponseID, &item.ErrorCode, &createdAt, &updatedAt); err != nil {
		return conversation.Message{}, err
	}
	item.ID = conversation.ID(id)
	item.ConversationID = conversation.ID(conversationID)
	item.Role = conversation.Role(role)
	item.Status = conversation.MessageStatus(status)
	var err error
	if item.CreatedAt, err = parseTimestamp(createdAt); err != nil {
		return conversation.Message{}, err
	}
	if item.UpdatedAt, err = parseTimestamp(updatedAt); err != nil {
		return conversation.Message{}, err
	}
	if err := item.Validate(); err != nil {
		return conversation.Message{}, fmt.Errorf("invalid stored message: %w", err)
	}
	return item, nil
}

func touchConversation(ctx context.Context, tx *sql.Tx, id conversation.ID, activityTime time.Time) error {
	repo := conversationRepository{tx: tx}
	item, err := repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := item.Touch(activityTime); err != nil {
		return err
	}
	return repo.Update(ctx, item)
}

func requireOneRow(result sql.Result, operation string) error {
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s rows affected: %w", operation, err)
	}
	if count == 0 {
		return ports.ErrNotFound
	}
	return nil
}

func requireAssistantUpdate(ctx context.Context, result sql.Result, tx *sql.Tx, id conversation.ID) error {
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update assistant message rows affected: %w", err)
	}
	if count != 0 {
		return nil
	}
	var exists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM messages WHERE id = ?`, id).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check assistant message update conflict: %w", err)
	}
	return ports.ErrConflict
}

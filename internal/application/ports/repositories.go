// Package ports declares application-owned persistence contracts.
package ports

import (
	"context"
	"errors"
	"time"

	"github.com/mafo02/chat-tui/internal/domain/conversation"
)

var (
	ErrNotFound = errors.New("repository: record not found")
	ErrConflict = errors.New("repository: record conflict")
)

type ConversationRepository interface {
	Create(context.Context, conversation.Conversation) error
	Get(context.Context, conversation.ID) (conversation.Conversation, error)
	List(context.Context) ([]conversation.Conversation, error)
	Update(context.Context, conversation.Conversation) error
}

type MessageRepository interface {
	Create(context.Context, conversation.Message) error
	Get(context.Context, conversation.ID) (conversation.Message, error)
	ListByConversation(context.Context, conversation.ID) ([]conversation.Message, error)
	NextSequence(context.Context, conversation.ID) (int64, error)
	Update(context.Context, conversation.Message) error
}

// Transaction exposes repository contracts without leaking SQL types.
type Transaction interface {
	Conversations() ConversationRepository
	Messages() MessageRepository
}

type UnitOfWork interface {
	WithinTransaction(context.Context, func(Transaction) error) error
}

type Recovery interface {
	RecoverStaleStreaming(context.Context, time.Time) (int, error)
}

package conversation

import (
	"fmt"
	"strings"
	"time"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type MessageStatus string

const (
	StatusCompleted   MessageStatus = "completed"
	StatusStreaming   MessageStatus = "streaming"
	StatusCancelled   MessageStatus = "cancelled"
	StatusFailed      MessageStatus = "failed"
	StatusInterrupted MessageStatus = "interrupted"
)

// Message is an immutable user message or a lifecycle-managed assistant
// response. Content is plain text in M1.
type Message struct {
	ID                 ID
	ConversationID     ID
	Sequence           int64
	Role               Role
	Content            string
	Status             MessageStatus
	ProviderResponseID string
	ErrorCode          string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func NewUserMessage(id, conversationID ID, sequence int64, content string, now time.Time) (Message, error) {
	now = now.UTC()
	m := Message{
		ID:             id,
		ConversationID: conversationID,
		Sequence:       sequence,
		Role:           RoleUser,
		Content:        content,
		Status:         StatusCompleted,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := m.Validate(); err != nil {
		return Message{}, err
	}
	return m, nil
}

func NewAssistantMessage(id, conversationID ID, sequence int64, now time.Time) (Message, error) {
	now = now.UTC()
	m := Message{
		ID:             id,
		ConversationID: conversationID,
		Sequence:       sequence,
		Role:           RoleAssistant,
		Status:         StatusStreaming,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := m.Validate(); err != nil {
		return Message{}, err
	}
	return m, nil
}

func (m Message) Validate() error {
	if strings.TrimSpace(string(m.ID)) == "" || strings.TrimSpace(string(m.ConversationID)) == "" {
		return fmt.Errorf("%w: empty identifier", ErrInvalidMessage)
	}
	if m.Sequence < 1 {
		return fmt.Errorf("%w: sequence must be positive", ErrInvalidMessage)
	}
	if m.CreatedAt.IsZero() || m.UpdatedAt.IsZero() || m.UpdatedAt.Before(m.CreatedAt) {
		return fmt.Errorf("%w: invalid timestamps", ErrInvalidMessage)
	}
	switch m.Role {
	case RoleUser:
		if m.Status != StatusCompleted || strings.TrimSpace(m.Content) == "" || m.ProviderResponseID != "" || m.ErrorCode != "" {
			return fmt.Errorf("%w: user messages require text, completed status, and no provider error metadata", ErrInvalidMessage)
		}
	case RoleAssistant:
		if !validAssistantStatus(m.Status) {
			return fmt.Errorf("%w: unsupported assistant status %q", ErrInvalidMessage, m.Status)
		}
		if m.Status == StatusFailed || m.Status == StatusInterrupted {
			if !validErrorCode(m.ErrorCode) {
				return fmt.Errorf("%w: %s messages require a safe error code", ErrInvalidMessage, m.Status)
			}
		} else if m.ErrorCode != "" {
			return fmt.Errorf("%w: %s messages cannot have an error code", ErrInvalidMessage, m.Status)
		}
	default:
		return fmt.Errorf("%w: unsupported role %q", ErrInvalidMessage, m.Role)
	}
	return nil
}

func validAssistantStatus(status MessageStatus) bool {
	switch status {
	case StatusStreaming, StatusCompleted, StatusCancelled, StatusFailed, StatusInterrupted:
		return true
	default:
		return false
	}
}

func validErrorCode(code string) bool {
	if len(code) == 0 || len(code) > 64 {
		return false
	}
	for _, char := range code {
		if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '_' && char != '-' {
			return false
		}
	}
	return true
}

// CheckpointContent replaces the persisted snapshot only when it extends the
// current content. It can only be used while the assistant response streams.
func (m *Message) CheckpointContent(content string, now time.Time) error {
	if err := m.requireStreamingAssistant(); err != nil {
		return err
	}
	if !strings.HasPrefix(content, m.Content) {
		return fmt.Errorf("%w: checkpoint would discard content", ErrInvalidTransition)
	}
	if err := m.touch(now); err != nil {
		return err
	}
	m.Content = content
	return nil
}

func (m *Message) MarkCompleted(providerResponseID string, now time.Time) error {
	if err := m.requireStreamingAssistant(); err != nil {
		return err
	}
	if err := m.touch(now); err != nil {
		return err
	}
	m.Status = StatusCompleted
	m.ProviderResponseID = providerResponseID
	m.ErrorCode = ""
	return nil
}

func (m *Message) MarkCancelled(now time.Time) error {
	return m.finish(StatusCancelled, "", now)
}

func (m *Message) MarkFailed(errorCode string, now time.Time) error {
	if !validErrorCode(errorCode) {
		return fmt.Errorf("%w: failed status requires a safe error code", ErrInvalidTransition)
	}
	return m.finish(StatusFailed, errorCode, now)
}

func (m *Message) MarkInterrupted(now time.Time) error {
	return m.finish(StatusInterrupted, "interrupted", now)
}

func (m *Message) finish(status MessageStatus, errorCode string, now time.Time) error {
	if err := m.requireStreamingAssistant(); err != nil {
		return err
	}
	if err := m.touch(now); err != nil {
		return err
	}
	m.Status = status
	m.ErrorCode = errorCode
	return nil
}

func (m *Message) requireStreamingAssistant() error {
	if m.Role == RoleUser {
		return ErrImmutableMessage
	}
	if m.Role != RoleAssistant || m.Status != StatusStreaming {
		return fmt.Errorf("%w: only streaming assistant messages can change", ErrInvalidTransition)
	}
	return nil
}

func (m *Message) touch(now time.Time) error {
	now = now.UTC()
	if now.Before(m.UpdatedAt) {
		return fmt.Errorf("%w: message timestamp moved backwards", ErrInvalidTransition)
	}
	m.UpdatedAt = now
	return nil
}

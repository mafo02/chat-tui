package conversation

import (
	"errors"
	"testing"
	"time"
)

func TestNewIDReturnsUUIDv4(t *testing.T) {
	id, err := NewID()
	if err != nil {
		t.Fatal(err)
	}
	if len(id) != 36 || id[14] != '4' {
		t.Fatalf("ID %q is not a UUIDv4", id)
	}
	if id[19] != '8' && id[19] != '9' && id[19] != 'a' && id[19] != 'b' {
		t.Fatalf("ID %q has an invalid UUID variant", id)
	}
}

func TestConversationAndMessageConstructorsSetM1Defaults(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.FixedZone("local", 3600))
	item, err := NewConversation("conversation-1", "openai", "model-test", now)
	if err != nil {
		t.Fatal(err)
	}
	if item.Title != DefaultTitle || item.CreatedAt.Location() != time.UTC {
		t.Fatalf("unexpected conversation defaults: %+v", item)
	}

	user, err := NewUserMessage("message-1", item.ID, 1, "  hello  ", now)
	if err != nil {
		t.Fatal(err)
	}
	if user.Status != StatusCompleted || user.Content != "  hello  " {
		t.Fatalf("unexpected user message: %+v", user)
	}
	assistant, err := NewAssistantMessage("message-2", item.ID, 2, now)
	if err != nil {
		t.Fatal(err)
	}
	if assistant.Status != StatusStreaming || assistant.Content != "" {
		t.Fatalf("unexpected assistant message: %+v", assistant)
	}
}

func TestUserMessageRejectsWhitespaceAndInvalidSequence(t *testing.T) {
	now := time.Now().UTC()
	if _, err := NewUserMessage("m1", "c1", 1, " \n\t", now); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("whitespace message error = %v", err)
	}
	if _, err := NewUserMessage("m1", "c1", 0, "hello", now); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("zero sequence error = %v", err)
	}
}

func TestAssistantLifecyclePreservesContentAndRejectsInvalidTransitions(t *testing.T) {
	start := time.Now().UTC().Truncate(time.Second)
	item, err := NewAssistantMessage("m1", "c1", 1, start)
	if err != nil {
		t.Fatal(err)
	}

	if err := item.CheckpointContent("partial", start.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := item.CheckpointContent("part", start.Add(2*time.Second)); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("truncating checkpoint error = %v", err)
	}
	if err := item.MarkFailed("network", start.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	if item.Status != StatusFailed || item.Content != "partial" || item.ErrorCode != "network" {
		t.Fatalf("failed message did not retain partial content: %+v", item)
	}
	if err := item.MarkCompleted("response-1", start.Add(3*time.Second)); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("terminal transition error = %v", err)
	}
}

func TestAssistantTerminalStatuses(t *testing.T) {
	for _, test := range []struct {
		name   string
		finish func(*Message, time.Time) error
		status MessageStatus
	}{
		{"completed", func(m *Message, t time.Time) error { return m.MarkCompleted("r-1", t) }, StatusCompleted},
		{"cancelled", (*Message).MarkCancelled, StatusCancelled},
		{"failed", func(m *Message, t time.Time) error { return m.MarkFailed("provider", t) }, StatusFailed},
		{"interrupted", (*Message).MarkInterrupted, StatusInterrupted},
	} {
		t.Run(test.name, func(t *testing.T) {
			now := time.Now().UTC()
			message, err := NewAssistantMessage("m1", "c1", 1, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := test.finish(&message, now.Add(time.Second)); err != nil {
				t.Fatal(err)
			}
			if message.Status != test.status {
				t.Fatalf("status = %q, want %q", message.Status, test.status)
			}
			if err := message.Validate(); err != nil {
				t.Fatalf("terminal message invalid: %v", err)
			}
		})
	}
}

func TestUserMessageCannotTransition(t *testing.T) {
	message, err := NewUserMessage("m1", "c1", 1, "hello", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := message.MarkCancelled(time.Now().Add(time.Second)); !errors.Is(err, ErrImmutableMessage) {
		t.Fatalf("user status transition error = %v", err)
	}
	if err := message.CheckpointContent("changed", time.Now().Add(time.Second)); !errors.Is(err, ErrImmutableMessage) {
		t.Fatalf("user content mutation error = %v", err)
	}
}

func TestDomainRejectsBackwardActivityTimes(t *testing.T) {
	now := time.Now().UTC()
	item, err := NewConversation("c1", "openai", "model", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := item.Touch(now.Add(-time.Second)); !errors.Is(err, ErrInvalidConversation) {
		t.Fatalf("backward conversation time error = %v", err)
	}
	message, err := NewAssistantMessage("m1", item.ID, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := message.CheckpointContent("x", now.Add(-time.Second)); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("backward message time error = %v", err)
	}
}

func TestConversationTitleAndErrorCodeBounds(t *testing.T) {
	now := time.Now().UTC()
	item, err := NewConversation("c1", "openai", "model", now)
	if err != nil {
		t.Fatal(err)
	}
	tooLong := make([]rune, maxTitleRunes+1)
	for i := range tooLong {
		tooLong[i] = 'x'
	}
	if err := item.Rename(string(tooLong), now.Add(time.Second)); !errors.Is(err, ErrInvalidConversation) {
		t.Fatalf("long title error = %v", err)
	}
	message, err := NewAssistantMessage("m1", item.ID, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := message.MarkFailed("provider timeout with sensitive details", now.Add(time.Second)); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("unsafe error code error = %v", err)
	}
}

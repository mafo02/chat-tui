package conversation

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const DefaultTitle = "New conversation"

const maxTitleRunes = 120

// Conversation is the provider-independent local record for a discussion.
type Conversation struct {
	ID             ID
	Title          string
	ProviderID     string
	ModelID        string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	LastActivityAt time.Time
}

// NewConversation creates a new local conversation with the agreed initial
// title. A model may remain unset until provider configuration is available.
func NewConversation(id ID, providerID, modelID string, now time.Time) (Conversation, error) {
	now = now.UTC()
	c := Conversation{
		ID:             id,
		Title:          DefaultTitle,
		ProviderID:     strings.TrimSpace(providerID),
		ModelID:        strings.TrimSpace(modelID),
		CreatedAt:      now,
		UpdatedAt:      now,
		LastActivityAt: now,
	}
	if err := c.Validate(); err != nil {
		return Conversation{}, err
	}
	return c, nil
}

func (c Conversation) Validate() error {
	if strings.TrimSpace(string(c.ID)) == "" {
		return fmt.Errorf("%w: empty ID", ErrInvalidConversation)
	}
	if strings.TrimSpace(c.Title) == "" {
		return fmt.Errorf("%w: empty title", ErrInvalidConversation)
	}
	if utf8.RuneCountInString(c.Title) > maxTitleRunes {
		return fmt.Errorf("%w: title exceeds %d characters", ErrInvalidConversation, maxTitleRunes)
	}
	if strings.TrimSpace(c.ProviderID) == "" {
		return fmt.Errorf("%w: empty provider ID", ErrInvalidConversation)
	}
	if c.CreatedAt.IsZero() || c.UpdatedAt.IsZero() || c.LastActivityAt.IsZero() {
		return fmt.Errorf("%w: timestamps are required", ErrInvalidConversation)
	}
	if c.UpdatedAt.Before(c.CreatedAt) || c.LastActivityAt.Before(c.CreatedAt) || c.UpdatedAt.Before(c.LastActivityAt) {
		return fmt.Errorf("%w: inconsistent timestamps", ErrInvalidConversation)
	}
	return nil
}

// Rename updates the local conversation title.
func (c *Conversation) Rename(title string, now time.Time) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return fmt.Errorf("%w: empty title", ErrInvalidConversation)
	}
	if utf8.RuneCountInString(title) > maxTitleRunes {
		return fmt.Errorf("%w: title exceeds %d characters", ErrInvalidConversation, maxTitleRunes)
	}
	if err := c.touch(now); err != nil {
		return err
	}
	c.Title = title
	return nil
}

// Touch records activity caused by adding or updating a message.
func (c *Conversation) Touch(now time.Time) error {
	return c.touch(now)
}

func (c *Conversation) touch(now time.Time) error {
	now = now.UTC()
	if now.Before(c.LastActivityAt) {
		return fmt.Errorf("%w: activity timestamp moved backwards", ErrInvalidConversation)
	}
	c.UpdatedAt = now
	c.LastActivityAt = now
	return nil
}

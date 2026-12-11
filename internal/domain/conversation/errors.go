package conversation

import "errors"

var (
	ErrInvalidConversation = errors.New("conversation domain: invalid conversation")
	ErrInvalidMessage      = errors.New("conversation domain: invalid message")
	ErrInvalidTransition   = errors.New("conversation domain: invalid message transition")
	ErrImmutableMessage    = errors.New("conversation domain: user messages are immutable")
)

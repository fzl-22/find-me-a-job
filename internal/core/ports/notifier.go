package ports

import "context"

// Message is an outbound notification message.
type Message struct {
	To          []string
	Subject     string
	Body        string
	Attachments []string
	IsHTML      bool
}

// Notifier is the contract for sending notifications (e.g. email).
type Notifier interface {
	Send(ctx context.Context, msg Message) error
}

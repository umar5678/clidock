package core

import (
	"errors"
	"time"
)

// ErrNotFound is what a store returns for an id it does not have.
var ErrNotFound = errors.New("not found")

// Store is the port to where conversations live.
type Store interface {
	List() ([]Conversation, error)
	Get(id string) (Conversation, error)
	Save(c Conversation) error
	Delete(id string) error
	Turns(id string) ([]Turn, error)
	AppendTurn(id string, t Turn) error
	Brief(id string) (string, error)
	SaveBrief(id, brief string) error
}

// Sink is the port to whoever watches a conversation, the window in practice.
type Sink interface {
	Publish(conversationID string, e Event)
}

// Clock is the port to time, so a test can set it.
type Clock interface{ Now() time.Time }

// Package core is the domain. It holds the types and the ports, and it
// imports nothing but the standard library. Every other package depends on
// core. Core depends on none of them.
package core

import "time"

// Mode is what the agent can do in the workspace. Each provider maps a mode
// to its own flags, so the UI never names a provider flag.
type Mode string

const (
	// ModeRead lets the agent read. A write or a command that needs
	// approval is denied, and the denial shows in the chat.
	ModeRead Mode = "read"
	// ModeEdit lets the agent create and edit files in the workspace.
	ModeEdit Mode = "edit"
)

// Valid reports whether m is a known mode.
func (m Mode) Valid() bool { return m == ModeRead || m == ModeEdit }

// Conversation is one chat. The app owns it. A provider session is only a
// cache that makes the next turn cheaper, see SessionRef.
type Conversation struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Provider  string     `json:"provider"`
	Model     string     `json:"model,omitempty"`
	Mode      Mode       `json:"mode"`
	Workspace string     `json:"workspace"`
	Session   SessionRef `json:"session"`
	// BriefThrough is the count of turns the brief already covers.
	BriefThrough int       `json:"briefThrough"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// SessionRef points at a session a provider CLI keeps on disk.
type SessionRef struct {
	Provider string    `json:"provider,omitempty"`
	ID       string    `json:"id,omitempty"`
	LastUsed time.Time `json:"lastUsed,omitzero"`
	// Turns is the count of turns the session has seen. A turn the session
	// did not see must be seeded, even inside the resume window.
	Turns int `json:"turns,omitempty"`
}

// Role names who wrote a turn.
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// TurnStatus is how an assistant turn ended.
type TurnStatus string

const (
	StatusComplete  TurnStatus = "complete"
	StatusCancelled TurnStatus = "cancelled"
	StatusFailed    TurnStatus = "failed"
)

// Turn is one message in the transcript. A user turn has one text block.
type Turn struct {
	ID       string     `json:"id"`
	Role     Role       `json:"role"`
	Blocks   []Block    `json:"blocks"`
	Status   TurnStatus `json:"status,omitempty"`
	Error    string     `json:"error,omitempty"`
	Provider string     `json:"provider,omitempty"`
	Usage    *Usage     `json:"usage,omitempty"`
	At       time.Time  `json:"at"`
}

// BlockKind names what a block holds.
type BlockKind string

const (
	BlockText   BlockKind = "text"
	BlockTool   BlockKind = "tool"
	BlockDenied BlockKind = "denied"
)

// Block is one part of a turn, in the order the agent produced it.
type Block struct {
	Kind BlockKind `json:"kind"`
	Text string    `json:"text,omitempty"`
	Tool *ToolCall `json:"tool,omitempty"`
}

// ToolCall is one tool the agent ran, or tried to run.
type ToolCall struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Input  string `json:"input,omitempty"`  // short, for a person to read
	Output string `json:"output,omitempty"` // an excerpt, never the whole output
	Done   bool   `json:"done"`
	Failed bool   `json:"failed,omitempty"`
}

// Usage is what a turn cost, as the provider reports it.
type Usage struct {
	InputTokens  int     `json:"inputTokens"`
	OutputTokens int     `json:"outputTokens"`
	CostUSD      float64 `json:"costUsd,omitempty"`
	DurationMS   int64   `json:"durationMs,omitempty"`
}

// Text joins the text blocks of a turn.
func (t Turn) Text() string {
	out := ""
	for _, b := range t.Blocks {
		if b.Kind == BlockText {
			out += b.Text
		}
	}
	return out
}

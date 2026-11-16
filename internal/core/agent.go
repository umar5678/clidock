package core

import "context"

// Agent is the port to one agent CLI on the user's machine. An adapter
// starts the official binary, and it never reads or stores a credential.
type Agent interface {
	Info() ProviderInfo
	// Status looks at the machine: is the binary there, is the user in.
	Status(ctx context.Context) ProviderStatus
	// Run does one turn in one short process. It calls emit for each event,
	// in order, from one goroutine. It returns when the process ends. When
	// ctx is cancelled, Run stops the process and returns ctx.Err().
	Run(ctx context.Context, req TurnRequest, emit func(Event)) error
}

// ProviderInfo is the fixed description of a provider. The setup screen
// shows it when the CLI is missing or the user is not signed in.
type ProviderInfo struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Binary       string `json:"binary"`
	InstallURL   string `json:"installUrl"`
	LoginCommand string `json:"loginCommand"`
	AuthURL      string `json:"authUrl"`
	// Experimental marks an adapter no one ran against the live binary yet.
	Experimental bool `json:"experimental,omitempty"`
}

// Tri is yes, no, or not known. A provider with no status command is "unknown".
type Tri string

const (
	Yes     Tri = "yes"
	No      Tri = "no"
	Unknown Tri = "unknown"
)

// ProviderStatus is what Status found.
type ProviderStatus struct {
	ProviderInfo
	Installed bool   `json:"installed"`
	Path      string `json:"path,omitempty"`
	Version   string `json:"version,omitempty"`
	LoggedIn  Tri    `json:"loggedIn"`
	Detail    string `json:"detail,omitempty"`
}

// Ready reports whether a turn can run. Unknown counts as ready: the turn
// itself then tells the truth.
func (s ProviderStatus) Ready() bool { return s.Installed && s.LoggedIn != No }

// TurnRequest is one turn for an agent.
type TurnRequest struct {
	Prompt    string
	Workspace string
	Mode      Mode
	Model     string
	// ResumeID asks the CLI to continue its own session. Empty starts fresh.
	ResumeID string
	// NoTools asks for a plain answer with no tool use. The brief writer sets it.
	NoTools bool
}

// EventKind names an Event.
type EventKind string

const (
	EvSession   EventKind = "session"    // SessionID is set
	EvTextDelta EventKind = "text_delta" // Text is set
	EvThinking  EventKind = "thinking"   // the model is reasoning, no content
	EvToolStart EventKind = "tool_start" // Tool is set
	EvToolEnd   EventKind = "tool_end"   // Tool is set, Done is true
	EvDenied    EventKind = "denied"     // Tool and Text (the reason) are set
	EvNotice    EventKind = "notice"     // Text is a line for the status bar
	EvDone      EventKind = "done"       // Usage is set
	EvError     EventKind = "error"      // Code and Text are set
	// EvEnd is the last event of every turn. The turn is saved by then, so
	// a watcher can load it. Adapters do not send it. The chat service does.
	EvEnd EventKind = "end"
)

// ErrorCode sorts a failure, so the UI can show the right help.
type ErrorCode string

const (
	ErrNotInstalled ErrorCode = "not_installed"
	ErrNotLoggedIn  ErrorCode = "not_logged_in"
	ErrResumeFailed ErrorCode = "resume_failed"
	ErrProvider     ErrorCode = "provider_error"
)

// Event is one thing that happened in a turn. Every adapter turns its own
// wire format into these, and nothing above the adapter sees the wire format.
type Event struct {
	Kind      EventKind `json:"kind"`
	Text      string    `json:"text,omitempty"`
	SessionID string    `json:"sessionId,omitempty"`
	Tool      *ToolCall `json:"tool,omitempty"`
	Usage     *Usage    `json:"usage,omitempty"`
	Code      ErrorCode `json:"code,omitempty"`
}

package claude

import (
	"encoding/json"
	"strings"

	"clidock/internal/core"
)

// parser turns the stream-json lines of `claude -p` into core events. It
// holds no process and reads no file, so a test can feed it a recording.
//
// The format is the one Claude Code 2.1 writes with
// --output-format stream-json --verbose --include-partial-messages.
// An unknown line type is skipped: the CLI adds types often.
type parser struct {
	// streamed holds the ids of messages whose text came as deltas, so the
	// full message that follows does not print the text a second time.
	streamed map[string]bool
	tools    map[string]*core.ToolCall
}

func newParser() *parser {
	return &parser{streamed: map[string]bool{}, tools: map[string]*core.ToolCall{}}
}

type line struct {
	Type            string       `json:"type"`
	Subtype         string       `json:"subtype"`
	SessionID       string       `json:"session_id"`
	ParentToolUseID *string      `json:"parent_tool_use_id"`
	APIMessageID    string       `json:"api_message_id"`
	Event           *streamEvent `json:"event"`
	Message         lazyMessage  `json:"message"`
	ToolName        string       `json:"tool_name"`
	ToolUseID       string       `json:"tool_use_id"`
	DecisionReason  string       `json:"decision_reason"`
	IsError         bool         `json:"is_error"`
	Result          string       `json:"result"`
	Errors          []string     `json:"errors"`
	DurationMS      int64        `json:"duration_ms"`
	TotalCostUSD    float64      `json:"total_cost_usd"`
	Usage           *usage       `json:"usage"`
}

type streamEvent struct {
	Type         string `json:"type"`
	ContentBlock struct {
		Type string `json:"type"`
	} `json:"content_block"`
	Delta struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"delta"`
}

// lazyMessage is the "message" field. It is an object on an assistant or a
// user line, and plain text on a permission_denied line.
type lazyMessage struct{ *message }

func (m *lazyMessage) UnmarshalJSON(raw []byte) error {
	var v message
	if json.Unmarshal(raw, &v) == nil {
		m.message = &v
	}
	return nil
}

type message struct {
	ID      string          `json:"id"`
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"` // a string or a list of blocks
}

type block struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
}

type usage struct {
	InputTokens         int `json:"input_tokens"`
	CacheCreationTokens int `json:"cache_creation_input_tokens"`
	CacheReadTokens     int `json:"cache_read_input_tokens"`
	OutputTokens        int `json:"output_tokens"`
}

func (p *parser) handle(raw []byte) []core.Event {
	var l line
	if json.Unmarshal(raw, &l) != nil {
		return nil
	}
	// A subagent's lines carry the id of the tool call that started it. The
	// chat shows that tool call, not the subagent's own stream.
	if l.ParentToolUseID != nil && *l.ParentToolUseID != "" {
		return nil
	}
	switch l.Type {
	case "system":
		return p.system(l)
	case "stream_event":
		return p.stream(l)
	case "assistant":
		return p.assistant(l)
	case "user":
		return p.toolResults(l)
	case "result":
		return p.result(l)
	}
	return nil
}

func (p *parser) system(l line) []core.Event {
	switch l.Subtype {
	case "init":
		return []core.Event{{Kind: core.EvSession, SessionID: l.SessionID}}
	case "permission_denied":
		t := p.tool(l.ToolUseID, l.ToolName)
		t.Done, t.Failed = true, true
		return []core.Event{{Kind: core.EvDenied, Tool: copyOf(t), Text: l.DecisionReason}}
	}
	return nil
}

func (p *parser) stream(l line) []core.Event {
	if l.Event == nil {
		return nil
	}
	switch l.Event.Type {
	case "content_block_start":
		if l.Event.ContentBlock.Type == "thinking" {
			return []core.Event{{Kind: core.EvThinking}}
		}
	case "content_block_delta":
		if l.Event.Delta.Type == "text_delta" && l.Event.Delta.Text != "" {
			p.streamed[l.APIMessageID] = true
			return []core.Event{{Kind: core.EvTextDelta, Text: l.Event.Delta.Text}}
		}
	}
	return nil
}

func (p *parser) assistant(l line) []core.Event {
	if l.Message.message == nil {
		return nil
	}
	var out []core.Event
	for _, b := range blocks(l.Message.Content) {
		switch b.Type {
		case "text":
			if !p.streamed[l.Message.ID] && b.Text != "" {
				out = append(out, core.Event{Kind: core.EvTextDelta, Text: b.Text})
			}
		case "tool_use":
			t := p.tool(b.ID, b.Name)
			t.Input = inputSummary(b.Input)
			out = append(out, core.Event{Kind: core.EvToolStart, Tool: copyOf(t)})
		}
	}
	return out
}

func (p *parser) toolResults(l line) []core.Event {
	if l.Message.message == nil {
		return nil
	}
	var out []core.Event
	for _, b := range blocks(l.Message.Content) {
		if b.Type != "tool_result" {
			continue
		}
		t, known := p.tools[b.ToolUseID]
		if !known || t.Done { // a denied call already closed
			continue
		}
		t.Done, t.Failed = true, b.IsError
		t.Output = core.OneLine(resultText(b.Content), 400)
		out = append(out, core.Event{Kind: core.EvToolEnd, Tool: copyOf(t)})
	}
	return out
}

func (p *parser) result(l line) []core.Event {
	if l.IsError {
		text := l.Result
		if text == "" {
			text = strings.Join(l.Errors, "\n")
		}
		if text == "" {
			text = "The CLI reported an error (" + l.Subtype + ")."
		}
		return []core.Event{{Kind: core.EvError, Code: core.ErrProvider, Text: text}}
	}
	u := &core.Usage{CostUSD: l.TotalCostUSD, DurationMS: l.DurationMS}
	if l.Usage != nil {
		u.InputTokens = l.Usage.InputTokens + l.Usage.CacheCreationTokens + l.Usage.CacheReadTokens
		u.OutputTokens = l.Usage.OutputTokens
	}
	return []core.Event{{Kind: core.EvDone, Usage: u}}
}

func (p *parser) tool(id, name string) *core.ToolCall {
	if t, ok := p.tools[id]; ok {
		return t
	}
	t := &core.ToolCall{ID: id, Name: name}
	p.tools[id] = t
	return t
}

func copyOf(t *core.ToolCall) *core.ToolCall { c := *t; return &c }

func blocks(raw json.RawMessage) []block {
	var bs []block
	if json.Unmarshal(raw, &bs) == nil {
		return bs
	}
	var s string
	if json.Unmarshal(raw, &s) == nil && s != "" {
		return []block{{Type: "text", Text: s}}
	}
	return nil
}

func resultText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var parts []string
	for _, b := range blocks(raw) {
		if b.Type == "text" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// inputSummary picks the one field a person wants to see from a tool input.
func inputSummary(raw json.RawMessage) string {
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return ""
	}
	for _, k := range []string{"command", "file_path", "path", "pattern", "url", "query", "description", "prompt", "skill"} {
		if s, ok := m[k].(string); ok && s != "" {
			return core.OneLine(s, 200)
		}
	}
	return core.OneLine(string(raw), 200)
}

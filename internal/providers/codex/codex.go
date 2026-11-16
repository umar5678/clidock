// Package codex is the adapter for the OpenAI Codex CLI, `codex`.
//
// EXPERIMENTAL. It follows the public docs for `codex exec --json`, and the
// parser has tests, but no one ran it against a live codex yet. Info marks
// it so, and the UI shows the mark. See docs/ARCHITECTURE.md, "Codex".
//
// Like every adapter, it starts the user's own binary and never reads,
// stores or sends a credential.
package codex

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"clidock/internal/core"
	"clidock/internal/providers/procrun"
)

// Agent is the Codex adapter.
type Agent struct{}

// New returns the adapter.
func New() *Agent { return &Agent{} }

// Info describes the provider.
func (*Agent) Info() core.ProviderInfo {
	return core.ProviderInfo{
		ID:           "codex",
		Name:         "Codex CLI",
		Binary:       "codex",
		InstallURL:   "https://developers.openai.com/codex/cli",
		LoginCommand: "codex login",
		AuthURL:      "https://developers.openai.com/codex/auth",
		Experimental: true,
	}
}

// Status finds the binary and runs `codex login status`. The docs do not
// fix the output of that command, so anything unclear is Unknown.
func (a *Agent) Status(ctx context.Context) core.ProviderStatus {
	st := core.ProviderStatus{ProviderInfo: a.Info(), LoggedIn: core.Unknown}
	path, ok := procrun.Find("codex")
	if !ok {
		st.Detail = "The codex command is not on this machine."
		return st
	}
	st.Installed, st.Path = true, path
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if v, code, err := procrun.Output(ctx, path, "--version"); err == nil && code == 0 {
		st.Version = strings.TrimSpace(strings.Split(v, "\n")[0])
	}
	if out, code, err := procrun.Output(ctx, path, "login", "status"); err == nil {
		low := strings.ToLower(out)
		switch {
		case strings.Contains(low, "not logged in"):
			st.LoggedIn = core.No
		case code == 0 && strings.Contains(low, "logged in"):
			st.LoggedIn = core.Yes
		}
	}
	return st
}

// args builds the command line. The "-" makes codex read the prompt from stdin.
func args(req core.TurnRequest) []string {
	a := []string{"exec"}
	if req.ResumeID != "" {
		a = append(a, "resume", req.ResumeID)
	}
	a = append(a, "--json", "--skip-git-repo-check")
	sandbox := "read-only"
	if req.Mode == core.ModeEdit && !req.NoTools {
		sandbox = "workspace-write"
	}
	a = append(a, "--sandbox", sandbox)
	if req.NoTools {
		a = append(a, "--ephemeral")
	}
	if req.Model != "" {
		a = append(a, "-m", req.Model)
	}
	return append(a, "-")
}

// Run does one turn.
func (a *Agent) Run(ctx context.Context, req core.TurnRequest, emit func(core.Event)) error {
	path, ok := procrun.Find("codex")
	if !ok {
		emit(core.Event{Kind: core.EvError, Code: core.ErrNotInstalled, Text: "The codex command is not on this machine."})
		return nil
	}
	ended := false
	res, err := procrun.Lines(ctx, procrun.Command{Path: path, Args: args(req), Dir: req.Workspace, Stdin: req.Prompt},
		func(raw []byte) {
			for _, e := range parse(raw) {
				if e.Kind == core.EvDone || e.Kind == core.EvError {
					if ended {
						continue
					}
					ended = true
				}
				emit(e)
			}
		})
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		emit(core.Event{Kind: core.EvError, Code: core.ErrProvider, Text: "Could not start codex: " + err.Error()})
		return nil
	}
	if !ended {
		code := core.ErrProvider
		if a.Status(ctx).LoggedIn == core.No {
			code = core.ErrNotLoggedIn
		} else if req.ResumeID != "" {
			// With no result at all on a resume, try once more as a new session.
			code = core.ErrResumeFailed
		}
		text := res.Stderr
		if text == "" {
			text = "codex ended with no result."
		}
		emit(core.Event{Kind: core.EvError, Code: code, Text: text})
	}
	return nil
}

type line struct {
	Type     string `json:"type"`
	ThreadID string `json:"thread_id"`
	Message  string `json:"message"`
	Error    *struct {
		Message string `json:"message"`
	} `json:"error"`
	Item  *item `json:"item"`
	Usage *struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

type item struct {
	ID               string `json:"id"`
	Type             string `json:"type"`
	Text             string `json:"text"`
	Command          string `json:"command"`
	AggregatedOutput string `json:"aggregated_output"`
	ExitCode         *int   `json:"exit_code"`
	Status           string `json:"status"`
	Server           string `json:"server"`
	Tool             string `json:"tool"`
	Query            string `json:"query"`
	Changes          []struct {
		Path string `json:"path"`
		Kind string `json:"kind"`
	} `json:"changes"`
}

// parse turns one JSONL line of `codex exec --json` into core events. Codex
// sends a whole message at once, so text does not stream by the word.
func parse(raw []byte) []core.Event {
	var l line
	if json.Unmarshal(raw, &l) != nil {
		return nil
	}
	switch l.Type {
	case "thread.started":
		return []core.Event{{Kind: core.EvSession, SessionID: l.ThreadID}}
	case "turn.completed":
		u := &core.Usage{}
		if l.Usage != nil {
			u.InputTokens, u.OutputTokens = l.Usage.InputTokens, l.Usage.OutputTokens
		}
		return []core.Event{{Kind: core.EvDone, Usage: u}}
	case "turn.failed", "error":
		text := l.Message
		if l.Error != nil && l.Error.Message != "" {
			text = l.Error.Message
		}
		if text == "" {
			text = "codex reported an error."
		}
		return []core.Event{{Kind: core.EvError, Code: core.ErrProvider, Text: text}}
	case "item.started", "item.completed":
		if l.Item != nil {
			return itemEvents(*l.Item, l.Type == "item.completed")
		}
	}
	return nil
}

func itemEvents(it item, completed bool) []core.Event {
	switch it.Type {
	case "agent_message":
		if completed && it.Text != "" {
			return []core.Event{{Kind: core.EvTextDelta, Text: it.Text + "\n\n"}}
		}
		return nil
	case "reasoning":
		return []core.Event{{Kind: core.EvThinking}}
	}
	t := &core.ToolCall{ID: it.ID, Done: completed}
	switch it.Type {
	case "command_execution":
		t.Name, t.Input = "Shell", core.OneLine(it.Command, 200)
		t.Output = core.OneLine(it.AggregatedOutput, 400)
		t.Failed = it.Status == "failed" || (it.ExitCode != nil && *it.ExitCode != 0)
	case "file_change":
		t.Name = "Edit"
		var paths []string
		for _, c := range it.Changes {
			paths = append(paths, c.Kind+" "+c.Path)
		}
		t.Input = core.OneLine(strings.Join(paths, ", "), 200)
		t.Failed = it.Status == "failed"
	case "mcp_tool_call":
		t.Name, t.Failed = it.Server+"."+it.Tool, it.Status == "failed"
	case "web_search":
		t.Name, t.Input = "WebSearch", core.OneLine(it.Query, 200)
	default:
		return nil
	}
	if completed {
		return []core.Event{{Kind: core.EvToolEnd, Tool: t}}
	}
	return []core.Event{{Kind: core.EvToolStart, Tool: t}}
}

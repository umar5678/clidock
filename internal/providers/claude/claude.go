// Package claude is the adapter for Claude Code, the `claude` CLI.
//
// It starts the user's own binary, one short process for each turn. It never
// reads, stores or sends a credential. The user signs in with `claude` itself.
package claude

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"clidock/internal/core"
	"clidock/internal/providers/procrun"
)

// Agent is the Claude Code adapter.
type Agent struct{}

// New returns the adapter.
func New() *Agent { return &Agent{} }

// Info describes the provider.
func (*Agent) Info() core.ProviderInfo {
	return core.ProviderInfo{
		ID:           "claude",
		Name:         "Claude Code",
		Binary:       "claude",
		InstallURL:   "https://code.claude.com/docs/en/setup",
		LoginCommand: "claude auth login",
		AuthURL:      "https://code.claude.com/docs/en/authentication",
	}
}

// Status finds the binary and asks it whether the user is signed in.
func (a *Agent) Status(ctx context.Context) core.ProviderStatus {
	st := core.ProviderStatus{ProviderInfo: a.Info(), LoggedIn: core.Unknown}
	path, ok := procrun.Find("claude")
	if !ok {
		st.Detail = "The claude command is not on this machine."
		return st
	}
	st.Installed, st.Path = true, path
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if v, code, err := procrun.Output(ctx, path, "--version"); err == nil && code == 0 {
		st.Version = strings.TrimSpace(strings.Split(v, "\n")[0])
	}
	// `claude auth status` prints JSON. Only loggedIn is read here. The
	// account fields in that output stay inside this function.
	out, _, err := procrun.Output(ctx, path, "auth", "status")
	if err != nil {
		return st
	}
	var auth struct {
		LoggedIn *bool `json:"loggedIn"`
	}
	if json.Unmarshal([]byte(out), &auth) == nil && auth.LoggedIn != nil {
		st.LoggedIn = core.No
		if *auth.LoggedIn {
			st.LoggedIn = core.Yes
		}
	}
	return st
}

// args builds the command line for one turn. The prompt goes on stdin, so
// it never shows in the process list.
func args(req core.TurnRequest) []string {
	a := []string{
		"-p",
		"--output-format", "stream-json",
		"--verbose", // stream-json needs it
		"--include-partial-messages",
		// No one can answer a prompt in a headless turn. "none" makes the
		// CLI deny such a call and say so, and the chat shows the denial.
		"--permission-prompts", "none",
	}
	switch {
	case req.NoTools:
		// --tools "" removes only the built-in tools. --strict-mcp-config
		// with no --mcp-config loads no MCP server, and --setting-sources ""
		// loads no user, project or local settings, so no hooks either.
		// Checked on Claude Code 2.1.326: the init line shows no tools, no
		// MCP servers and no slash commands.
		a = append(a, "--tools", "", "--strict-mcp-config", "--setting-sources", "",
			"--disable-slash-commands", "--no-session-persistence", "--permission-mode", "manual")
	case req.Mode == core.ModeEdit:
		a = append(a, "--permission-mode", "acceptEdits")
	default:
		a = append(a, "--permission-mode", "manual")
	}
	if req.Model != "" {
		a = append(a, "--model", req.Model)
	}
	if req.ResumeID != "" {
		a = append(a, "--resume", req.ResumeID)
	}
	return a
}

// Run does one turn.
func (a *Agent) Run(ctx context.Context, req core.TurnRequest, emit func(core.Event)) error {
	path, ok := procrun.Find("claude")
	if !ok {
		emit(core.Event{Kind: core.EvError, Code: core.ErrNotInstalled, Text: "The claude command is not on this machine."})
		return nil
	}
	p := newParser()
	var failure *core.Event
	finished := false
	res, err := procrun.Lines(ctx, procrun.Command{Path: path, Args: args(req), Dir: req.Workspace, Stdin: req.Prompt},
		func(raw []byte) {
			for _, e := range p.handle(raw) {
				switch e.Kind {
				case core.EvError: // held until the process ends, see classify
					failure = &e
				case core.EvDone:
					finished = true
					emit(e)
				default:
					emit(e)
				}
			}
		})
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		emit(core.Event{Kind: core.EvError, Code: core.ErrProvider, Text: "Could not start claude: " + err.Error()})
		return nil
	}
	if finished {
		return nil
	}
	if failure == nil {
		text := res.Stderr
		if text == "" {
			text = "claude ended with no result."
		}
		failure = &core.Event{Kind: core.EvError, Code: core.ErrProvider, Text: text}
	}
	failure.Code = a.classify(ctx, req, failure.Text+"\n"+res.Stderr)
	emit(*failure)
	return nil
}

// classify sorts a failure so the UI can show the right help.
func (a *Agent) classify(ctx context.Context, req core.TurnRequest, text string) core.ErrorCode {
	if req.ResumeID != "" && strings.Contains(text, "No conversation found") {
		return core.ErrResumeFailed
	}
	if a.Status(ctx).LoggedIn == core.No {
		return core.ErrNotLoggedIn
	}
	return core.ErrProvider
}

package claude

import (
	"bufio"
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"clidock/internal/core"
)

// replay feeds a recording of the real CLI to the parser.
func replay(t *testing.T, file string) []core.Event {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p := newParser()
	var out []core.Event
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		out = append(out, p.handle(sc.Bytes())...)
	}
	return out
}

// The recording is one real turn of Claude Code 2.1.325: it reads a file,
// then a shell write is denied, then it answers.
func TestParserReplaysARealTurn(t *testing.T) {
	events := replay(t, "testdata/turn_read_then_denied_write.jsonl")

	var kinds []string
	text := ""
	for _, e := range events {
		if e.Kind == core.EvTextDelta {
			text += e.Text
			if len(kinds) > 0 && kinds[len(kinds)-1] == "text_delta" {
				continue
			}
		}
		kinds = append(kinds, string(e.Kind))
	}
	want := "session tool_start tool_end tool_start denied thinking text_delta done"
	if got := strings.Join(kinds, " "); got != want {
		t.Fatalf("event order\n got: %s\nwant: %s", got, want)
	}
	if !strings.HasPrefix(text, "The secret word in `note.txt` is **plum**.") {
		t.Errorf("text = %q", text)
	}
	if n := strings.Count(text, "The secret word"); n != 1 {
		t.Errorf("the answer shows %d times, want 1: deltas and the full message must not both print", n)
	}

	read, denied, done := events[1].Tool, events[4], events[len(events)-1]
	if read.Name != "Read" || read.Input != "/work/note.txt" {
		t.Errorf("read tool = %+v", read)
	}
	if end := events[2].Tool; !end.Done || end.Failed || !strings.Contains(end.Output, "plum") {
		t.Errorf("read result = %+v", end)
	}
	if denied.Tool.Name != "Bash" || !denied.Tool.Failed || denied.Text == "" {
		t.Errorf("denied = %+v tool %+v", denied, denied.Tool)
	}
	if done.Usage == nil || done.Usage.OutputTokens != 543 || done.Usage.CostUSD == 0 {
		t.Errorf("usage = %+v", done.Usage)
	}
	if events[0].SessionID == "" {
		t.Error("no session id")
	}
}

func TestParserFailedResume(t *testing.T) {
	p := newParser()
	ev := p.handle([]byte(`{"type":"result","subtype":"error_during_execution","is_error":true,"errors":["No conversation found with session ID: x"]}`))
	if len(ev) != 1 || ev[0].Kind != core.EvError || !strings.Contains(ev[0].Text, "No conversation found") {
		t.Fatalf("got %+v", ev)
	}
}

func TestParserSkipsWhatItDoesNotKnow(t *testing.T) {
	p := newParser()
	for _, l := range []string{`not json`, `{"type":"rate_limit_event"}`, `{"type":"future_thing","x":1}`,
		`{"type":"assistant","parent_tool_use_id":"toolu_1","message":{"id":"m","content":[{"type":"text","text":"subagent"}]}}`} {
		if ev := p.handle([]byte(l)); len(ev) != 0 {
			t.Errorf("%s gave %+v", l, ev)
		}
	}
}

func TestArgs(t *testing.T) {
	read := strings.Join(args(core.TurnRequest{Mode: core.ModeRead}), " ")
	if !strings.Contains(read, "--permission-mode manual") || !strings.Contains(read, "--permission-prompts none") {
		t.Errorf("read args = %s", read)
	}
	edit := strings.Join(args(core.TurnRequest{Mode: core.ModeEdit, ResumeID: "abc", Model: "sonnet"}), " ")
	for _, want := range []string{"--permission-mode acceptEdits", "--resume abc", "--model sonnet"} {
		if !strings.Contains(edit, want) {
			t.Errorf("edit args lack %q: %s", want, edit)
		}
	}
	for _, a := range args(core.TurnRequest{Mode: core.ModeEdit}) {
		if strings.Contains(a, "bypass") || strings.Contains(a, "dangerously") {
			t.Errorf("an arg skips permissions: %s", a)
		}
	}
}

// The brief writer relies on NoTools for a plain answer. A dropped flag
// would let built-in tools, MCP servers or hooks back in.
func TestNoToolsArgs(t *testing.T) {
	a := args(core.TurnRequest{NoTools: true, Mode: core.ModeEdit})
	value := func(flag string) (string, bool) {
		for i, x := range a {
			if x == flag && i+1 < len(a) {
				return a[i+1], true
			}
		}
		return "", false
	}
	for flag, want := range map[string]string{"--tools": "", "--setting-sources": "", "--permission-mode": "manual", "--permission-prompts": "none"} {
		if got, ok := value(flag); !ok || got != want {
			t.Errorf("%s = %q (present %v), want %q: %q", flag, got, ok, want, a)
		}
	}
	for _, flag := range []string{"--strict-mcp-config", "--disable-slash-commands", "--no-session-persistence"} {
		if !slices.Contains(a, flag) {
			t.Errorf("NoTools args lack %s: %q", flag, a)
		}
	}
	for _, x := range a {
		if strings.Contains(x, "acceptEdits") || strings.Contains(x, "bypass") || strings.Contains(x, "dangerously") || x == "--mcp-config" {
			t.Errorf("NoTools args contain %q: %q", x, a)
		}
	}
}

// The live test runs the real CLI and spends a little of the user's plan.
// Run it with CLIDOCK_LIVE=1.
func TestLiveTurnAndResume(t *testing.T) {
	if os.Getenv("CLIDOCK_LIVE") == "" {
		t.Skip("set CLIDOCK_LIVE=1 to run against the real claude")
	}
	a := New()
	st := a.Status(context.Background())
	if !st.Ready() {
		t.Skipf("claude is not ready: %+v", st)
	}
	dir := t.TempDir()
	run := func(req core.TurnRequest) (text, session string, code core.ErrorCode) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		req.Workspace, req.Model = dir, "haiku"
		if err := a.Run(ctx, req, func(e core.Event) {
			switch e.Kind {
			case core.EvTextDelta:
				text += e.Text
			case core.EvSession:
				session = e.SessionID
			case core.EvError:
				code = e.Code
				t.Logf("error event: %s", e.Text)
			}
		}); err != nil {
			t.Fatal(err)
		}
		return
	}
	_, session, code := run(core.TurnRequest{Prompt: "Remember the word kiwi. Reply with only: ok"})
	if code != "" || session == "" {
		t.Fatalf("first turn: code=%q session=%q", code, session)
	}
	text, _, code := run(core.TurnRequest{Prompt: "Which word did I ask you to remember? Reply with only the word.", ResumeID: session})
	if code != "" || !strings.Contains(strings.ToLower(text), "kiwi") {
		t.Fatalf("resume: code=%q text=%q", code, text)
	}
	_, _, code = run(core.TurnRequest{Prompt: "hi", ResumeID: "00000000-0000-4000-8000-000000000000"})
	if code != core.ErrResumeFailed {
		t.Fatalf("a missing session gave code %q, want resume_failed", code)
	}
}

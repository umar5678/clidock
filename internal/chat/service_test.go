package chat

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"clidock/internal/core"
	"clidock/internal/storage/fsstore"
)

// fakeAgent records each request and plays a script.
type fakeAgent struct {
	id string
	mu sync.Mutex
	// reqs holds every request, the brief requests too.
	reqs []core.TurnRequest
	// play makes the events for request n. Nil gives a plain reply.
	play func(n int, req core.TurnRequest, emit func(core.Event), ctx context.Context) error
}

func (f *fakeAgent) Info() core.ProviderInfo { return core.ProviderInfo{ID: f.id, Name: f.id} }
func (f *fakeAgent) Status(context.Context) core.ProviderStatus {
	return core.ProviderStatus{ProviderInfo: f.Info(), Installed: true, LoggedIn: core.Yes}
}
func (f *fakeAgent) Run(ctx context.Context, req core.TurnRequest, emit func(core.Event)) error {
	f.mu.Lock()
	n := len(f.reqs)
	f.reqs = append(f.reqs, req)
	f.mu.Unlock()
	if f.play != nil {
		return f.play(n, req, emit, ctx)
	}
	if req.NoTools {
		emit(core.Event{Kind: core.EvTextDelta, Text: "Goal: the brief"})
	} else {
		emit(core.Event{Kind: core.EvSession, SessionID: "s" + string(rune('1'+n))})
		emit(core.Event{Kind: core.EvTextDelta, Text: "reply"})
	}
	emit(core.Event{Kind: core.EvDone, Usage: &core.Usage{}})
	return nil
}
func (f *fakeAgent) req(n int) core.TurnRequest { f.mu.Lock(); defer f.mu.Unlock(); return f.reqs[n] }
func (f *fakeAgent) count() int                 { f.mu.Lock(); defer f.mu.Unlock(); return len(f.reqs) }

type clock struct{ t time.Time }

func (c *clock) Now() time.Time { c.t = c.t.Add(time.Second); return c.t }

type sink struct {
	mu     sync.Mutex
	events []core.Event
	end    chan struct{}
}

func (s *sink) Publish(_ string, e core.Event) {
	s.mu.Lock()
	s.events = append(s.events, e)
	s.mu.Unlock()
	if e.Kind == core.EvEnd {
		s.end <- struct{}{}
	}
}
func (s *sink) has(kind core.EventKind) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range s.events {
		if e.Kind == kind {
			return true
		}
	}
	return false
}

type rig struct {
	t     *testing.T
	svc   *Service
	a, b  *fakeAgent
	clock *clock
	sink  *sink
	id    string
}

func newRig(t *testing.T) *rig {
	t.Helper()
	store, err := fsstore.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{t: t, a: &fakeAgent{id: "a"}, b: &fakeAgent{id: "b"},
		clock: &clock{t: time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC)}, sink: &sink{end: make(chan struct{}, 8)}}
	r.svc = New(Config{Store: store, Agents: []core.Agent{r.a, r.b}, Sink: r.sink, Clock: r.clock,
		Policy: core.ContextPolicy{ResumeWindow: 45 * time.Minute, RecentChars: 200, MinRecentTurns: 2}, DefaultWorkspace: t.TempDir()})
	c, err := r.svc.Create(Settings{})
	if err != nil {
		t.Fatal(err)
	}
	r.id = c.ID
	return r
}

func (r *rig) send(text string) {
	r.t.Helper()
	if _, err := r.svc.Send(r.id, text); err != nil {
		r.t.Fatal(err)
	}
	select {
	case <-r.sink.end:
	case <-time.After(5 * time.Second):
		r.t.Fatal("the turn did not end")
	}
}

func (r *rig) open() Opened {
	r.t.Helper()
	o, err := r.svc.Open(r.id)
	if err != nil {
		r.t.Fatal(err)
	}
	return o
}

func TestAWarmSessionIsResumedWithTheBareMessage(t *testing.T) {
	r := newRig(t)
	r.send("first question")
	r.send("second question")

	if got := r.a.req(0); got.ResumeID != "" || got.Prompt != "first question" {
		t.Errorf("turn 1 = %+v, want a new session and the bare message", got)
	}
	if got := r.a.req(1); got.ResumeID != "s1" || got.Prompt != "second question" {
		t.Errorf("turn 2 = %+v, want resume s1 and the bare message", got)
	}
	o := r.open()
	if len(o.Turns) != 4 || o.Turns[3].Status != core.StatusComplete || o.Conversation.Title != "first question" {
		t.Errorf("saved = %+v", o)
	}
}

func TestAColdSessionIsNotResumed(t *testing.T) {
	r := newRig(t)
	r.send("my dog is named Biscuit")
	r.clock.t = r.clock.t.Add(5 * time.Hour)
	r.send("what is my dog called?")

	got := r.a.req(1)
	if got.ResumeID != "" {
		t.Fatalf("resumed %q after 5 hours", got.ResumeID)
	}
	for _, want := range []string{"my dog is named Biscuit", "reply", "<new_message>\nwhat is my dog called?"} {
		if !strings.Contains(got.Prompt, want) {
			t.Errorf("the seed lacks %q:\n%s", want, got.Prompt)
		}
	}
	if r.sink.has(core.EvNotice) {
		t.Error("a short history needs no brief, but a notice showed")
	}
}

func TestOlderTurnsGoIntoTheBrief(t *testing.T) {
	r := newRig(t)
	long := strings.Repeat("detail ", 30) // 210 chars, over the 200 budget
	for i := 0; i < 3; i++ {
		r.send(long)
	}
	r.clock.t = r.clock.t.Add(5 * time.Hour)
	r.send("carry on")

	briefReq, turn := r.a.req(3), r.a.req(4)
	if !briefReq.NoTools || !strings.Contains(briefReq.Prompt, "<turns_to_fold_in>") {
		t.Fatalf("request 3 is not a brief request: %+v", briefReq)
	}
	if !strings.Contains(turn.Prompt, "<brief>\nGoal: the brief") || turn.ResumeID != "" {
		t.Errorf("the turn did not start from the brief:\n%s", turn.Prompt)
	}
	o := r.open()
	if o.Conversation.BriefThrough != 4 { // 6 turns, the last 2 stay word for word
		t.Errorf("BriefThrough = %d, want 4", o.Conversation.BriefThrough)
	}
	// The next cold start folds in only what the brief lacks.
	r.clock.t = r.clock.t.Add(5 * time.Hour)
	r.send("and again")
	if again := r.a.req(5); !again.NoTools || !strings.Contains(again.Prompt, "<current_brief>") || strings.Count(again.Prompt, "[user]") != 1 {
		t.Errorf("the second brief request must hold the old brief and one user turn:\n%s", again.Prompt)
	}
}

func TestALostSessionFallsBackToTheTranscript(t *testing.T) {
	r := newRig(t)
	r.send("remember plum")
	r.a.play = func(n int, req core.TurnRequest, emit func(core.Event), _ context.Context) error {
		if req.ResumeID != "" {
			emit(core.Event{Kind: core.EvError, Code: core.ErrResumeFailed, Text: "No conversation found"})
			return nil
		}
		emit(core.Event{Kind: core.EvSession, SessionID: "new"})
		emit(core.Event{Kind: core.EvTextDelta, Text: "plum"})
		emit(core.Event{Kind: core.EvDone})
		return nil
	}
	r.send("which word?")

	if r.a.count() != 3 || r.a.req(1).ResumeID != "s1" || r.a.req(2).ResumeID != "" || !strings.Contains(r.a.req(2).Prompt, "remember plum") {
		t.Fatalf("requests = %+v", r.a.reqs)
	}
	if r.sink.has(core.EvError) {
		t.Error("the user saw the resume error")
	}
	if o := r.open(); o.Turns[3].Status != core.StatusComplete || o.Conversation.Session.ID != "new" {
		t.Errorf("saved = %+v", o)
	}
}

func TestAnotherProviderGetsTheContext(t *testing.T) {
	r := newRig(t)
	r.send("the budget is 400 dollars")
	c := r.open().Conversation
	if _, err := r.svc.Update(r.id, Settings{Provider: "b", Mode: c.Mode, Workspace: c.Workspace}); err != nil {
		t.Fatal(err)
	}
	r.send("what is the budget?")
	if got := r.b.req(0); got.ResumeID != "" || !strings.Contains(got.Prompt, "the budget is 400 dollars") {
		t.Errorf("provider b got %+v", got)
	}
}

func TestStopSavesWhatArrivedAndDropsTheSession(t *testing.T) {
	r := newRig(t)
	started := make(chan struct{})
	r.a.play = func(_ int, _ core.TurnRequest, emit func(core.Event), ctx context.Context) error {
		emit(core.Event{Kind: core.EvSession, SessionID: "s1"})
		emit(core.Event{Kind: core.EvTextDelta, Text: "half an ans"})
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}
	if _, err := r.svc.Send(r.id, "long question"); err != nil {
		t.Fatal(err)
	}
	<-started
	if _, err := r.svc.Send(r.id, "second"); err != ErrBusy {
		t.Errorf("a second send while replying gave %v, want ErrBusy", err)
	}
	r.svc.Cancel(r.id)
	<-r.sink.end

	o := r.open()
	if len(o.Turns) != 2 || o.Turns[1].Status != core.StatusCancelled || o.Turns[1].Text() != "half an ans" {
		t.Fatalf("saved = %+v", o.Turns)
	}
	if o.Conversation.Session.ID != "" || o.Running {
		t.Errorf("a stopped turn must drop the session: %+v", o.Conversation.Session)
	}
}

func TestAFailureIsSavedWithItsReason(t *testing.T) {
	r := newRig(t)
	r.a.play = func(_ int, _ core.TurnRequest, emit func(core.Event), _ context.Context) error {
		emit(core.Event{Kind: core.EvError, Code: core.ErrNotLoggedIn, Text: "Please run claude auth login"})
		return nil
	}
	r.send("hello")
	if o := r.open(); o.Turns[1].Status != core.StatusFailed || !strings.Contains(o.Turns[1].Error, "auth login") {
		t.Errorf("saved = %+v", o.Turns[1])
	}
}

func TestSettingsAreChecked(t *testing.T) {
	r := newRig(t)
	ws := r.open().Conversation.Workspace
	for name, in := range map[string]Settings{
		"provider":  {Provider: "nope", Mode: core.ModeRead, Workspace: ws},
		"mode":      {Provider: "a", Mode: "yolo", Workspace: ws},
		"workspace": {Provider: "a", Mode: core.ModeRead, Workspace: "/no/such/folder"},
	} {
		if _, err := r.svc.Update(r.id, in); err == nil {
			t.Errorf("a bad %s passed", name)
		}
	}
	if _, err := r.svc.Send(r.id, "   "); err != ErrEmpty {
		t.Errorf("empty message gave %v", err)
	}
}

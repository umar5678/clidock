// Package chat holds the use cases: start a conversation, send a message,
// stop a reply. It knows the ports in core and no adapter, no window and no
// file path. main.go hands it the real parts, and a test hands it fakes.
package chat

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"clidock/internal/core"
)

// Errors the window shows as they are.
var (
	ErrBusy            = errors.New("this conversation is still replying")
	ErrEmpty           = errors.New("the message is empty")
	ErrUnknownProvider = errors.New("unknown provider")
	ErrBadWorkspace    = errors.New("the workspace folder does not exist")
	ErrBadMode         = errors.New("unknown mode")
)

// Config is what a Service needs.
type Config struct {
	Store  core.Store
	Agents []core.Agent // the first is the default
	Sink   core.Sink
	Clock  core.Clock
	Policy core.ContextPolicy
	// DefaultWorkspace is the folder a conversation gets when none is picked.
	DefaultWorkspace string
}

// Service runs conversations.
type Service struct {
	cfg    Config
	agents map[string]core.Agent

	mu      sync.Mutex
	running map[string]context.CancelFunc
	wg      sync.WaitGroup
}

// New builds a Service.
func New(cfg Config) *Service {
	s := &Service{cfg: cfg, agents: map[string]core.Agent{}, running: map[string]context.CancelFunc{}}
	for _, a := range cfg.Agents {
		s.agents[a.Info().ID] = a
	}
	return s
}

// Providers asks every agent for its status, all at once.
func (s *Service) Providers(ctx context.Context) []core.ProviderStatus {
	out := make([]core.ProviderStatus, len(s.cfg.Agents))
	var wg sync.WaitGroup
	for i, a := range s.cfg.Agents {
		wg.Add(1)
		go func() { defer wg.Done(); out[i] = a.Status(ctx) }()
	}
	wg.Wait()
	return out
}

// List returns the conversations, newest first.
func (s *Service) List() ([]core.Conversation, error) { return s.cfg.Store.List() }

// Opened is a conversation with its transcript.
type Opened struct {
	Conversation core.Conversation `json:"conversation"`
	Turns        []core.Turn       `json:"turns"`
	Running      bool              `json:"running"`
}

// Open loads one conversation.
func (s *Service) Open(id string) (Opened, error) {
	c, err := s.cfg.Store.Get(id)
	if err != nil {
		return Opened{}, err
	}
	turns, err := s.cfg.Store.Turns(id)
	return Opened{Conversation: c, Turns: turns, Running: s.isRunning(id)}, err
}

// Settings are the parts of a conversation the user can set.
type Settings struct {
	Title     string    `json:"title"`
	Provider  string    `json:"provider"`
	Model     string    `json:"model"`
	Mode      core.Mode `json:"mode"`
	Workspace string    `json:"workspace"`
}

// Create starts an empty conversation. Empty fields get the defaults.
func (s *Service) Create(in Settings) (core.Conversation, error) {
	now := s.cfg.Clock.Now()
	c := core.Conversation{ID: newID(now), Title: "New chat", CreatedAt: now, UpdatedAt: now}
	if in.Provider == "" && len(s.cfg.Agents) > 0 {
		in.Provider = s.cfg.Agents[0].Info().ID
	}
	if in.Mode == "" {
		in.Mode = core.ModeRead
	}
	if in.Workspace == "" {
		in.Workspace = s.cfg.DefaultWorkspace
	}
	if err := s.apply(&c, in); err != nil {
		return c, err
	}
	return c, s.cfg.Store.Save(c)
}

// Update changes the settings of a conversation. A new provider or a new
// workspace drops the session pointer, so the next turn starts a session
// there and seeds it from the transcript.
func (s *Service) Update(id string, in Settings) (core.Conversation, error) {
	if s.isRunning(id) {
		return core.Conversation{}, ErrBusy
	}
	c, err := s.cfg.Store.Get(id)
	if err != nil {
		return c, err
	}
	if err := s.apply(&c, in); err != nil {
		return c, err
	}
	return c, s.cfg.Store.Save(c)
}

func (s *Service) apply(c *core.Conversation, in Settings) error {
	if _, ok := s.agents[in.Provider]; !ok {
		return ErrUnknownProvider
	}
	if !in.Mode.Valid() {
		return ErrBadMode
	}
	if st, err := os.Stat(in.Workspace); err != nil || !st.IsDir() {
		return ErrBadWorkspace
	}
	if in.Provider != c.Provider || in.Workspace != c.Workspace {
		c.Session = core.SessionRef{}
	}
	if t := strings.TrimSpace(in.Title); t != "" {
		c.Title = core.OneLine(t, 80)
	}
	c.Provider, c.Model, c.Mode, c.Workspace = in.Provider, strings.TrimSpace(in.Model), in.Mode, in.Workspace
	return nil
}

// Delete stops a reply if one runs, then removes the conversation.
func (s *Service) Delete(id string) error {
	s.Cancel(id)
	return s.cfg.Store.Delete(id)
}

// Cancel stops the reply of a conversation. It is safe to call at any time.
func (s *Service) Cancel(id string) {
	s.mu.Lock()
	cancel := s.running[id]
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Shutdown stops every reply and waits for the turns to be saved.
func (s *Service) Shutdown() {
	s.mu.Lock()
	for _, cancel := range s.running {
		cancel()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

func (s *Service) isRunning(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running[id] != nil
}

// Send saves the user's message and starts the reply. It returns at once.
// The reply arrives at the Sink, and EvEnd is always its last event.
func (s *Service) Send(id, text string) (core.Turn, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return core.Turn{}, ErrEmpty
	}
	c, err := s.cfg.Store.Get(id)
	if err != nil {
		return core.Turn{}, err
	}
	agent, ok := s.agents[c.Provider]
	if !ok {
		return core.Turn{}, ErrUnknownProvider
	}
	history, err := s.cfg.Store.Turns(id)
	if err != nil {
		return core.Turn{}, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	if s.running[id] != nil {
		s.mu.Unlock()
		cancel()
		return core.Turn{}, ErrBusy
	}
	s.running[id] = cancel
	s.mu.Unlock()
	release := func() {
		s.mu.Lock()
		delete(s.running, id)
		s.mu.Unlock()
		cancel()
	}

	now := s.cfg.Clock.Now()
	user := core.Turn{ID: newID(now), Role: core.RoleUser, At: now,
		Blocks: []core.Block{{Kind: core.BlockText, Text: text}}}
	if len(history) == 0 {
		c.Title = core.OneLine(text, 60)
	}
	c.UpdatedAt = now
	if err := errors.Join(s.cfg.Store.AppendTurn(id, user), s.cfg.Store.Save(c)); err != nil {
		release()
		return core.Turn{}, err
	}

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.reply(ctx, agent, c, history, text)
		release()
		s.cfg.Sink.Publish(id, core.Event{Kind: core.EvEnd})
	}()
	return user, nil
}

// reply runs the turn and saves the result. History does not hold the new
// user message.
func (s *Service) reply(ctx context.Context, agent core.Agent, c core.Conversation, history []core.Turn, text string) {
	publish := func(e core.Event) { s.cfg.Sink.Publish(c.ID, e) }
	plan := s.cfg.Policy.Decide(c, history, s.cfg.Clock.Now())

	var acc *accumulator
	for attempt := 0; ; attempt++ {
		acc = &accumulator{}
		prompt := text
		if plan.ResumeID == "" && len(history) > 0 {
			brief := s.brief(ctx, agent, &c, history, plan.RecentFrom, publish)
			prompt = core.Seed(brief, history[plan.RecentFrom:], text)
		}
		retry := false
		err := agent.Run(ctx, core.TurnRequest{
			Prompt: prompt, Workspace: c.Workspace, Mode: c.Mode, Model: c.Model, ResumeID: plan.ResumeID,
		}, func(e core.Event) {
			// A session the CLI no longer has is not the user's problem.
			// Start a new one from the transcript and say nothing.
			if e.Kind == core.EvError && e.Code == core.ErrResumeFailed && attempt == 0 && len(acc.blocks) == 0 {
				retry = true
				return
			}
			acc.add(e)
			publish(e)
		})
		if retry && ctx.Err() == nil {
			plan = s.cfg.Policy.Fresh(history)
			continue
		}
		if err != nil && ctx.Err() == nil && acc.failure == "" {
			acc.failure = err.Error()
			publish(core.Event{Kind: core.EvError, Code: core.ErrProvider, Text: acc.failure})
		}
		break
	}

	now := s.cfg.Clock.Now()
	turn := core.Turn{ID: newID(now), Role: core.RoleAssistant, Provider: c.Provider, At: now,
		Blocks: acc.blocks, Usage: acc.usage, Status: core.StatusComplete, Error: acc.failure}
	switch {
	case ctx.Err() != nil:
		turn.Status = core.StatusCancelled
	case acc.failure != "" || !acc.done:
		turn.Status = core.StatusFailed
		if turn.Error == "" {
			turn.Error = "The reply ended early."
		}
	}
	// A session is safe to resume only if it saw this whole turn.
	c.Session = core.SessionRef{}
	if turn.Status == core.StatusComplete && acc.session != "" {
		c.Session = core.SessionRef{Provider: c.Provider, ID: acc.session, LastUsed: now, Turns: len(history) + 2}
	}
	c.UpdatedAt = now
	if err := errors.Join(s.cfg.Store.AppendTurn(c.ID, turn), s.cfg.Store.Save(c)); err != nil {
		publish(core.Event{Kind: core.EvError, Code: core.ErrProvider, Text: "Could not save the reply: " + err.Error()})
	}
}

// brief returns the brief that covers every turn before recentFrom. If the
// saved brief stops short, it asks the agent to fold the missing turns in.
// The agent gets no tools for that and keeps no session.
func (s *Service) brief(ctx context.Context, agent core.Agent, c *core.Conversation, history []core.Turn, recentFrom int, publish func(core.Event)) string {
	old, _ := s.cfg.Store.Brief(c.ID)
	if c.BriefThrough >= recentFrom {
		return old
	}
	publish(core.Event{Kind: core.EvNotice, Text: "Bringing the context up to date"})
	var out strings.Builder
	ok := false
	err := agent.Run(ctx, core.TurnRequest{
		Prompt: core.BriefPrompt(old, history[c.BriefThrough:recentFrom]), Workspace: c.Workspace,
		Mode: core.ModeRead, Model: c.Model, NoTools: true,
	}, func(e core.Event) {
		switch e.Kind {
		case core.EvTextDelta:
			out.WriteString(e.Text)
		case core.EvDone:
			ok = true
		}
	})
	fresh := strings.TrimSpace(out.String())
	if err != nil || !ok || fresh == "" {
		if ctx.Err() == nil {
			publish(core.Event{Kind: core.EvNotice, Text: "Could not update the brief. The oldest turns are left out of this reply."})
		}
		return old
	}
	c.BriefThrough = recentFrom
	if err := errors.Join(s.cfg.Store.SaveBrief(c.ID, fresh), s.cfg.Store.Save(*c)); err != nil {
		return old
	}
	return fresh
}

// accumulator folds the events of a turn into the blocks that get saved.
type accumulator struct {
	blocks  []core.Block
	usage   *core.Usage
	session string
	failure string
	done    bool
}

func (a *accumulator) add(e core.Event) {
	switch e.Kind {
	case core.EvSession:
		a.session = e.SessionID
	case core.EvTextDelta:
		if n := len(a.blocks); n > 0 && a.blocks[n-1].Kind == core.BlockText {
			a.blocks[n-1].Text += e.Text
		} else {
			a.blocks = append(a.blocks, core.Block{Kind: core.BlockText, Text: e.Text})
		}
	case core.EvToolStart, core.EvToolEnd, core.EvDenied:
		kind := core.BlockTool
		if e.Kind == core.EvDenied {
			kind = core.BlockDenied
			e.Tool.Output = e.Text
		}
		for i := range a.blocks {
			if t := a.blocks[i].Tool; t != nil && t.ID == e.Tool.ID {
				if e.Tool.Input == "" {
					e.Tool.Input = t.Input
				}
				a.blocks[i] = core.Block{Kind: kind, Tool: e.Tool}
				return
			}
		}
		a.blocks = append(a.blocks, core.Block{Kind: kind, Tool: e.Tool})
	case core.EvDone:
		a.done, a.usage = true, e.Usage
	case core.EvError:
		a.failure = e.Text
	}
}

// newID returns an id that sorts by time and is safe as a folder name.
func newID(now time.Time) string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s-%s", now.UTC().Format("20060102-150405"), hex.EncodeToString(b))
}

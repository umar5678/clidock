// Package e2e joins the real parts with no window: the chat service, the
// file store and the real claude CLI.
package e2e

import (
	"os"
	"strings"
	"testing"
	"time"

	"clidock/internal/chat"
	"clidock/internal/core"
	"clidock/internal/providers/claude"
	"clidock/internal/storage/fsstore"
)

type clock struct{ skew time.Duration }

func (c *clock) Now() time.Time { return time.Now().Add(c.skew) }

type sink struct{ end chan struct{} }

func (s sink) Publish(_ string, e core.Event) {
	if e.Kind == core.EvEnd {
		s.end <- struct{}{}
	}
}

// The promise of the app: a user who comes back hours later gets a new
// session that still knows the conversation. Run with CLIDOCK_LIVE=1.
func TestAColdStartKeepsTheContext(t *testing.T) {
	if os.Getenv("CLIDOCK_LIVE") == "" {
		t.Skip("set CLIDOCK_LIVE=1 to run against the real claude")
	}
	store, _ := fsstore.New(t.TempDir())
	ck, sk := &clock{}, sink{end: make(chan struct{}, 4)}
	svc := chat.New(chat.Config{Store: store, Agents: []core.Agent{claude.New()}, Sink: sk, Clock: ck,
		Policy: core.DefaultPolicy(), DefaultWorkspace: t.TempDir()})
	c, err := svc.Create(chat.Settings{Model: "haiku"})
	if err != nil {
		t.Fatal(err)
	}
	send := func(text string) chat.Opened {
		t.Helper()
		if _, err := svc.Send(c.ID, text); err != nil {
			t.Fatal(err)
		}
		select {
		case <-sk.end:
		case <-time.After(3 * time.Minute):
			t.Fatal("the turn did not end")
		}
		o, _ := svc.Open(c.ID)
		if last := o.Turns[len(o.Turns)-1]; last.Status != core.StatusComplete {
			t.Fatalf("turn status %s: %s", last.Status, last.Error)
		}
		return o
	}

	first := send("I am planning a trip to Skardu in March with a budget of 85000 rupees. Reply with only: noted")
	firstSession := first.Conversation.Session.ID

	ck.skew = 5 * time.Hour // the user comes back after five hours
	second := send("What is my budget, and where am I going? One short line.")
	answer := second.Turns[3].Text()

	if second.Conversation.Session.ID == firstSession {
		t.Error("the old session was resumed after five hours")
	}
	if !strings.Contains(answer, "85") || !strings.Contains(answer, "Skardu") {
		t.Errorf("the new session lost the context: %q", answer)
	}
	if strings.Contains(strings.ToLower(answer), "brief") || strings.Contains(strings.ToLower(answer), "new session") {
		t.Errorf("the reply talks about the handoff: %q", answer)
	}
	t.Logf("cold start answer: %s", answer)
}

package core

import (
	"strings"
	"testing"
	"time"
)

func turn(role Role, text string) Turn {
	return Turn{Role: role, Blocks: []Block{{Kind: BlockText, Text: text}}}
}

func TestDecide(t *testing.T) {
	p := ContextPolicy{ResumeWindow: 45 * time.Minute, RecentChars: 100, MinRecentTurns: 2}
	now := time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
	history := []Turn{turn(RoleUser, "a"), turn(RoleAssistant, "b")}
	warm := Conversation{Provider: "claude", Session: SessionRef{Provider: "claude", ID: "s", LastUsed: now.Add(-10 * time.Minute), Turns: 2}}

	cases := map[string]struct {
		change func(*Conversation)
		resume bool
	}{
		"warm":                {func(*Conversation) {}, true},
		"past the window":     {func(c *Conversation) { c.Session.LastUsed = now.Add(-46 * time.Minute) }, false},
		"another provider":    {func(c *Conversation) { c.Provider = "codex" }, false},
		"session missed turn": {func(c *Conversation) { c.Session.Turns = 0 }, false},
		"no session":          {func(c *Conversation) { c.Session = SessionRef{} }, false},
	}
	for name, tc := range cases {
		c := warm
		tc.change(&c)
		if got := p.Decide(c, history, now).ResumeID != ""; got != tc.resume {
			t.Errorf("%s: resume = %v, want %v", name, got, tc.resume)
		}
	}
}

func TestRecentTurnsStayInsideTheBudget(t *testing.T) {
	p := ContextPolicy{RecentChars: 100, MinRecentTurns: 2}
	big := strings.Repeat("x", 60)
	history := []Turn{turn(RoleUser, big), turn(RoleAssistant, big), turn(RoleUser, big), turn(RoleAssistant, big)}
	if got := p.Fresh(history).RecentFrom; got != 2 {
		t.Errorf("RecentFrom = %d, want 2: the last two turns pass the budget but stay", got)
	}
	if got := p.Fresh(history[:1]).RecentFrom; got != 0 {
		t.Errorf("RecentFrom = %d, want 0", got)
	}
}

func TestSeedAndRender(t *testing.T) {
	if got := Seed("", nil, "hi"); got != "hi" {
		t.Errorf("a first message must go as it is, got %q", got)
	}
	history := []Turn{
		turn(RoleUser, "fix the bug"),
		{Role: RoleAssistant, Status: StatusCancelled, Blocks: []Block{
			{Kind: BlockTool, Tool: &ToolCall{Name: "Read", Input: "main.go"}},
			{Kind: BlockDenied, Tool: &ToolCall{Name: "Bash", Input: "rm -rf build"}},
			{Kind: BlockText, Text: "Looking"},
		}},
	}
	got := Seed("Goal: ship", history, "go on")
	for _, want := range []string{"<brief>\nGoal: ship", "(ran Read: main.go)", "(Bash was denied: rm -rf build)", "(the user stopped this reply)", "<new_message>\ngo on"} {
		if !strings.Contains(got, want) {
			t.Errorf("the seed lacks %q:\n%s", want, got)
		}
	}
}

package core

import (
	"fmt"
	"strings"
	"time"
)

// ContextPolicy decides how a turn gets its context. The rule:
//
//  1. If the provider session is recent and saw every earlier turn, resume
//     it. The provider's prompt cache is still warm, so this is the cheap path.
//  2. If not, start a new session and seed it: the brief, then the last
//     turns word for word. An old session is never reopened, because a cold
//     resume pays for the whole old transcript again.
//
// The transcript in the app is the truth. A session is a cache.
type ContextPolicy struct {
	// ResumeWindow is how long a session stays worth resuming.
	ResumeWindow time.Duration
	// RecentChars is the budget for turns copied word for word into a seed.
	RecentChars int
	// MinRecentTurns stay word for word even when they pass the budget.
	MinRecentTurns int
}

// DefaultPolicy is the policy the app ships with.
func DefaultPolicy() ContextPolicy {
	return ContextPolicy{ResumeWindow: 45 * time.Minute, RecentChars: 12000, MinRecentTurns: 4}
}

// Plan is the decision for one turn.
type Plan struct {
	// ResumeID is set when the turn resumes a session.
	ResumeID string
	// RecentFrom is the index of the first turn the seed copies word for
	// word. Turns before it must be in the brief.
	RecentFrom int
}

// Decide plans the turn that follows history. History does not hold the new
// user message.
func (p ContextPolicy) Decide(c Conversation, history []Turn, now time.Time) Plan {
	s := c.Session
	if s.ID != "" && s.Provider == c.Provider && s.Turns == len(history) &&
		now.Sub(s.LastUsed) <= p.ResumeWindow {
		return Plan{ResumeID: s.ID}
	}
	return Plan{RecentFrom: p.recentFrom(history)}
}

// Fresh is the plan with no resume, for when a resume fails.
func (p ContextPolicy) Fresh(history []Turn) Plan {
	return Plan{RecentFrom: p.recentFrom(history)}
}

func (p ContextPolicy) recentFrom(history []Turn) int {
	used, from := 0, len(history)
	for i := len(history) - 1; i >= 0; i-- {
		n := len(history[i].Text())
		if len(history)-i > p.MinRecentTurns && used+n > p.RecentChars {
			break
		}
		used += n
		from = i
	}
	return from
}

// Seed builds the prompt for a new session: the brief, the recent turns, and
// the new message. With no history it returns the message alone.
func Seed(brief string, recent []Turn, message string) string {
	if strings.TrimSpace(brief) == "" && len(recent) == 0 {
		return message
	}
	var b strings.Builder
	b.WriteString("You are continuing a conversation with the user. This is a new session, so the context below is all you have of it. Carry on from it as if no break happened. Do not mention the handoff.\n\n")
	if strings.TrimSpace(brief) != "" {
		b.WriteString("<brief>\n" + strings.TrimSpace(brief) + "\n</brief>\n\n")
	}
	if len(recent) > 0 {
		b.WriteString("<recent_turns>\n")
		b.WriteString(Render(recent))
		b.WriteString("</recent_turns>\n\n")
	}
	b.WriteString("<new_message>\n" + message + "\n</new_message>")
	return b.String()
}

// Render writes turns as plain text. A tool call becomes one line, so the
// next session knows what was done without the tool output.
func Render(turns []Turn) string {
	var b strings.Builder
	for _, t := range turns {
		fmt.Fprintf(&b, "[%s]\n", t.Role)
		for _, bl := range t.Blocks {
			switch bl.Kind {
			case BlockText:
				b.WriteString(strings.TrimSpace(bl.Text) + "\n")
			case BlockTool:
				fmt.Fprintf(&b, "(ran %s: %s)\n", bl.Tool.Name, oneLine(bl.Tool.Input, 160))
			case BlockDenied:
				fmt.Fprintf(&b, "(%s was denied: %s)\n", bl.Tool.Name, oneLine(bl.Tool.Input, 160))
			}
		}
		if t.Status == StatusCancelled {
			b.WriteString("(the user stopped this reply)\n")
		}
		b.WriteString("\n")
	}
	return b.String()
}

// BriefPrompt asks an agent to fold older turns into the brief.
func BriefPrompt(oldBrief string, older []Turn) string {
	var b strings.Builder
	b.WriteString("Write the brief for a conversation, so a new session can continue it with no loss. Keep: the user's goal, decisions and their reasons, facts and names and paths and numbers, what was done, what is open, and how the user likes to be answered. Drop small talk. Use short plain lines under these headings: Goal, Decisions, Facts, Done, Open, Style. Stay under 400 words. Output only the brief.\n\n")
	if strings.TrimSpace(oldBrief) != "" {
		b.WriteString("<current_brief>\n" + strings.TrimSpace(oldBrief) + "\n</current_brief>\n\n")
	}
	b.WriteString("<turns_to_fold_in>\n" + Render(older) + "</turns_to_fold_in>")
	return b.String()
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		return string(r[:max]) + "..."
	}
	return s
}

// OneLine is oneLine for the adapters.
func OneLine(s string, max int) string { return oneLine(s, max) }

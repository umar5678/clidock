package codex

import (
	"strings"
	"testing"

	"clidock/internal/core"
)

// These lines are the samples in the Codex docs for non-interactive mode.
// They are not a recording of a live run.
func TestParseDocSamples(t *testing.T) {
	lines := []string{
		`{"type":"thread.started","thread_id":"0199a213-81c0-7800-8aa1-bbab2a035a53"}`,
		`{"type":"turn.started"}`,
		`{"type":"item.started","item":{"id":"item_1","type":"command_execution","command":"bash -lc ls","status":"in_progress"}}`,
		`{"type":"item.completed","item":{"id":"item_1","type":"command_execution","command":"bash -lc ls","aggregated_output":"docs\nsdk\n","exit_code":0,"status":"completed"}}`,
		`{"type":"item.completed","item":{"id":"item_3","type":"agent_message","text":"Repo contains docs, sdk, and examples directories."}}`,
		`{"type":"turn.completed","usage":{"input_tokens":24763,"cached_input_tokens":24448,"output_tokens":122,"reasoning_output_tokens":0}}`,
	}
	var kinds []string
	var all []core.Event
	for _, l := range lines {
		for _, e := range parse([]byte(l)) {
			kinds = append(kinds, string(e.Kind))
			all = append(all, e)
		}
	}
	if got, want := strings.Join(kinds, " "), "session tool_start tool_end text_delta done"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if all[0].SessionID == "" || all[2].Tool.Failed || !all[2].Tool.Done || all[4].Usage.OutputTokens != 122 {
		t.Errorf("events = %+v", all)
	}
}

func TestArgs(t *testing.T) {
	if got := strings.Join(args(core.TurnRequest{Mode: core.ModeRead}), " "); got != "exec --json --skip-git-repo-check --sandbox read-only -" {
		t.Errorf("read: %s", got)
	}
	got := strings.Join(args(core.TurnRequest{Mode: core.ModeEdit, ResumeID: "abc"}), " ")
	if got != "exec resume abc --json --skip-git-repo-check --sandbox workspace-write -" {
		t.Errorf("edit resume: %s", got)
	}
	if strings.Contains(got, "danger") {
		t.Error("an arg lifts the sandbox")
	}
}

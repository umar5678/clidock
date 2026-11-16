package fsstore

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"clidock/internal/core"
)

func TestRoundTrip(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 16, 10, 0, 0, 0, time.UTC)
	for i, id := range []string{"old", "new"} {
		if err := s.Save(core.Conversation{ID: id, Title: id, Mode: core.ModeRead, UpdatedAt: now.Add(time.Duration(i) * time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	list, _ := s.List()
	if len(list) != 2 || list[0].ID != "new" {
		t.Fatalf("list = %+v, want newest first", list)
	}
	turn := core.Turn{ID: "t1", Role: core.RoleUser, Blocks: []core.Block{{Kind: core.BlockText, Text: "hello\nthere"}}, At: now}
	if err := s.AppendTurn("new", turn); err != nil {
		t.Fatal(err)
	}
	// A half line from a crash must not hide the turns before it.
	f, _ := os.OpenFile(filepath.Join(s.root, "conversations", "new", "turns.jsonl"), os.O_APPEND|os.O_WRONLY, 0o600)
	f.WriteString(`{"id":"t2","role":"assis`)
	f.Close()
	turns, err := s.Turns("new")
	if err != nil || len(turns) != 1 || turns[0].Text() != "hello\nthere" {
		t.Fatalf("turns = %+v err %v", turns, err)
	}
	if err := s.SaveBrief("new", "Goal: x"); err != nil {
		t.Fatal(err)
	}
	if b, _ := s.Brief("new"); b != "Goal: x" {
		t.Errorf("brief = %q", b)
	}
	if err := s.Delete("new"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("new"); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("after delete: %v", err)
	}
}

func TestAnIDCannotLeaveTheStore(t *testing.T) {
	s, _ := New(t.TempDir())
	for _, id := range []string{"../x", "a/b", "", "..", "A B"} {
		if _, err := s.Get(id); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("Get(%q) = %v", id, err)
		}
		if err := s.Save(core.Conversation{ID: id}); err == nil {
			t.Errorf("Save(%q) passed", id)
		}
		if err := s.Delete(id); err == nil {
			t.Errorf("Delete(%q) passed", id)
		}
	}
}

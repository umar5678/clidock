// Package fsstore keeps conversations as plain files. No database: a person
// can read, back up, sync or delete a conversation with a file manager.
//
//	<root>/conversations/<id>/conversation.json   the settings and the session pointer
//	<root>/conversations/<id>/turns.jsonl         the transcript, one turn a line, append only
//	<root>/conversations/<id>/brief.md            the brief a new session starts from
package fsstore

import (
	"bufio"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"

	"clidock/internal/core"
)

// Store is a core.Store on a folder.
type Store struct {
	root string
	mu   sync.Mutex
}

// New returns a store on root, and makes the folder.
func New(root string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(root, "conversations"), 0o700); err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}

var idPattern = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)

// dir returns the folder of a conversation. An id that is not a plain slug
// is refused, so an id can never point outside the store.
func (s *Store) dir(id string) (string, error) {
	if !idPattern.MatchString(id) {
		return "", core.ErrNotFound
	}
	return filepath.Join(s.root, "conversations", id), nil
}

// List returns every conversation, newest first.
func (s *Store) List() ([]core.Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(filepath.Join(s.root, "conversations"))
	if err != nil {
		return nil, err
	}
	out := []core.Conversation{}
	for _, e := range entries {
		if c, err := s.get(e.Name()); err == nil {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

// Get returns one conversation.
func (s *Store) Get(id string) (core.Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.get(id)
}

func (s *Store) get(id string) (core.Conversation, error) {
	var c core.Conversation
	dir, err := s.dir(id)
	if err != nil {
		return c, err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "conversation.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return c, core.ErrNotFound
	}
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(raw, &c)
}

// Save writes the settings of a conversation.
func (s *Store) Save(c core.Conversation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := s.dir(c.ID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "conversation.json"), raw)
}

// Delete removes a conversation and its files.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := s.dir(id)
	if err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

// Turns returns the transcript. A line that does not parse is skipped, so
// one bad line from a crash does not hide the conversation.
func (s *Store) Turns(id string) ([]core.Turn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := s.dir(id)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(dir, "turns.jsonl"))
	if errors.Is(err, fs.ErrNotExist) {
		return []core.Turn{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := []core.Turn{}
	r := bufio.NewReader(f)
	for {
		line, rerr := r.ReadBytes('\n')
		var t core.Turn
		if len(line) > 1 && json.Unmarshal(line, &t) == nil {
			out = append(out, t)
		}
		if rerr != nil {
			return out, nil
		}
	}
}

// AppendTurn adds one turn to the transcript.
func (s *Store) AppendTurn(id string, t core.Turn) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := s.dir(id)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "turns.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(raw, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Brief returns the brief, or "" when there is none.
func (s *Store) Brief(id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := s.dir(id)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "brief.md"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(raw), err
}

// SaveBrief writes the brief.
func (s *Store) SaveBrief(id, brief string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := s.dir(id)
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "brief.md"), []byte(brief))
}

// writeAtomic writes beside the file and renames, so a crash leaves the old
// file or the new one, never half of one.
func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

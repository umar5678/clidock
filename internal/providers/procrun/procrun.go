// Package procrun starts an agent CLI as a short child process and reads its
// output line by line. Every adapter uses it, so process rules live in one place.
package procrun

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Command is one process to run.
type Command struct {
	Path  string
	Args  []string
	Dir   string
	Stdin string
}

// Result is how the process ended.
type Result struct {
	ExitCode int
	Stderr   string
}

// Lines runs c and calls onLine for each line of stdout. When ctx is
// cancelled it stops the process and its children, then returns ctx.Err().
func Lines(ctx context.Context, c Command, onLine func([]byte)) (Result, error) {
	cmd := exec.CommandContext(ctx, c.Path, c.Args...)
	cmd.Dir = c.Dir
	cmd.Env = envWithDir(filepath.Dir(c.Path))
	cmd.Stdin = strings.NewReader(c.Stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	isolate(cmd)
	cmd.Cancel = func() error { return stop(cmd) }
	cmd.WaitDelay = 3 * time.Second

	out, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, err
	}
	if err := cmd.Start(); err != nil {
		return Result{}, err
	}
	r := bufio.NewReaderSize(out, 64*1024)
	for {
		line, rerr := r.ReadBytes('\n')
		if line = bytes.TrimSpace(line); len(line) > 0 {
			onLine(line)
		}
		if rerr != nil {
			if !errors.Is(rerr, io.EOF) {
				_ = stop(cmd)
			}
			break
		}
	}
	werr := cmd.Wait()
	res := Result{ExitCode: cmd.ProcessState.ExitCode(), Stderr: strings.TrimSpace(stderr.String())}
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	var exit *exec.ExitError
	if werr != nil && !errors.As(werr, &exit) {
		return res, werr
	}
	return res, nil
}

// Output runs a short command and returns stdout and stderr together.
func Output(ctx context.Context, path string, args ...string) (string, int, error) {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = envWithDir(filepath.Dir(path))
	isolate(cmd)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return "", -1, err
	}
	return strings.TrimSpace(string(out)), cmd.ProcessState.ExitCode(), nil
}

var (
	findMu    sync.Mutex
	findCache = map[string]string{}
)

// Find returns the full path of a CLI. A desktop app does not get the PATH
// of the user's shell, so a CLI that a version manager installed is not on
// PATH. Find then asks the login shell, and then looks in the usual folders.
func Find(binary string) (string, bool) {
	findMu.Lock()
	defer findMu.Unlock()
	if p, ok := findCache[binary]; ok {
		if _, err := os.Stat(p); err == nil {
			return p, true
		}
		delete(findCache, binary)
	}
	p := lookPath(binary)
	if p == "" {
		p = askShell(binary)
	}
	if p == "" {
		p = usualFolders(binary)
	}
	if p == "" {
		return "", false
	}
	findCache[binary] = p
	return p, true
}

func lookPath(binary string) string {
	p, err := exec.LookPath(binary)
	if err != nil {
		return ""
	}
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

func usualFolders(binary string) string {
	home, _ := os.UserHomeDir()
	for _, dir := range []string{
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, ".claude", "local"),
		filepath.Join(home, "bin"),
		"/usr/local/bin",
		"/opt/homebrew/bin",
	} {
		for _, name := range exeNames(binary) {
			p := filepath.Join(dir, name)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}

// envWithDir puts the folder of the CLI first on PATH. A CLI that is a Node
// script finds the node that sits beside it that way.
func envWithDir(dir string) []string {
	env := os.Environ()
	for i, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok && strings.EqualFold(k, "PATH") {
			env[i] = k + "=" + dir + string(os.PathListSeparator) + v
			return env
		}
	}
	return append(env, "PATH="+dir)
}

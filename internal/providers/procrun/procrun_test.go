//go:build !windows

package procrun

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLinesReadsStdoutAndStdin(t *testing.T) {
	var got []string
	res, err := Lines(context.Background(), Command{Path: "/bin/sh", Args: []string{"-c", `read x; echo "one $x"; echo; echo two; echo oops >&2; exit 3`}, Stdin: "in\n"},
		func(l []byte) { got = append(got, string(l)) })
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, "|") != "one in|two" || res.ExitCode != 3 || res.Stderr != "oops" {
		t.Errorf("lines=%q result=%+v", got, res)
	}
}

// Stop must reach the children of the CLI, not only the CLI.
func TestCancelStopsTheWholeProcessGroup(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "child-lived")
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := Lines(ctx, Command{Path: "/bin/sh", Args: []string{"-c", `(sleep 1; touch "` + marker + `") & echo up; wait`}},
			func([]byte) { close(started) })
		done <- err
	}()
	<-started
	start := time.Now()
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("stop took %s", d)
	}
	time.Sleep(1500 * time.Millisecond)
	if _, err := os.Stat(marker); err == nil {
		t.Error("the child process outlived the stop")
	}
}

func TestFind(t *testing.T) {
	if p, ok := Find("sh"); !ok || !filepath.IsAbs(p) {
		t.Errorf("Find(sh) = %q %v", p, ok)
	}
	if p, ok := Find("clidock-no-such-cli"); ok {
		t.Errorf("found %q", p)
	}
}

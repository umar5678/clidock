//go:build windows

package procrun

import (
	"os/exec"
	"strconv"
	"syscall"
)

// Not run on Windows yet. See docs/ARCHITECTURE.md, "Windows".

func isolate(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x00000200} // CREATE_NEW_PROCESS_GROUP
}

// stop ends the process tree. taskkill /T reaches the children.
func stop(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
}

func exeNames(binary string) []string {
	return []string{binary + ".exe", binary + ".cmd", binary + ".bat"}
}

func askShell(string) string { return "" }

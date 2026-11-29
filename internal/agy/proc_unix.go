//go:build !windows

package agy

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// detachCommand puts agy in its own session so it has no controlling terminal (/dev/tty)
// for interactive OAuth prompts, and terminates the whole process group so child MCP
// servers shut down with it.
func detachCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error {
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM); errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		} else {
			return err
		}
	}
}

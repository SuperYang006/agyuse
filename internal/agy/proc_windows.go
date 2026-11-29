package agy

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// detachCommand detaches agy from the console so it has no controlling terminal (CONIN$)
// for interactive OAuth prompts and does not open a console window.
func detachCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS}
}

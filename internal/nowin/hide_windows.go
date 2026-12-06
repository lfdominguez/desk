package nowin

import (
	"os/exec"
	"syscall"
)

// createNoWindow gives a console program a console no one sees, so what it
// starts in turn (claude's shells, git's helpers) shares it instead of
// opening windows of their own. A GUI program (a browser, Zed) ignores it.
const createNoWindow = 0x08000000

// hide sets CREATE_NO_WINDOW on c.
func hide(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	return c
}

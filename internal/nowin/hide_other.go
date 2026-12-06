//go:build !windows

package nowin

import "os/exec"

// hide leaves c as it is: only Windows opens windows for console programs.
func hide(c *exec.Cmd) *exec.Cmd { return c }

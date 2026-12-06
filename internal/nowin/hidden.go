// Package nowin starts programs without a window of their own: desk is a
// GUI program on Windows (-H windowsgui), so every console program it ran
// (git, claude, bash, ssh helpers) opened a cmd window. Elsewhere it is
// os/exec as is.
package nowin

import (
	"context"
	"os/exec"
)

// Command is exec.Command, its program kept off the screen.
func Command(name string, arg ...string) *exec.Cmd {
	return hide(exec.Command(name, arg...))
}

// CommandContext is exec.CommandContext, its program kept off the screen.
func CommandContext(ctx context.Context, name string, arg ...string) *exec.Cmd {
	return hide(exec.CommandContext(ctx, name, arg...))
}

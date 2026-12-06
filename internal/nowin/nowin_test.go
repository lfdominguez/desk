package nowin

import (
	"context"
	"runtime"
	"testing"
)

// TestCommand: both give the program and its arguments, and only Windows
// gets CREATE_NO_WINDOW.
func TestCommand(t *testing.T) {
	for _, c := range []interface{ String() string }{Command("git", "status"), CommandContext(context.Background(), "git", "status")} {
		if c.String() == "" {
			t.Fatal("no command")
		}
	}
	c := Command("git", "status")
	if len(c.Args) != 2 || c.Args[1] != "status" {
		t.Fatalf("args %q", c.Args)
	}
	if hidden := c.SysProcAttr != nil; hidden != (runtime.GOOS == "windows") {
		t.Fatalf("SysProcAttr %+v on %s", c.SysProcAttr, runtime.GOOS)
	}
}

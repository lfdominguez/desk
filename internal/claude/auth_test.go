package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestStatus: `claude auth status --json` read as why a profile can't run
// Claude; exit 1 with its JSON is still read, what isn't JSON is no problem.
func TestStatus(t *testing.T) {
	fakeClaude(t, false)
	home := t.TempDir()
	args := filepath.Join(t.TempDir(), "args")
	t.Setenv("FAKE_ARGS", args)
	for _, tc := range []struct{ out, exit, want string }{
		{`{"loggedIn": true, "authMethod": "claude.ai", "loginExpiresAt": "2999-01-04T12:44:47.558Z"}`, "0", ""},
		{`{"loggedIn": true, "loginExpiresAt": null}`, "0", ""},
		{`{"loggedIn": false, "authMethod": "none", "loginExpiresAt": null}`, "1", NotLoggedIn},
		{`{"loggedIn": true, "loginExpiresAt": "2001-01-04T12:44:47.558Z"}`, "0", Expired},
		{`error: unknown command 'auth'`, "1", ""},
		{`{"other": 1}`, "0", ""},
	} {
		t.Setenv("FAKE_OUT", tc.out)
		t.Setenv("FAKE_EXIT", tc.exit)
		if got := Status(home, ""); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.out, got, tc.want)
		}
	}
	if b, _ := os.ReadFile(args); strings.TrimSpace(string(b)) != "auth status --json" {
		t.Errorf("ran %q", b)
	}
	t.Setenv("PATH", t.TempDir())
	if got := Status(home, ""); got != NotInstalled {
		t.Errorf("no claude: %q", got)
	}
}

// TestStatusUnreadable: a profile that can't start (no bwrap), a claude
// that can't run, one that never answers: no problem said, nothing waits.
func TestStatusUnreadable(t *testing.T) {
	if exe != "" {
		t.Skip("shell scripts as claude")
	}
	bin := fakeClaude(t, false)
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, "Secure", "Claudes", "Acme"), 0o700)
	defer func(g string) { storeBwrap = g }(storeBwrap)
	storeBwrap = filepath.Join(t.TempDir(), "none")
	if got := Status(home, "Acme"); got != "" {
		t.Errorf("no bwrap: %q", got)
	}
	os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/nonexistent/sh\n"), 0o755)
	if got := Status(home, ""); got != "" {
		t.Errorf("can't run: %q", got)
	}
	defer func(w time.Duration) { statusWait = w }(statusWait)
	statusWait = time.Millisecond
	os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\nwhile :; do :; done\n"), 0o755) // no PATH needed
	if got := Status(home, ""); got != "" {
		t.Errorf("never answers: %q", got)
	}
}

// TestProfile: an org shares the default login unless it has its own
// profile folder, and never inside a profile already.
func TestProfile(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, "Secure", "Claudes", "Acme"), 0o700)
	t.Setenv("CLAUDE_PROFILE", "")
	if Profile(home, "Acme") != "Acme" || Profile(home, "Globex") != "" || Profile(home, "") != "" {
		t.Fatal("profiles misread")
	}
	t.Setenv("CLAUDE_PROFILE", "Acme")
	if Profile(home, "Acme") != "" {
		t.Fatal("nested a profile")
	}
}

package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/kanban"
)

// fakeAuth replaces authStatus with whys by profile, safe from the check's
// goroutine; it returns the setter.
func fakeAuth(t *testing.T, whys map[string]string) func(k, why string) {
	var mu sync.Mutex
	authStatus = func(_, k string) string { mu.Lock(); defer mu.Unlock(); return whys[k] }
	t.Cleanup(func() { authStatus = claude.Status })
	return func(k, why string) { mu.Lock(); whys[k] = why; mu.Unlock() }
}

// TestClaudeLoginCheck: the check asks the default account and each org's
// own profile once; one that can't run opens the dialog; Later closes it
// and the toolbar's chip opens it again; Check again, all fine, closes it.
func TestClaudeLoginCheck(t *testing.T) {
	h := newHarness(t)
	h.u.home = t.TempDir()
	os.MkdirAll(filepath.Join(h.u.home, "Secure", "Claudes", "Acme"), 0o700)
	t.Setenv("CLAUDE_PROFILE", "")
	set := fakeAuth(t, map[string]string{"Acme": claude.NotLoggedIn})
	h.u.authCheck(true)
	h.pumpUntil("the check", func() bool { return h.u.cl.checking == 0 })
	if got := clSorted(h.u.cl.profiles, false); !slices.Equal(got, []string{"", "Acme"}) || !h.u.cl.open {
		t.Fatalf("profiles %v, open %v", got, h.u.cl.open)
	}
	if p := h.u.cl.profiles["Acme"]; p.org != "Acme" || p.why != claude.NotLoggedIn {
		t.Fatalf("Acme's: %+v", p)
	}
	h.frame()
	h.clickButton("clLater")
	if h.u.cl.open {
		t.Fatal("Later left it open")
	}
	h.frame()
	h.clickButton("tbClaudeLogin")
	if !h.u.cl.open {
		t.Fatal("the chip didn't open it")
	}
	set("Acme", "")
	h.frame()
	h.clickButton("clCheck")
	h.pumpUntil("the check again", func() bool { return h.u.cl.checking == 0 })
	if h.u.cl.open || len(clSorted(h.u.cl.profiles, true)) != 0 {
		t.Fatalf("all fine, still open %v: %+v", h.u.cl.open, h.u.cl.profiles)
	}
}

// TestClaudeLoginNotInstalled: without claude there is one row, how to
// install it; nothing wrong, no dialog.
func TestClaudeLoginNotInstalled(t *testing.T) {
	h := newHarness(t)
	h.u.home = t.TempDir()
	os.MkdirAll(filepath.Join(h.u.home, "Secure", "Claudes", "Acme"), 0o700)
	t.Setenv("CLAUDE_PROFILE", "")
	set := fakeAuth(t, map[string]string{"": claude.NotInstalled, "Acme": claude.NotInstalled})
	h.u.authCheck(true)
	h.pumpUntil("the check", func() bool { return h.u.cl.checking == 0 })
	if got := clSorted(h.u.cl.profiles, true); !slices.Equal(got, []string{""}) || !h.u.cl.open {
		t.Fatalf("need %v, open %v", got, h.u.cl.open)
	}
	h.frame()
	h.clickButton("clCopy")
	if h.u.toast != "Install command copied" {
		t.Fatalf("toast %q", h.u.toast)
	}
	set("", "")
	set("Acme", "")
	h.u.cl.open = false
	h.u.authCheck(true)
	h.pumpUntil("the check again", func() bool { return h.u.cl.checking == 0 })
	if h.u.cl.open {
		t.Fatal("opened with nothing wrong")
	}
}

// TestClaudeLoginSignIn: Log in runs `claude auth login` with the kind
// picked, in the dialog; signed in, the profile is checked again and the
// dialog closes; closing the dialog ends a sign-in.
func TestClaudeLoginSignIn(t *testing.T) {
	h := newHarness(t)
	set := fakeAuth(t, map[string]string{"": claude.Expired})
	var cmd *exec.Cmd
	script := []string{"read", "exit:0"}
	loginCmd = func(_, acct string) (*exec.Cmd, bool, error) { cmd = prog(script...); return cmd, false, nil }
	defer func() { loginCmd = claude.Login }()
	h.u.authCheck(true)
	h.pumpUntil("the check", func() bool { return h.u.cl.checking == 0 })
	h.frame()
	h.clickButton("clHow--console")
	h.clickButton("clLogin:")
	if h.u.login == nil || h.u.login.s != nil || cmd == nil || cmd.Args[len(cmd.Args)-1] != "--console" {
		t.Fatalf("sign-in %+v, cmd %v", h.u.login, cmd)
	}
	h.frame() // its terminal shows in the row
	h.u.clLater()
	h.u.loginFrame()
	if h.u.login != nil {
		t.Fatal("the closed dialog kept its sign-in")
	}
	set("", "")
	script = []string{"exit:0"}
	h.u.cl.open = true
	h.u.clSignIn("")
	h.pumpUntil("signed in and checked", func() bool { h.frame(); return h.u.login == nil && h.u.cl.checking == 0 && !h.u.cl.open })
	if h.u.toast != "Claude is ready" || h.u.cl.profiles[""].why != "" {
		t.Fatalf("toast %q, %+v", h.u.toast, h.u.cl.profiles)
	}
}

// TestClaudeLoginAuthError: a session failing on its login marks its
// profile and opens the dialog once; another error doesn't.
func TestClaudeLoginAuthError(t *testing.T) {
	h := newHarness(t)
	c := h.u.b.Add(0, kanban.Card{Title: "x", Org: "Globex"})
	h.u.onEvent(c.ID, 0, claude.Event{Kind: claude.KindResult, Error: true, Text: "Rate limited, try later"})
	if h.u.cl.open {
		t.Fatal("opened on another error")
	}
	h.u.onEvent(c.ID, 0, claude.Event{Kind: claude.KindResult, Error: true, Text: "Invalid API key · Please run /login"})
	if !h.u.cl.open || h.u.cl.profiles[""] != (clProfile{"Globex", claude.AuthError}) {
		t.Fatalf("open %v, %+v", h.u.cl.open, h.u.cl.profiles)
	}
	h.u.clLater()
	h.u.onEvent(c.ID, 0, claude.Event{Kind: claude.KindExit, Text: "OAuth token has expired"})
	if h.u.cl.open {
		t.Fatal("the same failure opened it again")
	}
	h.frame() // the chip, the error kept
}

// TestClaudeLoginSettings: General's Claude login checks on demand, then
// lists each profile; Set up opens the dialog, Log in a sign-in in it.
func TestClaudeLoginSettings(t *testing.T) {
	h := newHarness(t)
	fakeAuth(t, map[string]string{"": claude.NotLoggedIn})
	loginCmd = func(string, string) (*exec.Cmd, bool, error) { return prog("read"), false, nil }
	defer func() { loginCmd = claude.Login }()
	h.u.openConfig(cfgFolders)
	h.u.cfg.set.sub[cfgFolders] = "general"
	h.frame()
	h.clickButton("cfgClaudeCheck")
	h.pumpUntil("the check", func() bool { return h.u.cl.checking == 0 })
	if h.u.cl.open {
		t.Fatal("Check now opened the dialog")
	}
	h.frame()
	h.clickButton("cfgClaudeLogin:")
	if !h.u.cl.open || h.u.login != nil {
		t.Fatalf("Set up: open %v, sign-in %v", h.u.cl.open, h.u.login != nil)
	}
	h.u.cl.profiles[""] = clProfile{"", ""}
	h.u.cl.open = false
	h.frame()
	h.clickButton("cfgClaudeLogin:")
	if !h.u.cl.open || h.u.login == nil || h.u.login.s != nil {
		t.Fatalf("Log in: open %v, sign-in %+v", h.u.cl.open, h.u.login)
	}
	first := h.u.login
	h.u.clSignIn("") // another replaces it
	if h.u.login == first {
		t.Fatal("kept the first sign-in")
	}
	h.u.login.tt.t.Close()
	h.u.cl.open = false
	h.u.cl.profiles[""] = clProfile{"", claude.NotInstalled}
	h.frame()
	if !h.has("Claude Code") || !h.hasButton("cfgClaudeLogin:") {
		t.Fatal("not installed: not shown")
	}
	h.u.cl.checking = 1
	h.frame()
	if !h.has("Checking…") {
		t.Fatal("no Checking…")
	}
	h.u.cl.checking = 0
}

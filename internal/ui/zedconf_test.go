package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// zedFile writes text as a Zed settings file and returns its path.
func zedFile(t *testing.T, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "zed", "settings.json")
	if text != "" {
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func enroll(t *testing.T, p, cmd string) (bool, string) {
	t.Helper()
	wrote, err := zedEnroll(p, cmd)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	return wrote, string(b)
}

func TestZedEnrollKeepsCommentsAndIsIdempotent(t *testing.T) {
	p := zedFile(t, `{
  // my theme
  "theme": "Gruvbox Dark",
  "agent": {
    "dock": "right",
  },
}
`)
	wrote, got := enroll(t, p, "/opt/desk")
	if !wrote {
		t.Fatal("first run wrote nothing")
	}
	for _, s := range []string{"// my theme", `"theme": "Gruvbox Dark"`, `"dock": "right",`, `"agent_servers"`, `"command":"/opt/desk"`, `"args":["acp"]`, `"type":"custom"`} {
		if !strings.Contains(got, s) {
			t.Errorf("missing %q in\n%s", s, got)
		}
	}
	if wrote, again := enroll(t, p, "/opt/desk"); wrote || again != got {
		t.Errorf("second run changed it (wrote %v):\n%s", wrote, again)
	}
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 {
		t.Errorf("mode %v, want the file's own 0600", st.Mode().Perm())
	}
}

func TestZedEnrollUpdatesOnlyDesksKeys(t *testing.T) {
	p := zedFile(t, `{"agent_servers": {
    "other": {"type": "registry"},
    "desk": {"type": "custom", "command": "/old/desk", "args": ["acp"], "env": {"A": "1"}}
  }}`)
	wrote, got := enroll(t, p, "/new/desk")
	if !wrote || !strings.Contains(got, `"/new/desk"`) || strings.Contains(got, "/old/desk") {
		t.Fatalf("command not replaced (wrote %v):\n%s", wrote, got)
	}
	for _, s := range []string{`"A": "1"`, `"other": {"type": "registry"}`} {
		if !strings.Contains(got, s) {
			t.Errorf("lost %q:\n%s", s, got)
		}
	}
}

func TestZedEnrollAddsToExistingServersAndNewFile(t *testing.T) {
	p := zedFile(t, `{"agent_servers": {"other": {"type": "registry"}}}`)
	if _, got := enroll(t, p, "/d"); !strings.Contains(got, `"desk":{`) || !strings.Contains(got, `"other"`) {
		t.Errorf("desk not added beside other:\n%s", got)
	}
	p = zedFile(t, "")
	if wrote, got := enroll(t, p, "/d"); !wrote || !strings.Contains(got, `"command":"/d"`) || !strings.Contains(got, `"env":{}`) {
		t.Errorf("new file (wrote %v):\n%s", wrote, got)
	}
}

func TestZedEnrollRefusesBrokenFile(t *testing.T) {
	p := zedFile(t, `{"theme": `)
	if _, err := zedEnroll(p, "/d"); err == nil {
		t.Fatal("a broken file was overwritten")
	}
	if b, _ := os.ReadFile(p); string(b) != `{"theme": ` {
		t.Errorf("broken file changed: %q", b)
	}
}

func TestZedSettingsPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/cfg")
	if got := zedSettings(); got != filepath.Join("/cfg", "zed", "settings.json") {
		t.Errorf("got %q", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/me")
	if got := zedSettings(); got != filepath.Join("/home/me", ".config", "zed", "settings.json") {
		t.Errorf("got %q", got)
	}
}

func TestZedCmdPrefersPath(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	os.Symlink(self, filepath.Join(bin, "desk"))
	t.Setenv("PATH", bin)
	if got, _ := zedCmd(); got != filepath.Join(bin, "desk") {
		t.Errorf("got %q, want desk on PATH", got)
	}
	t.Setenv("PATH", t.TempDir())
	if got, _ := zedCmd(); got != self {
		t.Errorf("got %q, want this binary %q", got, self)
	}
}

func TestZedSetup(t *testing.T) {
	u := newHarness(t).u
	bin, set := zedBin, zedSettings
	t.Cleanup(func() { zedBin, zedSettings = bin, set })
	p := zedFile(t, "")
	zedSettings = func() string { return p }
	zedBin = func() string { return "" }
	u.zedSetup() // neither installed nor configured: nothing
	if _, err := os.Stat(p); err == nil {
		t.Fatal("made settings for a Zed that isn't there")
	}
	zedBin = func() string { return "/bin/zed" }
	u.zedSetup()
	(<-u.events)()
	if !strings.Contains(u.toast, "added") {
		t.Errorf("toast %q", u.toast)
	}
	u.zedSetup() // again: nothing to say
	select {
	case f := <-u.events:
		f()
		t.Errorf("second setup said %q", u.toast)
	default:
	}
	os.WriteFile(p, []byte("{"), 0o600)
	u.zedSetup()
	(<-u.events)()
	if !u.toastBad || !strings.Contains(u.toast, "Couldn't") {
		t.Errorf("toast %q bad %v", u.toast, u.toastBad)
	}
}

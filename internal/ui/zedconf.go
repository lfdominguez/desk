package ui

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"

	"github.com/lfdominguez/desk/internal/infra"
	"github.com/tailscale/hujson"
)

// zedSettings is Zed's settings.json: under XDG_CONFIG_HOME, else ~/.config,
// on Linux and macOS alike (Zed doesn't use ~/Library), %APPDATA%\Zed on
// Windows. A var tests replace.
var zedSettings = func() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(os.Getenv("APPDATA"), "Zed", "settings.json")
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "zed", "settings.json")
}

// zedCmd is the command Zed runs for desk: desk as PATH finds it when that is
// this very binary (a stable path, where a Nix store one changes with every
// upgrade), else this binary (infra.Self: an AppImage's own path).
func zedCmd() (string, error) {
	self, err := infra.Self()
	if err != nil {
		return "", err
	}
	if p, err := exec.LookPath("desk"); err == nil {
		a, errA := filepath.EvalSymlinks(p)
		b, errB := filepath.EvalSymlinks(self)
		if errA == nil && errB == nil && a == b {
			return p, nil
		}
	}
	return self, nil
}

// zedEnroll makes the Zed settings file at path name cmd as its "desk" agent
// (`desk acp`), saying whether it wrote. Only the entry's type, command and
// args are desk's: env and any other key the user put there stay, and a file
// that already has them is left untouched, so running it again does nothing.
// The file is JSON with comments and trailing commas (Zed's), edited in place
// by hujson so both survive; a missing one is made.
func zedEnroll(path, cmd string) (bool, error) {
	b, err := os.ReadFile(path)
	mode := fs.FileMode(0o644)
	if errors.Is(err, fs.ErrNotExist) {
		b = []byte("{}\n")
	} else if err != nil {
		return false, err
	} else if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	v, err := hujson.Parse(b)
	if err != nil {
		return false, err
	}
	want := map[string]any{"type": "custom", "command": cmd, "args": []any{"acp"}}
	type op struct {
		Op    string `json:"op"`
		Path  string `json:"path"`
		Value any    `json:"value"`
	}
	var ops []op
	switch {
	case v.Find("/agent_servers") == nil:
		ops = append(ops, op{"add", "/agent_servers", map[string]any{}}, op{"add", "/agent_servers/desk", zedEntry(want)})
	case v.Find("/agent_servers/desk") == nil:
		ops = append(ops, op{"add", "/agent_servers/desk", zedEntry(want)})
	default:
		for _, k := range []string{"type", "command", "args"} {
			if !zedHas(v.Find("/agent_servers/desk/"+k), want[k]) {
				ops = append(ops, op{"add", "/agent_servers/desk/" + k, want[k]})
			}
		}
	}
	if len(ops) == 0 {
		return false, nil
	}
	p, _ := json.Marshal(ops)
	if err := v.Patch(p); err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, writeAtomic(path, string(v.Pack()), mode)
}

// zedEntry is a new "desk" entry: want and an empty env, as Zed's docs show it.
func zedEntry(want map[string]any) map[string]any {
	e := map[string]any{"env": map[string]any{}}
	for k, x := range want {
		e[k] = x
	}
	return e
}

// zedHas says whether the settings' value v (nil: absent) is want.
func zedHas(v *hujson.Value, want any) bool {
	if v == nil {
		return false
	}
	c := v.Clone()
	c.Standardize()
	var got any
	return json.Unmarshal(c.Pack(), &got) == nil && reflect.DeepEqual(got, want)
}

// zedSetup enrolls desk in Zed's settings (Settings → IDE → Zed on: at start
// and on Save), off the UI goroutine; nothing when Zed is neither installed
// nor configured. It says so in a toast when it wrote or failed.
func (u *ui) zedSetup() {
	path := zedSettings()
	if _, err := os.Stat(path); err != nil && zedBin() == "" {
		return
	}
	cmd, err := zedCmd()
	wrote := false
	if err == nil {
		wrote, err = zedEnroll(path, cmd)
	}
	switch {
	case err != nil:
		u.later(func() { u.showToast("Couldn't add desk to Zed's agents: "+err.Error(), true) })
	case wrote:
		u.later(func() { u.showToast("desk added to Zed's agents", false) })
	}
}

package claude

import (
	"github.com/lfdominguez/desk/internal/nowin"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Confine says what a session working in dir mustn't see (hide: folders
// it finds empty) and, under those, what it still may (keep); desk sets
// it for its own sessions. nil: nothing is hidden.
var Confine func(dir string) (hide, keep []string)

// selfPath is desk's own binary; tests point it elsewhere.
var selfPath = os.Executable

// Jail runs cmd (claude, or bwrap with an account's profile around it)
// for a session working in dir, in a sandbox, with Confine's folders and
// the other accounts' profiles walled off, and its own folder and
// --add-dir folders kept. On Linux bwrap's: the walls are empty folders,
// and a pid namespace of its own keeps what it starts below it (desk knows
// its callers by their parents). On macOS sandbox-exec's: the walls can't
// be read or written. Without either, or elsewhere, cmd as it is.
// ponytail: Windows has no walls: nothing built in confines one program's
// files short of an AppContainer, which would have to be granted all of
// Claude Code's own.
func Jail(cmd *exec.Cmd, home, dir string) *exec.Cmd {
	if Confine == nil || os.Getenv("CLAUDE_PROFILE") != "" || NoBwrap && !seatbelt {
		return cmd
	}
	hide, keep := Confine(dir)
	hide = append(hide, filepath.Join(home, "Secure", "Claudes")) // the accounts' sessions; a profile's own is bound before
	keep = append(keep, dir)
	for _, a := range cmd.Args {
		if d, ok := strings.CutPrefix(a, "--add-dir="); ok {
			keep = append(keep, d)
		}
	}
	for _, kv := range cmd.Env { // macOS: a profile is its config folder, inside the profiles'
		if d, ok := strings.CutPrefix(kv, "CLAUDE_CONFIG_DIR="); ok {
			keep = append(keep, d)
		}
	}
	// real paths: bwrap can't mount on a symlink (an org folder linked
	// elsewhere), and Seatbelt matches real paths (/var is /private/var)
	for _, ps := range [][]string{hide, keep} {
		for i, p := range ps {
			if r, err := filepath.EvalSymlinks(p); err == nil {
				ps[i] = r
			}
		}
	}
	self, _ := selfPath() // desk itself: Claude runs it as its MCP server, maybe from inside a wall (a build in an org's folder)
	if r, err := filepath.EvalSymlinks(self); err == nil {
		self = r
	}
	slices.Sort(keep) // a folder around another first; each once
	keep = slices.Compact(keep)
	if seatbelt {
		if self != "" && slices.ContainsFunc(hide, func(h string) bool { return within(self, h) }) {
			keep = append(keep, self)
		}
		return sandboxed(cmd, hide, keep)
	}
	args := []string{"--unshare-pid"}
	var hidden []string
	for _, h := range hide {
		if isDir(h) {
			args, hidden = append(args, "--tmpfs", h), append(hidden, h)
		}
	}
	for _, k := range keep {
		if isDir(k) && slices.ContainsFunc(hidden, func(h string) bool { return within(k, h) }) {
			args = append(args, "--bind", k, k)
		}
	}
	if self != "" && slices.ContainsFunc(hidden, func(h string) bool { return within(self, h) }) {
		args = append(args, "--ro-bind", self, self)
	}
	if filepath.Base(cmd.Path) == "bwrap" { // a profile: before its command
		at := slices.Index(cmd.Args, "--")
		cmd.Args = slices.Concat(cmd.Args[:at], args, cmd.Args[at:])
		return jailed(cmd)
	}
	bwrap := bwrapBin()
	if bwrap == "" {
		return cmd
	}
	// its own bwrap is a user namespace too: the default account's ssh
	// config needs the copy a profile's gets, kept in its ~/.claude
	ssh := sshBinds(home, filepath.Join(home, ".claude"))
	c := nowin.Command(bwrap, slices.Concat([]string{"--dev-bind", "/", "/"}, ssh, args, []string{"--", cmd.Path}, cmd.Args[1:])...)
	c.Env, c.Dir = cmd.Env, cmd.Dir
	return jailed(c)
}

// Jailed is set (to 1) in what runs in a session's sandbox. desk run there
// finds desk's data folder empty, so no board lock to meet the running
// desk's: it refuses to open a second window instead.
const Jailed = "DESK_JAILED"

// jailed marks c's environment with Jailed.
func jailed(c *exec.Cmd) *exec.Cmd {
	if c.Env == nil {
		c.Env = os.Environ()
	}
	c.Env = append(c.Env, Jailed+"=1")
	return c
}

// seatbelt: macOS walls sessions in with sandbox-exec (Seatbelt), at
// sandboxExec; variables so tests reach it on any OS.
var (
	seatbelt    = runtime.GOOS == "darwin"
	sandboxExec = "/usr/bin/sandbox-exec"
)

// sandboxed is cmd under sandbox-exec: everything allowed but reading or
// writing in hide's folders, apart from keep's (Seatbelt's last matching
// rule wins). Its children inherit the sandbox.
func sandboxed(cmd *exec.Cmd, hide, keep []string) *exec.Cmd {
	paths := func(ps []string) string {
		var b strings.Builder
		for _, p := range ps {
			if isDir(p) {
				b.WriteString(` (subpath "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(p) + `")`)
			}
		}
		return b.String()
	}
	profile := "(version 1)\n(allow default)\n"
	if h := paths(hide); h != "" {
		profile += "(deny file-read* file-write*" + h + ")\n"
		if k := paths(keep); k != "" {
			profile += "(allow file-read* file-write*" + k + ")\n"
		}
	}
	c := nowin.Command(sandboxExec, slices.Concat([]string{"-p", profile, cmd.Path}, cmd.Args[1:])...)
	c.Env, c.Dir = cmd.Env, cmd.Dir
	return jailed(c)
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// within: p is dir or inside it.
func within(p, dir string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

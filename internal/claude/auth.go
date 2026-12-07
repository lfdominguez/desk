package claude

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Why a profile can't run Claude: what Status says, "" when it can.
const (
	NotInstalled = "not installed"
	NotLoggedIn  = "not logged in"
	Expired      = "login expired"
	AuthError    = "authentication failed"
)

// Profile is the account whose own profile folder (~/Secure/Claudes/<org>)
// Command runs org under, "" for the default one: profiles with the same
// answer share a login.
func Profile(home, org string) string {
	fi, err := os.Stat(filepath.Join(home, "Secure", "Claudes", org))
	if org == "" || err != nil || !fi.IsDir() || os.Getenv("CLAUDE_PROFILE") != "" {
		return ""
	}
	return org
}

// statusWait bounds `claude auth status`: it reads files and may refresh a
// token, never asks. A variable for tests.
var statusWait = 30 * time.Second

// Status says why org's account (Command's profile) can't run Claude, by
// `claude auth status --json`: NotInstalled, NotLoggedIn, Expired, or "".
// An answer it can't read (an older claude without the command, a profile
// bwrap can't start) is "": desk doesn't nag on a guess, and a session's
// own auth error still tells.
func Status(home, org string) string {
	cmd, err := Command(home, org, "auth", "status", "--json")
	if err != nil {
		if _, e := Bin(home); e != nil {
			return NotInstalled
		}
		return ""
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		return ""
	}
	t := time.AfterFunc(statusWait, func() { cmd.Process.Kill() })
	cmd.Wait() // logged out exits 1, its JSON printed all the same
	t.Stop()
	var v struct {
		LoggedIn *bool      `json:"loggedIn"`
		Expires  *time.Time `json:"loginExpiresAt"`
	}
	if json.Unmarshal(out.Bytes(), &v) != nil || v.LoggedIn == nil {
		return ""
	}
	switch {
	case !*v.LoggedIn:
		return NotLoggedIn
	case v.Expires != nil && v.Expires.Before(time.Now()):
		return Expired
	}
	return ""
}

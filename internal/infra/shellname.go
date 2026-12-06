package infra

import "strings"

// oscShell takes OSC 6976, the shell's name that shellIntegration (and
// psIntegration) print at every prompt: the latest wins, so a nested shell
// (sudo -i into bash from fish) names itself, and the outer one again once
// it exits. Caller holds mu, as for every OSC handler.
func (t *Term) oscShell(data []byte) bool {
	if _, s, _ := strings.Cut(string(data), ";"); s != "" {
		t.shell = s
	}
	return true
}

// Shell is the shell at the pane's prompt ("" before its first report).
func (t *Term) Shell() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.shell
}

// shellSaid is ", shell fish" for a term whose shell reported itself, else "".
func shellSaid(t *Term) string {
	if s := t.Shell(); s != "" {
		return ", shell " + s
	}
	return ""
}

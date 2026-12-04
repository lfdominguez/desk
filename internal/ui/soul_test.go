package ui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
)

// TestSoulTold: a card's Claude is pihelm, told before who the user is, and
// how to answer "who are you"; an organization's SOUL.md replaces it there,
// for its card and workspace Claudes alike.
func TestSoulTold(t *testing.T) {
	h := newHarness(t)
	orgs.SaveMe("I write Go.")
	c := h.u.b.Add(0, kanban.Card{Title: "Fix it", Org: "Acme"})
	h.u.send(c.ID, "who are you?")
	sys := h.claudes[0].opts.System
	soul := strings.Index(sys, "You are pihelm, desk's agent.")
	if soul < 0 || soul > strings.Index(sys, "I write Go.") || !strings.Contains(sys, "When you are asked who you are, answer as pihelm") {
		t.Fatalf("the card's Claude has no SOUL:\n%s", sys)
	}

	g := h.u.b.Add(0, kanban.Card{Title: "Look", Org: "Globex"})
	writeAt(filepath.Join(orgs.Dir(h.u.root, "Globex", ""), orgs.DeskDir, orgs.SoulFile), []byte("You are Ada, Globex's agent.\n"), 0o600)
	h.u.send(g.ID, "who are you?")
	if _, err := h.u.wsStart(g.ID); err != nil {
		t.Fatal(err)
	}
	for _, p := range h.claudes[1:] {
		if s := p.opts.System; !strings.Contains(s, "You are Ada, Globex's agent.") || strings.Contains(s, "pihelm") {
			t.Fatalf("the org's SOUL doesn't replace desk's:\n%s", s)
		}
	}
}

// TestConfigSoul: General shows desk's SOUL; saved untouched it stays
// unwritten (a newer desk's own reaches the user), rewritten it is kept,
// and back to desk's own it is dropped again.
func TestConfigSoul(t *testing.T) {
	h := newHarness(t)
	h.u.openConfig(cfgFolders)
	d := h.u.cfg
	if d.langs.text("soul") != strings.TrimSpace(claude.DefaultSoul) {
		t.Fatalf("not desk's own: %q", d.langs.text("soul"))
	}
	d.langs.ed("me").SetText("I write Go.")
	if !h.u.saveFolders(d) || orgs.GlobalSoul() != "" {
		t.Fatalf("%q, %q", d.err, orgs.GlobalSoul())
	}
	h.u.openConfig(cfgFolders)
	d = h.u.cfg
	d.langs.ed("soul").SetText("You are Ada.")
	if !h.u.saveFolders(d) || orgs.GlobalSoul() != "You are Ada." {
		t.Fatalf("%q, %q", d.err, orgs.GlobalSoul())
	}
	h.u.openConfig(cfgFolders)
	d = h.u.cfg
	if d.langs.text("soul") != "You are Ada." {
		t.Fatalf("not read back: %q", d.langs.text("soul"))
	}
	d.langs.ed("soul").SetText(claude.DefaultSoul)
	if !h.u.saveFolders(d) || orgs.GlobalSoul() != "" {
		t.Fatalf("%q, %q", d.err, orgs.GlobalSoul())
	}
}

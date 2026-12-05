package ui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
)

// TestInferProject: a file the card's session edits or writes adds its git
// repository to the workspace once, even under the organization's folder
// (the card's own when it has none); a file outside any repository, a
// failed edit, or the organization being that repository add nothing; Zed
// then opens the projects without the organization's folder.
func TestInferProject(t *testing.T) {
	h := newHarness(t)
	org := orgs.Dir(h.u.root, "Acme", "")
	repo := filepath.Join(org, "shop")
	os.MkdirAll(filepath.Join(repo, ".git"), 0o755)
	os.MkdirAll(filepath.Join(repo, "src"), 0o755)
	c := h.u.b.Add(h.u.b.Column("In progress"), kanban.Card{Title: "Fix", Org: "Acme"})
	h.u.send(c.ID, "start")
	main := h.mainClaudes()[0]
	n := 0
	edit := func(p string, failed bool) []string {
		n++
		id := "e" + string(rune('a'+n))
		main.on(claude.Event{Kind: claude.KindTool, ToolID: id, Text: "Edit", Path: p})
		main.on(claude.Event{Kind: claude.KindToolDone, ToolID: id, Error: failed})
		h.frame()
		return h.u.b.Card(c.ID).Projects
	}
	if got := edit(filepath.Join(org, "notes.md"), false); len(got) != 0 {
		t.Fatalf("no repository, added %v", got)
	}
	if got := edit(filepath.Join(repo, "src", "a.go"), true); len(got) != 0 {
		t.Fatalf("failed edit added %v", got)
	}
	if got := edit(filepath.Join(repo, "src", "a.go"), false); !slices.Equal(got, []string{repo}) {
		t.Fatalf("projects %v, want the repository", got)
	}
	if got := edit(filepath.Join(repo, "b.go"), false); len(got) != 1 {
		t.Fatalf("added twice: %v", got)
	}

	bin, open := zedBin, openZed
	t.Cleanup(func() { zedBin, openZed = bin, open })
	var opened []string
	openZed = func(dirs []string) error { opened = dirs; return nil }
	h.u.zedOpen(c.ID)
	if !slices.Equal(opened, []string{repo}) {
		t.Errorf("Zed opened %v, want only the repository", opened)
	}

	os.MkdirAll(filepath.Join(org, ".git"), 0o755) // the organization is the repository
	d := h.u.b.Add(h.u.b.Column("In progress"), kanban.Card{Title: "Docs", Org: "Acme"})
	h.u.inferProject(d.ID, filepath.Join(org, "README.md"))
	if p := h.u.b.Card(d.ID).Projects; len(p) != 0 {
		t.Errorf("the org's own repository added: %v", p)
	}
	h.u.inferProject("gone", filepath.Join(repo, "a.go")) // a card deleted meanwhile: nothing
}

package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
)

// TestZedOpen: the header's Open in Zed opens the card's workspace, puts its
// thread first in Zed's list, and says so when Zed doesn't start.
func TestZedOpen(t *testing.T) {
	h := newHarness(t)
	bin, open := zedBin, openZed
	t.Cleanup(func() { zedBin, openZed = bin, open })
	zedBin = func() string { return "/bin/zed" }
	var opened []string
	openZed = func(dirs []string) error { opened = dirs; return nil }
	h.u.b.Add(0, kanban.Card{Title: "New", Org: "Acme", Session: kanban.Session{ID: "s1"}})
	old := h.u.b.Add(0, kanban.Card{Title: "Old", Org: "Acme", Session: kanban.Session{ID: "s0"}, Projects: []string{"/srv/api"}})
	h.u.b.Card(old.ID).Updated = old.Created.AddDate(0, 0, -1)
	h.u.b.Add(0, kanban.Card{Title: "Newer", Org: "Acme", Session: kanban.Session{ID: "s2"}})

	h.u.zedOn.Store(true)
	h.u.view = "sess:" + old.ID
	h.clickTop("pnZed")
	if len(opened) != 1 || opened[0] != "/srv/api" { // the org's folder left out
		t.Fatalf("opened %v", opened)
	}
	h.u.b.Card(old.ID).Dir = "web" // a folder of its own goes first
	h.clickTop("pnZed")
	if len(opened) != 2 || opened[0] != h.u.cardDir(h.u.b.Card(old.ID)) || opened[1] != "/srv/api" {
		t.Fatalf("opened %v", opened)
	}
	if l := h.u.acpList(""); len(l) != 3 || l[0]["sessionId"] != old.ID {
		t.Errorf("list %v", l)
	}
	// Zed on a project added to the card lists that card, and only it.
	if l := h.u.acpList("/srv/api/cmd"); len(l) != 1 || l[0]["sessionId"] != old.ID {
		t.Errorf("project list %v", l)
	}

	openZed = func([]string) error { return errors.New("no display") }
	h.u.zedOpen(old.ID)
	if h.u.toast != "Zed didn't open: no display" {
		t.Errorf("toast %q", h.u.toast)
	}
	h.u.zedOpen("gone") // a card deleted meanwhile: nothing
}

func TestZedFind(t *testing.T) {
	look := func(have string) func(string) (string, error) {
		return func(n string) (string, error) {
			if n == have {
				return "/bin/" + n, nil
			}
			return "", errors.New("not found")
		}
	}
	if got := zedFind(look("zeditor")); got != "/bin/zeditor" {
		t.Errorf("zeditor: %q", got)
	}
	if got := zedFind(look("")); got != "" {
		t.Errorf("none: %q", got)
	}
}

// TestZedOff: off (the default), the header has no Open in Zed and desk acp
// refuses; Settings → IDE turns it on and saves it.
func TestZedOff(t *testing.T) {
	h := newHarness(t)
	bin := zedBin
	t.Cleanup(func() { zedBin = bin })
	zedBin = func() string { return "/bin/zed" }
	c := h.u.b.Add(0, kanban.Card{Title: "A", Org: "Acme", Session: kanban.Session{ID: "s1"}})
	h.u.view = "sess:" + c.ID
	h.frame()
	if h.hasButton("pnZed") {
		t.Fatal("Open in Zed while off")
	}
	z := newZed(h)
	h.u.zedOn.Store(false)
	m, _ := z.answer(z.call("initialize", map[string]any{"protocolVersion": 1}))
	if e, _ := m["error"].(map[string]any); e == nil || !strings.Contains(e["message"].(string), "Settings → IDE") {
		t.Fatalf("not refused: %v", m)
	}

	h.u.openConfig(cfgFolders)
	h.u.cfg.set.sub[cfgFolders] = "ide"
	sz, all, w := cfgHarness(h)
	h.draw(sz, w)
	h.clickIn(sz, all, w, "cfgZed")
	h.u.saveConfig()
	if !orgs.IDESettings().Zed || !h.u.zedOn.Load() {
		t.Fatal("not turned on")
	}
}

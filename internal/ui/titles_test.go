package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/kanban"
)

// TestRetitle: a turn's end asks Haiku with the card's request and latest
// messages, and its title lands on the card; one the user wrote stays.
func TestRetitle(t *testing.T) {
	h := newHarness(t)
	defer func(f func(context.Context, string, string, string, string, ...string) (string, error)) { nameCard = f }(nameCard)
	asked := make(chan string, 4)
	reply, fail := "Fix the login redirect", error(nil)
	nameCard = func(_ context.Context, _, _, _, about string, _ ...string) (string, error) {
		asked <- about
		return reply, fail
	}
	c := h.u.b.Add(h.u.b.Column("In progress"), kanban.Card{Title: "login", Notes: "the login loops", Org: "Acme"})
	id := c.ID
	h.u.say(id, "you", "please look")
	h.u.say(id, "tool", "ls")
	h.u.titleSoon(id) // a newer rest replaces this one: one ask
	h.u.onEvent(id, 0, claude.Event{Kind: claude.KindResult})
	h.pumped(func() bool { return h.u.b.Card(id).Title == "Fix the login redirect" })
	if a := <-asked; !strings.Contains(a, "Current title: login") || !strings.Contains(a, "the login loops") || !strings.Contains(a, "you: please look") || strings.Contains(a, "ls") {
		t.Fatalf("Haiku read %q", a)
	}
	rested := func() {
		t.Helper()
		h.u.onEvent(id, 0, claude.Event{Kind: claude.KindResult})
		h.pumped(func() bool { return len(h.u.titleWait) == 0 && !h.u.titling[id] })
	}
	if rested(); len(asked) != 0 {
		t.Fatal("asked again about the same conversation")
	}

	h.u.say(id, "claude", "found it")
	fail = errors.New("limit") // a failed ask keeps the title, and asks at the next rest
	rested()
	<-asked
	if h.u.b.Card(id).Title != "Fix the login redirect" {
		t.Fatalf("after a failure %q", h.u.b.Card(id).Title)
	}
	fail = nil
	if rested(); len(asked) != 1 {
		t.Fatal("a failed ask should be asked again")
	}
	<-asked

	h.u.say(id, "you", "more")
	h.u.b.Card(id).Status = kanban.StatusWorking // at work: not now
	h.u.retitle(id)
	h.u.b.Card(id).Status = ""
	h.u.b.Card(id).Named = true // the user's title
	h.u.retitle(id)
	if h.u.titling[id] || len(asked) != 0 {
		t.Fatal("a card at work or titled by the user should not be asked about")
	}
}

// TestRenameNames: changing a card's title in its editor makes it the user's.
func TestRenameNames(t *testing.T) {
	h := newHarness(t)
	c := h.u.b.Add(h.u.b.Column("Backlog"), kanban.Card{Title: "old", Org: "Acme"})
	h.u.open(c.ID)
	h.u.edit.title.SetText("mine")
	h.u.commit()
	if c := h.u.b.Card(c.ID); !c.Named || c.Title != "mine" {
		t.Fatalf("%+v", c)
	}
}

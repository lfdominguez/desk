package ui

import (
	"image"
	"strings"
	"testing"

	"gioui.org/layout"

	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/kanban"
)

// TestNextSuggested: a turn ending with DESK-NEXT offers it over the
// composer (not a failed turn's); a new message drops it.
func TestNextSuggested(t *testing.T) {
	h := newHarness(t)
	c := h.u.b.Add(0, kanban.Card{Title: "x", Org: "Acme"})
	h.u.onEvent(c.ID, 0, claude.Event{Kind: claude.KindText, Text: "Run the tests.\nDESK-NEXT: ! make test"})
	if h.u.nextUp[c.ID] != "" {
		t.Fatal("offered before the turn ended")
	}
	h.u.onEvent(c.ID, 0, claude.Event{Kind: claude.KindResult})
	if h.u.nextUp[c.ID] != "! make test" || h.u.chat(c.ID)[0].Text != "Run the tests." {
		t.Fatalf("next %q, chat %+v", h.u.nextUp[c.ID], h.u.chat(c.ID))
	}
	h.u.procs[c.ID] = &fakeClaude{}
	h.u.send(c.ID, "something else")
	if _, ok := h.u.nextUp[c.ID]; ok {
		t.Fatal("a new message kept the suggestion")
	}
	h.u.onEvent(c.ID, 0, claude.Event{Kind: claude.KindText, Text: "DESK-NEXT: yes"})
	h.u.onEvent(c.ID, 0, claude.Event{Kind: claude.KindResult, Error: true, Text: "boom"})
	if _, ok := h.u.nextUp[c.ID]; ok {
		t.Fatal("a failed turn offered its suggestion")
	}
}

// TestNextBar: Send sends the suggestion, Edit puts it in the box after
// what the user typed, × drops it.
func TestNextBar(t *testing.T) {
	h := newHarness(t)
	c := h.u.b.Add(0, kanban.Card{Title: "x", Org: "Acme"})
	fake := &fakeClaude{}
	h.u.procs[c.ID] = fake
	sz := image.Pt(700, 900)
	pane := func(gtx layout.Context) layout.Dimensions { return h.u.chatPane(gtx, c.ID, 700, false) }
	area := image.Rect(0, 500, 700, 900)
	h.u.nextUp[c.ID] = "yes, merge it"
	h.clickIn(sz, area, pane, "nxSend"+c.ID)
	if _, ok := h.u.nextUp[c.ID]; ok || len(fake.prompts) != 1 || !strings.HasSuffix(fake.prompts[0], "yes, merge it") {
		t.Fatalf("send: next %v, prompts %q", h.u.nextUp, fake.prompts)
	}
	h.u.nextUp[c.ID] = "! make test"
	h.u.chatIn.SetText("first")
	h.clickIn(sz, area, pane, "nxEdit"+c.ID)
	if _, ok := h.u.nextUp[c.ID]; ok || h.u.chatIn.Text() != "first\n! make test" || len(fake.prompts) != 1 {
		t.Fatalf("edit: box %q", h.u.chatIn.Text())
	}
	h.u.nextUp[c.ID] = "no"
	h.clickIn(sz, area, pane, "nxDrop"+c.ID)
	if _, ok := h.u.nextUp[c.ID]; ok || len(fake.prompts) != 1 {
		t.Fatal("× kept or sent it")
	}
}

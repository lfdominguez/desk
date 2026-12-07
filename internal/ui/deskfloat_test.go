package ui

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
)

// TestDeskFloat: the button opens the Desk agent's floating card over the
// board (making its card), without leaving the view; Ctrl+Shift+A and the
// card's close button put it away and open it again; esc in its box closes
// it; the settings keep it open; full window opens the Desk session, where
// neither button nor card shows.
func TestDeskFloat(t *testing.T) {
	h := newHarness(t)
	if !h.hasButton("floatBtn") || h.u.float.open {
		t.Fatal("no button, or open from the start")
	}
	h.clickButton("floatBtn")
	id := h.u.deskID()
	if id == "" || !h.u.float.open || h.u.view != "" || !orgs.FloatSettings().Open {
		t.Fatalf("not open: %q, view %q", id, h.u.view)
	}
	if !h.hasButton("float:fClose") || !h.has("Ask in plain words") {
		t.Fatal("no card")
	}
	h.send(press("A", key.ModShortcut|key.ModShift))
	if h.u.float.open || orgs.FloatSettings().Open {
		t.Fatal("the key did not close it")
	}
	h.send(press("A", key.ModShortcut|key.ModShift))
	h.frame()
	if !h.u.float.open || !h.floatFocused() {
		t.Fatal("the key did not open it, focused")
	}
	h.send(press(key.NameEscape, 0))
	if h.u.float.open {
		t.Fatal("esc did not close it")
	}
	h.clickButton("floatBtn")
	h.clickButton("float:fClose")
	if h.u.float.open {
		t.Fatal("close did not")
	}
	h.clickButton("floatBtn")
	h.clickButton("float:fFull")
	if h.u.view != "sess:"+id || h.u.float.open || h.hasButton("floatBtn") {
		t.Fatalf("full window: view %q, open %v", h.u.view, h.u.float.open)
	}
	h.send(press("A", key.ModShortcut|key.ModShift)) // from the full view: back to the board, the card up
	if h.u.view != "" || !h.u.float.open {
		t.Fatalf("the key from the full view: %q", h.u.view)
	}
	u2 := newUI(h.u.b, h.u.path) // a restart keeps it open
	if !u2.float.open {
		t.Fatal("not kept")
	}
}

// floatFocused is whether the floating card's box has the keyboard.
func (h *harness) floatFocused() bool { return h.r.Source().Focused(&h.u.float.p.chatIn) }

// TestDeskFloatTyping: what is typed in the floating card stays in its own
// box: the main panel's draft and the board's keys (E edits a card) are
// untouched, and enter sends it to the Desk agent.
func TestDeskFloatTyping(t *testing.T) {
	h := newHarness(t)
	c := h.u.b.Add(0, kanban.Card{Title: "Fix the login", Org: "Acme"})
	h.u.openPanel(c.ID)
	h.frame()
	h.u.mainPane.chatIn.SetText("main draft")
	h.u.floatToggle()
	h.frame()
	h.frame()
	if !h.floatFocused() {
		t.Fatal("its box has no keyboard")
	}
	h.r.Queue(press("E", 0))
	h.send(key.EditEvent{Text: "hello e"})
	if got := h.u.float.p.chatIn.Text(); got != "hello e" {
		t.Fatalf("float box %q", got)
	}
	if h.u.edit != nil || h.u.mainPane.chatIn.Text() != "main draft" || h.u.chatFor != c.ID || h.u.panel != c.ID {
		t.Fatalf("the main view changed: edit %v, box %q", h.u.edit != nil, h.u.mainPane.chatIn.Text())
	}
	h.send(press(key.NameReturn, 0))
	id := h.u.deskID()
	if len(h.claudes) != 1 || h.claudes[0].opts.Dir != h.u.root || len(h.claudes[0].prompts) != 1 || h.claudes[0].prompts[0] != "hello e" || h.u.float.p.chatIn.Text() != "" {
		t.Fatalf("not sent to the Desk agent: %+v", h.claudes)
	}
	if h.u.mainPane.chatIn.Text() != "main draft" || h.u.b.Card(id).Draft != "" {
		t.Fatal("drafts mixed up")
	}
	h.u.float.p.chatIn.SetText("half written")
	h.u.floatClose() // its text stays as the Desk agent's draft
	if h.u.b.Card(id).Draft != "half written" {
		t.Fatalf("draft %q", h.u.b.Card(id).Draft)
	}
}

// TestDeskFloatDot: the closed button shows a dot while the Desk agent
// works, asks, or has a reply not yet seen; none once the card was open.
func TestDeskFloatDot(t *testing.T) {
	h := newHarness(t)
	if _, dot := h.u.floatDot(""); dot {
		t.Fatal("a dot with no Desk agent")
	}
	id := h.u.deskCard()
	h.u.send(id, "what's on my board?")
	h.frame()
	if c, dot := h.u.floatDot(id); !dot || c != statusColor[kanban.StatusWorking] {
		t.Fatal("no working dot")
	}
	f := h.claudes[0]
	f.on(claude.Event{Kind: claude.KindAsk, Ask: &claude.Request{ID: "r1", Tool: "mcp__desk__card_delete"}})
	h.frame()
	if _, dot := h.u.floatDot(id); !dot || h.u.asks[id] == nil {
		t.Fatal("no dot for the request")
	}
	h.u.answerAsk(id, false)
	f.on(claude.Event{Kind: claude.KindText, Text: "Three cards."})
	f.on(claude.Event{Kind: claude.KindResult})
	h.frame()
	if c := h.u.b.Card(id); c.Status != kanban.StatusWaiting {
		t.Fatalf("status %q", c.Status)
	}
	if _, dot := h.u.floatDot(id); !dot {
		t.Fatal("no dot for the reply")
	}
	h.u.floatToggle()
	h.frame()
	h.u.floatClose()
	h.frame()
	if _, dot := h.u.floatDot(id); dot {
		t.Fatal("a dot for a reply seen")
	}
}

// TestDeskFloatLift: the button sits in the corner over the board's views,
// above what a session or the side panel has under its conversation (its
// message box, a permission box), and a fixed height up in the other views.
func TestDeskFloatLift(t *testing.T) {
	h := newHarness(t)
	gtx := layout.Context{Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
	for _, v := range []string{"", viewArchive, "tk:Acme"} {
		h.u.view = v
		if got := h.u.floatLift(gtx); got != 0 {
			t.Errorf("%q: %d", v, got)
		}
	}
	for _, v := range []string{"ws:x", "srv:Acme", "draw:/x"} {
		h.u.view = v
		if got := h.u.floatLift(gtx); got != floatComposer {
			t.Errorf("%q: %d", v, got)
		}
	}
	h.u.view = ""
	c := h.u.b.Add(0, kanban.Card{Title: "Fix the login", Org: "Acme"})
	h.u.openPanel(c.ID)
	h.frame()
	box := h.u.floatLift(gtx)
	if box < 90 {
		t.Fatalf("over the panel's box: %d", box)
	}
	h.u.asks[c.ID] = newAsk(&claude.Request{ID: "r1", Tool: "Bash", Input: []byte(`{"command":"ls"}`)})
	h.frame()
	if got := h.u.floatLift(gtx); got <= box {
		t.Fatalf("not over the permission box: %d", got)
	}
}

// TestDeskFloatResize: dragging the card's top-left corner resizes it, its
// bottom-right corner staying put; the size is kept.
func TestDeskFloatResize(t *testing.T) {
	h := newHarness(t)
	h.u.floatToggle()
	h.frame()
	sz := h.u.float.size
	if sz != image.Pt(floatDefW, floatDefH) {
		t.Fatalf("size %v", sz)
	}
	gap := floatGap
	tl := f32.Pt(float32(h.size.X-gap-sz.X+4), float32(h.size.Y-gap-floatBtn-10-sz.Y+4))
	h.send(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: tl},
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: tl.Sub(f32.Pt(60, 40))},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: tl.Sub(f32.Pt(60, 40))})
	if h.u.float.w != floatDefW+60 || h.u.float.h != floatDefH+40 {
		t.Fatalf("resized to %d×%d", h.u.float.w, h.u.float.h)
	}
	if f := orgs.FloatSettings(); f.W != floatDefW+60 || f.H != floatDefH+40 {
		t.Fatalf("kept %+v", f)
	}
}

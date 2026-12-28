package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/infra"
	"github.com/lfdominguez/desk/internal/kanban"
)

// infraWorkHarness is a board with one card, its infra tab's state set by
// tab ("" none), and a check of the card's status and column.
func infraWorkHarness(t *testing.T) (h *harness, id string, tab func(string), check func(status, note, col string)) {
	h = newHarness(t)
	grace := infraGrace
	infraGrace = 0
	t.Cleanup(func() { infraGrace = grace })
	h.create("A card", "Acme")
	id = h.only().ID
	delete(h.u.turnAt, id) // the turn creating it started
	tab = func(state string) {
		h.u.infraStatus([]infra.TabStatus{{Org: "Acme", State: "working"}, {Org: "Acme", Card: h.u.b.Card(id).Key(), State: state}})
	}
	check = func(status, note, col string) {
		t.Helper()
		c := h.u.b.Card(id)
		if at, _ := h.u.b.Find(id); c.Status != status || c.Note != note || at != h.u.b.Column(col) {
			t.Fatalf("status %q note %q in %q, want %q %q in %q", c.Status, c.Note, h.u.b.Columns[at].Title, status, note, col)
		}
	}
	return
}

const onServers, forApproval = "Its infra Claude is on the servers", "Its infra Claude waits for your approval"

// TestInfraWorkHoldsCard: a card is Working while its own infra Claude is,
// then as it was, column too; the organization's own tab doesn't count.
func TestInfraWorkHoldsCard(t *testing.T) {
	h, id, tab, check := infraWorkHarness(t)
	c := h.u.b.Card(id)
	c.Status, c.Note = kanban.StatusReview, "Look it over"
	h.u.moveTo(id, "Review")
	tab("idle")
	check(kanban.StatusReview, "Look it over", "Review")
	tab("working")
	check(kanban.StatusWorking, onServers, "In progress")
	tab("approval")
	check(kanban.StatusWorking, forApproval, "In progress")
	tab("your turn")
	check(kanban.StatusReview, "Look it over", "Review")

	tab("working")
	h.u.moveTo(id, "To do") // the user's own move stays
	tab("idle")
	check(kanban.StatusReview, "Look it over", "To do")
}

// TestInfraWorkLeaves: a question, a failure and a finished card show as
// they are, whatever the infra Claude does.
func TestInfraWorkLeaves(t *testing.T) {
	h, id, tab, check := infraWorkHarness(t)
	h.u.moveTo(id, "In progress")
	h.u.b.Card(id).Status = kanban.StatusFailed
	tab("working")
	check(kanban.StatusFailed, "", "In progress")
	h.u.b.Card(id).Status = kanban.StatusWaiting
	h.u.asks[id] = newAsk(&claude.Request{ID: "r1", Tool: "Bash"})
	tab("working")
	check(kanban.StatusWaiting, "", "In progress")
	delete(h.u.asks, id)
	h.u.b.Card(id).Status = kanban.StatusDone
	h.u.moveTo(id, "Done")
	tab("working")
	check(kanban.StatusDone, "", "Done")
}

// TestInfraWorkTurnEnd: a turn that ends with the infra Claude at work
// leaves the card Working and tells nobody; what it ended as comes, and is
// told once, when the infra Claude rests, unless a new turn comes first.
func TestInfraWorkTurnEnd(t *testing.T) {
	h, id, tab, check := infraWorkHarness(t)
	var got []string
	desktopNotify = func(title, body string) { got = append(got, title) }
	defer func() { desktopNotify = func(string, string) {} }()
	feed := func(l string) {
		for _, e := range claude.Parse([]byte(l)) {
			h.u.onEvent(id, 0, e)
		}
	}
	turn := func() {
		feed(`{"type":"system","subtype":"init","session_id":"s1"}`)
		tab("working")
		feed(`{"type":"assistant","message":{"content":[{"type":"text","text":"Handed over.\nDESK-STATUS: done"}]}}`)
		feed(`{"type":"result","subtype":"success","is_error":false}`)
	}
	turn()
	check(kanban.StatusWorking, onServers, "In progress")
	if len(got) != 0 {
		t.Fatalf("notified %q while the infra Claude works", got)
	}
	feed(`{"type":"system","subtype":"init","session_id":"s1"}`) // its answer: a turn of the card's own
	tab("idle")
	if c := h.u.b.Card(id); c.Status != kanban.StatusWorking || len(h.u.infraHeld) != 0 {
		t.Fatalf("status %q held %d: the turn goes on", c.Status, len(h.u.infraHeld))
	}
	turn()
	h.u.onEvent(id, 0, claude.Event{Kind: claude.KindExit}) // its idle process ending is no failure
	check(kanban.StatusWorking, onServers, "In progress")
	tab("idle")
	check(kanban.StatusReview, "", "Review")
	if len(got) != 1 || !strings.Contains(got[0], "DESK-") {
		t.Fatalf("notified %q", got)
	}
}

// TestInfraWorkGrace: the card stays Working just after the infra Claude
// rests, for the answer that starts its next turn.
func TestInfraWorkGrace(t *testing.T) {
	h, id, tab, check := infraWorkHarness(t)
	infraGrace = time.Hour
	h.u.b.Card(id).Status = kanban.StatusWaiting
	tab("working")
	tab("idle")
	check(kanban.StatusWorking, onServers, "In progress")
	h.u.infraHeld[id].idle = time.Now().Add(-2 * time.Hour)
	h.u.infraWork()
	if s := h.u.b.Card(id).Status; s != kanban.StatusWaiting {
		t.Fatalf("status %q once rested", s)
	}
}

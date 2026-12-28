package ui

import (
	"time"

	"github.com/lfdominguez/desk/internal/kanban"
)

// A card whose own infra Claude is at work is Working too, whatever its
// session's last turn ended as: that waits in an infraHold until the infra
// Claude rests, unless the card's Claude takes a turn first (what the infra
// Claude sends it starts one).

// infraGrace is how long an infra Claude rests before its card does: its
// answer starts the card's next turn just after, and a hold let go in
// between would tell the user it's their turn. A var tests set.
var infraGrace = 2 * time.Second

// infraHold is what a card goes back to once its infra Claude rests.
type infraHold struct {
	status, note, col string
	shown             string    // the note put on the card: changed by anyone else, the hold is void
	turn              bool      // it held a turn's end, which nobody was told of yet
	idle              time.Time // since when its infra Claude rests; zero while it works
}

// infraNote is what card c's own infra Claude is at, as a status note; ""
// when it rests or there is none.
func (u *ui) infraNote(c *kanban.Card) string {
	for _, s := range u.infraStat {
		if s.Card != c.Key() {
			continue
		}
		switch s.State {
		case "working":
			return "Its infra Claude is on the servers"
		case "approval":
			return "Its infra Claude waits for your approval"
		}
	}
	return ""
}

// infraHolds makes card id Working for its infra Claude, keeping its state
// and column (col, else the one it is in) for later; false when nothing
// changed: the infra Claude rests, the user finished the card, or it shows
// what only the user can settle (a question, a failure),
// or its own turn runs.
func (u *ui) infraHolds(id, col string, turn bool) bool {
	c := u.b.Card(id)
	at, _ := u.b.Find(id)
	if c == nil || at < 0 {
		return false
	}
	if col == "" {
		col = u.b.Columns[at].Title
	}
	note := u.infraNote(c)
	if note == "" || col == "Done" || c.Status == kanban.StatusFailed || u.asks[id] != nil || !u.turnAt[id].IsZero() {
		return false
	}
	if u.infraHeld == nil {
		u.infraHeld = map[string]*infraHold{}
	}
	u.infraHeld[id] = &infraHold{status: c.Status, note: c.Note, col: col, shown: note, turn: turn}
	c.Status, c.Note = kanban.StatusWorking, note
	u.moveTo(id, "In progress")
	return true
}

// infraHolding says whether card c is Working for its infra Claude alone,
// not for a turn, a command or the user's move since.
func (u *ui) infraHolding(c *kanban.Card) bool {
	h := u.infraHeld[c.ID]
	return h != nil && c.Status == kanban.StatusWorking && c.Note == h.shown && u.turnAt[c.ID].IsZero()
}

// infraWork brings the cards in step with their infra Claudes: each frame
// and each time the infra tabs' status changes.
func (u *ui) infraWork() {
	for _, s := range u.infraStat {
		if c := u.cardOfKey(s.Card); c != nil && c.Status != kanban.StatusWorking && u.infraHolds(c.ID, "", false) {
			u.save()
		}
	}
	for id, h := range u.infraHeld {
		c := u.b.Card(id)
		if c == nil || !u.infraHolding(c) {
			delete(u.infraHeld, id) // a turn, a command or the user took over
			continue
		}
		if note := u.infraNote(c); note != "" {
			h.idle = time.Time{}
			if note != h.shown {
				h.shown, c.Note = note, note
				u.save()
			}
			continue
		}
		if h.idle.IsZero() {
			h.idle = time.Now()
			if infraGrace > 0 {
				time.AfterFunc(infraGrace, func() { u.later(u.infraWork) })
			}
		}
		if time.Since(h.idle) < infraGrace {
			continue
		}
		delete(u.infraHeld, id)
		c.Status, c.Note = h.status, h.note
		if at, _ := u.b.Find(id); at == u.b.Column("In progress") { // moved by the user meanwhile: it stays there
			u.moveTo(id, h.col)
		}
		if c := u.b.Card(id); h.turn && c != nil {
			u.notifyChange(c, kanban.StatusWorking)
			u.pilotEnded(id)
		}
		u.save()
	}
}

package ui

import (
	"fmt"
	"image"
	"strings"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"

	"github.com/lfdominguez/desk/internal/kanban"
)

// Time tracking: the time log (kanban's time.jsonl beside the board) holds
// each Claude turn (sessions.go's KindResult) and the user's active time,
// WakaTime's way: a heartbeat whenever the focused main window gets a
// pointer move or press, typing in the composer, a workspace file or a
// card's terminal; heartbeats closer than activeIdle make one span, on the
// card in view ("" none). Nothing leaves this machine. The Time view
// (timeview.go) reads it through timereport.go.

// activeIdle is the longest gap between heartbeats still counted as
// active: WakaTime's 2 minutes.
const activeIdle = 2 * time.Minute

// activeChunk is how long a span grows before it is written and a new one
// starts: a crash loses at most this much.
const activeChunk = 5 * time.Minute

// activeSpan is the user's span being measured: on card (of org) from
// from, its last heartbeat at last; from zero none.
type activeSpan struct {
	card, org  string
	from, last time.Time
}

// timeLog is the time log, read from disk the first time it is asked for
// and kept in memory after.
func (u *ui) timeLog() []kanban.TimeEntry {
	if !u.tlRead {
		u.tlog, u.tlRead = kanban.LoadTime(kanban.TimePath(u.path)), true
	}
	return u.tlog
}

// addTime keeps e in the log, in memory and on disk; nothing for no time.
func (u *ui) addTime(e kanban.TimeEntry) {
	if e.Secs <= 0 {
		return
	}
	u.tlog = append(u.timeLog(), e)
	u.tlGen++
	if err := kanban.AppendTime(kanban.TimePath(u.path), e); err != nil {
		u.showToast("Time log: "+err.Error(), true)
	}
}

// claudeTime logs card c's Claude turn that started at and took secs.
func (u *ui) claudeTime(c *kanban.Card, at time.Time, secs int) {
	u.addTime(kanban.TimeEntry{Kind: kanban.TimeClaude, Card: c.ID, Org: c.Org, At: at, Secs: secs})
}

// heartbeat says the user is active on card ("" none) now: the span goes
// on, or the last one ends (at its last heartbeat after an idle gap, now
// otherwise) and a new one starts.
func (u *ui) heartbeat(now time.Time, card string) {
	a := &u.act
	if !a.from.IsZero() && (card != a.card || now.Sub(a.last) > activeIdle || now.Sub(a.from) >= activeChunk) {
		end := a.last
		if now.Sub(a.last) <= activeIdle {
			end = now
		}
		u.endActive(end)
	}
	if a.from.IsZero() {
		org := ""
		if c := u.b.Card(card); c != nil {
			org = c.Org
		}
		*a = activeSpan{card: card, org: org, from: now}
	}
	a.last = now
}

// endActive logs the span being measured, ending at end; quitting ends it
// at its last heartbeat.
func (u *ui) endActive(end time.Time) {
	if a := u.act; !a.from.IsZero() {
		u.act = activeSpan{}
		u.addTime(kanban.TimeEntry{Kind: kanban.TimeYou, Card: a.card, Org: a.org, At: a.from, Secs: int(end.Sub(a.from).Seconds())})
	}
}

// activeCard is the card the main window shows: its session, workspace,
// terminal, review or drawings, else the side panel's; "" none.
func (u *ui) activeCard() string {
	for _, p := range []string{"sess:", "ws:", "term:", "rv:", "drc:"} {
		if id, ok := strings.CutPrefix(u.view, p); ok {
			return id
		}
	}
	return u.panel
}

// typedSig changes when the user types in the composer or the workspace
// in view (a card's terminal sets u.typed itself).
func (u *ui) typedSig() string {
	n := 0
	if st := u.ws[strings.TrimPrefix(u.view, "ws:")]; st != nil {
		for _, t := range st.tabs {
			n += t.gen
		}
	}
	return fmt.Sprint(u.chatIn.Len(), n)
}

// activity, at the end of the main window's frame, takes the frame's
// input as heartbeats: a pass-through area over the whole window sees the
// pointer, typedSig and u.typed the keys. Unfocused, nothing counts.
// ponytail: detached windows don't beat; give detachedFrame the same call
// if their time matters.
func (u *ui) activity(gtx layout.Context) {
	acted := u.typed
	u.typed = false
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &u.act, Kinds: pointer.Move | pointer.Press | pointer.Drag})
		if !ok {
			break
		}
		if _, ok := ev.(pointer.Event); ok {
			acted = true
		}
	}
	if s := u.typedSig(); s != u.typedWas {
		acted, u.typedWas = acted || u.typedWas != "", s
	}
	if acted && u.focused {
		u.heartbeat(gtx.Now, u.activeCard())
	}
	area := clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &u.act)
	pass.Pop()
	area.Pop()
}

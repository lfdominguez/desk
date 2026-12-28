package infra

import (
	"cmp"
	"fmt"
	"slices"
)

// What waits on the user in the workspace, for desk to say over any view
// (ui's waiting.go): the sheets show only over the tab that asks.

// guiAsk is a question waiting, and whose it is: Org "" when unknown, Card
// "" when no card's tab asked.
type guiAsk struct {
	key       *question
	Org, Card string
	Title     string
	Masked    bool
}

// whose is the org and card question q is for: its pane's tab's, else the org
// of its dir (model goroutine).
func (m *model) whose(q *question) (org, card string) {
	for _, t := range m.tabs {
		t.mu.Lock()
		own := q.term != nil && slices.ContainsFunc(t.panes, func(p *Pane) bool { return p.term == q.term })
		t.mu.Unlock()
		if own {
			return t.org, t.card
		}
	}
	if q.dir != "" {
		for _, n := range m.tree {
			if n.dir == q.dir {
				return n.org, ""
			}
		}
	}
	return "", ""
}

// ask is the oldest question for what is on screen, nil for none: one never
// shows over another org's servers, nor beside another card's chat. One whose
// org isn't known shows anywhere, or nobody could answer it.
func (u *ui) ask() *guiAsk {
	for i, a := range u.st.Asks {
		if a.Org == "" || a.Org == u.org && (u.onlyCard == "" || a.Card == "" || a.Card == u.onlyCard) {
			return &u.st.Asks[i]
		}
	}
	return nil
}

// Wait is an approval a tab's Claude waits on, or a question of desk's
// own (a password, a code).
type Wait struct {
	ID              int    // the approval's number; 0 a question
	Org, Card, Host string // Host: the server, or the tab's name without one
	What, Cmd       string // "Claude wants to run a command", and which (a file change's file)
	tab             *Tab
	ask             *question
}

// waitingIn is every tab's approvals, and first the questions waiting (model
// goroutine).
func waitingIn(m *model) []Wait {
	var out []Wait
	for _, q := range m.asks {
		v := askFor(q.title)
		org, card := m.whose(q)
		out = append(out, Wait{Org: org, Card: card, Host: org, What: v.title, Cmd: cmp.Or(v.sub, v.caption), ask: q})
	}
	for _, t := range m.tabs {
		for _, a := range t.pending {
			ga := guiApprovalOf(t, a)
			what, _, _, _, _ := approvalText(ga)
			out = append(out, Wait{ID: a.id, Org: t.org, Card: t.card, Host: cmp.Or(ga.Host, t.name), What: what, Cmd: cmp.Or(a.file, a.cmd), tab: t})
		}
	}
	return out
}

// approvalUp says whether the approval sheet's approval is of a tab on screen.
func (u *ui) approvalUp() bool {
	a := u.st.Approval
	return a != nil && a.Org == u.org && (u.onlyCard == "" || u.tab() != nil)
}

// Waiting is what waits on the user. here: the window asking has just drawn
// the workspace (Layout), so without what its sheet shows: its question, or
// the approvals of the sheet's tab. UI goroutine.
func (w *Workspace) Waiting(here bool) []Wait {
	u := w.u
	if !here {
		return u.d.state.Load().Waiting
	}
	a := u.ask()
	return slices.DeleteFunc(slices.Clone(u.st.Waiting), func(x Wait) bool {
		if x.ask != nil {
			return a != nil && a.key == x.ask
		}
		return u.approvalUp() && x.tab == u.st.Approval.key
	})
}

// OnWaiting calls f, on a goroutine of its own, each time what waits
// changes, once Waiting says so. Call at start.
func (w *Workspace) OnWaiting(f func()) {
	w.u.d.act(func(*model) { w.u.d.onWaiting = f })
}

// tellWaiting calls onWaiting when the published snapshot's Waiting changed
// (model goroutine).
func (d *driver) tellWaiting() {
	sig := ""
	for _, x := range d.state.Load().Waiting {
		sig += fmt.Sprintf("%d %q %q %q %q|", x.ID, x.Org, x.Card, x.What, x.Cmd)
	}
	if sig != d.waitSig && d.onWaiting != nil {
		d.waitSig = sig
		go d.onWaiting()
	}
}

// OpenWaiting makes the tab waiting on approval id the active one; nothing
// when it's gone. Its sheet takes the keyboard, also when it was up before
// the user went elsewhere. UI goroutine.
func (w *Workspace) OpenWaiting(id int) {
	if !w.u.editing { // an edit under way is kept
		w.u.sheetSig = ""
	}
	w.u.d.act(func(m *model) {
		for _, t := range m.tabs {
			if slices.ContainsFunc(t.pending, func(a *approval) bool { return a.id == id }) {
				m.focus, m.group = t, ""
			}
		}
	})
}

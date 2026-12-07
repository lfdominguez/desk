package ui

import (
	"slices"
	"strings"

	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
	"github.com/lfdominguez/desk/internal/tgbot"
	"github.com/lfdominguez/desk/internal/tgfmt"
)

// Ad-hoc sessions: a Claude in an organization and nothing else. The card
// that holds one (Card.AdHoc) stays off the board (visible, count) and out
// of its columns (moveTo), listed in Agent Sessions from the start; its
// Claude hears no card (firstPrompt, claude.AdHoc), gets no worktree, and
// is named after the user's first message. toBoard makes it a card.

// adhocName is an ad-hoc session's name until its first message.
const adhocName = "New session"

// cardTitle is c's name as the sidebar and its header show it.
func cardTitle(c *kanban.Card) string {
	if c.Title == "" && c.AdHoc {
		return adhocName
	}
	return c.Title
}

// adhocTitle is the first line of the user's first message, short.
func adhocTitle(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return tgfmt.Clip(strings.TrimSpace(line), 60)
}

// startSession starts an ad-hoc session where it's obvious which
// organization (the one in view, or the only one), else asks through the
// palette's "New session in" actions.
func (u *ui) startSession() {
	org, _ := strings.CutPrefix(u.view, "org:")
	if org == u.view {
		org = ""
	}
	if org == "" && len(u.orgList) == 1 {
		org = u.orgList[0]
	}
	if org != "" {
		u.newSession(org, "")
		return
	}
	u.openPalette()
	u.pal.scope = palAction
	u.pal.q.SetText("New session in ")
}

// newSession opens an empty ad-hoc session in org's folder dir ("": the
// org's own), full window, its Claude started by the first message.
func (u *ui) newSession(org, dir string) {
	u.openSession(u.adhoc(org, dir))
}

// adhoc makes an ad-hoc session's card and says which.
func (u *ui) adhoc(org, dir string) string {
	c := u.b.Add(u.b.Column("In progress"), kanban.Card{Org: org, Dir: dir, AdHoc: true})
	u.lastOrg = org
	u.save()
	return c.ID
}

// toBoard makes ad-hoc session id a card on the board, in the column its
// status calls for.
func (u *ui) toBoard(id string) {
	c := u.b.Card(id)
	if c == nil || !c.AdHoc || c.Desk {
		return
	}
	c.AdHoc = false
	if c.Title == "" {
		c.Title = adhocName
	}
	switch c.Status {
	case kanban.StatusIdle: // never started
		u.moveTo(id, "To do")
	case kanban.StatusBlocked:
		u.moveTo(id, "Blocked")
	case kanban.StatusReview:
		u.moveTo(id, "Review")
	default:
		u.moveTo(id, "In progress")
	}
	u.save()
	u.showToast(c.Key()+" is on the board", false)
}

// gnSession is Telegram's /session [Org[/folder]] [question]: an ad-hoc
// session, asked the question when there is one; the organization asked
// by buttons when neither the words nor a lone organization say. A reply
// to its message goes to it.
func (u *ui) gnSession(arg string) {
	first, rest, _ := strings.Cut(arg, " ")
	name, dir, _ := strings.Cut(first, "/")
	org := ""
	if i := slices.IndexFunc(u.orgList, func(o string) bool { return strings.EqualFold(o, name) }); i >= 0 && (dir == "" || slices.Contains(u.subdirs(orgs.Dir(u.root, u.orgList[i], "")), dir)) {
		org, arg = u.orgList[i], strings.TrimSpace(rest)
	} else {
		dir = ""
	}
	if org == "" && len(u.orgList) == 1 {
		org = u.orgList[0]
	}
	if org != "" {
		u.gnSessionIn(org, dir, arg)
		return
	}
	var rows [][]tgbot.Button
	for i, o := range u.orgList {
		if i%3 == 0 {
			rows = append(rows, nil)
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], u.gnButton(o, "", func() string { u.gnSessionIn(o, "", arg); return o }))
	}
	u.gnPost("Which organization is the session in?", rows, "")
}

// gnSessionIn opens the ad-hoc session and says so, sending q first.
func (u *ui) gnSessionIn(org, dir, q string) {
	id := u.adhoc(org, dir)
	where := tgfmt.Escape(org)
	if dir != "" { // a folder as code: Escape would show its "/" escaped
		where += " · `" + strings.ReplaceAll(dir, "`", "'") + "`"
	}
	next := "Reply to this message with what to ask."
	if q != "" {
		u.send(id, q)
		next = "Asked. Reply to this message to go on."
	}
	u.gnPost("**"+u.b.Card(id).Key()+"** · an ad-hoc session in "+where+"\n\n"+next, nil, id)
}

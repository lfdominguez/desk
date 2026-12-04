package ui

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/x/outlay"

	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/infra"
	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/links"
	"github.com/lfdominguez/desk/internal/orgs"
	"github.com/lfdominguez/desk/internal/ui/kit"
	"github.com/lfdominguez/desk/internal/vault"
)

// links' ticket functions; tests and the demo replace them.
var (
	ticketRead    = links.Read
	ticketMoves   = links.Moves
	ticketMove    = links.Move
	ticketEdit    = links.Edit
	ticketComment = links.Comment
	ticketSearch  = links.Search
	prRead        = links.ReadPR
	prDiff        = links.Diff
	prReview      = links.Review
	prMerge       = links.Merge
)

// ticketOp answers the ticket tools (ticket_read, _move, _edit, _comment)
// over org's trackers, off the UI goroutine: a card's Claude's in its
// organization, the desk Claude's in the one it names. The writes reach
// here once the user allowed them.
func (u *ui) ticketOp(org, name string, raw json.RawMessage) (string, bool) {
	var a ticketArgs
	json.Unmarshal(raw, &a)
	cfg, err := orgs.Load(u.root, org)
	if err != nil {
		return err.Error(), false
	}
	if name == "ticket_search" {
		return u.searchTickets(cfg, a.Text, a.JQL)
	}
	if strings.HasPrefix(name, "pr_") {
		l, ok := links.Parse(a.URL, cfg)
		if !ok || !links.IsPR(l) {
			return fmt.Sprintf("%q is no pull or merge request desk reaches in %s: a GitHub pull request's or GitLab merge request's URL", a.URL, org), false
		}
		return u.prOp(cfg, l, name, a)
	}
	l, ok := links.Parse(a.Ticket, cfg)
	if !ok || !links.IsTicket(l) {
		return fmt.Sprintf("%q is no ticket desk reaches in %s: a Jira, Linear, GitHub or GitLab issue's URL, or a Jira or Linear key", a.Ticket, org), false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var text string
	switch name {
	case "ticket_read":
		text, err = ticketRead(ctx, l, cfg)
	case "ticket_move":
		var now string
		var moved []string
		if now, moved, err = u.moveTicket(ctx, org, l, a.Status, cfg); err == nil {
			text = fmt.Sprintf("%s is %s now.", l.Ref, now)
			for _, m := range moved {
				text += " " + m + "."
			}
		}
	case "ticket_edit":
		text, err = l.Ref+" changed.", ticketEdit(ctx, l, links.Fields{Title: a.Title, Body: a.Description, Assignee: a.Assignee,
			Priority: a.Priority, Add: a.AddLabels, Remove: a.RemoveLabels}, cfg)
	case "ticket_comment":
		text, err = "Commented on "+l.Ref+".", ticketComment(ctx, l, a.Text, cfg)
	default:
		return "no tool " + name, false
	}
	return u.toolAnswer(text, err)
}

// ticketArgs are the ticket and pull request tools' arguments.
type ticketArgs struct {
	Org, Ticket, Status, Title, Description, Text, URL, Verdict, Body, Method, Assignee, Priority, JQL, Path string
	AddLabels                                                                                                []string         `json:"add_labels"`
	RemoveLabels                                                                                             []string         `json:"remove_labels"`
	Comments                                                                                                 []links.LineNote // pr_review's, on lines of the change
}

// searchTickets answers ticket_search: a line per ticket found, and what
// an account that failed said.
func (u *ui) searchTickets(cfg orgs.Config, text, jql string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	ts, err := ticketSearch(ctx, cfg, text, jql)
	if len(ts) == 0 {
		return u.toolAnswer("No ticket matches.", err)
	}
	var b strings.Builder
	for _, t := range ts {
		fmt.Fprintf(&b, "%s [%s] %s · %s\n", t.Key, t.Status, t.Title, t.URL)
	}
	if err != nil {
		b.WriteString("Some accounts failed: " + err.Error())
	}
	return strings.TrimSpace(b.String()), true
}

// prOp answers the pull request tools for l, off the UI goroutine.
func (u *ui) prOp(cfg orgs.Config, l kanban.Link, name string, a ticketArgs) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var said string
	var err error
	switch name {
	case "pr_read":
		said, err = prRead(ctx, l, cfg)
	case "pr_diff":
		said, err = prDiff(ctx, l, a.Path, cfg)
	case "pr_comment":
		said, err = "Commented on "+l.Ref+".", ticketComment(ctx, l, a.Text, cfg)
	case "pr_review":
		said = "Reviewed " + l.Ref + ": " + a.Verdict
		if n := len(a.Comments); n > 0 {
			said += fmt.Sprintf(", %d line comments", n)
		}
		said, err = said+".", prReview(ctx, l, a.Verdict, a.Body, a.Comments, cfg)
	case "pr_merge":
		said, err = prMerge(ctx, l, a.Method, cfg)
	default:
		return "no tool " + name, false
	}
	return u.toolAnswer(said, err)
}

// toolAnswer is a tool's answer: text, or err's (a locked vault asks the
// user to unlock it).
func (u *ui) toolAnswer(text string, err error) (string, bool) {
	if le := (*vault.LockedError)(nil); errors.As(err, &le) {
		u.later(func() { u.vaultLocked(le) })
		return err.Error() + " (desk asks the user to unlock it; try again after)", false
	}
	if err != nil {
		return err.Error(), false
	}
	return text, true
}

// moveTicket moves ticket l of org to status, off the UI goroutine, and
// has every card of org linking it follow: to the column the workflow
// gives the status, else to the one its category stands for (byCategory).
// It says the status now and each card that moved ("DESK-4 moved to Done").
func (u *ui) moveTicket(ctx context.Context, org string, l kanban.Link, status string, cfg orgs.Config) (string, []string, error) {
	now, cat, err := ticketMove(ctx, l, status, cfg)
	if err != nil {
		return "", nil, err
	}
	moved, err := onBoard(u, func() ([]string, error) {
		var out []string
		for _, c := range u.boardCards() {
			i := slices.IndexFunc(c.Links, func(x kanban.Link) bool { return x.URL == l.URL || tracked(x) && x.Ref == l.Ref })
			if c.Org != org || i < 0 {
				continue
			}
			from, cl := u.columnOf(c.ID), c.Links[i]
			to := u.followColumn(cfg.Workflow, cl, now, from)
			if to == "" {
				to = byCategory(cat, from)
			}
			if u.followTicket(c.ID, cl.Ref, cl.URL, now, from, to) != "" {
				out = append(out, c.Key()+" moved to "+to)
			}
		}
		return out, nil
	})
	return now, moved, err
}

// byCategory is the column a card in column from goes to when its ticket
// moves to a status of category cat ("" an open GitHub or GitLab issue):
// "" when from already stands for it.
func byCategory(cat, from string) string {
	switch {
	case cat == links.Category(from), cat == "" && from != "Done":
		return ""
	case cat == "new":
		return "To do"
	case cat == "done":
		return "Done"
	}
	return "In progress"
}

// tkPicker is the Tickets view's open status picker, one ticket's.
type tkPicker struct {
	url   string
	moves []string // the statuses it can go to; nil while asking
	err   string
	to    string // the status it is moving to, "" none
}

// tkPick opens (or closes, when open) ticket t's status picker and asks
// its tracker where it can go.
func (u *ui) tkPick(org string, t links.Ticket) {
	u.tkGen++
	if u.tkPicked != nil && u.tkPicked.url == t.URL {
		u.tkPicked = nil
		return
	}
	p := &tkPicker{url: t.URL}
	u.tkPicked = p
	go func() {
		cfg, err := orgs.Load(u.root, org)
		var to []string
		if l, ok := links.Parse(t.URL, cfg); err == nil && ok {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			_, to, err = ticketMoves(ctx, l, cfg)
			cancel()
		}
		u.later(func() {
			p.moves, p.err = to, u.fetchErr(err)
			if err == nil && len(to) == 0 {
				p.err = "It can't move anywhere from " + t.Status + "."
			}
			u.tkGen++
		})
	}()
}

// tkMove moves ticket t to status s from its picker; the ticket's status in
// the view changes once the tracker took it.
func (u *ui) tkMove(org string, t links.Ticket, p *tkPicker, s string) {
	p.to, p.err = s, ""
	u.tkGen++
	go func() {
		cfg, err := orgs.Load(u.root, org)
		now, moved := "", []string(nil)
		if l, ok := links.Parse(t.URL, cfg); err == nil && ok {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			now, moved, err = u.moveTicket(ctx, org, l, s, cfg)
			cancel()
		}
		u.later(func() {
			u.tkGen++
			if err != nil {
				p.to, p.err = "", u.fetchErr(err)
				return
			}
			for i := range u.tickets[org] {
				if u.tickets[org][i].URL == t.URL {
					u.tickets[org][i].Status = now
				}
			}
			if u.tkPicked == p {
				u.tkPicked = nil
			}
			if len(moved) == 0 { // a card that followed said so itself
				u.showToast(t.Key+" is "+now, false)
			}
		})
	}()
}

// tkPickerRow is ticket t's open picker under its row: a chip per status
// it can go to, or what's going on.
func (u *ui) tkPickerRow(gtx layout.Context, org string, t links.Ticket, p *tkPicker) layout.Dimensions {
	k := u.k
	return layout.Inset{Left: 34, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		switch {
		case p.err != "":
			return k.Label(gtx, p.err, 12, kit.CRed, kit.Sans, 3)
		case p.to != "":
			return k.Label(gtx, "Moving to "+p.to+"…", 12, kit.CText3, kit.Sans, 1)
		case p.moves == nil:
			return k.Label(gtx, "Asking where it can go…", 12, kit.CText3, kit.Sans, 1)
		}
		return outlay.FlowWrap{}.Layout(gtx, len(p.moves), func(gtx layout.Context, i int) layout.Dimensions {
			s := p.moves[i]
			return layout.Inset{Right: 6, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				d, ok := k.Button(gtx, "tkTo"+t.URL+"\x00"+s, kit.CPanelCard, kit.CHover, kit.RCtl, layout.Inset{Top: 5, Bottom: 5, Left: 10, Right: 10}, k.Lbl(s, 12, kit.CText, kit.Medium(kit.Sans)))
				if ok {
					u.tkMove(org, t, p, s)
				}
				return d
			})
		})
	})
}

// ticketAsk is a ticket write's permission line, said as what it does
// ("Move ABC-123 to Done"), so the user knows what they allow; "" for
// other tools.
func ticketAsk(r *claude.Request) string {
	tool, _ := strings.CutPrefix(r.Tool, "mcp__desk__")
	if !slices.Contains(infra.TicketWrites, tool) {
		return ""
	}
	var a ticketArgs
	json.Unmarshal(r.Input, &a)
	t := a.Ticket + a.URL
	if a.Org != "" {
		t += " (" + a.Org + ")"
	}
	switch tool {
	case "ticket_move":
		return "Move " + t + " to " + a.Status
	case "pr_merge":
		return "Merge " + t + " (" + cmp.Or(a.Method, "merge") + ")"
	case "pr_review":
		s := cmp.Or(map[string]string{"approve": "Approve ", "changes": "Ask for changes on ", "comment": "Review "}[a.Verdict], "Review ") + t
		if a.Body != "" {
			s += ": " + strconv.Quote(clipKeep(a.Body, 300))
		}
		for _, n := range a.Comments { // each line's comment, so the user knows what goes where
			s += fmt.Sprintf("\n%s:%d: %s", n.Path, n.Line, strconv.Quote(clipKeep(n.Body, 200)))
		}
		return s
	case "ticket_edit":
		var what []string
		if a.Title != "" {
			what = append(what, "title "+strconv.Quote(a.Title))
		}
		if a.Description != "" {
			what = append(what, "description "+strconv.Quote(clipKeep(a.Description, 300)))
		}
		if a.Assignee != "" {
			what = append(what, "assignee "+a.Assignee)
		}
		if a.Priority != "" {
			what = append(what, "priority "+a.Priority)
		}
		if len(a.AddLabels) > 0 {
			what = append(what, "add labels "+strings.Join(a.AddLabels, ", "))
		}
		if len(a.RemoveLabels) > 0 {
			what = append(what, "remove labels "+strings.Join(a.RemoveLabels, ", "))
		}
		return "Edit " + t + ": " + strings.Join(what, ", ")
	}
	return "Comment on " + t + ": " + strconv.Quote(clipKeep(a.Text, 300))
}

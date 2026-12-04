package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/links"
	"github.com/lfdominguez/desk/internal/orgs"
	"github.com/lfdominguez/desk/internal/vault"
)

const abc1 = "https://acme.atlassian.net/browse/ABC-1"

// fakeTickets replaces links' ticket functions: a move to status takes the
// category cats gives it, "Locked" and "Nope" fail; it returns what each
// call did.
func fakeTickets(t *testing.T, cats map[string]string) *[]string {
	var did []string
	fail := func(s string) error {
		switch s {
		case "Locked":
			return &vault.LockedError{Vault: orgs.Vault{Name: "pw", Kind: "bitwarden"}}
		case "Nope":
			return errors.New("ABC-1 can't go there")
		}
		return nil
	}
	replace(t, &ticketRead, func(_ context.Context, l kanban.Link, _ orgs.Config) (string, error) {
		did = append(did, "read "+l.Ref)
		return l.Ref + ": Fix login", nil
	})
	replace(t, &ticketMove, func(_ context.Context, l kanban.Link, s string, _ orgs.Config) (string, string, error) {
		did = append(did, "move "+l.Ref+" "+s)
		return s, cats[s], fail(s)
	})
	replace(t, &ticketEdit, func(_ context.Context, l kanban.Link, f links.Fields, _ orgs.Config) error {
		did = append(did, "edit "+l.Ref+" "+strings.Join([]string{f.Title, f.Body, f.Assignee, f.Priority, strings.Join(f.Add, "+"), strings.Join(f.Remove, "+")}, "|"))
		return fail(f.Title)
	})
	replace(t, &ticketSearch, func(_ context.Context, _ orgs.Config, text, jql string) ([]links.Ticket, error) {
		did = append(did, "search "+text+"|"+jql)
		ts := []links.Ticket{{Key: "ABC-1", Title: "Fix login", Status: "To Do", URL: abc1}}
		switch text {
		case "none":
			return nil, nil
		case "some":
			return ts, errors.New("linear: Entity not found")
		case "Locked":
			return nil, fail(text)
		}
		return ts, nil
	})
	replace(t, &ticketComment, func(_ context.Context, l kanban.Link, text string, _ orgs.Config) error {
		did = append(did, "comment "+l.Ref+" "+text)
		return nil
	})
	return &did
}

// TestTicketTools: a card's Claude reads, moves, edits and comments on any
// ticket of its organization; a card linking a moved ticket follows to the
// column its status's category stands for. The desk Claude names the
// organization. Failures say why.
func TestTicketTools(t *testing.T) {
	h := newHarness(t)
	did := fakeTickets(t, map[string]string{"Done": "done", "In Review": "indeterminate", "To Do": "new"})
	c := h.u.b.Add(h.u.b.Column("In progress"), kanban.Card{Title: "Fix it", Org: "Acme", Links: []kanban.Link{{URL: abc1, Kind: links.KindJira, Ref: "ABC-1"}}})
	call := func(id, name string, args map[string]string) (text string, ok bool) {
		raw, _ := json.Marshal(args)
		h.off(func() { text, ok = h.u.cardTool(id, name, raw) })
		return text, ok
	}
	for _, tc := range []struct {
		id, name string
		args     map[string]string
		want     string
		wantOK   bool
		column   string
	}{
		{c.ID, "ticket_read", map[string]string{"ticket": abc1}, "ABC-1: Fix login", true, "In progress"},
		{c.ID, "ticket_move", map[string]string{"ticket": abc1, "status": "Done"}, "ABC-1 is Done now. " + c.Key() + " moved to Done.", true, "Done"},
		{c.ID, "ticket_move", map[string]string{"ticket": abc1, "status": "In Review"}, "moved to In progress.", true, "In progress"},
		{c.ID, "ticket_move", map[string]string{"ticket": abc1, "status": "In Review"}, "ABC-1 is In Review now.", true, "In progress"},
		{c.ID, "ticket_move", map[string]string{"ticket": abc1, "status": "To Do"}, "moved to To do.", true, "To do"},
		{c.ID, "ticket_move", map[string]string{"ticket": abc1, "status": "Nope"}, "can't go there", false, "To do"},
		{c.ID, "ticket_move", map[string]string{"ticket": abc1, "status": "Locked"}, "unlock", false, "To do"},
		{c.ID, "ticket_edit", map[string]string{"ticket": abc1, "title": "Fix the login", "assignee": "me", "priority": "High"}, "ABC-1 changed.", true, "To do"},
		{c.ID, "ticket_search", map[string]string{"text": "login"}, "ABC-1 [To Do] Fix login · " + abc1, true, "To do"},
		{c.ID, "ticket_search", map[string]string{"text": "none"}, "No ticket matches.", true, "To do"},
		{c.ID, "ticket_search", map[string]string{"text": "some"}, "Fix login · " + abc1 + "\nSome accounts failed: linear: Entity not found", true, "To do"},
		{"desk:", "ticket_search", map[string]string{"org": "Acme", "jql": "project = ABC"}, "ABC-1 [To Do]", true, "To do"},
		{c.ID, "ticket_comment", map[string]string{"ticket": abc1, "text": "On it"}, "Commented on ABC-1.", true, "To do"},
		{c.ID, "ticket_read", map[string]string{"ticket": "nope"}, "is no ticket desk reaches in Acme", false, "To do"},
		{c.ID, "ticket_read", map[string]string{"ticket": "https://github.com/acme/api/pull/3"}, "is no ticket", false, "To do"},
		{"ws:" + c.ID, "ticket_read", map[string]string{"ticket": abc1}, "no tool ticket_read", false, "To do"},
		{"gone", "ticket_read", map[string]string{"ticket": abc1}, "gone from the board", false, "To do"},
		{"desk:", "ticket_comment", map[string]string{"org": "acme", "ticket": abc1, "text": "Done here"}, "Commented on ABC-1.", true, "To do"},
		{"desk:", "ticket_read", map[string]string{"org": "Nowhere", "ticket": abc1}, `no organization "Nowhere"`, false, "To do"},
	} {
		if text, ok := call(tc.id, tc.name, tc.args); ok != tc.wantOK || !strings.Contains(text, tc.want) {
			t.Fatalf("%s %v: %q %v", tc.name, tc.args, text, ok)
		}
		if col := h.u.columnOf(c.ID); col != tc.column {
			t.Fatalf("%s %v: the card in %q, not %q", tc.name, tc.args, col, tc.column)
		}
	}
	if len(h.u.locked) != 1 || h.u.b.Card(c.ID).Pushed != "To do" || h.u.b.Card(c.ID).Links[0].Seen != "To Do" {
		t.Fatalf("locked %d, card %+v", len(h.u.locked), h.u.b.Card(c.ID))
	}
	want := "read ABC-1,move ABC-1 Done,move ABC-1 In Review,move ABC-1 In Review,move ABC-1 To Do,move ABC-1 Nope,move ABC-1 Locked," +
		"edit ABC-1 Fix the login||me|High||,search login|,search none|,search some|,search |project = ABC,comment ABC-1 On it,comment ABC-1 Done here"
	if got := strings.Join(*did, ","); got != want {
		t.Fatalf("did %s", got)
	}
	if text, ok := h.u.ticketOp("Acme", "ticket_edit", json.RawMessage(`{"ticket":"`+abc1+`","add_labels":["web","ux"],"remove_labels":["old"]}`)); !ok || (*did)[len(*did)-1] != "edit ABC-1 ||||web+ux|old" {
		t.Fatalf("labels: %q %v", text, *did)
	}
	if text, ok := h.u.ticketOp("Acme", "ticket_search", json.RawMessage(`{"text":"Locked"}`)); ok || !strings.Contains(text, "unlock") {
		t.Fatalf("search locked: %q", text)
	}
	if text, ok := h.u.ticketOp("Acme", "ticket_nope", json.RawMessage(`{"ticket":"`+abc1+`"}`)); ok || text != "no tool ticket_nope" {
		t.Fatalf("unknown: %q", text)
	}
	h.orgToml("Acme", "not toml [")
	if _, ok := call(c.ID, "ticket_read", map[string]string{"ticket": abc1}); ok {
		t.Fatal("a desk.toml that doesn't read")
	}
}

// TestByCategory: without a workflow, a card goes where its ticket's new
// status's category stands, and stays when its column already does.
func TestByCategory(t *testing.T) {
	for _, tc := range []struct{ cat, from, want string }{
		{"done", "Review", "Done"},
		{"done", "Done", ""},
		{"new", "Backlog", ""},
		{"new", "In progress", "To do"},
		{"indeterminate", "Review", ""},
		{"indeterminate", "To do", "In progress"},
		{"", "Done", "In progress"}, // a GitHub or GitLab issue reopened
		{"", "To do", ""},
	} {
		if got := byCategory(tc.cat, tc.from); got != tc.want {
			t.Errorf("%q from %s: %q, want %q", tc.cat, tc.from, got, tc.want)
		}
	}
}

// TestTicketAsk: a ticket write's permission says what it does, in a
// card's session too; other tools keep their line.
func TestTicketAsk(t *testing.T) {
	for in, want := range map[string]string{
		`mcp__desk__ticket_move {"ticket":"ABC-1","status":"Done"}`:                                                                           "Move ABC-1 to Done",
		`mcp__desk__ticket_edit {"org":"Acme","ticket":"ABC-1","title":"T","description":"D"}`:                                                `Edit ABC-1 (Acme): title "T", description "D"`,
		`mcp__desk__ticket_comment {"ticket":"#4","text":"` + strings.Repeat("x", 400) + `"}`:                                                 `Comment on #4: "` + strings.Repeat("x", 299) + `…"`,
		`mcp__desk__ticket_read {"ticket":"ABC-1"}`:                                                                                           "",
		`mcp__desk__ticket_edit {"ticket":"ABC-1","assignee":"Ana Ruiz","priority":"High","add_labels":["web"],"remove_labels":["old","ux"]}`: "Edit ABC-1: assignee Ana Ruiz, priority High, add labels web, remove labels old, ux",
		`Bash {"command":"ls"}`: "",
	} {
		tool, input, _ := strings.Cut(in, " ")
		if got := ticketAsk(&claude.Request{Tool: tool, Input: json.RawMessage(input)}); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
	h := newHarness(t)
	c := h.u.b.Add(h.u.b.Column("In progress"), kanban.Card{Title: "Fix it", Org: "Acme"})
	h.u.onEvent(c.ID, 0, claude.Event{Kind: claude.KindAsk, Ask: &claude.Request{ID: "r1", Tool: "mcp__desk__ticket_move", Line: "mcp__desk__ticket_move",
		Input: json.RawMessage(`{"ticket":"ABC-1","status":"Done"}`)}})
	if a := h.u.asks[c.ID]; a == nil || a.r.Line != "Move ABC-1 to Done" || h.u.b.Card(c.ID).Note != "Wants to run Move ABC-1 to Done: allow or deny" {
		t.Fatalf("ask %+v, note %q", a, h.u.b.Card(c.ID).Note)
	}
}

// TestTicketsViewMove: a ticket's status opens a picker of where it can
// go; a pick moves it and the row shows the new status; a second click
// closes the picker; failures show in it.
func TestTicketsViewMove(t *testing.T) {
	h := newHarness(t)
	fakeTickets(t, map[string]string{"Done": "done"})
	url := "https://globex.atlassian.net/browse/ABC-7"
	moves, movesErr := []string{"Test", "Done"}, error(nil)
	replace(t, &ticketMoves, func(context.Context, kanban.Link, orgs.Config) (string, []string, error) {
		return "In Progress", moves, movesErr
	})
	h.u.tickets["Globex"] = []links.Ticket{{Project: "ABC", Key: "ABC-7", Title: "Fix login", Status: "In Progress", URL: url}}
	h.frame()
	h.clickButton("sidetk:Globex")
	h.clickButton("tkSt" + url)
	h.pumpUntil("moves", func() bool { return h.u.tkPicked != nil && h.u.tkPicked.moves != nil })
	h.frame()
	h.clickButton("tkTo" + url + "\x00Done")
	h.pumpUntil("moved", func() bool { return h.u.tickets["Globex"][0].Status == "Done" })
	if h.u.tkPicked != nil || h.u.toast != "ABC-7 is Done" {
		t.Fatalf("picker %+v, toast %q", h.u.tkPicked, h.u.toast)
	}
	h.clickButton("tkSt" + url)
	h.clickButton("tkSt" + url)
	if h.u.tkPicked != nil {
		t.Fatal("a second click leaves it open")
	}
	for _, tc := range []struct {
		moves []string
		err   error
		want  string
	}{
		{nil, errors.New("no access"), "⚠ no access"},
		{[]string{}, nil, "It can't move anywhere from Done."},
	} {
		moves, movesErr = tc.moves, tc.err
		h.clickButton("tkSt" + url)
		h.pumpUntil("asked", func() bool { return h.u.tkPicked != nil && h.u.tkPicked.err != "" })
		if h.u.tkPicked.err != tc.want {
			t.Fatalf("%q", h.u.tkPicked.err)
		}
		h.frame()
		h.clickButton("tkSt" + url)
	}
	moves, movesErr = []string{"Nope"}, nil
	h.clickButton("tkSt" + url)
	h.pumpUntil("moves", func() bool { return h.u.tkPicked != nil && h.u.tkPicked.moves != nil })
	h.frame()
	h.clickButton("tkTo" + url + "\x00Nope")
	h.pumpUntil("refused", func() bool { return h.u.tkPicked.err != "" })
	if h.u.tkPicked.err != "⚠ ABC-1 can't go there" || h.u.tkPicked.to != "" || h.u.tickets["Globex"][0].Status != "Done" {
		t.Fatalf("refused: %+v", h.u.tkPicked)
	}
	h.frame()
	h.u.tkPicked.err, h.u.tkPicked.to = "", "Test"
	h.frame() // draws "Moving to…"
}

// TestPRTools: a card's Claude reads, comments on, reviews and merges any
// pull or merge request of its organization; the desk Claude names the
// organization; a URL that isn't one is refused.
func TestPRTools(t *testing.T) {
	h := newHarness(t)
	did := fakeTickets(t, nil)
	replace(t, &prRead, func(_ context.Context, l kanban.Link, _ orgs.Config) (string, error) {
		return l.Ref + " (waiting)", nil
	})
	replace(t, &prDiff, func(_ context.Context, l kanban.Link, path string, _ orgs.Config) (string, error) {
		return "diff " + l.Ref + " " + path, nil
	})
	replace(t, &prReview, func(_ context.Context, l kanban.Link, v, body string, notes []links.LineNote, _ orgs.Config) error {
		*did = append(*did, "review "+l.Ref+" "+v+"|"+body)
		for _, n := range notes {
			*did = append(*did, fmt.Sprintf("note %s:%d %s", n.Path, n.Line, n.Body))
		}
		if v == "nope" {
			return errors.New("a review is approve, changes or comment")
		}
		return nil
	})
	replace(t, &prMerge, func(_ context.Context, l kanban.Link, m string, _ orgs.Config) (string, error) {
		*did = append(*did, "merge "+l.Ref+" "+m)
		return l.Ref + " merged (abc1234)", nil
	})
	c := h.u.b.Add(h.u.b.Column("In progress"), kanban.Card{Title: "Fix it", Org: "Acme"})
	pr := "https://github.com/acme-corp/api/pull/9"
	call := func(id, name string, args map[string]string) (text string, ok bool) {
		raw, _ := json.Marshal(args)
		h.off(func() { text, ok = h.u.cardTool(id, name, raw) })
		return text, ok
	}
	for _, tc := range []struct {
		id, name string
		args     map[string]string
		want     string
		wantOK   bool
	}{
		{c.ID, "pr_read", map[string]string{"url": pr}, "PR #9 (waiting)", true},
		{c.ID, "pr_comment", map[string]string{"url": pr, "text": "On it"}, "Commented on PR #9.", true},
		{c.ID, "pr_review", map[string]string{"url": pr, "verdict": "approve"}, "Reviewed PR #9: approve.", true},
		{c.ID, "pr_review", map[string]string{"url": pr, "verdict": "nope"}, "approve, changes or comment", false},
		{c.ID, "pr_merge", map[string]string{"url": pr, "method": "squash"}, "PR #9 merged (abc1234)", true},
		{c.ID, "pr_read", map[string]string{"url": abc1}, "is no pull or merge request desk reaches in Acme", false},
		{"desk:", "pr_merge", map[string]string{"org": "Acme", "url": pr}, "PR #9 merged", true},
	} {
		if text, ok := call(tc.id, tc.name, tc.args); ok != tc.wantOK || !strings.Contains(text, tc.want) {
			t.Fatalf("%s %v: %q %v", tc.name, tc.args, text, ok)
		}
	}
	if got := strings.Join(*did, ","); got != "comment PR #9 On it,review PR #9 approve|,review PR #9 nope|,merge PR #9 squash,merge PR #9 " {
		t.Fatalf("did %s", got)
	}
	if text, ok := call(c.ID, "pr_diff", map[string]string{"url": pr, "path": "a.go"}); !ok || text != "diff PR #9 a.go" {
		t.Fatalf("diff: %q", text)
	}
	*did = nil
	raw := `{"url":"` + pr + `","verdict":"changes","body":"See inline","comments":[{"path":"a.go","line":12,"body":"Off by one"}]}`
	var text string
	var ok bool
	h.off(func() { text, ok = h.u.cardTool(c.ID, "pr_review", json.RawMessage(raw)) })
	if !ok || text != "Reviewed PR #9: changes, 1 line comments." || strings.Join(*did, ",") != "review PR #9 changes|See inline,note a.go:12 Off by one" {
		t.Fatalf("line review: %q %v %v", text, ok, *did)
	}
	cfg, _ := orgs.Load(h.u.root, "Acme")
	if text, ok := h.u.prOp(cfg, kanban.Link{Ref: "PR #9"}, "pr_nope", ticketArgs{}); ok || text != "no tool pr_nope" {
		t.Fatalf("unknown: %q", text)
	}
	for in, want := range map[string]string{
		`mcp__desk__pr_merge {"url":"` + pr + `"}`:                                                                          "Merge " + pr + " (merge)",
		`mcp__desk__pr_merge {"org":"Acme","url":"` + pr + `","method":"squash"}`:                                           "Merge " + pr + " (Acme) (squash)",
		`mcp__desk__pr_review {"url":"` + pr + `","verdict":"approve"}`:                                                     "Approve " + pr,
		`mcp__desk__pr_review {"url":"` + pr + `","verdict":"changes","body":"Add tests"}`:                                  "Ask for changes on " + pr + `: "Add tests"`,
		`mcp__desk__pr_review {"url":"` + pr + `","verdict":"comment","comments":[{"path":"a.go","line":3,"body":"Why?"}]}`: "Review " + pr + "\n" + `a.go:3: "Why?"`,
		`mcp__desk__pr_comment {"url":"` + pr + `","text":"LGTM"}`:                                                          "Comment on " + pr + `: "LGTM"`,
		`mcp__desk__pr_read {"url":"` + pr + `"}`:                                                                           "",
	} {
		tool, input, _ := strings.Cut(in, " ")
		if got := ticketAsk(&claude.Request{Tool: tool, Input: json.RawMessage(input)}); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
}

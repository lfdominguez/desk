package links

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
)

// TestTicketJira: a Jira issue's moves, a move to any of them (someone
// else's too), an edit and a comment, Markdown sent as Jira's document.
func TestTicketJira(t *testing.T) {
	status, assignee, posted := inProgress, "qa-7", []string{}
	_, cfg, l := fakeJira(t, &status, &assignee, &posted)
	cfg.Jira[0].Sync = new(bool) // a hand move leaves sync alone
	ctx := context.Background()
	now, to, err := Moves(ctx, l, cfg)
	if now != "In Progress" || strings.Join(to, ",") != "To Do,Test,Done" || err != nil {
		t.Fatalf("moves: %q %v %v", now, to, err)
	}
	if now, cat, err := Move(ctx, l, "done", cfg); now != "Done" || cat != "done" || err != nil || posted[0] != "41" {
		t.Fatalf("move: %q %q %v %v", now, cat, err, posted)
	}
	if now, cat, err := Move(ctx, l, "In progress", cfg); now != "In Progress" || cat != "indeterminate" || err != nil || len(posted) != 1 {
		t.Fatalf("there already: %q %q %v", now, cat, err)
	}
	if _, _, err := Move(ctx, l, "Deployed", cfg); err == nil || !strings.Contains(err.Error(), "it can go to: To Do") {
		t.Fatalf("no such status: %v", err)
	}
	if err := Edit(ctx, l, Fields{Title: "New title", Body: "It **fails**"}, cfg); err != nil || !strings.Contains(posted[1], `"summary":"New title"`) || !strings.Contains(posted[1], `"type":"strong"`) {
		t.Fatalf("edit: %v %v", err, posted)
	}
	if err := Edit(ctx, l, Fields{Title: "", Body: " "}, cfg); err == nil {
		t.Fatal("nothing to change")
	}
	if err := Comment(ctx, l, "Looked into it", cfg); err != nil || !strings.HasPrefix(posted[2], "POST ") || !strings.Contains(posted[2], "Looked into it") {
		t.Fatalf("comment: %v %v", err, posted)
	}
	if err := Comment(ctx, l, "", cfg); err == nil {
		t.Fatal("an empty comment")
	}
	want := "ABC-1 (Bug, In Progress, labels web): Login fails\nIt fails\nIt can move to: To Do, Test, Done\nAssigned to: QA Seven\nComments:\n- QA Seven, 2026-11-27: Seen on Safari"
	if got, err := Read(ctx, l, cfg); err != nil || got != want {
		t.Fatalf("read: %q %v", got, err)
	}
	none := kanban.Link{URL: "https://other.example.com/browse/XYZ-1", Kind: KindJira, Ref: "XYZ-1"}
	for _, f := range ticketOps {
		if err := f(ctx, none, orgs.Config{}); err == nil {
			t.Error("no Jira account: no error")
		}
	}
	jiraFails = "GET /rest/api/3/issue/ABC-1/transitions"
	defer func() { jiraFails = "" }()
	if _, _, err := Move(ctx, l, "Done", cfg); err == nil {
		t.Fatal("transitions failing")
	}
}

// ticketOps runs each ticket function on l, for what every one of them refuses.
var ticketOps = []func(context.Context, kanban.Link, orgs.Config) error{
	func(ctx context.Context, l kanban.Link, cfg orgs.Config) error {
		_, _, err := Moves(ctx, l, cfg)
		return err
	},
	func(ctx context.Context, l kanban.Link, cfg orgs.Config) error {
		_, _, err := Move(ctx, l, "Done", cfg)
		return err
	},
	func(ctx context.Context, l kanban.Link, cfg orgs.Config) error {
		return Edit(ctx, l, Fields{Title: "t"}, cfg)
	},
	func(ctx context.Context, l kanban.Link, cfg orgs.Config) error { return Comment(ctx, l, "c", cfg) },
}

// TestTicketLinear: a Linear issue's states, a move, an edit and a comment.
func TestTicketLinear(t *testing.T) {
	f, cfg, l := useLinear(t, "Todo", "someone")
	ctx := context.Background()
	now, to, err := Moves(ctx, l, cfg)
	if now != "Todo" || len(to) != len(linStates)-1 || to[0] != "Backlog" || err != nil {
		t.Fatalf("moves: %q %v %v", now, to, err)
	}
	if now, cat, err := Move(ctx, l, "in review", cfg); now != "In Review" || cat != "indeterminate" || err != nil || f.state != "In Review" {
		t.Fatalf("move: %q %q %v", now, cat, err)
	}
	if now, cat, _ := Move(ctx, l, "In Review", cfg); now != "In Review" || cat != "indeterminate" || len(f.moves) != 1 {
		t.Fatalf("there already: %q %q %v", now, cat, f.moves)
	}
	if _, _, err := Move(ctx, l, "Shipped", cfg); err == nil || !strings.Contains(err.Error(), "it has: Backlog") {
		t.Fatalf("no such state: %v", err)
	}
	if err := Edit(ctx, l, Fields{Title: "Fix the login", Body: "Steps"}, cfg); err != nil || f.made["title"] != "Fix the login" || f.made["description"] != "Steps" {
		t.Fatalf("edit: %v %v", err, f.made)
	}
	if err := Comment(ctx, l, "On it", cfg); err != nil || f.comment != "On it" {
		t.Fatalf("comment: %v %q", err, f.comment)
	}
	got, err := Read(ctx, l, cfg)
	if err != nil || !strings.Contains(got, "Fix login") || !strings.Contains(got, "It can move to: Backlog, Todo") {
		t.Fatalf("read: %q %v", got, err)
	}
	f.noMove = true
	if err := Edit(ctx, l, Fields{Title: "x", Body: ""}, cfg); err == nil {
		t.Fatal("linear refusing the edit")
	}
	f.notMade = true
	if err := Comment(ctx, l, "x", cfg); err == nil {
		t.Fatal("linear refusing the comment")
	}
	f.fail = "issue(id"
	for _, op := range ticketOps {
		if err := op(ctx, l, cfg); err == nil {
			t.Error("issue unreadable: no error")
		}
	}
	for _, op := range ticketOps {
		if err := op(ctx, l, orgs.Config{}); err == nil {
			t.Error("no Linear account: no error")
		}
	}
}

// TestTicketIssues: GitHub and GitLab issues are open or closed; each
// moves, takes an edit and a comment through its own API.
func TestTicketIssues(t *testing.T) {
	state := map[string]string{"gh": "open", "gl": "opened"}
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		which := "gh"
		if strings.HasPrefix(r.URL.Path, "/api/v4/projects/grp%2Fapp/issues/5") || strings.HasPrefix(r.URL.EscapedPath(), "/api/v4/projects/grp%2Fapp/issues/5") {
			which = "gl"
		} else if !strings.HasPrefix(r.URL.Path, "/repos/globex-org/api/issues/7") {
			w.WriteHeader(404)
			return
		}
		if r.Method != "GET" {
			sent = append(sent, which+" "+r.Method+" "+strings.TrimPrefix(r.URL.EscapedPath(), "/api/v4/projects/grp%2Fapp")+" "+string(b))
			var v map[string]string
			json.Unmarshal(b, &v)
			switch {
			case v["state"] != "":
				state[which] = v["state"]
			case v["state_event"] == "close":
				state[which] = "closed"
			case v["state_event"] == "reopen":
				state[which] = "opened"
			}
		}
		switch {
		case r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/comments"):
			var cs []string
			for i := range 12 {
				cs = append(cs, fmt.Sprintf(`{"user":{"login":"dev%d"},"body":"Note %d","created_at":"2026-11-%02dT10:00:00Z"}`, i, i, i+1))
			}
			w.Write([]byte("[" + strings.Join(cs, ",") + "]"))
			return
		case r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/notes"):
			w.Write([]byte(`[{"author":{"username":"bot"},"body":"changed the label","system":true,"created_at":"2026-11-02T10:00:00Z"},
				{"author":{"username":"dev"},"body":"Same here","created_at":"2026-11-01T10:00:00Z"}]`))
			return
		}
		w.Write([]byte(`{"state":"` + state[which] + `","title":"Login fails","body":"gh body","description":"gl body","assignees":[{"login":"me","username":"me"}],"labels":` +
			map[string]string{"gh": `[{"name":"bug"}]`, "gl": `["bug"]`}[which] + `}`))
	}))
	defer srv.Close()
	githubAPI = srv.URL
	defer func() { githubAPI = "https://api.github.com" }()
	cfg := orgs.Config{GitHub: []orgs.GitHub{{Owners: []string{"globex-org"}, Secret: orgs.Secret{Token: "tok"}}},
		GitLab: []orgs.GitLab{{URL: srv.URL, Secret: orgs.Secret{Token: "tok"}}}}
	gh := kanban.Link{URL: "https://github.com/globex-org/api/issues/7", Kind: KindGitHubIssue, Ref: "#7"}
	gl, ok := Parse(srv.URL+"/grp/app/-/issues/5", cfg)
	if !ok || gl.Kind != KindGitLabIssue || gl.Ref != "#5" {
		t.Fatalf("parse: %+v", gl)
	}
	ctx := context.Background()
	for _, l := range []kanban.Link{gh, gl} {
		if now, to, err := Moves(ctx, l, cfg); now != "open" || len(to) != 1 || to[0] != "closed" || err != nil {
			t.Fatalf("%s moves: %q %v %v", l.Ref, now, to, err)
		}
		if now, cat, err := Move(ctx, l, "Closed", cfg); now != "closed" || cat != "done" || err != nil {
			t.Fatalf("%s close: %q %q %v", l.Ref, now, cat, err)
		}
		if now, to, _ := Moves(ctx, l, cfg); now != "closed" || to[0] != "open" {
			t.Fatalf("%s closed: %q %v", l.Ref, now, to)
		}
		if now, cat, _ := Move(ctx, l, "closed", cfg); now != "closed" || cat != "done" {
			t.Fatalf("%s closed already: %q %q", l.Ref, now, cat)
		}
		if now, cat, err := Move(ctx, l, "open", cfg); now != "open" || cat != "" || err != nil {
			t.Fatalf("%s reopen: %q %q %v", l.Ref, now, cat, err)
		}
		if _, _, err := Move(ctx, l, "Test", cfg); err == nil {
			t.Fatalf("%s: open or closed only", l.Ref)
		}
		if err := Edit(ctx, l, Fields{Title: "Login fails on Safari", Body: "Steps"}, cfg); err != nil {
			t.Fatal(err)
		}
		if err := Comment(ctx, l, "On it", cfg); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{
		`gh PATCH /repos/globex-org/api/issues/7 {"state":"closed","state_reason":"completed"}`,
		`gh PATCH /repos/globex-org/api/issues/7 {"state":"open"}`,
		`gh PATCH /repos/globex-org/api/issues/7 {"body":"Steps","title":"Login fails on Safari"}`,
		`gh POST /repos/globex-org/api/issues/7/comments {"body":"On it"}`,
		`gl PUT /issues/5 {"state_event":"close"}`,
		`gl PUT /issues/5 {"state_event":"reopen"}`,
		`gl PUT /issues/5 {"description":"Steps","title":"Login fails on Safari"}`,
		`gl POST /issues/5/notes {"body":"On it"}`,
	}
	if strings.Join(sent, "\n") != strings.Join(want, "\n") {
		t.Fatalf("sent:\n%s", strings.Join(sent, "\n"))
	}
	if got, err := Read(ctx, gl, cfg); err != nil || got != "grp/app #5 (open, labels bug): Login fails\ngl body\nIt can move to: closed\nAssigned to: me\nComments:\n- dev, 2026-11-01: Same here" {
		t.Fatalf("read: %q %v", got, err)
	}
	if got, err := Read(ctx, gh, cfg); err != nil || !strings.Contains(got, "\nAssigned to: me\nThe latest 10 of its 12 comments:\n- dev2, 2026-11-03: Note 2\n") ||
		!strings.HasSuffix(got, "- dev11, 2026-11-12: Note 11") {
		t.Fatalf("read github: %q %v", got, err)
	}
	if err := Edit(ctx, gh, Fields{Assignee: "me"}, cfg); err == nil || !strings.Contains(err.Error(), "only Jira and Linear") {
		t.Fatalf("github assignee: %v", err)
	}
	if s, tone, err := Check(ctx, gl, cfg); s != "open" || tone != ToneWait || err != nil {
		t.Fatalf("check: %q %q %v", s, tone, err)
	}
	Move(ctx, gl, "closed", cfg)
	if s, tone, _ := Check(ctx, gl, cfg); s != "closed" || tone != ToneDone {
		t.Fatalf("check closed: %q %q", s, tone)
	}
	for _, l := range []kanban.Link{
		{URL: "https://github.com/someone/else/issues/1", Kind: KindGitHubIssue, Ref: "#1"},
		{URL: "https://gitlab.example.com/other/app/-/issues/1", Kind: KindGitLabIssue, Ref: "#1"},
		{URL: "https://globex.example.com/x", Kind: KindURL},
		{URL: "::", Kind: KindGitHubIssue},
		{URL: "::", Kind: KindJira},
	} {
		for _, op := range ticketOps {
			if err := op(ctx, l, cfg); err == nil {
				t.Errorf("%s: no error", l.URL)
			}
		}
	}
	if _, err := Describe(ctx, kanban.Link{URL: "https://gitlab.example.com/other/app/-/issues/1", Kind: KindGitLabIssue}, cfg); err == nil {
		t.Fatal("describe without a GitLab account")
	}
	if got, _ := Read(ctx, kanban.Link{URL: "https://globex.example.com/x", Kind: KindURL}, cfg); got != "" {
		t.Fatalf("read of no ticket: %q", got)
	}
	if !IsTicket(gl) || !IsTicket(gh) || IsTicket(kanban.Link{Kind: KindGitHubPR}) || Category("Done") != "done" {
		t.Fatal("IsTicket, Category")
	}
}

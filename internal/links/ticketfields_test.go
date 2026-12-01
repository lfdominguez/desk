package links

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
)

// TestTicketFieldsJira: a Jira issue's assignee (me, someone by name,
// nobody), priority and labels change in one PUT; a name that fits several
// or nobody is an error naming them.
func TestTicketFieldsJira(t *testing.T) {
	status, assignee, posted := inProgress, "qa-7", []string{}
	_, cfg, l := fakeJira(t, &status, &assignee, &posted)
	ctx := context.Background()
	err := Edit(ctx, l, Fields{Assignee: " me ", Priority: "High", Add: []string{"web"}, Remove: []string{"old"}}, cfg)
	if want := `PUT {"fields":{"assignee":{"accountId":"me-1"},"priority":{"name":"High"}},"update":{"labels":[{"add":"web"},{"remove":"old"}]}}`; err != nil || posted[0] != want {
		t.Fatalf("edit: %v %v", err, posted)
	}
	if err := Edit(ctx, l, Fields{Assignee: "Bruno"}, cfg); err != nil || posted[1] != `PUT {"fields":{"assignee":{"accountId":"u-bruno"}}}` {
		t.Fatalf("by name: %v %v", err, posted)
	}
	if err := Edit(ctx, l, Fields{Assignee: "none"}, cfg); err != nil || posted[2] != `PUT {"fields":{"assignee":null}}` {
		t.Fatalf("nobody: %v %v", err, posted)
	}
	if err := Edit(ctx, l, Fields{Assignee: "ana"}, cfg); err == nil || err.Error() != "ana could be: Ana Ruiz, Anabel Soto; say which" {
		t.Fatalf("several: %v", err)
	}
	if err := Edit(ctx, l, Fields{Assignee: "zed"}, cfg); err == nil || !strings.Contains(err.Error(), "nobody called zed") {
		t.Fatalf("nobody fits: %v", err)
	}
	jiraFails = "GET /rest/api/3/user/assignable/search"
	if err := Edit(ctx, l, Fields{Assignee: "Bruno"}, cfg); err == nil {
		t.Fatal("search failing")
	}
	jiraFails = "GET /rest/api/2/issue/ABC-1"
	if _, err := people(ctx, l, cfg); err == nil {
		t.Fatal("comments failing")
	}
	jiraFails = ""
	if pick, err := pickPerson("ana@globex.com", []person{{"u-1", "Ana", "ana@globex.com"}, {"u-2", "Ana B", ""}}); pick != "u-1" || err != nil {
		t.Fatalf("by email: %q %v", pick, err)
	}
}

// TestTicketFieldsLinear: a Linear issue's assignee, priority by name and
// labels by name (as ids), and its comments, oldest first, in Read.
func TestTicketFieldsLinear(t *testing.T) {
	f, cfg, l := useLinear(t, "Todo", "u-ana")
	ctx := context.Background()
	if err := Edit(ctx, l, Fields{Assignee: "Ana Ruiz", Priority: "Urgent", Add: []string{"bug"}, Remove: []string{"ux"}}, cfg); err != nil ||
		f.made["assigneeId"] != "u-ana" || f.made["priority"] != 1.0 || f.made["addedLabelIds"].([]any)[0] != "l-bug" || f.made["removedLabelIds"].([]any)[0] != "l-ux" {
		t.Fatalf("edit: %v %v", err, f.made)
	}
	for who, want := range map[string]any{"me": "me", "anabel": "u-anabel", "none": nil} {
		if err := Edit(ctx, l, Fields{Assignee: who}, cfg); err != nil || f.made["assigneeId"] != want {
			t.Fatalf("%s: %v %v", who, err, f.made)
		}
	}
	for name, fs := range map[string]Fields{
		"several":     {Assignee: "an"},
		"priority":    {Priority: "Critical"},
		"no label":    {Add: []string{"perf"}},
		"no label rm": {Remove: []string{"perf"}},
	} {
		if err := Edit(ctx, l, fs, cfg); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	got, err := Read(ctx, l, cfg)
	if want := "\nAssigned to: Ana Ruiz\nComments:\n- someone, 2026-11-28: First\n- Ana Ruiz, 2026-11-29: Second"; err != nil || !strings.HasSuffix(got, want) {
		t.Fatalf("read: %q %v", got, err)
	}
	for q, fs := range map[string]Fields{"users(first": {Assignee: "x"}, "issueLabels": {Add: []string{"bug"}}} {
		f.fail = q
		if err := Edit(ctx, l, fs, cfg); err == nil {
			t.Errorf("%s failing: no error", q)
		}
	}
	f.fail = "team(id"
	if _, _, err := Move(ctx, l, "Done", cfg); err == nil {
		t.Fatal("states failing")
	}
	f.fail = "comments(first"
	if _, err := people(ctx, l, cfg); err == nil {
		t.Fatal("comments failing")
	}
}

// TestSearch: text looks in every Jira (text ~) and Linear account (of its
// teams); jql only in Jira; nothing to look for is an error.
func TestSearch(t *testing.T) {
	status, assignee, posted := inProgress, "", []string{}
	_, cfg, _ := fakeJira(t, &status, &assignee, &posted)
	f, lin, _ := useLinear(t, "Todo", "")
	cfg.Linear = lin.Linear
	ctx := context.Background()
	ts, err := Search(ctx, cfg, ` login "web" `, "")
	if err != nil || len(ts) != 2 || ts[0].Key != "ABC-1" || ts[1].Key != "ENG-1" || ts[1].Status != "Done" {
		t.Fatalf("text: %+v %v", ts, err)
	}
	if posted[0] != `JQL text ~ "login \"web\"" ORDER BY updated DESC 25` {
		t.Fatal(posted)
	}
	if ts, err := Search(ctx, cfg, "", "project = ABC"); err != nil || len(ts) != 1 || posted[1] != "JQL project = ABC 25" {
		t.Fatalf("jql: %+v %v %v", ts, err, posted)
	}
	if _, err := Search(ctx, cfg, " ", ""); err == nil {
		t.Fatal("nothing to look for")
	}
	f.fail = "searchIssues"
	if ts, err := Search(ctx, cfg, "login", ""); err == nil || len(ts) != 1 {
		t.Fatalf("linear failing: %+v %v", ts, err)
	}
	cfg.Linear[0].Secret.Token = ""
	cfg.Linear[0].Secret.TokenCmd = "exit 1"
	if _, err := Search(ctx, cfg, "login", ""); err == nil {
		t.Fatal("linear without a token")
	}
}

// TestPeopleFails: Read's assignee and comments fail with the ticket's
// account, its comments, or a link that's no ticket; a long comment is cut.
func TestPeopleFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/comments") {
			w.WriteHeader(500)
			return
		}
		w.Write([]byte(`{"state":"open"}`))
	}))
	defer srv.Close()
	githubAPI = srv.URL
	defer func() { githubAPI = "https://api.github.com" }()
	cfg := orgs.Config{GitHub: []orgs.GitHub{{Owners: []string{"globex-org"}, Secret: orgs.Secret{Token: "tok"}}}}
	ctx := context.Background()
	for _, l := range []kanban.Link{
		{URL: "https://github.com/globex-org/api/issues/7", Kind: KindGitHubIssue, Ref: "#7"},
		{URL: "https://github.com/someone/else/issues/1", Kind: KindGitHubIssue, Ref: "#1"},
		{URL: "https://globex.atlassian.net/browse/ABC-1", Kind: KindJira, Ref: "ABC-1"},
		{URL: "https://linear.app/acme/issue/ENG-1", Kind: KindLinear, Ref: "ENG-1"},
		{URL: "https://globex.example.com/x", Kind: KindURL},
	} {
		if _, err := people(ctx, l, cfg); err == nil {
			t.Errorf("%s: no error", l.URL)
		}
	}
	if _, err := Read(ctx, kanban.Link{URL: "https://linear.app/acme/issue/ENG-1", Kind: KindLinear, Ref: "ENG-1"}, cfg); err == nil {
		t.Fatal("read without a Linear account")
	}
	if _, _, err := Move(ctx, kanban.Link{URL: "https://github.com/someone/else/issues/1", Kind: KindGitHubIssue, Ref: "#1"}, "closed", cfg); err == nil {
		t.Fatal("close without an account")
	}
	if got := clipNote(strings.Repeat("ab ", 300)); len([]rune(got)) != 501 || !strings.HasSuffix(got, "…") {
		t.Fatalf("clip: %q", got)
	}
}

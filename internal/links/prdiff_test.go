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

// patch changes main.go: line 2 removed, 2–3 added, the rest context.
const patch = "@@ -1,3 +1,4 @@\n package main\n-var x = 1\n+var x = 2\n+var y = 3\n func main() {}\n\\ No newline at end of file\n"

// reviewServer is a GitHub and a GitLab with one change each (main.go,
// and on GitLab old.go renamed to new.go with no text), recording what is
// sent; drafts are the account's draft notes already pending, failDraft
// fails the draft note on that line.
func reviewServer(t *testing.T, drafts *int, failDraft *int) (*httptest.Server, *[]string, orgs.Config) {
	var sent []string
	next := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		path := strings.TrimPrefix(r.URL.EscapedPath(), "/api/v4/projects/grp%2Fapp")
		if r.Method != "GET" {
			sent = append(sent, r.Method+" "+path+" "+string(b))
		}
		pj, _ := json.Marshal(patch)
		switch {
		case r.Method == "GET" && path == "/repos/globex-org/api/pulls/9/files":
			fmt.Fprintf(w, `[{"filename":"main.go","patch":%s},{"filename":"bin.png"}]`, pj)
		case r.Method == "GET" && (path == "/merge_requests/4" || path == "/merge_requests/5" || path == "/merge_requests/6"):
			w.Write([]byte(`{"diff_refs":{"base_sha":"b1","start_sha":"s1","head_sha":"h1"}}`)) // 5 has no drafts list, 6 no diffs
		case r.Method == "GET" && path == "/merge_requests/6/draft_notes":
			w.Write([]byte("[]"))
		case r.Method == "GET" && path == "/merge_requests/4/draft_notes":
			if *drafts > 0 {
				w.Write([]byte("[" + strings.TrimSuffix(strings.Repeat(`{"id":1},`, *drafts), ",") + "]"))
			} else {
				w.Write([]byte("[]"))
			}
		case r.Method == "GET" && path == "/merge_requests/4/diffs":
			if r.URL.Query().Get("page") == "1" {
				fmt.Fprintf(w, `[{"old_path":"main.go","new_path":"main.go","diff":%s},{"old_path":"old.go","new_path":"new.go","diff":""}]`, pj)
			} else {
				w.Write([]byte("[]"))
			}
		case r.Method == "POST" && path == "/merge_requests/4/draft_notes":
			var p map[string]map[string]any
			json.Unmarshal(b, &p)
			if l, _ := p["position"]["new_line"].(float64); int(l) == *failDraft {
				w.WriteHeader(400)
				w.Write([]byte(`{"message":"line_code is invalid"}`))
				return
			}
			next++
			fmt.Fprintf(w, `{"id":%d}`, next)
		case r.Method != "GET":
			w.Write([]byte(`{}`))
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(srv.Close)
	githubAPI = srv.URL
	t.Cleanup(func() { githubAPI = "https://api.github.com" })
	cfg := orgs.Config{GitHub: []orgs.GitHub{{Owners: []string{"globex-org"}, Secret: orgs.Secret{Token: "tok"}}},
		GitLab: []orgs.GitLab{{URL: srv.URL, Secret: orgs.Secret{Token: "tok"}}}}
	return srv, &sent, cfg
}

// TestLines: a patch's lines numbered before and after, from its hunks.
func TestLines(t *testing.T) {
	got := lines(patch + "@@ bad\n@@ -10 +11 @@\n x\n")
	want := []diffLine{{' ', 1, 1, "package main"}, {'-', 2, 0, "var x = 1"}, {'+', 0, 2, "var x = 2"}, {'+', 0, 3, "var y = 3"},
		{' ', 3, 4, "func main() {}"}, {' ', 10, 11, "x"}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("%v", got)
	}
}

// TestDiff: the change with its lines numbered; one file by path; a file
// without text says so; a path not changed is an error.
func TestDiff(t *testing.T) {
	none := 0
	srv, _, cfg := reviewServer(t, &none, &none)
	gl, _ := Parse(srv.URL+"/grp/app/-/merge_requests/4", cfg)
	gh, _ := Parse("https://github.com/globex-org/api/pull/9", cfg)
	ctx := context.Background()
	got, err := Diff(ctx, gl, "", cfg)
	if err != nil || !strings.Contains(got, "=== main.go\n      1     1 | package main\n-     2       | var x = 1\n+           2 | var x = 2\n") ||
		!strings.Contains(got, "=== old.go → new.go\n(no text change shown") {
		t.Fatalf("%q %v", got, err)
	}
	if got, err := Diff(ctx, gh, "bin.png", cfg); err != nil || strings.Contains(got, "main.go") || !strings.Contains(got, "=== bin.png") {
		t.Fatalf("one file: %q %v", got, err)
	}
	if _, err := Diff(ctx, gh, "nope.go", cfg); err == nil {
		t.Fatal("a file not changed should be an error")
	}
	if _, err := Diff(ctx, kanban.Link{URL: "https://github.com/someone/else/pull/1", Kind: KindGitHubPR}, "", cfg); err == nil {
		t.Fatal("no account should be an error")
	}
	if _, err := Diff(ctx, kanban.Link{URL: srv.URL + "/grp/other/-/merge_requests/1", Kind: KindGitLabMR}, "", cfg); err == nil {
		t.Fatal("no such MR should be an error")
	}
}

// TestDiffLong: past diffMax the files left are named, not shown; nothing
// changed says so.
func TestDiffLong(t *testing.T) {
	big := "@@ -1 +1 @@\n+" + strings.Repeat("x", diffMax) + "\n"
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n++; n > 1 {
			w.Write([]byte("[]"))
			return
		}
		bj, _ := json.Marshal(big)
		fmt.Fprintf(w, `[{"filename":"a.go","patch":%s},{"filename":"b.go","patch":%s}]`, bj, bj)
	}))
	defer srv.Close()
	githubAPI = srv.URL
	defer func() { githubAPI = "https://api.github.com" }()
	cfg := orgs.Config{GitHub: []orgs.GitHub{{Owners: []string{"globex-org"}, Secret: orgs.Secret{Token: "tok"}}}}
	gh, _ := Parse("https://github.com/globex-org/api/pull/9", cfg)
	got, err := Diff(context.Background(), gh, "", cfg)
	if err != nil || !strings.Contains(got, "=== a.go") || strings.Contains(got, "=== b.go") || !strings.HasSuffix(got, "(ask for each by path): b.go\n") {
		t.Fatalf("%.200q %v", got[len(got)-200:], err)
	}
	if got, err := Diff(context.Background(), gh, "", cfg); err != nil || got != "PR #9 changes nothing." {
		t.Fatalf("empty: %q %v", got, err)
	}
}

// TestReviewLines: line comments go as GitHub review comments and as one
// GitLab review (drafts on their lines, published with the summary and
// state, then the approval), each line checked before anything is sent.
func TestReviewLines(t *testing.T) {
	none, fail := 0, -1
	srv, sent, cfg := reviewServer(t, &none, &fail)
	gl, _ := Parse(srv.URL+"/grp/app/-/merge_requests/4", cfg)
	gh, _ := Parse("https://github.com/globex-org/api/pull/9", cfg)
	ctx := context.Background()
	notes := []LineNote{{Path: "main.go", Line: 3, Body: "Why y?"}, {Path: "main.go", Line: 2, Side: "old", Body: "Keep 1"}, {Path: "main.go", Line: 4, Body: "ok"}}
	if err := Review(ctx, gh, "changes", "", notes, cfg); err != nil {
		t.Fatal(err)
	}
	if err := Review(ctx, gl, "changes", "See inline", notes, cfg); err != nil {
		t.Fatal(err)
	}
	if err := Review(ctx, gl, "approve", "", notes[:1], cfg); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`POST /repos/globex-org/api/pulls/9/reviews {"comments":[{"body":"Why y?","line":3,"path":"main.go","side":"RIGHT"},{"body":"Keep 1","line":2,"path":"main.go","side":"LEFT"},{"body":"ok","line":4,"path":"main.go","side":"RIGHT"}],"event":"REQUEST_CHANGES"}`,
		`POST /merge_requests/4/draft_notes {"note":"Why y?","position":{"base_sha":"b1","head_sha":"h1","new_line":3,"new_path":"main.go","old_path":"main.go","position_type":"text","start_sha":"s1"}}`,
		`POST /merge_requests/4/draft_notes {"note":"Keep 1","position":{"base_sha":"b1","head_sha":"h1","new_path":"main.go","old_line":2,"old_path":"main.go","position_type":"text","start_sha":"s1"}}`,
		`POST /merge_requests/4/draft_notes {"note":"ok","position":{"base_sha":"b1","head_sha":"h1","new_line":4,"new_path":"main.go","old_line":3,"old_path":"main.go","position_type":"text","start_sha":"s1"}}`,
		`POST /merge_requests/4/draft_notes/bulk_publish {"note":"See inline","reviewer_state":"requested_changes"}`,
		`POST /merge_requests/4/draft_notes {"note":"Why y?","position":{"base_sha":"b1","head_sha":"h1","new_line":3,"new_path":"main.go","old_path":"main.go","position_type":"text","start_sha":"s1"}}`,
		`POST /merge_requests/4/draft_notes/bulk_publish {"reviewer_state":"reviewed"}`,
		`POST /merge_requests/4/approve {}`,
	}
	if strings.Join(*sent, "\n") != strings.Join(want, "\n") {
		t.Fatalf("sent:\n%s", strings.Join(*sent, "\n"))
	}
}

// TestReviewLinesRefused: a line not in the change, a bad side or an empty
// comment sends nothing; drafts already pending refuse the review; a
// draft that fails takes back those made, and nothing is published.
func TestReviewLinesRefused(t *testing.T) {
	drafts, fail := 0, -1
	srv, sent, cfg := reviewServer(t, &drafts, &fail)
	gl, _ := Parse(srv.URL+"/grp/app/-/merge_requests/4", cfg)
	gh, _ := Parse("https://github.com/globex-org/api/pull/9", cfg)
	ctx := context.Background()
	for name, n := range map[string]LineNote{
		"not in change": {Path: "main.go", Line: 9, Body: "x"},
		"not old":       {Path: "main.go", Line: 5, Side: "old", Body: "x"},
		"bad side":      {Path: "main.go", Line: 1, Side: "left", Body: "x"},
		"no body":       {Path: "main.go", Line: 1, Body: " "},
		"no such file":  {Path: "other.go", Line: 1, Body: "x"},
	} {
		for _, l := range []kanban.Link{gh, gl} {
			if err := Review(ctx, l, "approve", "", []LineNote{n}, cfg); err == nil {
				t.Errorf("%s %s: no error", name, l.Ref)
			}
		}
	}
	if len(*sent) != 0 {
		t.Fatalf("sent %v", *sent)
	}
	drafts = 2
	if err := Review(ctx, gl, "comment", "", []LineNote{{Path: "main.go", Line: 1, Body: "x"}}, cfg); err == nil || !strings.Contains(err.Error(), "2 unpublished draft") {
		t.Fatalf("pending: %v", err)
	}
	drafts, fail = 0, 4
	err := Review(ctx, gl, "approve", "", []LineNote{{Path: "main.go", Line: 1, Body: "a"}, {Path: "main.go", Line: 4, Body: "b"}}, cfg)
	if err == nil || !strings.Contains(err.Error(), "main.go:4") {
		t.Fatalf("failed draft: %v", err)
	}
	if got := strings.Join(*sent, "\n"); !strings.HasSuffix(got, "DELETE /merge_requests/4/draft_notes/1 ") || strings.Contains(got, "bulk_publish") || strings.Contains(got, "approve") {
		t.Fatalf("sent:\n%s", got)
	}
	for _, mr := range []string{"5", "6"} { // its drafts, then its diffs, unreadable
		l := kanban.Link{URL: srv.URL + "/grp/app/-/merge_requests/" + mr, Kind: KindGitLabMR}
		if err := Review(ctx, l, "comment", "", []LineNote{{Path: "main.go", Line: 1, Body: "x"}}, cfg); err == nil {
			t.Errorf("MR %s: no error", mr)
		}
	}
	for _, l := range []kanban.Link{gh, gl} { // the account, the MR or its files unreachable
		bad := kanban.Link{URL: strings.Replace(l.URL, "9", "8", 1), Kind: l.Kind}
		if l.Kind == KindGitLabMR {
			bad.URL = srv.URL + "/grp/other/-/merge_requests/1"
		}
		if err := Review(ctx, bad, "comment", "", []LineNote{{Path: "main.go", Line: 1, Body: "x"}}, cfg); err == nil {
			t.Errorf("%s unreachable: no error", l.Ref)
		}
	}
}

package links

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
)

// TestPullRequests: a GitHub pull request and a GitLab merge request read,
// take comments and reviews, and merge, each through its own API.
func TestPullRequests(t *testing.T) {
	var sent []string
	merged := `{"merged":true,"sha":"abcdef123456"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		path := strings.TrimPrefix(r.URL.EscapedPath(), "/api/v4/projects/grp%2Fapp")
		if r.Method != "GET" {
			sent = append(sent, r.Method+" "+path+" "+string(b))
		}
		switch {
		case strings.Contains(path, "other"):
			w.WriteHeader(404)
		case r.Method == "GET" && path == "/repos/globex-org/api/pulls/9":
			w.Write([]byte(`{"title":"Retry the login","body":"Fixes #7","mergeable_state":"clean","state":"open","head":{"ref":"fix-login"},"base":{"ref":"main"},
				"user":{"login":"me"},"additions":10,"deletions":2,"changed_files":3}`))
		case r.Method == "GET" && path == "/repos/globex-org/api/pulls/9/reviews":
			w.Write([]byte(`[{"user":{"login":"qa"},"state":"APPROVED"}]`))
		case r.Method == "GET" && path == "/merge_requests/4":
			w.Write([]byte(`{"title":"Bump the chart","description":"For 1.2","state":"opened","source_branch":"bump","target_branch":"main",
				"detailed_merge_status":"mergeable","changes_count":"2","author":{"username":"me"}}`))
		case r.Method == "PUT" && path == "/repos/globex-org/api/pulls/9/merge":
			w.Write([]byte(merged))
		case r.Method == "PUT" && path == "/merge_requests/4/merge":
			w.Write([]byte(`{"state":"merged","merge_commit_sha":"0123456789"}`))
		case r.Method != "GET":
			w.Write([]byte(`{}`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	githubAPI = srv.URL
	defer func() { githubAPI = "https://api.github.com" }()
	cfg := orgs.Config{GitHub: []orgs.GitHub{{Owners: []string{"globex-org"}, Secret: orgs.Secret{Token: "tok"}}},
		GitLab: []orgs.GitLab{{URL: srv.URL, Secret: orgs.Secret{Token: "tok"}}}}
	gh, _ := Parse("https://github.com/globex-org/api/pull/9", cfg)
	gl, _ := Parse(srv.URL+"/grp/app/-/merge_requests/4", cfg)
	ctx := context.Background()
	if got, err := ReadPR(ctx, gh, cfg); err != nil || got != "PR #9 (approved — merge) by me: Retry the login\nfix-login → main, 3 files +10 −2, merge: clean\nFixes #7" {
		t.Fatalf("github: %q %v", got, err)
	}
	if got, err := ReadPR(ctx, gl, cfg); err != nil || got != "MR !4 (waiting) by me: Bump the chart\nbump → main, 2 files, merge: mergeable\nFor 1.2" {
		t.Fatalf("gitlab: %q %v", got, err)
	}
	for _, l := range []kanban.Link{gh, gl} {
		if !IsPR(l) {
			t.Fatalf("%s is a pull request", l.Ref)
		}
		if err := Comment(ctx, l, "Looks fine", cfg); err != nil {
			t.Fatal(err)
		}
		for _, v := range [][2]string{{"approve", ""}, {"changes", "Add a test"}, {"Comment", "Nice"}} {
			if err := Review(ctx, l, v[0], v[1], nil, cfg); err != nil {
				t.Fatalf("%s %s: %v", l.Ref, v[0], err)
			}
		}
	}
	if err := Review(ctx, gl, "approve", "LGTM", nil, cfg); err != nil {
		t.Fatal(err)
	}
	if got, err := Merge(ctx, gh, "", cfg); got != "PR #9 merged (abcdef1)" || err != nil {
		t.Fatalf("merge: %q %v", got, err)
	}
	if got, err := Merge(ctx, gl, "Squash", cfg); got != "MR !4 merged (0123456)" || err != nil {
		t.Fatalf("gitlab merge: %q %v", got, err)
	}
	want := []string{
		`POST /repos/globex-org/api/issues/9/comments {"body":"Looks fine"}`,
		`POST /repos/globex-org/api/pulls/9/reviews {"event":"APPROVE"}`,
		`POST /repos/globex-org/api/pulls/9/reviews {"body":"Add a test","event":"REQUEST_CHANGES"}`,
		`POST /repos/globex-org/api/pulls/9/reviews {"body":"Nice","event":"COMMENT"}`,
		`POST /merge_requests/4/notes {"body":"Looks fine"}`,
		`POST /merge_requests/4/approve {}`,
		`POST /merge_requests/4/notes {"body":"Add a test"}`,
		`POST /merge_requests/4/notes {"body":"Nice"}`,
		`POST /merge_requests/4/approve {}`,
		`POST /merge_requests/4/notes {"body":"LGTM"}`,
		`PUT /repos/globex-org/api/pulls/9/merge {"merge_method":"merge"}`,
		`PUT /merge_requests/4/merge {"squash":true}`,
	}
	if strings.Join(sent, "\n") != strings.Join(want, "\n") {
		t.Fatalf("sent:\n%s", strings.Join(sent, "\n"))
	}
	merged = `{"merged":false,"message":"Head branch was modified"}`
	if _, err := Merge(ctx, gh, "rebase", cfg); err == nil || !strings.Contains(err.Error(), "Head branch was modified") {
		t.Fatalf("not merged: %v", err)
	}
	for name, err := range map[string]error{
		"bad verdict":     Review(ctx, gh, "lgtm", "", nil, cfg),
		"changes, no why": Review(ctx, gh, "changes", " ", nil, cfg),
		"no account":      Review(ctx, kanban.Link{URL: "https://github.com/someone/else/pull/1", Kind: KindGitHubPR}, "approve", "", nil, cfg),
		"gitlab rebase":   errOf(Merge(ctx, gl, "rebase", cfg)),
		"bad method":      errOf(Merge(ctx, gh, "fast", cfg)),
		"no account mr":   errOf(Merge(ctx, kanban.Link{URL: "https://gitlab.example.com/x/y/-/merge_requests/1", Kind: KindGitLabMR}, "", cfg)),
		"not a pr":        errOf(ReadPR(ctx, kanban.Link{URL: "https://globex.example.com/x", Kind: KindURL}, cfg)),
		"broken url":      errOf(ReadPR(ctx, kanban.Link{URL: "::", Kind: KindGitHubPR}, cfg)),
		"no such pr":      errOf(ReadPR(ctx, kanban.Link{URL: "https://github.com/globex-org/api/pull/1", Kind: KindGitHubPR, Ref: "PR #1"}, cfg)),
		"no such mr":      errOf(ReadPR(ctx, kanban.Link{URL: srv.URL + "/grp/app/-/merge_requests/1", Kind: KindGitLabMR}, cfg)),
		"comment no acct": Comment(ctx, kanban.Link{URL: "https://github.com/someone/else/pull/1", Kind: KindGitHubPR}, "x", cfg),
		"merge 404":       errOf(Merge(ctx, kanban.Link{URL: "https://github.com/globex-org/api/pull/1", Kind: KindGitHubPR}, "", cfg)),
		"gitlab 404":      errOf(Merge(ctx, kanban.Link{URL: srv.URL + "/grp/other/-/merge_requests/1", Kind: KindGitLabMR}, "", cfg)),
	} {
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if err := Review(ctx, kanban.Link{URL: srv.URL + "/grp/other/-/merge_requests/1", Kind: KindGitLabMR}, "approve", "", nil, cfg); err == nil {
		t.Error("gitlab approve 404: no error")
	}
	if _, err := ReadPR(ctx, kanban.Link{URL: "https://github.com/globex-org/api/pull/9", Kind: KindGitHubPR, Ref: "PR #9"}, orgs.Config{GitHub: cfg.GitHub}); err != nil {
		t.Fatal(err)
	}
}

// errOf is f's error, whatever else it returns.
func errOf[T any](_ T, err error) error { return err }

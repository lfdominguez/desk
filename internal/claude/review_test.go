package claude

import (
	"slices"
	"strings"
	"testing"
)

// TestReviewSafe: only a command understood whole that changes neither
// existing files nor services is safe.
func TestReviewSafe(t *testing.T) {
	for _, tc := range []struct {
		r    Review
		safe bool
	}{
		{Review{Understood: true}, true},
		{Review{}, false},
		{Review{Understood: true, Files: true}, false},
		{Review{Understood: true, Services: true}, false},
	} {
		if tc.r.Safe() != tc.safe {
			t.Errorf("%+v: safe %v", tc.r, !tc.safe)
		}
	}
}

// TestReviewArgs: Haiku with no tools, no MCP and no session, the command
// and its context last.
func TestReviewArgs(t *testing.T) {
	a := ReviewArgs("df -h", "Server: web1")
	i := slices.Index(a, "--tools")
	if i < 0 || a[i+1] != "" || !slices.Contains(a, "--strict-mcp-config") || !slices.Contains(a, "--no-session-persistence") ||
		a[slices.Index(a, "--model")+1] != "haiku" || a[slices.Index(a, "--json-schema")+1] != reviewSchema {
		t.Errorf("args: %q", a)
	}
	if p := a[len(a)-1]; !strings.HasPrefix(p, reviewBrief) || !strings.HasSuffix(p, "Server: web1\n\nThe command:\ndf -h") {
		t.Errorf("prompt: %q", p)
	}
}

// TestParseReview: the structured output, or why there is none.
func TestParseReview(t *testing.T) {
	r, err := ParseReview([]byte(`{"structured_output":{"understood":true,"changes_existing_files":false,"changes_services":true,"reason":"reloads nginx"}}`))
	if err != nil || r != (Review{Understood: true, Services: true, Reason: "reloads nginx"}) {
		t.Errorf("%+v %v", r, err)
	}
	for _, out := range []string{`nope`, `{"is_error":true,"result":"rate limited"}`, `{}`} {
		if _, err := ParseReview([]byte(out)); err == nil {
			t.Errorf("%s: no error", out)
		}
	}
	if _, err := ParseReview([]byte(`{"is_error":true,"result":"rate limited"}`)); err.Error() != "rate limited" {
		t.Errorf("the error is Claude's: %v", err)
	}
}

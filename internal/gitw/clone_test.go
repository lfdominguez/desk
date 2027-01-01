package gitw

import (
	"os"
	"path/filepath"
	"testing"
)

// TestClone: the default branch's latest commit, another branch by name, and
// git's own words when it can't.
func TestClone(t *testing.T) {
	clone, origin := repo(t)
	must(t, clone, "checkout", "-q", "-b", "next")
	write(t, clone, "b.txt", "two\n")
	must(t, clone, "add", ".")
	must(t, clone, "commit", "-q", "-m", "second")
	must(t, clone, "push", "-q", "origin", "next")
	dir := filepath.Join(t.TempDir(), "x")
	if c, err := Clone(origin, "", dir); err != nil || c != must(t, clone, "rev-parse", "main") {
		t.Fatalf("%q %v", c, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "b.txt")); err == nil {
		t.Error("main has no b.txt")
	}
	if c, err := Clone(origin, "next", dir+"2"); err != nil || c != must(t, clone, "rev-parse", "next") {
		t.Fatalf("next %q %v", c, err)
	}
	if _, err := Clone(origin, "--upload-pack=x", dir+"3"); err == nil {
		t.Error("a branch that isn't there")
	}
}

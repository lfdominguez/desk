package docs

import (
	"os"
	"strings"
	"testing"
)

// goldenFloor is Search's Recall@3 on testdata/golden.tsv it must keep:
// what it reached (0.878 on 82 questions), less a small margin.
const goldenFloor = 0.85

// TestGolden: Recall@3 and MRR (at 10) on newcomers' questions in their
// own words (testdata/golden.tsv: a question, then the refs that answer it;
// a page alone takes any of its sections); Recall@3 keeps its floor.
func TestGolden(t *testing.T) {
	if _, err := os.Stat("../../site/src/content/docs"); err != nil {
		t.Skip("no docs site here")
	}
	b, err := os.ReadFile("testdata/golden.tsv")
	if err != nil {
		t.Fatal(err)
	}
	var r3, mrr, n float64
	for l := range strings.SplitSeq(strings.TrimSpace(string(b)), "\n") {
		q, rs, _ := strings.Cut(l, "\t")
		if strings.HasPrefix(l, "#") {
			continue
		}
		refs := strings.Fields(rs)
		for _, r := range refs {
			if _, err := Page(r); err != nil {
				t.Errorf("golden %q: %v", q, err)
			}
		}
		n++
		var got []string
		for rank, h := range Search(q, 10) {
			got = append(got, h.Ref)
			if answers(h.Ref, refs) {
				if rank < 3 {
					r3++
				}
				mrr += 1 / float64(rank+1)
				break
			}
		}
		if testing.Verbose() {
			t.Logf("%-50s %s", q, strings.Join(got[:min(3, len(got))], "  "))
		}
	}
	for _, c := range idx().chunks {
		for _, l := range c.links {
			if _, err := Page(l); c.hidden && err != nil {
				t.Errorf("glossary links %s: %v", l, err)
			}
		}
	}
	if syn := len(idx().syn); syn < 200 {
		t.Errorf("only %d glossary aliases", syn)
	}
	t.Logf("%.0f questions: Recall@3 %.3f, MRR %.3f", n, r3/n, mrr/n)
	if r3/n < goldenFloor {
		t.Errorf("Recall@3 %.3f under its floor %.3f", r3/n, goldenFloor)
	}
}

// answers reports whether hit is one of refs, or in one's page when it
// names a page alone.
func answers(hit string, refs []string) bool {
	for _, r := range refs {
		if hit == r || !strings.Contains(r, "#") && strings.Split(hit, "#")[0] == r {
			return true
		}
	}
	return false
}

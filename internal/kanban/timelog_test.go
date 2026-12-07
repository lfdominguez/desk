package kanban

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// cols is c's Moves' columns.
func cols(c *Card) []string {
	var out []string
	for _, m := range c.Moves {
		out = append(out, m.Col)
	}
	return out
}

// TestMovesRecorded: Add, a move to another column (not within one),
// archive and restore each note the column entered.
func TestMovesRecorded(t *testing.T) {
	b := Default()
	c := b.Add(1, Card{Title: "x", Moves: []Move{{"stale", time.Time{}}}})
	b.MoveBefore(c.ID, 2, "")
	b.MoveBefore(c.ID, 2, "") // same column: no new move
	b.MoveBefore(c.ID, b.Column("Done"), "")
	b.ArchiveCard(c.ID)
	b.Restore(c.ID)
	got := cols(b.Card(c.ID))
	want := []string{"To do", "In progress", "Done"}
	if len(got) != len(want) {
		t.Fatalf("moves %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("moves %v", got)
		}
	}
	if b.Card(c.ID).Moves[0].At.IsZero() {
		t.Fatal("no time")
	}
	b.MoveBefore(c.ID, 0, "")
	if g := cols(b.Card(c.ID)); g[len(g)-1] != "Backlog" {
		t.Fatalf("moves %v", g)
	}
}

// TestMovesMigrated: a board from before Moves gets what is known: a
// card's column since it was made, a finished one's Done since then.
func TestMovesMigrated(t *testing.T) {
	made, fin := time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC), time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)
	b := Default()
	b.Columns[2].Cards = []Card{{ID: "a", Num: 1, Created: made}}
	b.Columns[5].Cards = []Card{{ID: "b", Num: 2, Created: made, Finished: fin}}
	b.Archive = []Card{{ID: "c", Num: 3, Created: made, From: "Review"}}
	b.migrate()
	if m := b.Card("a").Moves; len(m) != 1 || m[0] != (Move{"In progress", made}) {
		t.Fatalf("a %v", m)
	}
	if m := b.Card("b").Moves; len(m) != 1 || m[0] != (Move{"Done", fin}) {
		t.Fatalf("b %v", m)
	}
	if m := b.Card("c").Moves; len(m) != 1 || m[0].Col != "Review" {
		t.Fatalf("c %v", m)
	}
}

// TestTimeLog: entries append as lines, 0600, and read back; a torn line
// is skipped.
func TestTimeLog(t *testing.T) {
	p := TimePath(filepath.Join(t.TempDir(), "desk", "board.json"))
	at := time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC)
	for _, e := range []TimeEntry{{Kind: TimeYou, Card: "a", Org: "Acme", At: at, Secs: 60}, {Kind: TimeClaude, Card: "a", At: at, Secs: 90}} {
		if err := AppendTime(p, e); err != nil {
			t.Fatal(err)
		}
	}
	f, _ := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(`{"kind":"you","se`)
	f.Close()
	got := LoadTime(p)
	if len(got) != 2 || got[0].Org != "Acme" || got[1].Secs != 90 || !got[0].At.Equal(at) {
		t.Fatalf("%+v", got)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", fi.Mode())
	}
	if LoadTime(p+".none") != nil {
		t.Fatal("missing file")
	}
}

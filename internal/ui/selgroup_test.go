package ui

import (
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/layout"
)

// TestSelectAcrossBlocks: a drag from one block of a reply into another
// selects everything between, whatever kind of block it ends in (each kind's
// text sits at its own inset), up or down, and copies it as one text; a
// table's cells stay out of it.
func TestSelectAcrossBlocks(t *testing.T) {
	h := newHarness(t)
	src := "First paragraph here\n\nSecond one\n\n- item one\n- item two\n\n> a quote\n\n> [!NOTE]\n> an alert\n\n```\ncode line\n```\n\n| a | b |\n|---|---|\n| c | d |"
	sz := image.Pt(600, 1200)
	w := func(gtx layout.Context) layout.Dimensions { return h.u.markdown(gtx, "m", src) }
	h.draw(sz, w)
	g := h.u.sgrps["grp:m"]
	if g == nil || len(g.blocks) != 7 {
		t.Fatalf("group blocks: %+v", g)
	}
	// at is where rune i of block b is drawn, in the window.
	at := func(b, i int) f32.Point {
		st := g.blocks[b]
		for _, p := range st.pieces {
			if i >= p.at && i < p.at+len(p.xs)-1 {
				l := st.lines[p.line]
				return f32.Pt(float32(g.at[b].X+p.x+p.xs[i-p.at]), float32(g.at[b].Y+l.top+l.h/2)) // its left edge: past the rune before's middle
			}
		}
		t.Fatalf("block %d has no rune %d", b, i)
		return f32.Point{}
	}
	var clock time.Duration
	drag := func(from, to f32.Point) {
		clock += time.Second // never a double click
		ev := func(k pointer.Kind, p f32.Point) pointer.Event {
			clock += 10 * time.Millisecond
			e := pointer.Event{Kind: k, Source: pointer.Mouse, Position: p, Time: clock}
			if k != pointer.Release {
				e.Buttons = pointer.ButtonPrimary
			}
			return e
		}
		h.r.Queue(ev(pointer.Press, from), ev(pointer.Move, to), ev(pointer.Release, to))
		h.draw(sz, w)
	}
	for b := 1; b < len(g.blocks); b++ { // each kind's inset: the drag ends on rune 1
		drag(at(0, 6), at(b, 1))
		if got := g.blocks[b].sel; got != [2]int{0, 1} {
			t.Errorf("drag into block %d (%q) ends at %v", b, string(g.blocks[b].src), got)
		}
	}
	drag(at(0, 6), at(3, 2))
	_, copied, _ := h.r.WriteClipboard()
	if want := "paragraph here\n\nSecond one\n\nitem one\nit"; string(copied) != want || h.u.toast != "Copied" {
		t.Fatalf("copied %q, want %q", copied, want)
	}
	drag(at(4, 3), at(1, 2)) // upward: from the quote back into the second paragraph
	if s := g.selected(); s != "cond one\n\nitem one\nitem two\n\na q" || g.blocks[0].sel != [2]int{} {
		t.Fatalf("upward %q", s)
	}
	cell := h.u.rsels["m-7-0-0"]
	if cell == nil || cell.grp != nil {
		t.Fatal("a table's cell joined the reply's selection")
	}
	drag(at(1, 1), at(1, 4)) // inside one block, as before
	if s := g.selected(); s != "eco" {
		t.Fatalf("one block %q", s)
	}
	h.u.clearSel(nil)
	if g.selected() != "" || h.u.chatGrp != nil || h.u.chatGrp.sig() != "" {
		t.Fatal("cleared, a selection is left")
	}
	if !strings.Contains(g.sig(), "[0 0]") {
		t.Fatalf("sig %q", g.sig())
	}
}

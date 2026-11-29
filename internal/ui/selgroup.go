package ui

import (
	"fmt"
	"image"
	"io"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// selGroup is one message's rich blocks selecting as one: a drag that starts
// in a block goes on through the blocks it reaches. Gio sends a drag only to
// the areas under its press, so the message's own area, around the blocks,
// follows it, in the message's coordinates.
type selGroup struct {
	blocks []*richSel    // last frame's, in order
	at     []image.Point // where each one's text starts in the message
	li     []bool        // a list item: copied one per line
	next   selGroupFrame // this frame's, while it is laid out
	anchor int           // the block the drag started in, -1 none
}

type selGroupFrame struct {
	blocks []*richSel
	at     []image.Point
	li     []bool
}

// mdPlace is where markdown is in a message while it lays it out: the group,
// the block's top, and where the next rich block's text starts inside it.
type mdPlace struct {
	g   *selGroup
	top int
	at  image.Point
	li  bool
}

func (u *ui) selGroup(gtx layout.Context, id string) *selGroup {
	key := "grp:" + id
	g := u.sgrps[key]
	if g == nil {
		g = &selGroup{anchor: -1}
		u.sgrps[key] = g // pruned by sweepSels with the blocks
	}
	u.selSeen[key] = gtx.Now
	g.next = selGroupFrame{}
	return g
}

// join puts st in the group being laid out, at the place markdown gave it.
func (u *ui) join(st *richSel) {
	st.grp = u.md.g
	if g := u.md.g; g != nil {
		g.next.blocks = append(g.next.blocks, st)
		g.next.at = append(g.next.at, u.md.at.Add(image.Pt(0, u.md.top)))
		g.next.li = append(g.next.li, u.md.li)
	}
	u.md.at, u.md.li = image.Point{}, false
}

// groupSelect draws the blocks inside the message's own area and takes its
// events, after the blocks took theirs: a press there has made one of them
// u.chatSel.
func (u *ui) groupSelect(gtx layout.Context, g *selGroup, size image.Point, blocks op.CallOp) {
	g.blocks, g.at, g.li = g.next.blocks, g.next.at, g.next.li
	a := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, g)
	blocks.Add(gtx.Ops)
	a.Pop()
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: g, Kinds: pointer.Press | pointer.Drag | pointer.Release})
		if !ok {
			return
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch e.Kind {
		case pointer.Press:
			g.anchor = -1
			for i, b := range g.blocks { // the block this press was in, if one was
				if b == u.chatSel && b.downAt == e.Time {
					g.anchor, u.chatGrp = i, g
				}
			}
		case pointer.Drag:
			if g.anchor >= 0 && g.blocks[g.anchor].clicks.n == 1 {
				g.drag(e.Position.Round())
			}
		case pointer.Release:
			if g.anchor < 0 {
				break
			}
			a := g.blocks[g.anchor]
			g.anchor = -1
			if s := g.selected(); s != "" {
				gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(s))})
				u.showToast("Copied", false)
			} else if a.link != "" {
				openURL(a.link)
			}
		}
	}
}

// drag selects from the anchor's press to p: the blocks between whole.
func (g *selGroup) drag(p image.Point) {
	f := 0 // the block p is in, or the last above it
	for i, at := range g.at {
		if p.Y >= at.Y {
			f = i
		}
	}
	end := g.blocks[f].hit(p.Sub(g.at[f]))
	lo, hi := min(g.anchor, f), max(g.anchor, f)
	for i, b := range g.blocks {
		n := len(b.src)
		switch {
		case i == g.anchor && i == f:
			b.sel[1] = end
		case i == g.anchor:
			b.sel[1] = map[bool]int{true: n, false: 0}[f > i]
		case i == f:
			b.sel = [2]int{map[bool]int{true: 0, false: n}[f > g.anchor], end}
		case i > lo && i < hi:
			b.sel = [2]int{0, n}
		default:
			b.sel = [2]int{}
		}
	}
}

// selected is the group's selection as text: a blank line between blocks,
// a newline between list items.
func (g *selGroup) selected() string {
	var b strings.Builder
	last := -1
	for i, st := range g.blocks {
		s := st.selected()
		if s == "" {
			continue
		}
		if last >= 0 {
			b.WriteString(map[bool]string{true: "\n", false: "\n\n"}[g.li[last] && g.li[i]])
		}
		b.WriteString(s)
		last = i
	}
	return b.String()
}

// sig is what the group's selection draws, for sig: a drag changes blocks
// drawn before the message's events are read.
func (g *selGroup) sig() string {
	if g == nil {
		return ""
	}
	var b strings.Builder
	for _, st := range g.blocks {
		fmt.Fprint(&b, st.sel)
	}
	return b.String()
}

// clearSel drops the chat's selection but keep's, one at a time.
func (u *ui) clearSel(keep *richSel) {
	if u.chatSel != nil && u.chatSel != keep {
		u.chatSel.sel = [2]int{}
	}
	if g := u.chatGrp; g != nil {
		for _, b := range g.blocks {
			if b != keep {
				b.sel = [2]int{}
			}
		}
		u.chatGrp = nil
	}
}

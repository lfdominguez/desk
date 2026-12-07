package ui

import (
	"cmp"
	"image"
	"image/color"
	"strings"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
	"github.com/lfdominguez/desk/internal/ui/kit"
)

// The Desk agent's floating card: a round pastel green button in the main
// window's toolbar, beside New card, opening a compact chat with the Desk
// agent at the window's bottom right, over every view (under the dialogs and
// toasts), as a support widget does. Its
// card is drawn by chatPane in a pane of its own (deskFloat.p), so its
// message box, draft, scroll and focus never touch the main view's. Main
// window only: a detached window has no button. Its open state and size are
// settings.toml's [desk_float] (orgs.Float).

// The floating card's sizes in dp: the button (the toolbar's buttons' height),
// the card's margin to the window's edges, its default and least size.
const (
	floatBtn             = 28
	floatGap             = 16
	floatDefW, floatDefH = 420, 580
	floatMinW, floatMinH = 320, 300
	floatGrip            = 14  // the top-left corner a drag resizes it by
	floatComposer        = 146 // a message box with its keys row, which the card keeps above where it isn't measured
	cvControlsH          = 44  // the canvas's Fit and Handoffs row at its foot, which the card keeps above too
)

// floatGreen is the button's pastel green, the company view's second pastel.
var floatGreen = kit.RGB(0x8fe3bd)

// deskFloat is the floating card's state.
type deskFloat struct {
	p     pane        // its own message box, conversation and focus
	open  bool        // the card is up (the button always is)
	w, h  int         // its size in dp, 0 the default
	seen  int         // the Desk agent's messages when it was last on screen: newer ones put the dot on the button; -1 not yet counted
	size  image.Point // its size in px as last drawn: where the grip's drag is measured from
	block int         // the tag of the area that keeps the pointer off what's under the card
	grip  struct {
		dragging bool
		at       f32.Point // the press, from the card's bottom-right corner (px)
		w, h     float32   // the card's size then (dp)
	}
}

// floatLoad sets the floating card as the settings left it.
func (u *ui) floatLoad() {
	u.float.p.init()
	f := orgs.FloatSettings()
	u.float.open, u.float.w, u.float.h, u.float.seen = f.Open && u.deskID() != "", f.W, f.H, -1
}

// floatKeep saves the floating card's open state and size.
func (u *ui) floatKeep() {
	if err := orgs.SetFloat(orgs.Float{Open: u.float.open, W: u.float.w, H: u.float.h}); err != nil {
		u.showToast("The Desk agent's card wasn't saved: "+err.Error(), true)
	}
}

// floatToggle opens the floating card (making the Desk agent's card the
// first time) or closes it: the button and Ctrl+Shift+A. From the Desk's
// full session view, it goes back to the board with the card open.
func (u *ui) floatToggle() {
	if u.float.open && u.view != "sess:"+u.deskID() {
		u.floatClose()
		return
	}
	id := u.deskCard()
	if u.view == "sess:"+id {
		u.mainPane.view, u.mainPane.blur = "", true
	}
	u.float.open, u.float.p.chatFocus = true, true
	u.floatKeep()
}

// floatClose puts the card away, its text kept as the Desk agent's draft;
// the keyboard leaves it.
func (u *ui) floatClose() {
	u.float.open = false
	u.inPane(&u.float.p, u.keepDraft)
	u.mainPane.blur = true
	u.floatKeep()
}

// floatExpand shows the Desk agent full window instead (its session view):
// the card's text goes along as the draft.
func (u *ui) floatExpand(id string) {
	u.inPane(&u.float.p, func() { u.keepDraft(); u.chatFor = "" })
	u.float.open = false
	u.floatKeep()
	u.inPane(&u.mainPane, func() { u.openSession(id) })
}

// floatSig is the floating card's part of sig.
func (u *ui) floatSig() any {
	f := &u.float
	return [...]any{f.open, f.w, f.h, f.seen, f.grip.dragging, f.p.chatFocus, f.p.sub, f.p.chatIn.Len()}
}

// floatTyping is whether the floating card's box or text has the keyboard.
func (u *ui) floatTyping(gtx layout.Context) bool {
	p := &u.float.p
	return gtx.Focused(&p.chatIn) || p.selFocus != nil && p.selFocus.Focused()
}

// floatDot is the button's dot: Claude working, a request waiting, or a
// reply the user hasn't seen; none while the card shows.
func (u *ui) floatDot(id string) (color.NRGBA, bool) {
	c := u.b.Card(id)
	switch {
	case c == nil || u.float.open:
		return color.NRGBA{}, false
	case u.asks[id] != nil:
		return kit.COrange, true
	case c.Status == kanban.StatusWorking:
		return statusColor[kanban.StatusWorking], true
	case c.Status == kanban.StatusWaiting && len(u.chat(id)) > u.float.seen:
		return kit.CGreen, true
	}
	return color.NRGBA{}, false
}

// floatLift is how far up (px) the card sits from the window's bottom
// corner: over the board and its lists, none; over a session or the side
// panel, above what chatPane laid out under the conversation this frame
// (its message box, permission box, usage strip; pane.foot), so Send and
// Allow stay in reach. ponytail: the workspace, drawings, servers, terminal
// and review get one fixed height; measure theirs if one grows past it.
func (u *ui) floatLift(gtx layout.Context) int {
	v, _, _ := strings.Cut(u.view, ":")
	switch {
	case v == "ws" || v == "draw" || v == "srv" || v == "term" || v == "rv":
		return gtx.Dp(floatComposer)
	case v == "sess" || u.panel != "":
		return u.mainPane.foot
	}
	return 0
}

// floatDesk draws the open card over the main window.
func (u *ui) floatDesk(gtx layout.Context) {
	id := u.deskID()
	if id != "" && (u.view == "sess:"+id || u.panel == id) { // on screen already
		u.float.seen = len(u.chat(id))
		return
	}
	if id != "" && u.float.seen < 0 {
		u.float.seen = len(u.chat(id))
	}
	gtx.Constraints.Min = image.Point{}
	room := gtx.Constraints.Max
	gap := gtx.Dp(floatGap)
	if u.float.open && id != "" && u.detached[id] == nil {
		u.float.seen = len(u.chat(id))
		u.floatCard(gtx, id, image.Rect(gap, gap, room.X-gap, room.Y-gap-u.floatLift(gtx)))
	}
}

// floatButton is the toolbar's round Desk agent button beside New card: a
// pastel green circle with the agent's spark (× while the card is up) and
// floatDot's dot; none while the Desk agent's session is on screen already.
func (u *ui) floatButton(gtx layout.Context) layout.Dimensions {
	id := u.deskID()
	if id != "" && (u.view == "sess:"+id || u.panel == id) {
		return layout.Dimensions{}
	}
	k := u.k
	bs := gtx.Dp(floatBtn)
	ico := kit.IcoSpark
	if u.float.open {
		ico = kit.IcoX
	}
	d, ok := k.Button(gtx, "floatBtn", floatGreen, kit.Mix(floatGreen, kit.CWhite, .2), unit.Dp(floatBtn/2), layout.Inset{}, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(image.Pt(bs, bs))
		return layout.Center.Layout(gtx, kit.Icon(15, kit.CPane, ico))
	})
	if c, dot := u.floatDot(id); dot {
		s, rim := gtx.Dp(9), gtx.Dp(2)
		r := image.Rect(bs-s+rim, -rim, bs+rim, s-rim)
		paint.FillShape(gtx.Ops, kit.CPanel, clip.Ellipse{Min: r.Min.Sub(image.Pt(rim, rim)), Max: r.Max.Add(image.Pt(rim, rim))}.Op(gtx.Ops))
		paint.FillShape(gtx.Ops, c, clip.Ellipse{Min: r.Min, Max: r.Max}.Op(gtx.Ops))
	}
	if ok {
		u.floatToggle()
	}
	return d
}

// floatCard draws the open card at the bottom right of within: the Desk
// agent's session as chatPane draws it, in the card's own pane, its header
// floatHead's; the grip at its top-left corner resizes it.
func (u *ui) floatCard(gtx layout.Context, id string, within image.Rectangle) {
	f := &u.float
	w := min(gtx.Dp(unit.Dp(max(cmp.Or(f.w, floatDefW), floatMinW))), within.Dx())
	h := min(gtx.Dp(unit.Dp(max(cmp.Or(f.h, floatDefH), floatMinH))), within.Dy())
	if w <= 0 || h <= 0 {
		return
	}
	f.size = image.Pt(w, h)
	defer op.Offset(image.Pt(within.Max.X-w, within.Max.Y-h)).Push(gtx.Ops).Pop()
	rect := image.Rectangle{Max: f.size}
	for { // the pointer stops at the card: no hover, click or scroll reaches the view beneath
		if _, ok := gtx.Event(pointer.Filter{Target: &f.block, Kinds: pointer.Press | pointer.Move | pointer.Enter | pointer.Leave | pointer.Scroll, ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}}); !ok {
			break
		}
	}
	cl := clip.Rect(rect).Push(gtx.Ops)
	event.Op(gtx.Ops, &f.block)
	pointer.CursorDefault.Add(gtx.Ops)
	cl.Pop()
	rad := gtx.Dp(kit.RSheet)
	kit.FillRRect(gtx.Ops, rect.Inset(-gtx.Dp(1)), rad+gtx.Dp(1), kit.CRim)
	prev := u.k.Scope
	u.k.Scope = "float:"    // its buttons apart from the main view's
	u.inPane(&f.p, func() { // esc in its box is keys.go's escape: Gio hands it to the focus-less filters first
		rr := clip.UniformRRect(rect, rad).Push(gtx.Ops)
		cgtx := gtx
		cgtx.Constraints = layout.Exact(f.size)
		u.chatPane(cgtx, id, w, false)
		rr.Pop()
	})
	u.k.Scope = prev
	u.floatGrip(gtx)
}

// floatGrip is the card's top-left corner: dragging it resizes the card,
// whose bottom-right corner stays put; the size is saved on release.
func (u *ui) floatGrip(gtx layout.Context) {
	f := &u.float
	g := &f.grip
	sz := f32.Pt(float32(f.size.X), float32(f.size.Y))
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: g, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			break
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		rel := e.Position.Sub(sz) // from the bottom-right corner, which doesn't move
		ppd := gtx.Metric.PxPerDp
		switch e.Kind {
		case pointer.Press:
			g.dragging, g.at, g.w, g.h = true, rel, sz.X/ppd, sz.Y/ppd
		case pointer.Drag:
			if g.dragging {
				d := rel.Sub(g.at)
				f.w, f.h = min(max(int(g.w-d.X/ppd+.5), floatMinW), 1600), min(max(int(g.h-d.Y/ppd+.5), floatMinH), 1200)
			}
		case pointer.Release, pointer.Cancel:
			if g.dragging {
				u.floatKeep()
			}
			g.dragging = false
		}
	}
	s := gtx.Dp(floatGrip)
	var p clip.Path // a small corner mark
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(float32(gtx.Dp(4)), float32(gtx.Dp(4))))
	p.LineTo(f32.Pt(float32(s-gtx.Dp(2)), float32(gtx.Dp(4))))
	p.LineTo(f32.Pt(float32(gtx.Dp(4)), float32(s-gtx.Dp(2))))
	p.Close()
	paint.FillShape(gtx.Ops, kit.CText3, clip.Outline{Path: p.End()}.Op())
	st := clip.Rect(image.Rect(0, 0, s, s)).Push(gtx.Ops)
	event.Op(gtx.Ops, g)
	pointer.CursorNorthWestResize.Add(gtx.Ops)
	st.Pop()
}

// floatHead is the card's compact header: the Desk agent, its status, and
// Stop, Start fresh, full window and close.
func (u *ui) floatHead(gtx layout.Context, c *kanban.Card, act *func()) layout.Dimensions {
	k := u.k
	id := c.ID
	ib := func(bid string, ico kit.IconPath, tip string, f func()) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d, ok := k.IconBtn(gtx, bid, ico, false)
			k.Tip(gtx, bid, d, tip, true)
			if ok {
				*act = f
			}
			return d
		})
	}
	kids := []layout.FlexChild{
		layout.Rigid(kit.Icon(16, kit.CAccText, kit.IcoSpark)), layout.Rigid(kit.HGap(8)),
		layout.Rigid(k.Lbl("Desk agent", 14, kit.CText, kit.Semi(kit.Sans))),
	}
	if sc, ok := statusColor[c.Status]; ok {
		kids = append(kids, layout.Rigid(kit.HGap(8)), layout.Rigid(k.Pill(statusName[c.Status], sc, kit.Mix(sc, kit.CPanel, .82))))
	}
	kids = append(kids, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, 0)}
	}))
	if c.Status == kanban.StatusWorking {
		kids = append(kids, ib("fStop", kit.IcoStop, "Stop its turn", func() { u.stop(id) }))
	}
	kids = append(kids,
		ib("pnFresh", kit.IcoReload, "Start a new conversation", u.deskForget),
		ib("fFull", kit.IcoSide, "Open full window", func() { u.floatExpand(id) }),
		ib("fClose", kit.IcoX, "Close (Esc, Ctrl+Shift+A)", u.floatClose))
	return layout.Inset{Top: 8, Bottom: 8, Left: 14, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	})
}

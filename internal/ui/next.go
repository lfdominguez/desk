package ui

import (
	"strings"

	"gioui.org/layout"

	"github.com/lfdominguez/desk/internal/ui/kit"
)

// nextBar offers, above card id's composer, what its Claude expects the
// user to send next (DESK-NEXT): Send it as is, Edit it in the box, or let
// it go. Anything the card is sent drops it (deliver).
func (u *ui) nextBar(gtx layout.Context, id, text string, act *func()) layout.Dimensions {
	k := u.k
	fg, face := kit.CText, kit.Sans
	if bang(text) != "" { // a command: as the box shows one
		fg, face = kit.COrange, kit.Mono
	}
	btn := func(bid string, kind kit.Kind, label string, do func()) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				d, ok := k.KBtn(gtx, bid+id, kind, label, "")
				if ok {
					*act = func() { delete(u.nextUp, id); do() }
				}
				return d
			})
		})
	}
	return layout.Inset{Top: 6, Left: 12, Right: 12}.Layout(gtx, kit.Boxed(kit.CPanelCard, kit.CLine, kit.RCard, layout.Inset{Top: 7, Bottom: 7, Left: 12, Right: 8}, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(k.Lbl("Suggested next", 12, kit.CText3, kit.Sans)),
			layout.Rigid(kit.HGap(10)),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return k.Label(gtx, text, 13, fg, face, 2) }),
			btn("nxSend", kit.Primary, "Send", func() { u.send(id, text) }),
			btn("nxEdit", kit.Secondary, "Edit", func() {
				t := text
				if mine := strings.TrimSpace(u.chatIn.Text()); mine != "" { // what the user typed stays
					t = mine + "\n" + text
				}
				u.chatIn.SetText(t)
				n := len([]rune(t))
				u.chatIn.SetCaret(n, n)
				u.chatFocus = true
			}),
			btn("nxDrop", kit.Ghost, "×", func() {}))
	}))
}

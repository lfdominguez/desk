package ui

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"gioui.org/layout"

	"github.com/lfdominguez/desk/internal/skills"
	"github.com/lfdominguez/desk/internal/ui/kit"
)

// skillsView is the skills by place, and the one picked read beside them.
func (u *ui) skillsView(gtx layout.Context) layout.Dimensions {
	k, s := u.k, &u.skl
	gtx.Constraints.Min = gtx.Constraints.Max
	kit.Fill(gtx, kit.CPane)
	gs := u.skillGroups()
	type item struct {
		g *skillGroup
		e *skillEntry
	}
	var items []item
	s.shown = s.shown[:0]
	for i := range gs {
		items = append(items, item{g: &gs[i]})
		if gs[i].folded {
			continue
		}
		for j := range gs[i].es {
			e := &gs[i].es[j]
			if p := s.list.Position; e.Path == s.cur && s.scroll && (len(items) <= p.First || len(items) >= p.First+p.Count-1) {
				s.list.ScrollTo(len(items) - 1) // the row over it kept in view
			}
			items = append(items, item{e: e})
			s.shown = append(s.shown, *e)
		}
	}
	s.scroll = false
	pv := u.skillAt(s.cur)
	var act func() // the buttons', run once all is drawn
	defer func() {
		if act != nil {
			act()
		}
	}()
	list := func(gtx layout.Context) layout.Dimensions {
		if len(items) == 0 {
			t := "No skills yet. Install one from a repository or a folder."
			switch {
			case !s.read:
				t = "Reading the skills…"
			case len(s.groups) > 0:
				t = "Nothing matches the search and filters."
			}
			return layout.N.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 40}.Layout(gtx, k.Lbl(t, 13, kit.CText3, kit.Sans))
			})
		}
		s.list.Axis = layout.Vertical
		return s.list.Layout(gtx, len(items), func(gtx layout.Context, n int) layout.Dimensions {
			if g := items[n].g; g != nil {
				return u.skillHead(gtx, g, n == 0, &act)
			}
			return u.skillRow(gtx, *items[n].e, &act)
		})
	}
	w := min(gtx.Constraints.Max.X-gtx.Dp(48), gtx.Dp(960))
	if pv != nil {
		w = gtx.Constraints.Max.X - gtx.Dp(48)
	}
	return layout.N.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(image.Pt(w, gtx.Constraints.Max.Y))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 16, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return u.skillBar(gtx, &act) })
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if pv == nil {
					return list(gtx)
				}
				return layout.Flex{}.Layout(gtx,
					layout.Flexed(1, list),
					layout.Rigid(kit.HGap(16)),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						pw := min(gtx.Dp(620), gtx.Constraints.Max.X*11/20)
						gtx.Constraints.Min.X, gtx.Constraints.Max.X = pw, pw
						return layout.Inset{Bottom: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return u.skillPreview(gtx, *pv, &act) })
					}))
			}))
	})
}

// skillBar is the chips (an organization's, or what is off) and Install.
func (u *ui) skillBar(gtx layout.Context, act *func()) layout.Dimensions {
	k, s := u.k, &u.skl
	names, vals := []string{"All"}, []string{""}
	for _, o := range u.orgList {
		names, vals = append(names, o), append(vals, o)
	}
	names, vals = append(names, "Turned off"), append(vals, skillsOff)
	cur := 0
	for i, v := range vals {
		if v == s.org {
			cur = i
		}
	}
	return layout.Flex{Alignment: layout.Start}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.W.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return u.choice(gtx, "skOrg", names, cur, noTint, func(i int) { *act = func() { s.org = vals[i]; s.ver++ } })
			})
		}),
		layout.Rigid(kit.HGap(12)),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d, ok := k.KBtn(gtx, "skInstall", kit.Primary, "Install skill", "")
			if ok {
				*act = func() { u.openSkillDialog("") }
			}
			return d
		}))
}

// skillHead is a place: its name and how many it has; a click folds it.
func (u *ui) skillHead(gtx layout.Context, g *skillGroup, first bool, act *func()) layout.Dimensions {
	k, s := u.k, &u.skl
	in := layout.Inset{Top: 12, Bottom: 2}
	if first {
		in.Top = 0
	}
	return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		d, ok := k.Button(gtx, "skGrp"+g.Dir, color.NRGBA{}, kit.CHover, kit.RCtl, layout.Inset{Top: 6, Bottom: 6, Left: 8, Right: 10}, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			ico := kit.IcoDown
			if g.folded {
				ico = kit.IcoRight
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(kit.Icon(12, kit.CText3, ico)), layout.Rigid(kit.HGap(8)),
				layout.Rigid(k.Lbl(g.Title, 13, kit.CText, kit.Semi(kit.Sans))), layout.Rigid(kit.HGap(8)),
				layout.Rigid(k.Lbl(fmt.Sprint(len(g.es)), 12, kit.CText3, kit.Mono)), layout.Rigid(kit.HGap(12)),
				layout.Flexed(1, k.LblFill(u.tilde(g.Dir), 11, kit.CText3, kit.Mono)))
		})
		if ok {
			dir, folded := g.Dir, !g.folded
			*act = func() {
				if s.open == nil {
					s.open = map[string]bool{}
				}
				s.open[dir] = folded
				s.ver++
			}
		}
		return d
	})
}

// skillTone words how e is turned on: nothing said when it is everywhere.
func (u *ui) skillTone(e skillEntry) (string, color.NRGBA) {
	off := len(u.skl.offIn(e))
	switch {
	case off == 0:
		return "", kit.CGreen
	case off == len(e.g.Orgs):
		return "off", kit.CIdle
	}
	return fmt.Sprintf("off in %d of %d", off, len(e.g.Orgs)), kit.COrange
}

// skillRow is one skill: whether it is on, its name and what it is for.
func (u *ui) skillRow(gtx layout.Context, e skillEntry, act *func()) layout.Dimensions {
	k := u.k
	bg := color.NRGBA{}
	if e.Path == u.skl.cur {
		bg = kit.CPanelCard
	}
	word, c := u.skillTone(e)
	name := kit.CText
	if word == "off" {
		name = kit.CText3
	}
	d, ok := k.Button(gtx, "sk"+e.Path, bg, kit.CHover, kit.RCtl, layout.Inset{Top: 7, Bottom: 7, Left: 10, Right: 10}, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		kids := []layout.FlexChild{
			layout.Rigid(kit.Dot(c)), layout.Rigid(kit.HGap(10)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = gtx.Constraints.Max.X * 3 / 5
				return k.Label(gtx, e.Name(), 13, name, kit.Medium(kit.Sans), 1)
			}), layout.Rigid(kit.HGap(12)),
			layout.Flexed(1, k.LblFill(e.Desc, 12, kit.CText3, kit.Sans)),
		}
		if e.Plugin {
			kids = append(kids, layout.Rigid(kit.HGap(10)), layout.Rigid(k.Lbl(plural(len(e.Holds), "skill", "skills"), 11, kit.CText3, kit.Sans)))
		}
		if word != "" {
			kids = append(kids, layout.Rigid(kit.HGap(10)), layout.Rigid(k.Lbl(word, 11, c, kit.Medium(kit.Sans))))
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	})
	if ok {
		*act = func() { u.skillShow(e) }
	}
	return d
}

// skillRuns is what a skill can run, a line each; none when it is only text.
func skillRuns(d skills.Detail) (out []string) {
	if n := len(d.Scripts); n > 0 {
		out = append(out, plural(n, "program in it", "programs in it")+": "+few(d.Scripts))
	}
	if n := len(d.Commands); n > 0 {
		out = append(out, plural(n, "command", "commands")+" run as it loads: "+few(d.Commands))
	}
	if d.Hooks {
		out = append(out, "Hooks: commands run around Claude's tools")
	}
	if len(d.Tools) > 0 {
		out = append(out, "Without asking you: "+few(d.Tools))
	}
	return out
}

// few is ss in a line: the first three, and how many more.
func few(ss []string) string {
	n := min(len(ss), 3)
	t := strings.Join(ss[:n], ", ")
	if more := len(ss) - n; more > 0 {
		t += fmt.Sprintf(" and %d more", more)
	}
	return t
}

// skillPreview is e read in place: what it is for, a switch per
// organization that has it, where it came from, what it can run, its text.
func (u *ui) skillPreview(gtx layout.Context, e skillEntry, act *func()) layout.Dimensions {
	k, s := u.k, &u.skl
	cap := func(t string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 16, Bottom: 6}.Layout(gtx, k.Lbl(t, 11, kit.CText3, kit.Semi(kit.Sans)))
		}
	}
	text := func(t string, c color.NRGBA) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return k.Label(gtx, t, 12, c, kit.Sans, 0) })
		}
	}
	btn := func(id string, kind kit.Kind, label, key string, f func()) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			d, ok := k.KBtn(gtx, id, kind, label, key)
			if ok {
				*act = f
			}
			return d
		}
	}
	ws := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return k.Label(gtx, e.Name(), 17, kit.CText, kit.Semi(kit.Sans), 0)
		},
		kit.VGap(4), text(e.g.Title, kit.CText3),
	}
	if e.Desc != "" {
		ws = append(ws, kit.VGap(8), func(gtx layout.Context) layout.Dimensions { return k.Label(gtx, e.Desc, 13, kit.CText2, kit.Sans, 6) })
	}
	var bs []layout.Widget
	if !e.Plugin {
		bs = append(bs, btn("skCopy", kit.Secondary, "Copy to…", "", func() { u.openSkillDialog(e.Path) }))
	}
	bs = append(bs, btn("skFolder", kit.Secondary, "Open folder", "", func() { openURL(e.Path) }))
	if !e.Plugin {
		bs = append(bs, btn("skRemove", kit.Danger, "Remove", "Del", func() { u.skillRemove(e) }))
	}
	ws = append(ws, kit.VGap(12), func(gtx layout.Context) layout.Dimensions { return kit.Wrap(gtx, 6, bs) }, cap("USED IN"))
	if e.Fixed {
		ws = append(ws, text("Always on: the organization's Claude account manages this plugin.", kit.CText2))
	} else {
		for _, o := range e.g.Orgs {
			ws = append(ws, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Inset{Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, k.LblFill(o, 13, kit.CText, kit.Sans)),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							on := !s.isOff(o, e.Key)
							d, ok := k.Switch(gtx, "skOn"+o, on)
							if ok {
								*act = func() { u.skillSet(e, o, on) }
							}
							return d
						}))
				})
			})
		}
		ws = append(ws, text("Only desk's Claudes, from their next start: your own terminal keeps every skill. The infra Claude and the Desk agent use none.", kit.CText3))
	}
	ws = append(ws, cap("FROM"))
	switch {
	case e.Source != nil:
		t := e.Source.From
		if e.Source.Path != "." {
			t += " · " + e.Source.Path
		}
		if e.Source.Commit != "" {
			t += " · " + e.Source.Commit[:min(7, len(e.Source.Commit))]
		}
		ws = append(ws, text(t, kit.CText2), text("Installed "+e.Source.At.Local().Format("Jan 2 2006"), kit.CText3))
	case e.Plugin:
		ws = append(ws, text(e.Key+", a Claude Code plugin: install and remove it with claude plugin", kit.CText2))
	default:
		ws = append(ws, text("Not installed by desk", kit.CText2))
	}
	if e.Link != "" {
		ws = append(ws, text("A link to "+u.tilde(e.Link), kit.CText3))
	}
	if e.Plugin {
		ws = append(ws, cap("ITS SKILLS"))
		for _, h := range e.Holds {
			ws = append(ws, text(h, kit.CText2))
		}
	} else if s.detErr != nil {
		ws = append(ws, cap("CAN RUN"), text("Not read: "+s.detErr.Error(), kit.CRed))
	} else {
		ws = append(ws, cap("CAN RUN"))
		runs := skillRuns(s.det)
		for _, r := range runs {
			ws = append(ws, text(r, kit.COrange))
		}
		if len(runs) == 0 {
			ws = append(ws, text("Nothing: it is only text for Claude", kit.CText2))
		}
		ws = append(ws, cap(skills.File), func(gtx layout.Context) layout.Dimensions { return u.markdown(gtx, "skBody"+e.Path, s.det.Body) })
	}
	return kit.Boxed(kit.CPanel, kit.CLine, kit.RCard, layout.UniformInset(0), func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = gtx.Constraints.Max
		s.prev.Axis = layout.Vertical
		return s.prev.Layout(gtx, len(ws), func(gtx layout.Context, i int) layout.Dimensions {
			in := layout.Inset{Left: 18, Right: 18}
			if i == 0 {
				in.Top = 16
			}
			if i == len(ws)-1 {
				in.Bottom = 16
			}
			return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return ws[i](gtx)
			})
		})
	})(gtx)
}

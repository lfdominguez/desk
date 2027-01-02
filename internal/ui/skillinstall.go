package ui

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"

	"github.com/lfdominguez/desk/internal/orgs"
	"github.com/lfdominguez/desk/internal/skills"
	"github.com/lfdominguez/desk/internal/ui/kit"
)

// Who gets an installed skill.
const (
	skillOneOrg = iota
	skillProject
	skillEverywhere
)

// skillInstall is the Install skill dialog: a source, the skills found in
// it to read and tick, and who gets them. Nothing is written, and nothing of
// the source runs, before Install.
type skillInstall struct {
	src   widget.Editor
	focus bool
	busy  string // what it is doing, "" nothing
	err   string
	got   *skills.Fetched
	tick  map[int]bool
	cur   int    // the skill read
	file  string // and which of its files
	lines []string
	where int
	org   string
	proj  string
	projs []string // org's folders
	done  bool     // closed: what comes back late is dropped
	gen   int      // bumped by every change, for sig

	list        widget.List // the body, in a window too short for it
	found, text layout.List
	act         func()
}

func (d *skillInstall) sig() string {
	if d == nil {
		return ""
	}
	return fmt.Sprint(d.gen, d.busy, d.err, d.cur, d.file, d.where, d.org, d.proj)
}

// fetchSkills is skills.Fetch; a var tests replace.
var fetchSkills = skills.Fetch

// openSkillDialog asks what to install; with from, a folder, it is read at once.
func (u *ui) openSkillDialog(from string) {
	d := &skillInstall{focus: true}
	d.src.SingleLine, d.src.Submit = true, true
	d.list.Axis, d.found.Axis, d.text.Axis = layout.Vertical, layout.Vertical, layout.Vertical
	for _, o := range []string{u.skl.org, u.lastOrg} {
		if d.org == "" && slices.Contains(u.orgList, o) {
			d.org = o
		}
	}
	if d.org == "" && len(u.orgList) > 0 {
		d.org = u.orgList[0]
	}
	if d.org == "" {
		d.where = skillEverywhere
	}
	d.projs = u.skillProjects(d.org)
	u.skl.dlg = d
	if from != "" {
		d.src.SetText(from)
		u.skillFetch(d)
	}
}

// skillProjects is org's folders, to install in one.
func (u *ui) skillProjects(org string) []string {
	if org == "" {
		return nil
	}
	return u.subdirs(orgs.Dir(u.root, org, ""))
}

func (u *ui) closeSkillDialog() {
	if d := u.skl.dlg; d != nil {
		d.done = true
		if d.busy == "" { // else its goroutine still reads it: it closes it
			d.got.Close()
		}
	}
	u.skl.dlg, u.blur = nil, true
}

// skillFetch reads the source typed.
func (u *ui) skillFetch(d *skillInstall) {
	if d.busy != "" {
		return
	}
	d.got.Close()
	d.got, d.tick, d.err = nil, map[int]bool{}, ""
	d.gen++
	r, err := skills.ParseRef(d.src.Text(), u.home)
	if err != nil {
		d.err = err.Error()
		return
	}
	d.busy = "Reading it…"
	if r.URL != "" {
		d.busy = "Fetching " + r.URL + "…"
	}
	go func() {
		got, err := fetchSkills(r)
		u.later(func() {
			if d.done {
				got.Close()
				return
			}
			d.busy = ""
			if err != nil {
				d.err = err.Error()
				return
			}
			d.got = got
			if len(got.Skills) == 1 && got.Skills[0].Err == nil {
				d.tick[0] = true
			}
			d.read(0, skills.File)
		})
	}()
}

// read shows file of the skill i.
func (d *skillInstall) read(i int, file string) {
	d.cur, d.file = i, file
	t := d.got.Skills[i].Read(file)
	if t == "" {
		t = "(empty, or not text)"
	}
	d.lines = strings.Split(unhide(t), "\n")
	d.text.Position = layout.Position{}
	d.gen++
}

// unhide is t as it is read, what wouldn't show told by its code: text hidden
// from the user would still reach Claude.
func unhide(t string) string {
	var b strings.Builder
	for _, r := range t {
		switch {
		case r == '\t':
			b.WriteString("    ")
		case r == '\n':
			b.WriteRune(r)
		case r == '\r', r == '\ufeff':
		case unicode.In(r, unicode.Cf, unicode.Cc, unicode.Co), unicode.Is(unicode.Variation_Selector, r) && r != '\ufe0f': // that one only makes an emoji colored
			fmt.Fprintf(&b, "<U+%04X>", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ticked is the skills to install.
func (d *skillInstall) ticked() (out []skills.Found) {
	if d.got == nil {
		return nil
	}
	for i, s := range d.got.Skills {
		if d.tick[i] {
			out = append(out, s)
		}
	}
	return out
}

// skillDo installs the ticked ones; those that fail stay ticked, with why.
func (u *ui) skillDo(d *skillInstall) {
	ss, dirs := d.ticked(), d.dests(u)
	if d.busy != "" || len(ss) == 0 || len(dirs) == 0 {
		return
	}
	d.busy, d.err = "Installing…", ""
	got := d.got
	go func() {
		var errs []error
		var in []string
		for _, s := range ss {
			if err := got.Install(s, dirs); err != nil {
				errs = append(errs, err)
			} else {
				in = append(in, s.Name)
			}
		}
		u.later(func() {
			d.busy = ""
			if len(in) > 0 {
				u.skillsRead()
				u.showToast("Installed "+few(in), false)
			}
			if d.done {
				got.Close()
				return
			}
			if err := errors.Join(errs...); err != nil {
				d.err = err.Error()
				for i, s := range got.Skills {
					if slices.Contains(in, s.Name) {
						d.tick[i] = false
					}
				}
				d.gen++
				return
			}
			u.skl.cur = filepath.Join(dirs[0], ss[0].Name)
			u.closeSkillDialog()
		})
	}()
}

// skillDialog draws it.
func (u *ui) skillDialog(gtx layout.Context) {
	d := u.skl.dlg
	if d == nil {
		return
	}
	k := u.k
	if d.focus {
		gtx.Execute(key.FocusCmd{Tag: &d.src})
		d.focus = false
	}
	for {
		ev, ok := d.src.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.SubmitEvent); ok {
			d.act = func() { u.skillFetch(d) }
		}
	}
	row := func(w layout.Widget) layout.FlexChild { return layout.Rigid(w) }
	note := func(t string, c color.NRGBA) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return k.Label(gtx, t, 12, c, kit.Sans, 0) })
		})
	}
	k.Modal(gtx, d, 60, 900, nil, func(gtx layout.Context) layout.Dimensions {
		body := func(gtx layout.Context) layout.Dimensions {
			kids := []layout.FlexChild{
				row(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Start}.Layout(gtx,
						layout.Rigid(iconTile(kit.IcoTools, kit.CAccText, kit.CPanelCard)), layout.Rigid(kit.HGap(12)),
						layout.Flexed(1, k.Title("Install skill", "Read it before you install it: a skill tells Claude what to do, and can run programs")))
				}),
				row(kit.VGap(16)), row(k.Caption("From")), row(kit.VGap(6)),
				row(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, k.Field(&d.src, "A GitHub link, owner/repo, a git address or a folder", 0)), layout.Rigid(kit.HGap(8)),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							dm, ok := k.KBtn(gtx, "skFetch", kit.Secondary, "Find skills", "↵")
							if ok {
								d.act = func() { u.skillFetch(d) }
							}
							return dm
						}))
				}),
			}
			if d.busy != "" {
				kids = append(kids, note(d.busy, kit.CText3))
			}
			if d.err != "" {
				kids = append(kids, note(d.err, kit.CRed))
			}
			if d.got != nil {
				kids = append(kids, row(kit.VGap(14)), row(func(gtx layout.Context) layout.Dimensions { return u.skillFound(gtx, d) }),
					row(kit.VGap(14)), row(k.Caption("Who gets it")), row(kit.VGap(6)), row(func(gtx layout.Context) layout.Dimensions { return u.skillWhere(gtx, d) }))
				var runs []string
				for _, s := range d.ticked() {
					for _, r := range skillRuns(s.Detail) {
						runs = append(runs, s.Name+" · "+r)
					}
				}
				if len(runs) > 0 {
					kids = append(kids, row(kit.VGap(14)), row(k.Caption("What it can run")))
					for _, r := range runs {
						kids = append(kids, note(r, kit.COrange))
					}
				}
			}
			return layout.Inset{Top: 20, Bottom: 18, Left: 20, Right: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
			})
		}
		foot := func(gtx layout.Context) layout.Dimensions {
			return dialogFoot(gtx, func(gtx layout.Context) layout.Dimensions {
				n := len(d.ticked())
				hint, label, kind := "Nothing is installed until you say so", "Install", kit.Secondary
				if n > 0 {
					label = "Install " + plural(n, "skill", "skills")
					if kind = kit.Primary; len(d.dests(u)) == 0 {
						hint, kind = "Pick the project first", kit.Secondary
					}
				} else if d.got != nil {
					hint = "Tick what to install"
				}
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, k.LblFill(hint, 12, kit.CText3, kit.Sans)),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						dm, ok := k.KBtn(gtx, "skCancel", kit.Ghost, "Cancel", "esc")
						if ok {
							d.act = u.closeSkillDialog
						}
						return dm
					}), layout.Rigid(kit.HGap(8)),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						dm, ok := k.KBtn(gtx, "skDo", kind, label, "")
						if ok {
							d.act = func() { u.skillDo(d) }
						}
						return dm
					}))
			})
		}
		return kit.Pinned(gtx, &d.list, body, foot)
	})
	if act := d.act; act != nil { // after drawing: it may close the dialog
		d.act = nil
		act()
	}
}

// skillFound is the skills found, to tick, beside the one being read.
func (u *ui) skillFound(gtx layout.Context, d *skillInstall) layout.Dimensions {
	k := u.k
	h := gtx.Dp(330)
	cur := d.got.Skills[d.cur]
	box := func(w layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = h, h
			return kit.Boxed(kit.CPane, kit.CLine, kit.RCtl, layout.UniformInset(6), func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				return w(gtx)
			})(gtx)
		}
	}
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(260), gtx.Dp(260)
			return box(func(gtx layout.Context) layout.Dimensions {
				return d.found.Layout(gtx, len(d.got.Skills), func(gtx layout.Context, i int) layout.Dimensions {
					s, on := d.got.Skills[i], d.tick[i]
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if s.Err != nil { // can't be ticked
								return layout.UniformInset(7).Layout(gtx, kit.Icon(16, kit.CRed, kit.IcoWarn))
							}
							return u.archBox(gtx, fmt.Sprint("skTick", i), on, func() {
								d.act = func() {
									d.tick[i] = !on
									if !on { // what is ticked is what is read
										d.read(i, skills.File)
									}
									d.gen++
								}
							})
						}),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							bg := color.NRGBA{}
							if i == d.cur {
								bg = kit.CPanelCard
							}
							dm, ok := k.Button(gtx, fmt.Sprint("skRead", i), bg, kit.CHover, kit.RCtl, layout.Inset{Top: 6, Bottom: 6, Left: 8, Right: 8}, k.LblFill(s.Name, 13, kit.CText, kit.Medium(kit.Sans)))
							if ok {
								d.act = func() { d.read(i, skills.File) }
							}
							return dm
						}))
				})
			})(gtx)
		}),
		layout.Rigid(kit.HGap(10)),
		layout.Flexed(1, box(func(gtx layout.Context) layout.Dimensions {
			if cur.Err != nil {
				return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return k.Label(gtx, "It can't be installed: "+cur.Err.Error(), 12, kit.CRed, kit.Sans, 0)
				})
			}
			var names []string
			at := 0
			for i, f := range cur.Files[:min(len(cur.Files), 40)] { // ponytail: the first 40 to pick from; a list when a skill has more worth reading
				if names = append(names, f.Rel); f.Rel == d.file {
					at = i
				}
			}
			if more := len(cur.Files) - len(names); more > 0 {
				names = append(names, fmt.Sprintf("and %d more", more))
			}
			// the files' chips scroll away with the text: many wouldn't leave room for it
			return d.text.Layout(gtx, len(d.lines)+1, func(gtx layout.Context, i int) layout.Dimensions {
				if i == 0 {
					return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return u.choice(gtx, "skFile", names, at, noTint, func(i int) {
							if i < len(cur.Files) && i < 40 {
								d.act = func() { d.read(d.cur, cur.Files[i].Rel) }
							}
						})
					})
				}
				return layout.Inset{Left: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return k.Label(gtx, d.lines[i-1]+" ", 12, kit.CText2, kit.Mono, 0)
				})
			})
		})))
}

// skillWhere picks who gets it, and says what that means.
func (u *ui) skillWhere(gtx layout.Context, d *skillInstall) layout.Dimensions {
	k := u.k
	set := func(f func()) { d.act = func() { f(); d.gen++ } }
	pick := func(id string, names []string, cur string, f func(string)) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return u.choice(gtx, id, names, slices.Index(names, cur), noTint, func(i int) { set(func() { f(names[i]) }) })
			})
		})
	}
	kids := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return u.choice(gtx, "skWhere", []string{"One organization", "One project", "Everywhere"}, d.where, noTint, func(i int) { set(func() { d.where = i }) })
	})}
	say := "Every organization: a copy in each Claude profile. Your own terminal's Claude gets it too."
	if d.where != skillEverywhere {
		kids = append(kids, pick("skTo", u.orgList, d.org, func(o string) { d.org, d.proj, d.projs = o, "", u.skillProjects(o) }))
		say = "Every card, workspace and lead of " + d.org + "."
	}
	if d.where == skillProject {
		kids = append(kids, pick("skProj", d.projs, d.proj, func(p string) { d.proj = p }))
		say = "The cards that work in that folder. Ones in a git worktree of their own get it once you commit it."
		if len(d.projs) == 0 {
			say = d.org + " has no folders to install it in."
		}
	}
	for _, dir := range d.dests(u) {
		say += "\n" + u.tilde(dir)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, append(kids, layout.Rigid(kit.VGap(6)),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return k.Label(gtx, say, 12, kit.CText3, kit.Sans, 0) }))...)
}

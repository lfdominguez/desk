package ui

import (
	"fmt"
	"image/color"
	"io"
	"runtime"
	"slices"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/widget"

	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/orgs"
	"github.com/lfdominguez/desk/internal/ui/kit"
)

// authStatus is claude.Status; tests replace it. Run checks every profile
// with it at start (never in tests or `desk demo`).
var authStatus = claude.Status

// clProfile is one Claude login desk runs sessions under: org is an
// organization using it ("" the default account), why what's wrong ("" fine).
type clProfile struct{ org, why string }

// claudeLogin is the Claude login check: each profile's state, by
// claude.Profile, and the dialog that helps sign in the ones that can't run.
type claudeLogin struct {
	profiles map[string]clProfile // nil until checked
	open     bool                 // the dialog shows
	how      int                  // the sign-in kind, an index in loginHows
	checking int                  // checks running
	list     widget.List
	act      func() // a button's action, run after the dialog is drawn
}

func (c *claudeLogin) sig() string {
	return fmt.Sprint(c.open, c.how, c.checking, clKeys(c.profiles, true))
}

// loginHows are `claude auth login`'s kinds of account.
var loginHows = []struct{ label, flag, hint string }{
	{"Claude subscription", "--claudeai", "Pro, Max, Team or Enterprise"},
	{"Anthropic Console", "--console", "API usage billing"},
	{"SSO", "--sso", "Your company's single sign-on"},
}

// installCmd is Claude Code's official install command for this OS.
var installCmd = map[bool]string{false: "curl -fsSL https://claude.ai/install.sh | bash", true: "irm https://claude.ai/install.ps1 | iex"}[runtime.GOOS == "windows"]

// clKeys lists ps's profiles, the default first, with their state when
// state (for sig).
func clKeys(ps map[string]clProfile, state bool) string {
	ks := make([]string, 0, len(ps))
	for k, p := range ps {
		if state {
			k += "=" + p.why
		}
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return strings.Join(ks, ";")
}

// clSorted is ps's keys, the default account first, then by name.
func clSorted(ps map[string]clProfile, need bool) []string {
	var ks []string
	for k, p := range ps {
		if !need || p.why != "" {
			ks = append(ks, k)
		}
	}
	slices.Sort(ks) // "" sorts first
	return ks
}

// authCheck asks every profile desk runs sessions under (the default
// account and each organization's own) whether it can run Claude, off the
// UI goroutine; with open, the dialog shows when one can't.
func (u *ui) authCheck(open bool) {
	who := map[string]string{"": ""}
	for _, org := range u.orgList {
		if k := claude.Profile(u.home, orgs.Account(u.root, org)); who[k] == "" {
			who[k] = org
		}
	}
	u.cl.checking++
	home := u.home
	go func() {
		got := map[string]clProfile{}
		for k, org := range who {
			got[k] = clProfile{org, authStatus(home, k)}
		}
		if got[""].why == claude.NotInstalled { // one claude for them all
			got = map[string]clProfile{"": got[""]}
		}
		u.later(func() {
			u.cl.checking--
			u.cl.profiles = got
			if len(clSorted(got, true)) == 0 {
				u.cl.open = false
			} else if open {
				u.cl.open = true
			}
		})
	}()
}

// authRecheck checks profile k again, after its sign-in: once none needs
// attention, the dialog closes.
func (u *ui) authRecheck(k string) {
	p, home := u.cl.profiles[k], u.home
	u.cl.checking++
	go func() {
		p.why = authStatus(home, k)
		u.later(func() {
			u.cl.checking--
			u.cl.profiles[k] = p // k came from them
			if len(clSorted(u.cl.profiles, true)) == 0 && u.cl.open {
				u.cl.open = false
				u.showToast("Claude is ready", false)
			}
		})
	}()
}

// authFailed marks org's profile failing when its session's error says
// the login did (claude.AuthFailed), and opens the dialog; once per failure.
func (u *ui) authFailed(org, msg string) {
	if !claude.AuthFailed(msg) {
		return
	}
	k := claude.Profile(u.home, orgs.Account(u.root, org))
	if u.cl.profiles[k].why != "" {
		return
	}
	if u.cl.profiles == nil {
		u.cl.profiles = map[string]clProfile{}
	}
	u.cl.profiles[k] = clProfile{org, claude.AuthError}
	u.cl.open = true
}

// clSignIn runs `claude auth login` for profile k in the dialog's terminal,
// with the kind of account picked; signed in, it checks k again.
func (u *ui) clSignIn(k string) {
	if u.login != nil {
		u.login.tt.t.Close()
		u.login = nil
	}
	u.signInWith(nil, u.cl.profiles[k].org, loginHows[u.cl.how].flag, func() { u.authRecheck(k) })
}

// clName is profile k's name as the dialog shows it.
func (u *ui) clName(k string) string { return u.accountName(u.cl.profiles[k].org) }

// claudeLoginChip is the toolbar's way back to the dialog after Later,
// while a profile still can't run Claude.
func (u *ui) claudeLoginChip(gtx layout.Context) layout.Dimensions {
	if u.cl.open || len(clSorted(u.cl.profiles, true)) == 0 {
		return layout.Dimensions{}
	}
	k := u.k
	d, clicked := k.Button(gtx, "tbClaudeLogin", kit.CPanelCard, kit.CHover, kit.RCtl, layout.Inset{Top: 5, Bottom: 5, Left: 10, Right: 10}, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(kit.Icon(13, kit.COrange, kit.IcoWarn)),
			layout.Rigid(kit.HGap(6)),
			layout.Rigid(k.Lbl("Claude login", 12, kit.CText, kit.Medium(kit.Sans))))
	})
	if clicked {
		u.cl.open = true
	}
	return layout.Inset{Right: 8}.Layout(gtx, func(layout.Context) layout.Dimensions { return d })
}

// claudeLoginDialog lists the profiles that can't run Claude and why, with
// a sign-in for each (or how to install claude), Later and Check again.
func (u *ui) claudeLoginDialog(gtx layout.Context) {
	c := &u.cl
	if !c.open {
		return
	}
	k := u.k
	need := clSorted(c.profiles, true)
	loggable := slices.ContainsFunc(need, func(n string) bool { return c.profiles[n].why != claude.NotInstalled })
	k.Modal(gtx, c, 100, 560, nil, func(gtx layout.Context) layout.Dimensions {
		body := func(gtx layout.Context) layout.Dimensions {
			kids := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Start}.Layout(gtx,
					layout.Rigid(iconTile(kit.IcoTerminal, kit.COrange, kit.CPanelCard)),
					layout.Rigid(kit.HGap(12)),
					layout.Flexed(1, k.Title("Set up Claude", "desk runs every session through Claude Code. These accounts can't run it yet.")))
			})}
			if loggable {
				kids = append(kids, layout.Rigid(kit.VGap(18)), layout.Rigid(k.Caption("Sign in with")), layout.Rigid(kit.VGap(6)),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						var ch []layout.FlexChild
						for i, h := range loginHows {
							kind := kit.Ghost
							if i == c.how {
								kind = kit.Secondary
							}
							ch = append(ch, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								d, ok := k.KBtn(gtx, "clHow"+h.flag, kind, h.label, "")
								if ok {
									c.how = i
								}
								return d
							}), layout.Rigid(kit.HGap(6)))
						}
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
					}),
					layout.Rigid(kit.VGap(4)), layout.Rigid(k.Lbl(loginHows[c.how].hint, 11, kit.CText3, kit.Sans)))
			}
			for _, n := range need {
				kids = append(kids, layout.Rigid(kit.VGap(14)), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.clRow(gtx, n) }))
			}
			return layout.Inset{Top: 20, Bottom: 18, Left: 20, Right: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
			})
		}
		foot := func(gtx layout.Context) layout.Dimensions {
			return dialogFoot(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, k.Lbl("Checked at start and when a session's login fails", 12, kit.CText3, kit.Sans)),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						d, ok := k.KBtn(gtx, "clLater", kit.Ghost, "Later", "esc")
						if ok {
							c.act = u.clLater
						}
						return d
					}), layout.Rigid(kit.HGap(8)), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						label := "Check again"
						if c.checking > 0 {
							label = "Checking…"
						}
						d, ok := k.KBtn(gtx, "clCheck", kit.Primary, label, "")
						if ok && c.checking == 0 {
							c.act = func() { u.authCheck(false) }
						}
						return d
					}))
			})
		}
		return kit.Pinned(gtx, &c.list, body, foot)
	})
	if act := c.act; act != nil { // after drawing: Later closes it
		c.act = nil
		act()
	}
}

// clLater closes the dialog; the toolbar's chip opens it again.
func (u *ui) clLater() { u.cl.open, u.blur = false, true }

// clRow is one profile in the dialog: its name and why, then its sign-in
// (Log in, or the running one), or how to install claude.
func (u *ui) clRow(gtx layout.Context, n string) layout.Dimensions {
	k, c, p := u.k, &u.cl, u.cl.profiles[n]
	name := u.clName(n)
	if p.why == claude.NotInstalled {
		name = "Claude Code"
	}
	head := layout.Flex{Alignment: layout.Middle}
	ch := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return head.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(k.Lbl(name, 13, kit.CText, kit.Semi(kit.Sans))), layout.Rigid(kit.HGap(8)),
					layout.Rigid(k.Pill(p.why, kit.COrange, kit.CPanelCard)))
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if p.why == claude.NotInstalled || u.login != nil && u.login.s == nil && u.login.org == p.org {
					return layout.Dimensions{}
				}
				d, ok := k.KBtn(gtx, "clLogin:"+n, kit.Primary, "Log in", "")
				if ok {
					c.act = func() { u.clSignIn(n) }
				}
				return d
			}))
	})}
	switch l := u.login; {
	case p.why == claude.NotInstalled:
		ch = append(ch, layout.Rigid(kit.VGap(8)),
			layout.Rigid(k.Lbl("desk didn't find claude on PATH nor in ~/.local/bin. Install it in a terminal, then Check again:", 12, kit.CText2, kit.Sans)),
			layout.Rigid(kit.VGap(6)), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return u.selText(gtx, "clInstall", installCmd, 12, kit.CAccText, kit.Mono, 2)
					}),
					layout.Rigid(kit.HGap(10)),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						d, ok := k.KBtn(gtx, "clCopy", kit.Secondary, "Copy", "")
						if ok {
							gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(installCmd))})
							u.showToast("Install command copied", false)
						}
						return d
					}))
			}))
	case l != nil && l.s == nil && l.org == p.org:
		ch = append(ch, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.signInBox(gtx, l) }))
	}
	return kit.Boxed(kit.CPane, kit.CLine, kit.RCard, layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 12}, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, ch...)
	})(gtx)
}

// cfgClaudeLogin is Settings → General's Claude login: each profile's
// state with Log in, or Check now before the first check.
func (u *ui) cfgClaudeLogin(gtx layout.Context) layout.Dimensions {
	k, d := u.k, u.cfg
	rows := []layout.FlexChild{layout.Rigid(k.Lbl("Claude login", 11, kit.CText3, kit.Semi(kit.Sans))), layout.Rigid(kit.VGap(6))}
	row := func(id, name, state string, tone color.NRGBA, btn string, act func()) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(k.Lbl(name, 13, kit.CText, kit.Sans)), layout.Rigid(kit.HGap(8)),
							layout.Rigid(k.Pill(state, tone, kit.CPanelCard)))
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						dim, ok := k.KBtn(gtx, id, kit.Secondary, btn, "")
						if ok {
							d.act = act
						}
						return dim
					}))
			})
		})
	}
	switch {
	case u.cl.checking > 0:
		rows = append(rows, layout.Rigid(k.Lbl("Checking…", 12, kit.CText3, kit.Sans)))
	case u.cl.profiles == nil:
		rows = append(rows, row("cfgClaudeCheck", "Not checked yet", "unknown", kit.CText3, "Check now", func() { u.authCheck(false) }))
	default:
		for _, n := range clSorted(u.cl.profiles, false) {
			p := u.cl.profiles[n]
			name := u.clName(n)
			if p.why == "" {
				rows = append(rows, row("cfgClaudeLogin:"+n, name, "signed in", kit.CGreen, "Log in", func() { u.cl.open = true; u.clSignIn(n) }))
				continue
			}
			if p.why == claude.NotInstalled {
				name = "Claude Code"
			}
			rows = append(rows, row("cfgClaudeLogin:"+n, name, p.why, kit.COrange, "Set up", func() { u.cl.open = true }))
		}
	}
	rows = append(rows, layout.Rigid(k.Lbl("The accounts desk runs Claude under: the default one, and each organization's own profile. Checked at start.", 11, kit.CText3, kit.Sans)))
	return layout.Inset{Bottom: 22}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
	})
}

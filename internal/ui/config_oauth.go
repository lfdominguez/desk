package ui

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/layout"

	"github.com/lfdominguez/desk/internal/links"
	"github.com/lfdominguez/desk/internal/ui/kit"
)

// githubClientID and gitlabClientID are the public client ids of desk's
// OAuth apps, for an account card's Sign in with GitHub/GitLab (the device
// flow: no secret ships). Empty, the button is off and says so.
// ponytail: empty until the publisher registers the apps and fills these in:
// GitHub, an OAuth App (Settings → Developer settings → OAuth Apps) with
// "Enable Device Flow" checked; GitLab, an application on gitlab.com (User
// settings → Applications) that is not confidential, with the device grant and the
// scopes api and read_user. Self-hosted servers need their own app, so
// sign-in is github.com's and gitlab.com's only.
var (
	githubClientID = ""
	gitlabClientID = ""
)

// oauthStart and oauthWait are the device flow's two calls; tests replace them.
var (
	oauthStart = func(ctx context.Context, o links.OAuth) (links.Device, error) { return o.Start(ctx) }
	oauthWait  = func(ctx context.Context, o links.OAuth, d links.Device) (string, error) { return o.Wait(ctx, d) }
)

// oauthRun is a sign-in under way for account e: its code once the
// provider gave one, or why it failed. Changed on the UI goroutine only.
type oauthRun struct {
	e      *cfgEntry
	name   string // GitHub, GitLab
	dev    links.Device
	err    string
	cancel context.CancelFunc
}

func (r *oauthRun) sig() string {
	if r == nil {
		return ""
	}
	return fmt.Sprintf(" oauth %p %s %s", r.e, r.dev.User, r.err)
}

func (r *oauthRun) stop() {
	if r != nil {
		r.cancel()
	}
}

// tokenPage is where e's service makes a token, with the scopes desk needs
// already picked where the page takes them; "" for kinds without one.
func tokenPage(e *cfgEntry) string {
	switch e.kind {
	case "github":
		return "https://" + cmp.Or(e.text("host"), "github.com") + "/settings/tokens/new?scopes=repo,read:org&description=desk"
	case "gitlab":
		return strings.TrimRight(cmp.Or(e.text("url"), "https://gitlab.com"), "/") + "/-/user_settings/personal_access_tokens?name=desk&scopes=api,read_user"
	case "linear":
		return "https://linear.app/settings/account/security"
	case "jira", "bitbucket": // Bitbucket's API tokens are Atlassian account tokens too
		return "https://id.atlassian.com/manage-profile/security/api-tokens"
	}
	return ""
}

// oauthFor is e's device flow and the provider's name; why says why it
// can't run here ("" when it can), and ok is false for kinds without one.
func oauthFor(e *cfgEntry) (o links.OAuth, name, why string, ok bool) {
	off := "OAuth isn't set up in this build: create a token instead"
	switch e.kind {
	case "github":
		host := e.text("host")
		o, name = links.GitHubOAuth("", githubClientID), "GitHub"
		switch {
		case githubClientID == "":
			why = off
		case host != "" && host != "github.com":
			why = "Sign-in is github.com's only: create a token on your server instead"
		}
		return o, name, why, true
	case "gitlab":
		url := strings.TrimRight(e.text("url"), "/")
		o, name = links.GitLabOAuth("", gitlabClientID), "GitLab"
		switch {
		case gitlabClientID == "":
			why = off
		case url != "" && url != "https://gitlab.com":
			why = "Sign-in is gitlab.com's only: create a token on your server instead"
		}
		return o, name, why, true
	}
	return o, "", "", false
}

// oauthSignIn runs o's device flow for e: the code shows on the card while
// desk polls; the token lands in e's own token field (In desk.toml, as a
// pasted one would), kept once the settings are saved.
func (u *ui) oauthSignIn(d *cfgDialog, e *cfgEntry, o links.OAuth, name string) {
	d.oauth.stop()
	ctx, cancel := context.WithCancel(context.Background())
	r := &oauthRun{e: e, name: name, cancel: cancel}
	d.oauth = r
	go func() {
		dev, err := oauthStart(ctx, o)
		if err == nil {
			u.later(func() { r.dev = dev })
			var tok string
			if tok, err = oauthWait(ctx, o, dev); err == nil {
				u.later(func() {
					e.src["."] = srcFile
					e.ed("..token").SetText(tok) // the account's own secret (".")'s token key
					if d.oauth == r {
						d.oauth = nil
					}
					u.showToast("Signed in with "+name+": Save keeps the token", false)
				})
				return
			}
		}
		if ctx.Err() == nil {
			u.later(func() { r.err = err.Error() })
		}
	}()
}

// cfgTokenHelp is under an account's token: Create token (the service's
// page), Sign in with GitHub/GitLab, and a sign-in's code while it runs.
func (u *ui) cfgTokenHelp(gtx layout.Context, id string, e *cfgEntry) layout.Dimensions {
	k, d := u.k, u.cfg
	page := tokenPage(e)
	o, name, why, ok := oauthFor(e)
	if page == "" && !ok {
		return layout.Dimensions{}
	}
	var btns []layout.FlexChild
	if page != "" {
		btns = append(btns, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			dim, clicked := k.KBtn(gtx, id+"tokpage", kit.Ghost, "Create token ↗", "")
			k.Tip(gtx, id+"tokpage", dim, page, false)
			if clicked {
				openURL(page)
			}
			return dim
		}), layout.Rigid(kit.HGap(6)))
	}
	if ok {
		btns = append(btns, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			bid := id + "oauth"
			if why != "" { // dimmed but hoverable, so its tooltip says why
				dim, _ := k.RimButton(gtx, bid, kit.CPanelCard, kit.CPanelCard, kit.CBtnRim, kit.RCtl, layout.Inset{Top: 6, Bottom: 6, Left: 12, Right: 12}, k.Lbl("Sign in with "+name, 12, kit.CText3, kit.Semi(kit.Sans)))
				k.Tip(gtx, bid, dim, why, false)
				return dim
			}
			dim, clicked := k.KBtn(gtx, bid, kit.Secondary, "Sign in with "+name, "")
			if clicked {
				d.act = func() { u.oauthSignIn(d, e, o, name) }
			}
			return dim
		}), layout.Rigid(kit.HGap(4)), layout.Rigid(u.cfgHelpBtn("accounts.sign-in")))
	}
	kids := []layout.FlexChild{layout.Rigid(kit.VGap(8)), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, btns...)
	})}
	if r := d.oauth; r != nil && r.e == e {
		kids = append(kids, layout.Rigid(kit.VGap(8)), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.oauthBox(gtx, id, r) }))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}

// oauthBox is a sign-in's state: asking, the code to enter with Copy and
// Open, or what went wrong; Cancel ends it.
func (u *ui) oauthBox(gtx layout.Context, id string, r *oauthRun) layout.Dimensions {
	k, d := u.k, u.cfg
	cancel := func(label string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			dim, ok := k.KBtn(gtx, id+"oauthx", kit.Ghost, label, "")
			if ok {
				d.act = func() {
					r.stop()
					if d.oauth == r {
						d.oauth = nil
					}
				}
			}
			return dim
		})
	}
	var kids []layout.FlexChild
	switch {
	case r.err != "":
		kids = append(kids, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return k.Label(gtx, "Sign-in with "+r.name+" failed: "+r.err, 12, kit.CRedText, kit.Sans, 0)
		}), cancel("Close"))
	case r.dev.User == "":
		kids = append(kids, layout.Flexed(1, k.Lbl("Asking "+r.name+" for a code…", 12, kit.CText3, kit.Sans)), cancel("Cancel"))
	default:
		url := cmp.Or(r.dev.Complete, r.dev.URL)
		kids = append(kids,
			layout.Rigid(k.Lbl(r.dev.User, 22, kit.CText, kit.Bold(kit.Mono))),
			layout.Rigid(kit.HGap(12)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				dim, ok := k.KBtn(gtx, id+"oauthcopy", kit.Secondary, "Copy", "")
				if ok {
					gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(r.dev.User))})
					u.showToast("Code copied", false)
				}
				return dim
			}),
			layout.Rigid(kit.HGap(6)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				dim, ok := k.KBtn(gtx, id+"oauthopen", kit.Primary, "Open "+r.name, "")
				if ok {
					openURL(url)
				}
				return dim
			}),
			layout.Rigid(kit.HGap(12)),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return k.Label(gtx, "Enter the code at "+r.dev.URL+"; desk waits for it, then fills the token in.", 12, kit.CText3, kit.Sans, 0)
			}),
			cancel("Cancel"))
	}
	return kit.Boxed(kit.CPane, kit.CLine, kit.RCard, layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 12}, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
	})(gtx)
}

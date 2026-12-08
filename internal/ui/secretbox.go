package ui

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"

	"github.com/lfdominguez/desk/internal/links"
	"github.com/lfdominguez/desk/internal/ui/kit"
)

// secret_ask: the Desk agent has the user type a token into a masked box in
// its session (full window or floating card) and desk saves it where it
// belongs, as Settings' "In desk.toml" does, so the secret never passes
// through Claude: its tool call waits for the box and hears only saved or
// cancelled.

// secretWait is how long a secret_ask waits for the box before it gives up.
var secretWait = 15 * time.Minute

// secretAccounts are the desk.toml accounts whose own table holds a secret.
var secretAccounts = []string{"github", "gitlab", "jira", "linear", "bitbucket", "nagios", "provider", "metrics"}

// secretBox is an open secret_ask: where its secret goes, the masked field,
// and a sign-in under way. Changed on the UI goroutine only.
type secretBox struct {
	org, key, label string
	ed              widget.Editor
	show            bool   // the secret shows as typed
	err             string // why the last save failed
	focus           bool   // focus the field on the next frame
	page            string // Create token's page, "" none
	oauth           links.OAuth
	oname           string // the sign-in's provider, "" none in this build or for this account
	dev             links.Device
	oerr            string
	cancel          context.CancelFunc // the sign-in's
	done            chan string        // what the tool call says: saved or cancelled
}

func (s *secretBox) sig() string {
	if s == nil {
		return ""
	}
	return fmt.Sprintf("secret %p %v %s %s %s %d", s, s.show, s.err, s.dev.User, s.oerr, s.ed.Len())
}

// secretTarget checks key, in org's file ("" settings.toml), is a table
// desk keeps a secret in (its token key).
func secretTarget(org, key string) error {
	segs := strings.Split(strings.TrimSpace(key), ".")
	num := func(s string) bool { _, err := strconv.Atoi(s); return err == nil }
	var ok bool
	switch {
	case org == "":
		ok = key == "telegram" || key == "telegram.api_hash"
	case len(segs) == 2:
		ok = slices.Contains(secretAccounts, segs[0]) && num(segs[1])
	case len(segs) == 3:
		ok = segs[0] == "vault" && num(segs[1]) && (segs[2] == "password" || segs[2] == "client_secret")
	}
	if !ok {
		if org == "" {
			return fmt.Errorf("key %q: settings.toml keeps secrets in telegram (the bot token) and telegram.api_hash", key)
		}
		return fmt.Errorf("key %q: an account (%s.N) or a vault's password (vault.N.password)", key, strings.Join(secretAccounts, ".N, "))
	}
	return nil
}

// secretAsk is secret_ask, off the UI goroutine: the box opens in the Desk
// agent's session and the call waits for the user's Save or Cancel.
func (u *ui) secretAsk(a deskArgs) (string, error) {
	s, err := onBoard(u, func() (*secretBox, error) {
		org, err := u.deskOrg(a.Org, false)
		if err != nil {
			return nil, err
		}
		if err := secretTarget(org, a.Key); err != nil {
			return nil, err
		}
		if u.phone != nil && u.phone.gnAsked {
			return nil, errors.New("the user is on their phone: secrets are typed in desk's window only, never in a chat. Tell them to ask you again from the Desk agent in desk's window")
		}
		if u.secret != nil {
			return nil, errors.New("a secret box is open already: wait for the user to save or cancel it")
		}
		s := u.newSecretBox(org, strings.TrimSpace(a.Key), cmp.Or(strings.TrimSpace(a.Label), "Secret"))
		u.secret = s
		if id := u.deskCard(); !u.float.open && u.view != "sess:"+id && u.panel != id {
			u.floatToggle()
		}
		return s, nil
	})
	if err != nil {
		return "", err
	}
	select {
	case r := <-s.done:
		return r, nil
	case <-time.After(secretWait):
		onBoard(u, func() (bool, error) {
			if u.secret == s {
				u.secretEnd("")
			}
			return true, nil
		})
		return "No answer: the box was closed after waiting. Nothing was saved.", nil
	}
}

// newSecretBox is the box for key in org's file, with Create token and a
// sign-in where the account's kind has them.
func (u *ui) newSecretBox(org, key, label string) *secretBox {
	s := &secretBox{org: org, key: key, label: label, focus: true, done: make(chan string, 1)}
	s.ed.SingleLine, s.ed.Submit = true, true
	kind, _, _ := strings.Cut(key, ".")
	if org == "" {
		return s
	}
	e := &cfgEntry{kind: kind, eds: map[string]*widget.Editor{}}
	if _, raw, err := u.configFile(org); err == nil { // its host or url, for the page and the sign-in
		if l, ok := raw[kind].([]map[string]any); ok {
			if i, _ := strconv.Atoi(strings.TrimPrefix(key, kind+".")); i < len(l) {
				for _, f := range []string{"host", "url"} {
					if v, ok := l[i][f].(string); ok {
						e.ed(f).SetText(v)
					}
				}
			}
		}
	}
	s.page = tokenPage(e)
	if o, name, why, ok := oauthFor(e); ok && why == "" {
		s.oauth, s.oname = o, name
	}
	return s
}

// secretSave writes value as the token of s's table, its other sources
// removed, as Settings' Save does for "In desk.toml", then takes the file in.
func (u *ui) secretSave(s *secretBox, value string) error {
	_, raw, err := u.configFile(s.org)
	if err != nil {
		return err
	}
	segs := strings.Split(s.key, ".")
	var n any = raw
	for _, keys := range srcKeys {
		for _, k := range keys {
			if m, err := setIn(n, append(slices.Clone(segs), k), nil, true); err == nil {
				n = m
			}
		}
	}
	if n, err = setIn(n, append(segs, "token"), value, false); err != nil {
		return err
	}
	return u.configSave(s.org, n.(map[string]any))
}

// secretSubmit is the box's Save: the secret saved and the box closed, or
// why not under the field.
func (u *ui) secretSubmit() {
	s := u.secret
	v := strings.TrimSpace(s.ed.Text())
	if v == "" {
		return
	}
	if err := u.secretSave(s, v); err != nil {
		s.err = firstLine(err.Error())
		return
	}
	u.showToast("Saved "+s.label, false)
	u.secretEnd("Saved: the user typed it and desk saved it as " + s.key + "'s token. Check with setup_status.")
}

// secretEnd closes the box with what the tool call says ("" cancelled).
func (u *ui) secretEnd(said string) {
	s := u.secret
	if s == nil {
		return
	}
	if s.cancel != nil {
		s.cancel()
	}
	s.ed.SetText("")
	u.secret, u.blur = nil, true
	s.done <- cmp.Or(said, "Cancelled: the user closed the box. Nothing was saved.")
}

// secretSignIn runs the device flow for s: its code shows in the box, the
// token it gives is saved as a typed one would be.
func (u *ui) secretSignIn(s *secretBox) {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel, s.oerr = cancel, ""
	go func() {
		dev, err := oauthStart(ctx, s.oauth)
		if err == nil {
			u.later(func() { s.dev = dev })
			var tok string
			if tok, err = oauthWait(ctx, s.oauth, dev); err == nil {
				u.later(func() {
					if u.secret != s {
						return
					}
					if err := u.secretSave(s, tok); err != nil {
						s.oerr = firstLine(err.Error())
						return
					}
					u.showToast("Signed in with "+s.oname, false)
					u.secretEnd("Saved: the user signed in with " + s.oname + " and desk saved the token as " + s.key + "'s. Check with setup_status.")
				})
				return
			}
		}
		if ctx.Err() == nil {
			u.later(func() { s.oerr = err.Error() })
		}
	}()
}

// secretView is the open box, docked above the Desk agent's message box:
// what to type, the masked field with Show, Create token and the sign-in,
// Cancel and Save.
func (u *ui) secretView(gtx layout.Context, s *secretBox, act *func()) layout.Dimensions {
	for {
		ev, ok := s.ed.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.SubmitEvent); ok {
			*act = u.secretSubmit
		}
	}
	if s.focus {
		s.focus = false
		gtx.Execute(key.FocusCmd{Tag: &s.ed})
	}
	s.ed.Mask = map[bool]rune{false: '•'}[s.show]
	k := u.k
	btn := func(bid string, kind kit.Kind, label, cap string, run func()) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d, ok := k.KBtn(gtx, bid, kind, label, cap)
			if ok {
				*act = run
			}
			return d
		})
	}
	where := s.key + "'s token in desk's settings.toml"
	if s.org != "" {
		where = s.key + "'s token in " + s.org + "'s desk.toml"
	}
	kids := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(kit.Icon(15, kit.CAccText, kit.IcoLock)), layout.Rigid(kit.HGap(8)),
				layout.Flexed(1, k.LblFill(s.label, 13, kit.CText, kit.Bold(kit.Sans))))
		}),
		layout.Rigid(kit.VGap(4)),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return k.Label(gtx, "Paste it here: desk saves it itself, as "+where+" (readable by you only). Claude never sees it.", 12, kit.CText3, kit.Sans, 0)
		}),
		layout.Rigid(kit.VGap(8)),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, k.Field(&s.ed, "", 0)), layout.Rigid(kit.HGap(6)),
				btn("secShow", kit.Ghost, map[bool]string{false: "Show", true: "Hide"}[s.show], "", func() { s.show = !s.show }))
		}),
	}
	if s.err != "" {
		kids = append(kids, layout.Rigid(kit.VGap(6)), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return k.Label(gtx, "Not saved: "+s.err, 12, kit.CRedText, kit.Sans, 3)
		}))
	}
	if s.dev.User != "" || s.oerr != "" {
		text := "Enter " + s.dev.User + " at " + s.dev.URL + "; desk waits for it, then saves the token."
		if s.oerr != "" {
			text = "Sign-in with " + s.oname + " failed: " + s.oerr
		}
		kids = append(kids, layout.Rigid(kit.VGap(6)), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return k.Label(gtx, text, 12, kit.CText2, kit.Sans, 0)
		}))
	}
	row := []layout.FlexChild{}
	if s.page != "" {
		row = append(row, btn("secPage", kit.Ghost, "Create token ↗", "", func() { openURL(s.page) }), layout.Rigid(kit.HGap(6)))
	}
	if s.oname != "" {
		label, run := "Sign in with "+s.oname, func() { u.secretSignIn(s) }
		if s.dev.User != "" {
			label, run = "Open "+s.oname, func() { openURL(cmp.Or(s.dev.Complete, s.dev.URL)) }
		}
		row = append(row, btn("secOAuth", kit.Secondary, label, "", run))
	}
	row = append(row, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, 0)}
	}),
		btn("secCancel", kit.Ghost, "Cancel", "", func() { u.secretEnd("") }), layout.Rigid(kit.HGap(6)),
		btn("secSave", kit.Primary, "Save", "↵", u.secretSubmit))
	kids = append(kids, layout.Rigid(kit.VGap(10)), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, row...)
	}))
	return layout.Inset{Top: 10, Left: 12, Right: 12}.Layout(gtx, kit.Boxed(kit.CPanel, kit.Mix(kit.CAcc, kit.CPanel, .5), kit.RSheet,
		layout.Inset{Top: 12, Bottom: 12, Left: 16, Right: 12}, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		}))
}

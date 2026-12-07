package links

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OAuth is a provider's OAuth 2.0 device authorization grant (RFC 8628):
// a desktop app signs in with a public client id, no secret and no
// redirect. GitHub and GitLab have it; Jira's OAuth (3LO) is code grant
// only and needs the app's secret, so desk can't ship it; Linear's has
// PKCE, which needs a browser redirect back to desk (a loopback server),
// not built: a personal API key does the same.
type OAuth struct {
	DeviceURL, TokenURL string
	ClientID, Scope     string // Scope space separated
}

// GitHubOAuth is host's (github.com when "") device flow, with the scopes
// desk's calls need: repo (issues, pull requests, Actions' runs and logs)
// and read:org (an organization's repositories).
func GitHubOAuth(host, clientID string) OAuth {
	base := "https://" + cmp.Or(host, "github.com")
	return OAuth{base + "/login/device/code", base + "/login/oauth/access_token", clientID, "repo read:org"}
}

// GitLabOAuth is base's (https://gitlab.com when "") device flow, with api
// (issues, merge requests, pipelines) and read_user.
func GitLabOAuth(base, clientID string) OAuth {
	base = strings.TrimRight(cmp.Or(base, "https://gitlab.com"), "/")
	return OAuth{base + "/oauth/authorize_device", base + "/oauth/token", clientID, "api read_user"}
}

// Device is a sign-in under way: the code the user types at URL.
type Device struct {
	Code     string `json:"device_code"`
	User     string `json:"user_code"`
	URL      string `json:"verification_uri"`
	Complete string `json:"verification_uri_complete"` // URL with the code in it, when the provider gives one
	Expires  int    `json:"expires_in"`
	Interval int    `json:"interval"`
}

// ErrExpired and ErrDenied end a sign-in the user didn't finish.
var (
	ErrExpired = errors.New("the code expired before it was entered: sign in again")
	ErrDenied  = errors.New("sign-in was cancelled")
)

// devSleep waits between polls; tests replace it so no test sleeps.
var devSleep = func(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// devReply is both endpoints' answer: a code, a token or an error.
type devReply struct {
	Device
	Token    string `json:"access_token"`
	Error    string `json:"error"`
	Describe string `json:"error_description"`
}

// post sends form to u and decodes the JSON reply, whatever its status:
// the token endpoint says "pending" as a 400 (GitLab) or a 200 (GitHub).
func post(ctx context.Context, u string, form url.Values) (devReply, error) {
	var r devReply
	req, err := http.NewRequestWithContext(ctx, "POST", u, strings.NewReader(form.Encode()))
	if err != nil {
		return r, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json") // GitHub answers a form without it
	res, err := client.Do(req)
	if err != nil {
		return r, err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<16))
	if json.Unmarshal(b, &r) != nil || (r.Error == "" && res.StatusCode/100 != 2) {
		return r, fmt.Errorf("%s: %s %s", req.URL.Host, res.Status, strings.TrimSpace(string(b[:min(len(b), 300)])))
	}
	return r, nil
}

// Start asks for a device code.
func (o OAuth) Start(ctx context.Context) (Device, error) {
	r, err := post(ctx, o.DeviceURL, url.Values{"client_id": {o.ClientID}, "scope": {o.Scope}})
	switch {
	case err != nil:
		return Device{}, err
	case r.Error != "":
		return Device{}, fmt.Errorf("%s: %s", r.Error, r.Describe)
	case r.Code == "" || r.User == "" || r.URL == "":
		return Device{}, errors.New("the provider sent no device code")
	}
	return r.Device, nil
}

// Wait polls for the token until the user enters d's code, keeping to the
// interval it asks for (5 s more on each slow_down), until it expires.
func (o OAuth) Wait(ctx context.Context, d Device) (string, error) {
	every := time.Duration(cmp.Or(d.Interval, 5)) * time.Second
	form := url.Values{"client_id": {o.ClientID}, "device_code": {d.Code}, "grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}}
	for {
		if err := devSleep(ctx, every); err != nil {
			return "", err
		}
		r, err := post(ctx, o.TokenURL, form)
		if err != nil {
			return "", err
		}
		switch r.Error {
		case "":
			if r.Token == "" {
				return "", errors.New("the provider sent no token")
			}
			return r.Token, nil
		case "authorization_pending":
		case "slow_down":
			every = max(every+5*time.Second, time.Duration(r.Interval)*time.Second)
		case "expired_token":
			return "", ErrExpired
		case "access_denied":
			return "", ErrDenied
		default:
			return "", fmt.Errorf("%s: %s", r.Error, r.Describe)
		}
	}
}

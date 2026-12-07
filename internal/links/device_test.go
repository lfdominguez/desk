package links

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// deviceServer answers the device endpoint, then the token endpoint with
// replies in turn (status code and body).
func deviceServer(t *testing.T, replies ...string) (OAuth, *[]time.Duration) {
	t.Helper()
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Header.Get("Accept") != "application/json" || r.Form.Get("client_id") != "cid" {
			t.Errorf("request %s %v %v", r.URL.Path, r.Header, r.Form)
		}
		if r.URL.Path == "/oauth/authorize_device" {
			if r.Form.Get("scope") != "api read_user" {
				t.Errorf("scope %q", r.Form.Get("scope"))
			}
			fmt.Fprint(w, `{"device_code":"dc","user_code":"ABCD-1234","verification_uri":"https://gitlab.example.com/oauth/device","expires_in":300,"interval":2}`)
			return
		}
		if r.Form.Get("device_code") != "dc" || r.Form.Get("grant_type") != "urn:ietf:params:oauth:grant-type:device_code" {
			t.Errorf("token form %v", r.Form)
		}
		code, body, _ := strings.Cut(replies[n], " ")
		n++
		var c int
		fmt.Sscan(code, &c)
		w.WriteHeader(c)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	var slept []time.Duration
	old := devSleep
	devSleep = func(_ context.Context, d time.Duration) error { slept = append(slept, d); return nil }
	t.Cleanup(func() { devSleep = old })
	return GitLabOAuth(srv.URL, "cid"), &slept
}

// TestDeviceFlow: pending, then slow_down (5 s more), then the token.
func TestDeviceFlow(t *testing.T) {
	o, slept := deviceServer(t, `400 {"error":"authorization_pending"}`, `400 {"error":"slow_down"}`, `200 {"access_token":"tok","token_type":"bearer"}`)
	d, err := o.Start(context.Background())
	if err != nil || d.User != "ABCD-1234" || d.URL == "" {
		t.Fatalf("Start = %+v, %v", d, err)
	}
	tok, err := o.Wait(context.Background(), d)
	if err != nil || tok != "tok" {
		t.Fatalf("Wait = %q, %v", tok, err)
	}
	if want := []time.Duration{2 * time.Second, 2 * time.Second, 7 * time.Second}; !slices.Equal(*slept, want) {
		t.Errorf("waited %v, want %v", *slept, want)
	}
}

// TestDeviceFlowEnds: an expired code, a cancelled sign-in, another error.
func TestDeviceFlowEnds(t *testing.T) {
	for reply, want := range map[string]error{
		`400 {"error":"expired_token"}`: ErrExpired,
		`200 {"error":"access_denied"}`: ErrDenied,
	} {
		o, _ := deviceServer(t, reply)
		if _, err := o.Wait(context.Background(), Device{Code: "dc"}); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", reply, err, want)
		}
	}
	o, _ := deviceServer(t, `200 {"error":"device_flow_disabled","error_description":"off"}`)
	if _, err := o.Wait(context.Background(), Device{Code: "dc"}); err == nil || !strings.Contains(err.Error(), "device_flow_disabled") {
		t.Errorf("disabled: %v", err)
	}
	o, _ = deviceServer(t, `500 oops`)
	if _, err := o.Wait(context.Background(), Device{Code: "dc"}); err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("500: %v", err)
	}
	o, _ = deviceServer(t, `200 {}`)
	if _, err := o.Wait(context.Background(), Device{Code: "dc"}); err == nil {
		t.Error("no token: no error")
	}
}

// TestDeviceStartErrors: a refused client, a reply without a code, a dead
// server; a cancelled wait ends.
func TestDeviceStartErrors(t *testing.T) {
	for _, body := range []string{`{"error":"invalid_client","error_description":"no"}`, `{}`, `nope`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
		if _, err := GitLabOAuth(srv.URL, "cid").Start(context.Background()); err == nil {
			t.Errorf("%s: no error", body)
		}
		srv.Close()
	}
	if _, err := (OAuth{DeviceURL: "http://127.0.0.1:1/x"}).Start(context.Background()); err == nil {
		t.Error("dead server: no error")
	}
	if _, err := (OAuth{DeviceURL: "::"}).Start(context.Background()); err == nil {
		t.Error("bad URL: no error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (OAuth{TokenURL: "http://127.0.0.1:1/x"}).Wait(ctx, Device{}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
	old := devSleep
	devSleep = func(context.Context, time.Duration) error { return nil }
	defer func() { devSleep = old }()
	if _, err := (OAuth{TokenURL: "::"}).Wait(context.Background(), Device{}); err == nil {
		t.Error("bad token URL: no error")
	}
	g := GitHubOAuth("", "x")
	if g.DeviceURL != "https://github.com/login/device/code" || g.TokenURL != "https://github.com/login/oauth/access_token" || g.Scope != "repo read:org" {
		t.Errorf("GitHub %+v", g)
	}
	if g := GitHubOAuth("ghe.example.com", "x"); !strings.HasPrefix(g.DeviceURL, "https://ghe.example.com/") {
		t.Errorf("Enterprise %+v", g)
	}
}

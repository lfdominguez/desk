package ui

import (
	"os"
	"strings"
	"testing"

	"github.com/lfdominguez/desk/internal/orgs"
)

// TestConfigKeepLogin: an org page's "Show the server's login message"
// reads clear_login = false, counts as a change when flipped, and Save
// writes clear_login = false (on) or drops the key (off), the other keys kept.
func TestConfigKeepLogin(t *testing.T) {
	for _, tc := range []struct{ file, want string }{
		{"record = false\n", "clear_login = false"},   // off → on
		{"record = false\nclear_login = false\n", ""}, // on → off: the key goes
		{"record = false\nclear_login = true\n", "clear_login = false"},
	} {
		h := newHarness(t)
		h.orgToml("Acme", tc.file)
		h.u.openConfig("Acme")
		h.u.cfg.set.sub["Acme"] = "servers"
		h.frame()
		was := h.u.cfg.opts.on["keep_login"]
		if was != strings.Contains(tc.file, "clear_login = false") {
			t.Fatalf("%q: read as %v", tc.file, was)
		}
		if h.u.cfg.changes() != 0 {
			t.Fatalf("%q: changed on open", tc.file)
		}
		h.clickButton("cfgKeepLogin")
		if h.u.cfg.opts.on["keep_login"] == was || h.u.cfg.changes() != 1 {
			t.Fatalf("%q: flip: %v, %d changes", tc.file, h.u.cfg.opts.on["keep_login"], h.u.cfg.changes())
		}
		h.u.saveConfig()
		b, _ := os.ReadFile(orgs.File(h.u.root, "Acme"))
		got := string(b)
		if !strings.Contains(got, "record = false") {
			t.Errorf("%q: record lost:\n%s", tc.file, got)
		}
		if tc.want == "" && strings.Contains(got, "clear_login") || tc.want != "" && !strings.Contains(got, tc.want) {
			t.Errorf("%q: saved\n%s", tc.file, got)
		}
		if c, err := orgs.Load(h.u.root, "Acme"); err != nil || (c.ClearLogin != nil && !*c.ClearLogin) == was {
			t.Errorf("%q: reads back %v %v", tc.file, c.ClearLogin, err)
		}
	}
}

// TestConfigReview: "Let Haiku approve harmless commands" reads and writes
// [approvals] review, keeping allow and deny; off drops the key, and the
// table once nothing is left.
func TestConfigReview(t *testing.T) {
	for _, tc := range []struct{ file, want, gone string }{
		{"", "review = true", ""}, // off → on: a new table
		{"[approvals]\nallow = [\"df *\"]\nreview = true\n", "allow = [", "review"}, // on → off: allow kept
		{"[approvals]\nreview = true\n", "record", "approvals"},                     // on → off: the table goes
		{"[approvals]\ndeny = [\"reboot*\"]\n", "review = true", ""},                // off → on beside deny
	} {
		h := newHarness(t)
		h.orgToml("Acme", "record = true\n"+tc.file)
		h.u.openConfig("Acme")
		h.u.cfg.set.sub["Acme"] = "servers"
		h.frame()
		was := h.u.cfg.opts.on["review"]
		if was != strings.Contains(tc.file, "review = true") || h.u.cfg.changes() != 0 {
			t.Fatalf("%q: read as %v, %d changes", tc.file, was, h.u.cfg.changes())
		}
		h.clickButton("cfgReview")
		if h.u.cfg.opts.on["review"] == was || h.u.cfg.changes() != 1 {
			t.Fatalf("%q: flip", tc.file)
		}
		h.u.saveConfig()
		b, _ := os.ReadFile(orgs.File(h.u.root, "Acme"))
		got := string(b)
		if !strings.Contains(got, tc.want) || tc.gone != "" && strings.Contains(got, tc.gone) {
			t.Errorf("%q: saved\n%s", tc.file, got)
		}
		if c, err := orgs.Load(h.u.root, "Acme"); err != nil || c.Approvals.Review == was {
			t.Errorf("%q: reads back %+v %v", tc.file, c.Approvals, err)
		}
	}
}

// TestConfigFreeRein: the Servers part's warned "Free rein" switch reads and
// writes [approvals] free_rein beside review, and off drops the key.
func TestConfigFreeRein(t *testing.T) {
	h := newHarness(t)
	h.orgToml("Acme", "record = true\n[approvals]\nreview = true\n")
	for i, want := range []bool{true, false} {
		h.u.openConfig("Acme")
		h.u.cfg.set.sub["Acme"] = "servers"
		h.frame()
		if h.u.cfg.opts.on["free_rein"] == want || !h.has("WARNING: the infra Claude asks only before") {
			t.Fatalf("%d: read as %v, or no warning", i, h.u.cfg.opts.on["free_rein"])
		}
		h.clickButton("cfgFreeRein")
		h.u.saveConfig()
		h.frame()
		c, err := orgs.Load(h.u.root, "Acme")
		if err != nil || c.Approvals.FreeRein != want || !c.Approvals.Review {
			t.Fatalf("want %v: %+v %v", want, c.Approvals, err)
		}
	}
	if b, _ := os.ReadFile(orgs.File(h.u.root, "Acme")); strings.Contains(string(b), "free_rein") {
		t.Errorf("off kept the key:\n%s", b)
	}
}

// TestConfigInfraInstructions: the Servers part's instructions for the infra
// Claude read and write [servers] instructions, keeping its other keys; an
// emptied field drops the key, and the table once nothing is left.
func TestConfigInfraInstructions(t *testing.T) {
	h := newHarness(t)
	h.orgToml("Acme", "record = false\n\n[servers]\nfile = \"hosts\"\ninstructions = \"Use sudo -i.\"\n")
	h.u.openConfig("Acme")
	h.u.cfg.set.sub["Acme"] = "servers"
	h.frame()
	ed := h.u.cfg.opts.ed("infra")
	if ed.Text() != "Use sudo -i." || h.u.cfg.changes() != 0 {
		t.Fatalf("read %q, %d changes", ed.Text(), h.u.cfg.changes())
	}
	ed.SetText("Never restart db-1.\nLogs are in journald.")
	h.frame()
	if h.u.cfg.changes() != 1 {
		t.Fatalf("%d changes", h.u.cfg.changes())
	}
	h.u.saveConfig()
	c, err := orgs.Load(h.u.root, "Acme")
	if err != nil || c.Servers.Instructions != "Never restart db-1.\nLogs are in journald." || c.Servers.File != "hosts" || c.Record == nil {
		t.Fatalf("saved %+v %v", c.Servers, err)
	}
	h.u.openConfig("Acme")
	h.u.cfg.set.sub["Acme"] = "servers"
	h.frame()
	h.u.cfg.opts.ed("infra").SetText("")
	h.u.saveConfig()
	if c, _ := orgs.Load(h.u.root, "Acme"); c.Servers.Instructions != "" || c.Servers.File != "hosts" {
		t.Fatalf("emptied %+v", c.Servers)
	}
	h.orgToml("Acme", "[servers]\ninstructions = \"x\"\n")
	h.u.openConfig("Acme")
	h.u.cfg.set.sub["Acme"] = "servers"
	h.frame()
	h.u.cfg.opts.ed("infra").SetText("")
	h.u.saveConfig()
	if b, _ := os.ReadFile(orgs.File(h.u.root, "Acme")); strings.Contains(string(b), "servers") {
		t.Fatalf("an empty [servers] kept:\n%s", b)
	}
}

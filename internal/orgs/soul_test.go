package orgs

import (
	"path/filepath"
	"testing"
)

// TestSoul: an organization's .desk/SOUL.md, else the settings' SOUL, else
// nothing (desk's own then); a blank SOUL.md doesn't count; no org, only
// the settings'.
func TestSoul(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := t.TempDir()
	soul := func(org, s string) { writeAt(filepath.Join(root, org, DeskDir, SoulFile), []byte(s), 0o600) }
	soul("Acme", "You are Ada.\n")
	soul("Globex", " \n")
	if Soul(root, "Initech") != "" || Soul(root, "") != "" {
		t.Fatal("a SOUL nobody wrote")
	}
	if err := SaveSoul("You are Bob."); err != nil || GlobalSoul() != "You are Bob." {
		t.Fatalf("%v %q", err, GlobalSoul())
	}
	for org, want := range map[string]string{"Acme": "You are Ada.\n", "Globex": "You are Bob.", "Initech": "You are Bob.", "": "You are Bob."} {
		if got := Soul(root, org); got != want {
			t.Errorf("%q: %q, want %q", org, got, want)
		}
	}
}

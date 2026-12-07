package orgs

import (
	"os"
	"testing"
)

// TestSettingsRaw: settings.toml as tables, written back with keys desk's
// settings type doesn't know kept, refused when it wouldn't read back, and
// empty when missing or unreadable as an error.
func TestSettingsRaw(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if raw, err := LoadSettingsRaw(); err != nil || len(raw) != 0 {
		t.Fatalf("missing: %v %v", raw, err)
	}
	if err := SaveSettingsRaw(map[string]any{"chat_lang": "Spanish", "someday": "kept"}); err != nil {
		t.Fatal(err)
	}
	raw, err := LoadSettingsRaw()
	if _, chat := Langs(); err != nil || chat != "Spanish" || raw["someday"] != "kept" {
		t.Fatalf("saved %v %v %s", raw, err, chat)
	}
	if err := SaveSettingsRaw(map[string]any{"folder": 3}); err == nil {
		t.Fatal("a folder that isn't one saved")
	}
	if err := SaveSettingsRaw(map[string]any{"bad": func() {}}); err == nil {
		t.Fatal("encoded what TOML can't hold")
	}
	os.WriteFile(SettingsFile(), []byte("not toml ="), 0o600)
	if _, err := LoadSettingsRaw(); err == nil {
		t.Fatal("a broken file read")
	}
}

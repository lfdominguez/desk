package orgs

import (
	"errors"
	"io/fs"

	"github.com/BurntSushi/toml"
)

// Editor is how the user left a card workspace's panes and editor, for every
// card: the widths of its tree and chat in dp (0, the default), word wrap.
type Editor struct {
	Tree int  `toml:"tree,omitempty"`
	Chat int  `toml:"chat,omitempty"`
	Wrap bool `toml:"wrap,omitempty"`
}

// EditorSettings is the settings' editor part, the zero Editor when unset.
// It reads the file: read it once, not per frame.
func EditorSettings() Editor { return loadSettings().Editor }

// SetEditor keeps e as the editor settings, the others as they are.
func SetEditor(e Editor) error { return setSettings(func(s *settings) { s.Editor = e }) }

// Float is how the user left the Desk agent's floating card: open or not,
// its size in dp (0, the default).
type Float struct {
	Open bool `toml:"open,omitempty"`
	W    int  `toml:"width,omitempty"`
	H    int  `toml:"height,omitempty"`
}

// FloatSettings is settings.toml's [desk_float], the zero Float when unset.
// It reads the file: read it once, not per frame.
func FloatSettings() Float { return loadSettings().Float }

// SetFloat keeps f as the floating card's settings, the others as they are.
func SetFloat(f Float) error { return setSettings(func(s *settings) { s.Float = f }) }

// setSettings changes one part of the settings file through set; a file
// that doesn't parse isn't rewritten (it would lose its folders).
func setSettings(set func(*settings)) error {
	var s settings
	if _, err := toml.DecodeFile(SettingsFile(), &s); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	set(&s)
	return saveSettings(s)
}

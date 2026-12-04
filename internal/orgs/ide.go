package orgs

// IDE is settings.toml's [ide]: the editors desk works with, all off until
// the user turns one on.
type IDE struct {
	Zed bool `toml:"zed,omitempty"` // `desk acp` answers Zed, and a session's header opens the card in it
}

// IDESettings is settings.toml's [ide].
func IDESettings() IDE { return loadSettings().IDE }

// SaveIDE keeps i as [ide], the rest as it is.
func SaveIDE(i IDE) error {
	s := loadSettings()
	s.IDE = i
	return saveSettings(s)
}

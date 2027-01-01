// Package skills is Claude Code's skills as desk manages them (no GUI): where
// they are and which organizations' Claudes see them (Scan), turned off for
// one organization's sessions (Off, SetOff, Args), and installed from a
// repository or a folder (Fetch, Install).
package skills

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lfdominguez/desk/internal/orgs"
)

// Skill is a skill folder, or a plugin with the skills it brings.
type Skill struct {
	// Key is what turns it off: its folder's name (Claude Code goes by it,
	// not by the frontmatter's), a plugin's name@marketplace.
	Key    string
	Desc   string
	Path   string   // its folder
	Link   string   // where the folder really is, when it is a symlink
	Plugin bool     // a plugin: Holds are its skills
	Holds  []string // by folder name
	Fixed  bool     // a managed plugin: the company's settings win over desk's
	Source *Source  // where desk installed it from, nil when desk didn't
}

// Name is how it reads: a plugin's without its marketplace.
func (s Skill) Name() string {
	if s.Plugin {
		n, _, _ := strings.Cut(s.Key, "@")
		return n
	}
	return s.Key
}

// Where a group's skills are.
const (
	Personal = "personal" // a Claude profile's own
	OrgWide  = "org"      // an organization's .claude/skills
	Project  = "project"  // a folder's inside an organization
	Plugins  = "plugins"  // a profile's plugins
)

// Group is the skills of one place.
type Group struct {
	Kind, Title string
	Dir         string   // the folder its skills are in
	Orgs        []string // whose Claudes see them
	Skills      []Skill
}

// Org is an organization, for Scan.
type Org struct {
	Name, Dir string
	Profile   string // its own Claude profile (claude.Profile), "" the user's
}

// ConfigDir is where Claude Code keeps profile's things, "" the user's own.
func ConfigDir(home, profile string) string {
	if profile == "" {
		return filepath.Join(home, ".claude")
	}
	return filepath.Join(home, "Secure", "Claudes", profile)
}

// Scan is every skill the organizations os see: each profile's personal
// ones, each organization's and its projects', then the profiles' plugins.
// Places without skills are left out.
func Scan(home string, os []Org) []Group {
	profiles := []string{""}
	sees := map[string][]string{}
	dirs := map[string]bool{}
	for _, o := range os {
		if !slices.Contains(profiles, o.Profile) {
			profiles = append(profiles, o.Profile)
		}
		sees[o.Profile] = append(sees[o.Profile], o.Name)
		dirs[filepath.Clean(o.Dir)] = true
	}
	var out []Group
	add := func(g Group) {
		if len(g.Skills) > 0 {
			out = append(out, g)
		}
	}
	title := func(s, profile string) string {
		if profile != "" {
			s += " · " + profile + "'s profile"
		}
		return s
	}
	for _, p := range profiles {
		dir := filepath.Join(ConfigDir(home, p), "skills")
		add(Group{Personal, title("Personal", p), dir, sees[p], List(dir)})
	}
	for _, o := range os {
		dir := filepath.Join(o.Dir, ".claude", "skills")
		add(Group{OrgWide, o.Name, dir, []string{o.Name}, List(dir)})
		for _, d := range projects(o.Dir, dirs) {
			rel, _ := filepath.Rel(o.Dir, d)
			dir := filepath.Join(d, ".claude", "skills")
			add(Group{Project, o.Name + " / " + filepath.ToSlash(rel), dir, []string{o.Name}, List(dir)})
		}
	}
	for _, p := range profiles {
		dir := filepath.Join(ConfigDir(home, p), "plugins")
		add(Group{Plugins, title("Plugins", p), dir, sees[p], plugins(home, p)})
	}
	return out
}

// deep is how far below an organization's folder its projects are looked for.
const deep = 3

// projects is the folders under root with skills of their own; not those of
// another organization inside it (orgDirs), hidden ones or dependencies.
func projects(root string, orgDirs map[string]bool) []string {
	var out []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil // unreadable: nothing to list there
		}
		if p == root {
			return nil
		}
		if n := d.Name(); strings.HasPrefix(n, ".") || n == "node_modules" || n == "vendor" || orgDirs[p] {
			return filepath.SkipDir
		}
		if fi, err := os.Stat(filepath.Join(p, ".claude", "skills")); err == nil && fi.IsDir() {
			out = append(out, p)
		}
		if rel, _ := filepath.Rel(root, p); strings.Count(rel, string(filepath.Separator))+1 >= deep {
			return filepath.SkipDir
		}
		return nil
	})
	return out
}

// List is the skills in dir: each subfolder with a SKILL.md, a linked one
// too, by name. Claude Code's own folders there (synced, .trash) have none.
func List(dir string) []Skill {
	ents, _ := os.ReadDir(dir)
	var out []Skill
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		raw, err := os.ReadFile(filepath.Join(p, File))
		if err != nil {
			continue
		}
		s := Skill{Key: e.Name(), Desc: Parse(raw).Desc, Path: p, Source: readSource(p)}
		if e.Type()&fs.ModeSymlink != 0 {
			s.Link, _ = filepath.EvalSymlinks(p)
		}
		out = append(out, s)
	}
	return out // ReadDir sorts
}

// plugins is profile's installed plugins that bring skills and are on, by
// name: Claude Code's own record of them (installed_plugins.json) and the
// settings that turn them on.
func plugins(home, profile string) []Skill {
	conf := ConfigDir(home, profile)
	var rec struct {
		Plugins map[string][]struct {
			Scope       string `json:"scope"`
			InstallPath string `json:"installPath"`
			ProjectPath string `json:"projectPath"`
		} `json:"plugins"`
	}
	raw, _ := os.ReadFile(filepath.Join(conf, "plugins", "installed_plugins.json"))
	json.Unmarshal(raw, &rec) // none when it doesn't read
	var out []Skill
	for id, at := range rec.Plugins {
		for _, in := range at {
			on := in.Scope == "managed" || enabled(filepath.Join(conf, "settings.json"), id)
			if in.ProjectPath != "" {
				on = on || enabled(filepath.Join(in.ProjectPath, ".claude", "settings.json"), id) ||
					enabled(filepath.Join(in.ProjectPath, ".claude", "settings.local.json"), id)
			}
			if !on {
				continue
			}
			path := in.InstallPath
			if rel, ok := strings.CutPrefix(path, ConfigDir(home, "")+string(filepath.Separator)); ok { // as its Claude sees it: the profile is mounted there
				path = filepath.Join(conf, rel)
			}
			s := Skill{Key: id, Path: path, Plugin: true, Fixed: in.Scope == "managed"}
			for _, k := range List(filepath.Join(path, "skills")) {
				s.Holds = append(s.Holds, k.Key)
			}
			if len(s.Holds) == 0 {
				continue
			}
			var m struct {
				Description string `json:"description"`
			}
			raw, _ := os.ReadFile(filepath.Join(path, ".claude-plugin", "plugin.json"))
			json.Unmarshal(raw, &m)
			s.Desc = m.Description
			out = append(out, s)
			break // installed for several projects: one plugin
		}
	}
	slices.SortFunc(out, func(a, b Skill) int { return cmp.Compare(a.Key, b.Key) })
	return out
}

// enabled is whether Claude Code's settings file turns plugin id on.
func enabled(file, id string) bool {
	var s struct {
		On map[string]any `json:"enabledPlugins"`
	}
	raw, _ := os.ReadFile(file)
	json.Unmarshal(raw, &s)
	v, ok := s.On[id]
	return ok && v != false
}

// offFile is where an organization's switched off skills are kept: beside
// its desk.toml rather than in it, so a click never rewrites a file the user
// keeps by hand.
func offFile(orgDir string) string { return filepath.Join(orgDir, orgs.DeskDir, "skills.json") }

type offs struct {
	Off []string `json:"off"`
}

// Off is the keys turned off for the organization in orgDir.
func Off(orgDir string) []string {
	o, _ := readOff(orgDir) // one that doesn't read turns nothing off
	return o.Off
}

func readOff(orgDir string) (offs, error) {
	var o offs
	raw, err := os.ReadFile(offFile(orgDir))
	if errors.Is(err, fs.ErrNotExist) {
		return o, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &o)
	}
	if err != nil {
		return offs{}, fmt.Errorf("%s: %w", offFile(orgDir), err)
	}
	return o, nil
}

// SetOff turns key off, or on again, for the organization in orgDir; a file
// it can't read is left alone.
func SetOff(orgDir, key string, off bool) error {
	o, err := readOff(orgDir)
	if err != nil {
		return err
	}
	o.Off = slices.DeleteFunc(o.Off, func(k string) bool { return k == key })
	if off {
		o.Off = append(o.Off, key)
		slices.Sort(o.Off)
	}
	raw, _ := json.MarshalIndent(o, "", "  ") // strings only: it can't fail
	path := offFile(orgDir)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// Args are the flags that turn the keys off for one session: settings of its
// own, so neither Claude Code's files nor the user's terminal change. A
// plugin goes whole: Claude Code has no switch for one of its skills.
func Args(off []string) []string {
	if len(off) == 0 {
		return nil
	}
	s := map[string]map[string]any{}
	set := func(k, key string, v any) {
		if s[k] == nil {
			s[k] = map[string]any{}
		}
		s[k][key] = v
	}
	for _, k := range off {
		if strings.Contains(k, "@") {
			set("enabledPlugins", k, false)
		} else {
			set("skillOverrides", k, "off")
		}
	}
	j, _ := json.Marshal(s)
	return []string{"--settings", string(j)}
}

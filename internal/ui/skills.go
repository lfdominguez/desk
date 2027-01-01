package ui

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"gioui.org/io/key"
	"gioui.org/layout"

	"github.com/lfdominguez/desk/internal/bin"
	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/fzf"
	"github.com/lfdominguez/desk/internal/keys"
	"github.com/lfdominguez/desk/internal/orgs"
	"github.com/lfdominguez/desk/internal/skills"
)

// viewSkills is the sidebar's Skills: the Claude Code skills every
// organization's Claudes have, turned off per organization, installed and
// removed (skillsview.go draws it, skillinstall.go is its dialog).
const viewSkills = "skills"

// skillFold is how many skills a place shows before it starts folded.
const skillFold = 12

// skillState is the Skills view's.
type skillState struct {
	groups []skills.Group
	off    map[string][]string // what each organization turned off
	read   bool                // groups were read once
	asked  int                 // reads asked for: only the last one's answer counts
	org    string              // the chip lit: an organization, skillsOff, "" all
	open   map[string]bool     // places folded or unfolded by hand, by folder
	cur    string              // the skill shown, by folder
	det    skills.Detail       // cur's, read when it was picked
	detErr error
	scroll bool // bring cur into view on the next frame
	ver    int  // bumped by every change, for sig
	shown  []skillEntry
	list   layout.List
	prev   layout.List
	dlg    *skillInstall
}

// skillsOff is the chip for the skills turned off somewhere.
const skillsOff = "\x00off"

func (s *skillState) sig() string { return fmt.Sprint(s.ver, s.dlg.sig()) }

// skillEntry is a skill and the place it is in.
type skillEntry struct {
	skills.Skill
	g *skills.Group
}

// skillArgs turns off, for a Claude of org, what its organization has off.
func (u *ui) skillArgs(org string) []string {
	if org == "" {
		return nil
	}
	return skills.Args(skills.Off(orgs.Dir(u.root, org, "")))
}

// openSkills shows the Skills view, read again: skills come and go without desk.
func (u *ui) openSkills() {
	u.view, u.sel = viewSkills, ""
	u.skillsRead()
}

// skillsRead reads every skill off the UI goroutine.
func (u *ui) skillsRead() {
	s := &u.skl
	s.asked++
	n, home := s.asked, u.home
	var os []skills.Org
	for _, o := range u.orgList {
		os = append(os, skills.Org{Name: o, Dir: orgs.Dir(u.root, o, ""), Profile: claude.Profile(home, orgs.Account(u.root, o))})
	}
	go func() {
		gs, off := skills.Scan(home, os), map[string][]string{}
		for _, o := range os {
			off[o.Name] = skills.Off(o.Dir)
		}
		u.later(func() {
			if s.asked != n {
				return
			}
			s.groups, s.off, s.read = gs, off, true
			s.ver++
			if e := u.skillAt(s.cur); e != nil {
				u.skillShow(*e) // it may have changed
			} else {
				s.cur = ""
			}
		})
	}()
}

// skillAt is the skill in folder path, nil when there is none.
func (u *ui) skillAt(path string) *skillEntry {
	for i := range u.skl.groups {
		g := &u.skl.groups[i]
		for _, k := range g.Skills {
			if k.Path == path && path != "" {
				return &skillEntry{k, g}
			}
		}
	}
	return nil
}

// skillShow reads e beside the list.
func (u *ui) skillShow(e skillEntry) {
	s := &u.skl
	s.cur, s.det, s.detErr = e.Path, skills.Detail{}, nil
	if !e.Plugin {
		s.det, s.detErr = skills.Inspect(e.Path, e.Path)
	}
	s.ver++
}

// isOff is whether org has key turned off.
func (s *skillState) isOff(org, key string) bool { return slices.Contains(s.off[org], key) }

// offIn is the organizations that have e turned off.
func (s *skillState) offIn(e skillEntry) (out []string) {
	for _, o := range e.g.Orgs {
		if !e.Fixed && s.isOff(o, e.Key) {
			out = append(out, o)
		}
	}
	return out
}

// skillGroup is a place as listed: its skills the search and the chip let
// through, and whether it is folded.
type skillGroup struct {
	*skills.Group
	es     []skillEntry
	folded bool
}

// skillGroups is what the list shows, in the places' order. A search or the
// Off chip unfolds them: what they left is what was asked for.
func (u *ui) skillGroups() []skillGroup {
	s, q := &u.skl, strings.TrimSpace(u.search.Text())
	var out []skillGroup
	for i := range s.groups {
		g := skillGroup{Group: &s.groups[i]}
		if s.org != "" && s.org != skillsOff && !slices.Contains(g.Orgs, s.org) {
			continue
		}
		for _, k := range g.Skills {
			e := skillEntry{k, g.Group}
			if s.org == skillsOff && len(s.offIn(e)) == 0 {
				continue
			}
			if _, ok := fzf.Match(q, k.Name()+" "+strings.Join(k.Holds, " ")+" "+k.Desc); ok || q == "" {
				g.es = append(g.es, e)
			}
		}
		if len(g.es) == 0 {
			continue
		}
		if q == "" && s.org != skillsOff {
			var ok bool
			if g.folded, ok = s.open[g.Dir]; !ok {
				g.folded = len(g.es) > skillFold
			}
		}
		out = append(out, g)
	}
	return out
}

// skillSet turns e off or on for org's sessions.
func (u *ui) skillSet(e skillEntry, org string, off bool) {
	dir := orgs.Dir(u.root, org, "")
	if err := skills.SetOff(dir, e.Key, off); err != nil {
		u.showToast("Skills: "+err.Error(), true)
		return
	}
	u.skl.off[org] = skills.Off(dir)
	u.skl.ver++
}

// skillRemove moves e's folder to desk's bin; the toast puts it back.
func (u *ui) skillRemove(e skillEntry) {
	if e.Plugin {
		return
	}
	it, err := desksBin().Put(bin.KindSkill, e.Name(), e.Path)
	if err != nil && !errors.Is(err, bin.ErrLeft) {
		u.showToast("Skills: "+err.Error(), true)
		return
	}
	u.skillsRead()
	if err != nil {
		u.showToast(e.Name()+" is in the bin, but some of it is left: "+err.Error(), true)
		return
	}
	u.showUndo("Removed "+e.Name(), func() {
		if _, err := u.restoreBin(it.ID); err != nil {
			u.showToast("Skills: "+err.Error(), true)
		}
		u.skillsRead()
	})
}

// skillKey is the view's keys: ↑/↓ over last frame's rows, Delete removes
// the one shown. Every arrow is taken: the board's would move a card nobody sees.
func (u *ui) skillKey(e key.Event) bool {
	s := &u.skl
	i := slices.IndexFunc(s.shown, func(e skillEntry) bool { return e.Path == s.cur })
	switch {
	case e.Name == key.NameUpArrow, e.Name == key.NameDownArrow:
		if e.Name == key.NameUpArrow {
			i = max(i-1, 0)
		} else {
			i++
		}
		if i < len(s.shown) {
			u.skillShow(s.shown[i])
			s.scroll = true
		}
	case e.Name == key.NameLeftArrow, e.Name == key.NameRightArrow, e.Name == key.NameReturn:
	case keys.Is("skill.remove", e):
		if i >= 0 {
			u.skillRemove(s.shown[i])
		}
	default:
		return false
	}
	return true
}

// skillsSentence is the view in words.
func (u *ui) skillsSentence() string {
	s := &u.skl
	if !s.read {
		return "Reading the skills…"
	}
	n, off := 0, 0
	for i := range s.groups {
		for _, k := range s.groups[i].Skills {
			n += max(1, len(k.Holds))
			if len(s.offIn(skillEntry{k, &s.groups[i]})) > 0 {
				off++
			}
		}
	}
	t := plural(n, "skill", "skills") + " your cards', workspaces' and leads' Claudes can use"
	if off > 0 {
		t += fmt.Sprintf(" · %d turned off somewhere", off)
	}
	return t
}

// dests is the skills folders a skill installed for where goes to.
func (d *skillInstall) dests(u *ui) []string {
	switch d.where {
	case skillEverywhere: // a copy per Claude profile: one with its own doesn't see the user's
		dirs := []string{filepath.Join(skills.ConfigDir(u.home, ""), "skills")}
		for _, o := range u.orgList {
			if p := filepath.Join(skills.ConfigDir(u.home, claude.Profile(u.home, orgs.Account(u.root, o))), "skills"); !slices.Contains(dirs, p) {
				dirs = append(dirs, p)
			}
		}
		return dirs
	case skillProject:
		if d.proj == "" {
			return nil
		}
		return []string{filepath.Join(orgs.Dir(u.root, d.org, d.proj), ".claude", "skills")}
	}
	if d.org == "" {
		return nil
	}
	return []string{filepath.Join(orgs.Dir(u.root, d.org, ""), ".claude", "skills")}
}

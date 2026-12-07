package ui

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/lfdominguez/desk/internal/orgs"
	"github.com/lfdominguez/desk/internal/ui/kit"
)

// addOrg makes dir an organization (orgs.Add: its .desk/desk.toml), looks
// for organizations again and opens its Settings, to set up its accounts;
// with unsaved settings it only says so, since opening would drop them.
// A refusal is a toast. It says the organization's name, "" refused.
func (u *ui) addOrg(dir string) string {
	name, err := orgs.Add(u.root, dir)
	if err != nil {
		u.showToast(firstLine(err.Error()), true)
		return ""
	}
	u.reloadConfig()
	if u.cfg != nil && u.cfg.total() > 0 {
		u.cfg.prevKey = "" // the preview scans again: it is no longer skipped
		u.showToast(name+" added: save or discard, then set up its accounts on its page", false)
		return name
	}
	u.openConfig(name)
	u.showToast(name+" added: set up its accounts here", false)
	return name
}

// deskAddOrg is the Desk agent's org_add, which the user allowed: at a
// full path (or from ~), else the skipped subfolder of that name, else a new
// one in the first search folder; then organizations are looked for again.
func (u *ui) deskAddOrg(at string) (string, error) {
	at = strings.TrimSpace(at)
	dir := orgs.Expand(at)
	if !filepath.IsAbs(dir) {
		u.orgList = orgs.List(u.root)
		if i := slices.IndexFunc(orgs.Skipped(u.root), func(f orgs.Found) bool { return strings.EqualFold(f.Name, at) }); i >= 0 {
			dir = orgs.Skipped(u.root)[i].Dir
		} else if fs := orgs.Folders(u.root); len(fs) > 0 && at != "" {
			dir = filepath.Join(orgs.Expand(fs[0].Path), at)
		}
	}
	name, err := orgs.Add(u.root, dir)
	if err != nil {
		return "", err
	}
	u.reloadConfig()
	return name + " is an organization now, at " + u.tilde(orgs.Dir(u.root, name, "")) + ". Its accounts are set up in Settings, or with config_set.", nil
}

// openAddOrg opens the palette on the folders Add organization can take:
// the search folders' subfolders that aren't organizations, read now.
func (u *ui) openAddOrg() {
	u.orgList = orgs.List(u.root)
	u.openPalette()
	u.pal.adds = orgs.Skipped(u.root)
	u.pal.adding = true
}

// addItems is what the palette lists while adding: a folder each, and a
// typed name no folder has as a new one in the first search folder.
func (u *ui) addItems() []*palItem {
	var out []*palItem
	for _, f := range u.pal.adds {
		dir := f.Dir
		out = append(out, &palItem{id: "add:" + dir, kind: palAction, title: "Add " + f.Name, sub: "· " + u.tilde(dir), ico: kit.IcoPlus,
			preview: [][2]string{{"Folder", u.tilde(dir)}}, run: func() { u.addOrg(dir) }})
	}
	q := strings.TrimSpace(u.pal.q.Text())
	taken := func(n string) bool { return strings.EqualFold(n, q) }
	fs := orgs.Folders(u.root)
	if q != "" && len(fs) > 0 && !strings.ContainsAny(q, `/\`) && !strings.HasPrefix(q, ".") && !strings.HasPrefix(q, "_") &&
		!slices.ContainsFunc(u.pal.adds, func(f orgs.Found) bool { return taken(f.Name) }) && !slices.ContainsFunc(u.orgList, taken) {
		dir := filepath.Join(orgs.Expand(fs[0].Path), q)
		out = append(out, &palItem{id: "add:new", kind: palAction, title: "New organization " + q, sub: "· makes " + u.tilde(dir), ico: kit.IcoPlus,
			preview: [][2]string{{"Folder", u.tilde(dir) + " (new)"}}, run: func() { u.addOrg(dir) }})
	}
	return out
}

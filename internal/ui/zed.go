package ui

import (
	"github.com/lfdominguez/desk/internal/nowin"
	"os/exec"
	"sync"

	"github.com/lfdominguez/desk/internal/orgs"
)

// zedBin is Zed's command line, "" without one; looked up once, since the
// session header asks every frame. A var tests replace.
var zedBin = sync.OnceValue(func() string { return zedFind(exec.LookPath) })

// zedFind is the first of Zed's names look finds ("zeditor" and "zedit" are
// how some distributions ship it).
func zedFind(look func(string) (string, error)) string {
	for _, n := range []string{"zed", "zeditor", "zedit"} {
		if p, err := look(n); err == nil {
			return p
		}
	}
	return ""
}

// openZed opens dirs as one workspace in a new Zed window; a var tests replace.
var openZed = func(dirs []string) error {
	return nowin.Command(zedBin(), append([]string{"-n"}, dirs...)...).Start()
}

// zedOpen opens the card's workspace in Zed (its folder, its worktree's when
// it has one, then the projects added to it; without the organization's
// folder once it has projects: a whole org is too much for one window), and
// puts its thread first in what Zed lists from desk (acpList).
// ponytail: Zed can't be told which agent thread to open (zed://agent takes
// only a prompt), so the user picks it, first in the list; open it directly
// once Zed has a link to a thread.
func (u *ui) zedOpen(id string) {
	c := u.b.Card(id)
	if c == nil {
		return
	}
	u.zedLast = id
	dirs := u.projects(c)
	if len(dirs) > 1 && dirs[0] == orgs.Dir(u.root, c.Org, "") {
		dirs = dirs[1:]
	}
	if err := openZed(dirs); err != nil {
		u.showToast("Zed didn't open: "+err.Error(), true)
	}
}

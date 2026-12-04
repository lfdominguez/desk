package ui

import (
	"os/exec"
	"sync"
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

// openZed opens dir in Zed; a var tests replace.
var openZed = func(dir string) error { return exec.Command(zedBin(), dir).Start() }

// zedOpen opens the card's folder (its worktree's when it has one) in Zed,
// and puts its thread first in what Zed lists from desk (acpList).
// ponytail: Zed can't be told which agent thread to open (zed://agent takes
// only a prompt), so the user picks it, first in the list; open it directly
// once Zed has a link to a thread.
func (u *ui) zedOpen(id string) {
	c := u.b.Card(id)
	if c == nil {
		return
	}
	u.zedLast = id
	if err := openZed(u.cardDir(c)); err != nil {
		u.showToast("Zed didn't open: "+err.Error(), true)
	}
}

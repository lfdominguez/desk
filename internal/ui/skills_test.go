package ui

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"gioui.org/io/key"

	"github.com/lfdominguez/desk/internal/bin"
	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/skills"
)

// skillsHarness is a window on the Skills view, over a home of its own: two
// personal skills, Acme's deploy, and a plugin.
func skillsHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.u.home = t.TempDir()
	h.skill(filepath.Join(h.u.home, ".claude", "skills", "notes"), "Takes notes")
	h.skill(filepath.Join(h.u.home, ".claude", "skills", "pdf"), "Reads PDFs")
	h.skill(filepath.Join(h.acme(), "deploy"), "Deploys the site")
	kit := filepath.Join(h.u.home, ".claude", "plugins", "kit")
	h.skill(filepath.Join(kit, "skills", "one"), "")
	corp := filepath.Join(h.u.home, ".claude", "plugins", "corp")
	h.skill(filepath.Join(corp, "skills", "rule"), "")
	h.put(filepath.Join(h.u.home, ".claude", "settings.json"), `{"enabledPlugins":{"kit@m":true}}`)
	h.put(filepath.Join(h.u.home, ".claude", "plugins", "installed_plugins.json"),
		`{"plugins":{"kit@m":[{"scope":"user","installPath":"`+filepath.ToSlash(kit)+`"}],"corp@m":[{"scope":"managed","installPath":"`+filepath.ToSlash(corp)+`"}]}}`)
	h.clickButton("side" + viewSkills)
	h.pumpUntil("the skills", func() bool { return h.u.skl.read })
	h.frame()
	return h
}

func (h *harness) acme() string { return filepath.Join(h.u.root, "Acme", ".claude", "skills") }

func (h *harness) put(path, text string) {
	h.t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) skill(dir, desc string) {
	h.put(filepath.Join(dir, skills.File), "---\nname: "+filepath.Base(dir)+"\ndescription: "+desc+"\n---\n# Body of "+filepath.Base(dir)+"\n")
}

func (h *harness) skillNames() (out []string) {
	h.frame()
	for _, e := range h.u.skl.shown {
		out = append(out, e.Name())
	}
	return out
}

// TestSkillsView: the skills by place, narrowed by an organization's chip,
// the search and what is off, and one read beside them.
func TestSkillsView(t *testing.T) {
	h := skillsHarness(t)
	if got := h.skillNames(); !slices.Equal(got, []string{"notes", "pdf", "deploy", "corp", "kit"}) {
		t.Fatal(got)
	}
	if h.u.viewTitle() != "Skills" || !strings.HasPrefix(h.u.sentence(), "5 skills") {
		t.Error(h.u.viewTitle(), h.u.sentence())
	}
	h.clickButton("skOrg2") // All, Acme, Globex
	if got := h.skillNames(); slices.Contains(got, "deploy") || len(got) != 4 {
		t.Error("Globex's: ", got)
	}
	h.clickButton("skOrg0")
	h.u.search.SetText("deploys")
	if got := h.skillNames(); !slices.Equal(got, []string{"deploy"}) {
		t.Error(got)
	}
	h.u.search.SetText("zzzz")
	if h.skillNames(); !h.has("Nothing matches") {
		t.Error("says nothing matches")
	}
	h.u.search.SetText("")
	h.clickButton("sk" + filepath.Join(h.acme(), "deploy"))
	h.frame()
	if h.u.skl.det.Body != "# Body of deploy" || !h.has("only text for Claude") || !h.has("Not installed by desk") {
		t.Error("the preview")
	}
	opened := ""
	defer func(f func(string)) { openURL = f }(openURL)
	openURL = func(s string) { opened = s }
	h.clickButton("skFolder")
	if opened != filepath.Join(h.acme(), "deploy") {
		t.Error("Open folder: ", opened)
	}
	h.clickButton("skGrp" + h.acme())
	if got := h.skillNames(); slices.Contains(got, "deploy") {
		t.Error("folded: ", got)
	}
}

// TestSkillsEmpty: the view before it is read, and with nothing to list.
func TestSkillsEmpty(t *testing.T) {
	h := newHarness(t)
	h.u.home = t.TempDir()
	h.u.view = viewSkills
	h.frame()
	if !h.has("Reading the skills") || h.u.sentence() != "Reading the skills…" {
		t.Error("not read yet")
	}
	h.u.openSkills()
	h.pumpUntil("the skills", func() bool { return h.u.skl.read })
	h.frame()
	if !h.has("No skills yet") {
		t.Error("none")
	}
	if h.u.skillAt("") != nil {
		t.Error("a skill from nowhere")
	}
}

// TestSkillsFold: a place with many starts folded, and a search looks in it.
func TestSkillsFold(t *testing.T) {
	h := skillsHarness(t)
	for i := range skillFold {
		h.skill(filepath.Join(h.acme(), "s"+string(rune('a'+i))), "")
	}
	h.u.openSkills()
	h.pumpUntil("them", func() bool { return h.u.skillAt(filepath.Join(h.acme(), "sa")) != nil })
	if got := h.skillNames(); slices.Contains(got, "sa") {
		t.Error("unfolded: ", got)
	}
	h.u.search.SetText("deploys")
	if got := h.skillNames(); !slices.Contains(got, "deploy") {
		t.Error("a search opens it: ", got)
	}
}

// TestSkillSwitch: off for one organization, its next Claudes start without
// it, and the others keep it.
func TestSkillSwitch(t *testing.T) {
	h := skillsHarness(t)
	notes := filepath.Join(h.u.home, ".claude", "skills", "notes")
	h.clickButton("sk" + notes)
	h.clickButton("skOnAcme")
	e := h.u.skillAt(notes)
	if got := h.u.skl.offIn(*e); !slices.Equal(got, []string{"Acme"}) {
		t.Fatal(got)
	}
	if w, _ := h.u.skillTone(*e); w != "off in 1 of 2" || !strings.Contains(h.u.sentence(), "1 turned off") {
		t.Error(w, h.u.sentence())
	}
	want := `{"skillOverrides":{"notes":"off"}}`
	has := func(args []string) bool { i := slices.Index(args, "--settings"); return i >= 0 && args[i+1] == want }
	card := h.u.b.Add(0, kanban.Card{Title: "x", Org: "Acme"})
	args, err := h.u.agentArgs(h.u.b.Card(card.ID))
	if err != nil || !has(args) {
		t.Error("a card's: ", args, err)
	}
	if _, err := h.u.wsStart(card.ID); err != nil || !has(h.claudes[len(h.claudes)-1].opts.Args) {
		t.Error("a workspace's")
	}
	if !has(h.u.optAsk("Acme", "", "x", "").Args) || has(h.u.optAsk("Globex", "", "x", "").Args) || h.u.skillArgs("") != nil {
		t.Error("Improve's")
	}
	h.clickButton("skOrg3") // Turned off
	if got := h.skillNames(); !slices.Equal(got, []string{"notes"}) {
		t.Error(got)
	}
	h.clickButton("skOnGlobex")
	if w, _ := h.u.skillTone(*e); w != "off" {
		t.Error(w)
	}
	h.frame()
	h.clickButton("skOnAcme")
	if h.u.skl.isOff("Acme", "notes") {
		t.Error("on again")
	}
	h.put(filepath.Join(h.u.root, "Acme", ".desk", "skills.json"), "{")
	h.u.skillSet(*e, "Acme", true)
	if !strings.Contains(h.u.toast, "skills.json") {
		t.Error(h.u.toast)
	}
}

// TestSkillPlugin: a plugin is one switch, a managed one none, and neither
// is removed here.
func TestSkillPlugin(t *testing.T) {
	h := skillsHarness(t)
	kit := *h.u.skillAt(filepath.Join(h.u.home, ".claude", "plugins", "kit"))
	h.clickButton("sk" + kit.Path)
	h.frame()
	if !h.has("a Claude Code plugin") || !h.has("one") {
		t.Error("the plugin")
	}
	h.u.skillSet(kit, "Acme", true)
	if a := h.u.skillArgs("Acme"); len(a) != 2 || a[1] != `{"enabledPlugins":{"kit@m":false}}` {
		t.Error(a)
	}
	h.u.skillRemove(kit)
	if its, _ := desksBin().List(); len(its) != 0 {
		t.Error("removed a plugin")
	}
	h.clickButton("sk" + filepath.Join(h.u.home, ".claude", "plugins", "corp"))
	h.frame()
	if !h.has("Always on") {
		t.Error("the managed one")
	}
}

// TestSkillRemove: Delete puts the skill shown in the bin, undone from the
// toast; the arrows move over the list.
func TestSkillRemove(t *testing.T) {
	h := skillsHarness(t)
	for _, n := range []key.Name{key.NameDownArrow, key.NameDownArrow, key.NameDownArrow, key.NameUpArrow, key.NameUpArrow, key.NameUpArrow, key.NameLeftArrow, key.NameReturn, key.NameDownArrow} {
		h.send(press(n, 0))
	}
	pdf := filepath.Join(h.u.home, ".claude", "skills", "pdf")
	if h.u.skl.cur != pdf {
		t.Fatal(h.u.skl.cur)
	}
	h.frame()
	h.clickButton("skRemove")
	h.pumpUntil("it gone", func() bool { return h.u.skillAt(pdf) == nil })
	if _, err := os.Stat(pdf); err == nil || h.u.skl.cur != "" {
		t.Error("still there")
	}
	if its, _ := desksBin().List(); len(its) != 1 || binWhat(its[0].Kind) != "Skill" || binWhat("note") != "note" {
		t.Error(its)
	}
	undo := h.u.undo
	h.send(press("Z", key.ModShortcut))
	h.pumpUntil("it back", func() bool { return h.u.skillAt(pdf) != nil })
	undo() // nothing left to restore
	if !strings.Contains(h.u.toast, "Skills: ") {
		t.Error(h.u.toast)
	}
	h.u.skillShow(*h.u.skillAt(pdf))
	h.frame()
	h.send(press(key.NameDeleteForward, 0))
	h.pumpUntil("Delete too", func() bool { return h.u.skillAt(pdf) == nil })
	h.send(press("N", key.ModShortcut)) // not the view's: the board's New card
	if h.u.edit == nil {
		t.Error("New card")
	}
}

// TestSkillRemoveFails: a folder that can't be moved, and one only copied.
func TestSkillRemoveFails(t *testing.T) {
	h := skillsHarness(t)
	e := *h.u.skillAt(filepath.Join(h.acme(), "deploy"))
	file := filepath.Join(t.TempDir(), "file")
	h.put(file, "")
	was := desksBin
	desksBin = func() bin.Bin { return bin.Bin{Dir: file} }
	h.u.skillRemove(e)
	desksBin = was
	if _, err := os.Stat(e.Path); err != nil || !strings.HasPrefix(h.u.toast, "Skills: ") {
		t.Error(h.u.toast)
	}
	defer func(f func(string, string) error) { bin.Rename = f }(bin.Rename)
	bin.Rename = func(string, string) error { return bin.ErrLeft }
	h.u.skillRemove(e)
	if !strings.Contains(h.u.toast, "some of it is left") {
		t.Error(h.u.toast)
	}
}

// TestSkillRuns: what a skill can run, in words.
func TestSkillRuns(t *testing.T) {
	d := skills.Detail{Scripts: []string{"a.sh", "b.sh", "c.sh", "d.sh"}, Commands: []string{"git status"}}
	d.Hooks, d.Tools = true, []string{"Bash(rm *)"}
	want := []string{"4 programs in it: a.sh, b.sh, c.sh and 1 more", "1 command run as it loads: git status", "Hooks: commands run around Claude's tools", "Without asking you: Bash(rm *)"}
	if got := skillRuns(d); !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	if got := unhide("a\tb\r\n\ufeffc\u200b\u202e\U000e0101\ufe0f"); got != "a    b\nc<U+200B><U+202E><U+E0101>\ufe0f" {
		t.Errorf("%q", got)
	}
}

// source is a folder with skills to install: pdf2 with a program, and one
// that links outside it.
func (h *harness) source() string {
	dir := h.t.TempDir()
	h.skill(filepath.Join(dir, "pdf2"), "More PDFs")
	h.put(filepath.Join(dir, "pdf2", "run.sh"), "echo ran")
	h.skill(filepath.Join(dir, "plain"), "Text")
	return dir
}

// TestSkillInstall: a folder typed in, its skills read and ticked, one
// installed for an organization, and refused a second time.
func TestSkillInstall(t *testing.T) {
	h := skillsHarness(t)
	dir := h.source()
	if runtime.GOOS != "windows" {
		h.skill(filepath.Join(dir, "sly"), "")
		os.Symlink(filepath.Join(h.u.home, ".claude", "settings.json"), filepath.Join(dir, "sly", "x"))
	}
	for i := range 45 {
		h.put(filepath.Join(dir, "plain", "n"+string(rune('0'+i/10))+string(rune('0'+i%10))), "x")
	}
	h.u.skl.org = "Acme"
	h.clickButton("skInstall")
	d := h.u.skl.dlg
	h.u.skl.org = ""
	h.send(press(key.NameReturn, 0)) // nothing typed
	if d.err == "" {
		t.Error("no source")
	}
	h.u.skillDo(d) // nothing ticked
	h.send(key.EditEvent{Text: dir})
	h.clickButton("skFetch")
	h.pumpUntil("the skills found", func() bool { return d.got != nil })
	h.frame()
	if len(d.ticked()) != 0 || !h.has("Tick what to install") {
		t.Error("several: none ticked for the user")
	}
	if runtime.GOOS != "windows" {
		h.clickButton("skRead2")
		h.frame()
		if !h.has("links outside") {
			t.Error("says why it can't be installed")
		}
	}
	h.clickButton("skRead1")
	h.frame()
	if !h.has("and 6 more") {
		t.Error("the files past the first 40")
	}
	h.clickButton("skTick0")
	h.frame()
	if !h.has("pdf2 · 1 program in it: run.sh") || !h.has("Install 1 skill") {
		t.Error("what it can run")
	}
	h.clickButton("skFile1")
	h.frame()
	if !h.has("echo ran") {
		t.Error("its program's text")
	}
	h.clickButton("skDo")
	to := filepath.Join(h.acme(), "pdf2")
	h.pumpUntil("it installed", func() bool { return h.u.skillAt(to) != nil })
	if h.u.skl.dlg != nil || h.u.skl.cur != to {
		t.Error("closed, and shown: ", h.u.skl.cur)
	}
	h.frame()
	if !h.has("Installed ") || !h.has(dir) {
		t.Error("where it came from")
	}

	// again, with another: the free one goes in, the taken one says so
	h.clickButton("skCopy")
	d = h.u.skl.dlg
	h.pumpUntil("it read", func() bool { return d.got != nil })
	if len(d.ticked()) != 1 {
		t.Error("the one to copy is ticked")
	}
	d.src.SetText(dir)
	h.u.skillFetch(d)
	h.u.skillFetch(d) // busy: once
	h.pumpUntil("both", func() bool { return d.got != nil })
	d.tick[0], d.tick[1] = true, true
	h.u.skillDo(d)
	h.u.skillDo(d)
	h.pumpUntil("the answer", func() bool { return d.err != "" })
	if !strings.Contains(d.err, "already in") || h.u.skl.dlg != d || !d.tick[0] || d.tick[1] {
		t.Error(d.err, d.tick)
	}
	h.send(press(key.NameEscape, 0))
	if h.u.skl.dlg != nil {
		t.Error("esc closes it")
	}
}

// TestSkillInstallWhere: a project of an organization, and every profile.
func TestSkillInstallWhere(t *testing.T) {
	h := skillsHarness(t)
	os.MkdirAll(filepath.Join(h.u.home, "Secure", "Claudes", "Globex"), 0o755)
	h.u.openSkillDialog(filepath.Join(h.source(), "plain"))
	d := h.u.skl.dlg
	h.pumpUntil("it read", func() bool { return d.got != nil })
	h.clickButton("skWhere1")
	h.frame()
	if !h.has("Pick the project first") || d.dests(h.u) != nil {
		t.Error("no project yet")
	}
	h.u.skillDo(d)
	h.clickButton("skTo1") // Globex: no folders
	h.frame()
	if !h.has("no folders to install it in") {
		t.Error("none in Globex")
	}
	h.clickButton("skTo0")
	h.clickButton("skProj0")
	if got := d.dests(h.u); !slices.Equal(got, []string{filepath.Join(h.u.root, "Acme", "api", ".claude", "skills")}) {
		t.Error(got)
	}
	h.clickButton("skWhere2")
	if t.Setenv("CLAUDE_PROFILE", ""); claude.Profile(h.u.home, "Globex") != "Globex" {
		t.Fatal("the profile")
	}
	want := []string{filepath.Join(h.u.home, ".claude", "skills"), filepath.Join(h.u.home, "Secure", "Claudes", "Globex", "skills")}
	if got := d.dests(h.u); !slices.Equal(got, want) {
		t.Error(got)
	}
	h.clickButton("skDo")
	h.pumpUntil("both copies", func() bool { return h.u.skillAt(filepath.Join(want[1], "plain")) != nil })
	if h.u.skillAt(filepath.Join(want[0], "plain")) == nil {
		t.Error("the user's own")
	}
	h.u.orgList = nil
	h.u.openSkillDialog("")
	if d := h.u.skl.dlg; d.where != skillEverywhere || d.dests(h.u) == nil {
		t.Error("no organizations: everywhere")
	}
	h.u.skl.dlg.where = skillOneOrg
	if h.u.skl.dlg.dests(h.u) != nil {
		t.Error("no organization to install in")
	}
}

// TestSkillDialogLate: what comes back after the dialog closed is dropped,
// and a fetch that fails says why.
func TestSkillDialogLate(t *testing.T) {
	h := skillsHarness(t)
	defer func(f func(skills.Ref) (*skills.Fetched, error)) { fetchSkills = f }(fetchSkills)
	go1, gone := make(chan bool), make(chan bool, 1)
	fetchSkills = func(skills.Ref) (*skills.Fetched, error) {
		<-go1
		defer func() { gone <- true }()
		return nil, errors.New("no network")
	}
	h.u.openSkillDialog("globex-org/skills")
	h.frame()
	if !h.has("Fetching https://github.com/globex-org/skills") {
		t.Error("says what it does")
	}
	late := h.u.skl.dlg
	h.clickButton("skCancel")
	go1 <- true
	<-gone
	h.u.openSkillDialog("globex-org/skills")
	d := h.u.skl.dlg
	go1 <- true
	h.pumpUntil("why", func() bool { return d.err == "no network" })
	if late.err != "" {
		t.Error("the closed one's answer")
	}
	h.u.closeSkillDialog()
	h.u.closeSkillDialog()

	// closed while it installs: it still goes in
	fetchSkills = skills.Fetch
	h.u.openSkillDialog(filepath.Join(h.source(), "plain"))
	d = h.u.skl.dlg
	h.pumpUntil("it read", func() bool { return d.got != nil })
	h.u.skillDo(d)
	h.u.closeSkillDialog()
	h.pumpUntil("it in", func() bool { return h.u.skillAt(filepath.Join(h.acme(), "plain")) != nil })
}

// TestSkillPalette: both are in the palette.
func TestSkillPalette(t *testing.T) {
	h := newHarness(t)
	h.u.home = t.TempDir()
	for _, it := range h.u.palItems() {
		if it.id == "act:skillnew" {
			it.run()
		}
	}
	if h.u.view != viewSkills || h.u.skl.dlg == nil {
		t.Error("Install skill")
	}
}

// TestSkillBroken: one it can't read says so, one with a program and a link
// to elsewhere says both, and the arrows scroll a long list.
func TestSkillBroken(t *testing.T) {
	h := skillsHarness(t)
	real := filepath.Join(t.TempDir(), "linked")
	h.skill(real, "Elsewhere")
	h.put(filepath.Join(real, "run.sh"), "echo")
	if err := os.Symlink(real, filepath.Join(h.acme(), "linked")); err != nil {
		t.Skip("no symlinks here: ", err)
	}
	h.skill(filepath.Join(h.acme(), "sly"), "")
	os.Symlink(real, filepath.Join(h.acme(), "sly", "x"))
	for i := range 60 {
		h.skill(filepath.Join(h.u.home, ".claude", "skills", "z"+string(rune('0'+i/10))+string(rune('0'+i%10))), "")
	}
	h.u.skl.open = map[string]bool{filepath.Join(h.u.home, ".claude", "skills"): false}
	h.u.openSkills()
	h.u.openSkills() // the first answer is late: dropped
	h.pumpUntil("them", func() bool { return h.u.skillAt(filepath.Join(h.acme(), "sly")) != nil })
	h.u.skillShow(*h.u.skillAt(filepath.Join(h.acme(), "linked")))
	h.frame()
	if !h.has("A link to") || !h.has("1 program in it") {
		t.Error("the link")
	}
	h.u.skillShow(*h.u.skillAt(filepath.Join(h.acme(), "sly")))
	h.frame()
	if !h.has("Not read: ") {
		t.Error("the one it can't read")
	}
	h.u.skl.list.ScrollTo(0)
	h.frame()
	h.send(press(key.NameUpArrow, 0))
	h.frame()
	if h.u.skl.list.Position.First == 0 {
		t.Error("the one shown stays out of view")
	}
}

package skills

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// put writes files (path → text) under dir.
func put(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, s := range files {
		p = filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func md(name, desc string) string {
	return "---\nname: " + name + "\ndescription: " + desc + "\n---\n# " + name + "\n"
}

func link(t *testing.T, to, at string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(at), 0o755)
	if err := os.Symlink(to, at); err != nil {
		t.Skip("no symlinks here: ", err)
	}
}

func keys(g Group) (out []string) {
	for _, s := range g.Skills {
		out = append(out, s.Key)
	}
	return out
}

// TestScan: each profile's, organization's and project's skills, who sees
// them, and the plugins that are on.
func TestScan(t *testing.T) {
	home := t.TempDir()
	work := filepath.Join(home, "Work")
	prof := filepath.Join(home, "Secure", "Claudes", "Globex")
	cache := filepath.Join(home, ".claude", "plugins", "cache", "m")
	rec := func(m map[string]any) string { j, _ := json.Marshal(map[string]any{"plugins": m}); return string(j) }
	at := func(scope, path, project string) []map[string]string {
		return []map[string]string{{"scope": scope, "installPath": path, "projectPath": project}}
	}
	put(t, home, map[string]string{
		".claude/skills/notes/SKILL.md":      md("other-name", "Takes notes"),
		".claude/skills/.trash/old/SKILL.md": md("old", ""),
		".claude/skills/synced/x/SKILL.md":   md("x", ""),
		".claude/settings.json":              `{"enabledPlugins":{"kit@m":true,"off@m":false,"bare@m":true}}`,
		".claude/plugins/installed_plugins.json": rec(map[string]any{
			"kit@m": at("user", filepath.Join(cache, "kit"), ""), "off@m": at("user", filepath.Join(cache, "kit"), ""), "bare@m": at("user", filepath.Join(cache, "bare"), ""),
			"here@m":  append(at("project", filepath.Join(cache, "kit"), filepath.Join(work, "Acme", "web")), at("project", "", "")...),
			"local@m": at("local", filepath.Join(cache, "kit"), filepath.Join(work, "Acme", "api")),
			"gone@m":  at("project", filepath.Join(cache, "kit"), filepath.Join(work, "Acme", "none"))}),
		".claude/plugins/cache/m/kit/skills/a/SKILL.md":                   md("a", ""),
		".claude/plugins/cache/m/kit/skills/b/SKILL.md":                   md("b", ""),
		".claude/plugins/cache/m/kit/.claude-plugin/plugin.json":          `{"description":"A kit"}`,
		".claude/plugins/cache/m/bare/README.md":                          "no skills",
		"Secure/Claudes/Globex/skills/own/SKILL.md":                       md("own", ""),
		"Secure/Claudes/Globex/plugins/installed_plugins.json":            rec(map[string]any{"corp@m": at("managed", filepath.Join(cache, "corp"), "")}),
		"Secure/Claudes/Globex/plugins/cache/m/corp/skills/rule/SKILL.md": md("rule", ""),
		"Work/Acme/.claude/skills/deploy/SKILL.md":                        md("deploy", "Deploys"),
		"Work/Acme/web/.claude/skills/ui/SKILL.md":                        md("ui", ""),
		"Work/Acme/web/.claude/settings.json":                             `{"enabledPlugins":{"here@m":true}}`,
		"Work/Acme/api/.claude/settings.local.json":                       `{"enabledPlugins":{"local@m":true}}`,
		"Work/Acme/a/b/c/.claude/skills/deep/SKILL.md":                    md("deep", ""),
		"Work/Acme/a/b/c/d/.claude/skills/deeper/SKILL.md":                md("deeper", ""),
		"Work/Acme/node_modules/x/.claude/skills/dep/SKILL.md":            md("dep", ""),
		"Work/Acme/.worktrees/x/.claude/skills/wt/SKILL.md":               md("wt", ""),
		"Work/Acme/Inner/.claude/skills/inner/SKILL.md":                   md("inner", ""),
	})
	_ = prof
	gs := Scan(home, []Org{{"Acme", filepath.Join(work, "Acme"), ""}, {"Inner", filepath.Join(work, "Acme", "Inner"), ""}, {"Globex", filepath.Join(work, "Globex"), "Globex"}})
	type row struct {
		kind, title, orgs, keys string
	}
	var got []row
	for _, g := range gs {
		got = append(got, row{g.Kind, g.Title, strings.Join(g.Orgs, ","), strings.Join(keys(g), ",")})
	}
	want := []row{
		{Personal, "Personal", "Acme,Inner", "notes"},
		{Personal, "Personal · Globex's profile", "Globex", "own"},
		{OrgWide, "Acme", "Acme", "deploy"},
		{Project, "Acme / a/b/c", "Acme", "deep"},
		{Project, "Acme / web", "Acme", "ui"},
		{OrgWide, "Inner", "Inner", "inner"},
		{Plugins, "Plugins", "Acme,Inner", "here@m,kit@m,local@m"},
		{Plugins, "Plugins · Globex's profile", "Globex", "corp@m"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got\n%v\nwant\n%v", got, want)
	}
	if s := gs[0].Skills[0]; s.Desc != "Takes notes" || s.Name() != "notes" {
		t.Errorf("%+v", s)
	}
	kit := gs[6].Skills[1]
	if kit.Name() != "kit" || kit.Desc != "A kit" || !slices.Equal(kit.Holds, []string{"a", "b"}) || kit.Fixed {
		t.Errorf("%+v", kit)
	}
	if c := gs[7].Skills[0]; !c.Fixed || !slices.Equal(c.Holds, []string{"rule"}) {
		t.Errorf("managed, its path in the profile: %+v", c)
	}
}

// TestListLink: a linked skill says where it really is.
func TestListLink(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"real/x/SKILL.md": md("x", "")})
	link(t, filepath.Join(dir, "real", "x"), filepath.Join(dir, "skills", "x"))
	ss := List(filepath.Join(dir, "skills"))
	real, _ := filepath.EvalSymlinks(filepath.Join(dir, "real", "x"))
	if len(ss) != 1 || ss[0].Link != real {
		t.Fatalf("%+v", ss)
	}
}

// TestOff: turned off and on again per organization, and a file that
// doesn't read is left alone.
func TestOff(t *testing.T) {
	org := t.TempDir()
	if o := Off(org); o != nil {
		t.Fatal(o)
	}
	for _, k := range []string{"b", "a", "b"} {
		if err := SetOff(org, k, true); err != nil {
			t.Fatal(err)
		}
	}
	if o := Off(org); !slices.Equal(o, []string{"a", "b"}) {
		t.Fatal(o)
	}
	if err := SetOff(org, "a", false); err != nil || !slices.Equal(Off(org), []string{"b"}) {
		t.Fatal(err, Off(org))
	}
	os.WriteFile(offFile(org), []byte("{"), 0o644)
	if err := SetOff(org, "c", true); err == nil || Off(org) != nil {
		t.Error("overwrote a file it can't read")
	}
	file := filepath.Join(org, "file")
	os.WriteFile(file, nil, 0o644)
	if SetOff(file, "a", true) == nil {
		t.Error("no folder to write in")
	}
	org = t.TempDir()
	os.MkdirAll(offFile(org)+".tmp", 0o755)
	if SetOff(org, "a", true) == nil {
		t.Error("the write failed")
	}
}

// TestArgs: one --settings with both switches, none when all is on.
func TestArgs(t *testing.T) {
	if a := Args(nil); a != nil {
		t.Fatal(a)
	}
	a := Args([]string{"deploy", "kit@m"})
	if want := []string{"--settings", `{"enabledPlugins":{"kit@m":false},"skillOverrides":{"deploy":"off"}}`}; !slices.Equal(a, want) {
		t.Fatal(a)
	}
}

// TestParse: the frontmatter as YAML, and line by line when it isn't.
func TestParse(t *testing.T) {
	h := Parse([]byte("\ufeff---\r\nname: x\r\ndescription: >\r\n  Two\r\n  lines\r\nallowed-tools:\r\n  - Read\r\n  - Bash(git *)\r\nhooks: {}\r\n---\r\nBody\r\n"))
	if h.Desc != "Two lines" || !slices.Equal(h.Tools, []string{"Read", "Bash(git *)"}) || !h.Hooks || h.Body != "Body" {
		t.Errorf("%+v", h)
	}
	h = Parse([]byte("---\ndescription: Use when: asked\nallowed-tools: Bash(rm *)\nhooks:\n  PreToolUse: x\n---\nBody"))
	if h.Desc != "Use when: asked" || !slices.Equal(h.Tools, []string{"Bash(rm *)"}) || !h.Hooks {
		t.Errorf("not YAML: %+v", h)
	}
	for _, s := range []string{"# No head", "---\nname: x\nno end"} {
		if h := Parse([]byte(s)); h.Body != s || h.Desc != "" {
			t.Errorf("%q: %+v", s, h)
		}
	}
	if h := Parse([]byte("---\n---")); h.Body != "" {
		t.Errorf("%+v", h)
	}
}

// TestInspect: what a skill can run, its files with SKILL.md first, and
// links: followed inside what was fetched, refused outside.
func TestInspect(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "s")
	put(t, root, map[string]string{
		"s/SKILL.md":       "---\ndescription: d\n---\nNow: !`git status`\n```!\nls -la\n```\n",
		"s/A.md":           "first by name",
		"s/scripts/run.PY": "print()",
		"s/scripts/tool":   "#!/bin/sh",
		"s/logo.png":       "\x89PNG\x00",
		"s/.git/config":    "x",
		"s/.desk.json":     "{}",
		"shared.md":        "shared text",
	})
	os.Chmod(filepath.Join(dir, "scripts", "tool"), 0o755)
	d, err := Inspect(root, dir)
	if err != nil {
		t.Fatal(err)
	}
	var rels []string
	for _, f := range d.Files {
		rels = append(rels, f.Rel)
	}
	if !slices.Equal(rels, []string{"SKILL.md", "scripts/run.PY", "scripts/tool", "A.md", "logo.png"}) && runtime.GOOS != "windows" {
		t.Error(rels)
	}
	if want := []string{"scripts/run.PY", "scripts/tool"}; runtime.GOOS != "windows" && !slices.Equal(d.Scripts, want) {
		t.Error(d.Scripts)
	}
	if !slices.Equal(d.Commands, []string{"git status", "ls -la"}) {
		t.Error(d.Commands)
	}
	if d.Read("A.md") != "first by name" || d.Read("logo.png") != "" || d.Read("none") != "" {
		t.Error("read")
	}
	if _, err := Inspect(root, filepath.Join(root, "none")); err == nil {
		t.Error("no folder")
	}
	if _, err := Inspect(filepath.Join(root, "none"), dir); err == nil {
		t.Error("no root")
	}

	at := filepath.Join(dir, "link")
	link(t, filepath.Join(root, "shared.md"), at)
	if d, err := Inspect(root, dir); err != nil || d.Read("link") != "shared text" {
		t.Error("a link inside: ", err)
	}
	secret := filepath.Join(t.TempDir(), "id_rsa")
	os.WriteFile(secret, []byte("key"), 0o600)
	for to, why := range map[string]string{secret: "links outside", filepath.Join(root, "gone"): "broken link", filepath.Join(dir, "scripts"): "isn't a file"} {
		os.Remove(at)
		link(t, to, at)
		if _, err := Inspect(root, dir); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v", why, err)
		}
	}
	os.Remove(at)
	big, _ := os.Create(at)
	big.Truncate(bytesMax + 1)
	big.Close()
	if _, err := Inspect(root, dir); err == nil || !strings.Contains(err.Error(), "too big") {
		t.Error(err)
	}
}

// TestInspectUnreadable: a folder it can't list is an error, not a skill
// with files missing from the review.
func TestInspectUnreadable(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissions don't stop this user")
	}
	root := t.TempDir()
	put(t, root, map[string]string{"SKILL.md": md("x", ""), "in/a": "a"})
	in := filepath.Join(root, "in")
	os.Chmod(in, 0)
	t.Cleanup(func() { os.Chmod(in, 0o755) })
	if _, err := Inspect(root, root); err == nil {
		t.Error("read it")
	}
}

// TestParseRef: every way to name a source.
func TestParseRef(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, "mine"), 0o755)
	for in, want := range map[string]Ref{
		"~/mine":                                                  {Local: filepath.Join(home, "mine")},
		filepath.Join(home, "mine"):                               {Local: filepath.Join(home, "mine")},
		"globex-org/skills":                                       {URL: "https://github.com/globex-org/skills"},
		"globex-org/skills/a/b":                                   {URL: "https://github.com/globex-org/skills", Sub: "a/b"},
		" https://example.com/o/r.git":                            {URL: "https://example.com/o/r.git"},
		"https://github.com/o/r/?tab=readme#x":                    {URL: "https://github.com/o/r"},
		"https://github.com/o/r/tree/main/skills/pdf":             {URL: "https://github.com/o/r", Branch: "main", Sub: "skills/pdf"},
		"https://github.com/o/r/blob/main/skills/pdf/SKILL.md":    {URL: "https://github.com/o/r", Branch: "main", Sub: "skills/pdf"},
		"https://gitlab.example.com/g/sub/r/-/tree/v1/skills/pdf": {URL: "https://gitlab.example.com/g/sub/r", Branch: "v1", Sub: "skills/pdf"},
		"git@example.com:o/r.git":                                 {URL: "git@example.com:o/r.git"},
		"ssh://git@example.com/o/r":                               {URL: "ssh://git@example.com/o/r"},
	} {
		if got, err := ParseRef(in, home); err != nil || got != want {
			t.Errorf("%q: %+v %v", in, got, err)
		}
	}
	for _, in := range []string{"", "pdf", "~/none", "ext::sh -c x", "--upload-pack=x", "http://example.com/o/r", "https://exa mple.com/\x7f"} {
		if r, err := ParseRef(in, home); err == nil {
			t.Errorf("%q: %+v", in, r)
		}
	}
}

// git runs git in dir, away from the user's own config.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-c", "user.name=me", "-c", "user.email=me@globex.com", "-c", "commit.gpgsign=false"}, args...)...)
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %s", args, out)
	}
}

// TestFetchInstall: a repository's skills, each once, one of them installed
// in two places with where it came from, and refused where it already is.
func TestFetchInstall(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	base := t.TempDir()
	repo := filepath.Join(base, "globex-org", "skills")
	put(t, repo, map[string]string{
		"SKILL.md":                 md("root", "The whole repository"),
		"skills/pdf/SKILL.md":      md("pdf", "Reads PDFs"),
		"skills/pdf/run.sh":        "echo",
		"skills/pdf/in/SKILL.md":   md("in", "inside another"),
		"a/b/c/pdf/SKILL.md":       md("pdf", "a copy"),
		"skills/bad name/SKILL.md": md("bad", ""),
		"node_modules/x/SKILL.md":  md("dep", ""),
		"skills/pdf/.desk.json":    `{"from":"a lie"}`,
		"docs/readme.md":           "x",
	})
	os.Chmod(filepath.Join(repo, "skills", "pdf", "run.sh"), 0o755)
	git(t, repo, "init", "-q", "-b", "main")
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-q", "-m", "x")
	defer func(s string) { github = s }(github)
	github = filepath.ToSlash(base) + "/"
	r, err := ParseRef("globex-org/skills", "")
	if err != nil {
		t.Fatal(err)
	}
	f, err := Fetch(r)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range f.Skills {
		names = append(names, s.Name)
	}
	if !slices.Equal(names, []string{"bad name", "pdf", "skills"}) {
		t.Fatal(names)
	}
	a, b := filepath.Join(base, "one", ".claude", "skills"), filepath.Join(base, "two")
	if err := f.Install(f.Skills[0], []string{a}); err == nil {
		t.Error("a name that can't be one")
	}
	if err := f.Install(f.Skills[1], []string{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := f.Install(f.Skills[1], []string{filepath.Join(base, "three"), a}); err == nil {
		t.Error("installed over it")
	}
	if _, err := os.Stat(filepath.Join(base, "three")); err == nil {
		t.Error("wrote the free one before looking at the taken one")
	}
	ss := List(b)
	if len(ss) != 1 || ss[0].Desc != "Reads PDFs" || ss[0].Source == nil {
		t.Fatalf("%+v", ss)
	}
	if s := ss[0].Source; s.From != r.URL || s.Path != "skills/pdf" || len(s.Commit) != 40 || s.Hash == "" {
		t.Errorf("%+v", s)
	}
	if fi, _ := os.Stat(filepath.Join(b, "pdf", "run.sh")); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o755 {
		t.Error(fi.Mode())
	}
	tmp := f.tmp
	f.Close()
	if _, err := os.Stat(tmp); err == nil {
		t.Error("the copy stays")
	}
	(*Fetched)(nil).Close()

	// a copy from a folder keeps where the original came from
	l, err := Fetch(Ref{Local: filepath.Join(b, "pdf")})
	if err != nil {
		t.Fatal(err)
	}
	c := filepath.Join(base, "copy")
	if err := l.Install(l.Skills[1], []string{c}); err != nil {
		t.Fatal(err)
	}
	if s := List(c)[0].Source; s.From != r.URL || s.Hash != ss[0].Source.Hash {
		t.Errorf("%+v", s)
	}
	l.Close()
	if _, err := os.Stat(filepath.Join(b, "pdf")); err != nil {
		t.Error("Close took the user's own folder")
	}

	for why, r := range map[string]Ref{
		"no skills":  {Local: filepath.Join(repo, "docs")},
		"no folder":  {URL: r.URL, Sub: "nope"},
		"git clone":  {URL: filepath.Join(base, "none")},
		"no folder ": {Local: repo, Sub: "../../etc-none"},
	} {
		if _, err := Fetch(r); err == nil || !strings.Contains(err.Error(), strings.TrimSpace(why)) && why != "git clone" {
			t.Errorf("%s: %v", why, err)
		}
	}
	if f, err := Fetch(Ref{URL: r.URL, Sub: "skills/pdf"}); err != nil || len(f.Skills) != 2 {
		t.Errorf("a folder of it: %v", err)
	} else {
		f.Close()
	}
}

// TestInstallFails: what can't be written or read says so and leaves
// nothing half there.
func TestInstallFails(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"x/SKILL.md": md("x", ""), "x/a": "a", "file": ""})
	f, err := Fetch(Ref{Local: filepath.Join(dir, "x")})
	if err != nil {
		t.Fatal(err)
	}
	s := f.Skills[0]
	if f.Install(s, []string{filepath.Join(dir, "file", "in")}) == nil {
		t.Error("no folder to make")
	}
	gone := s
	gone.Files = append(slices.Clone(s.Files), Item{Rel: "b", path: filepath.Join(dir, "none")})
	clash := s
	clash.Files = append(slices.Clone(s.Files), Item{Rel: "a/b", path: s.Files[0].path})
	note := s
	note.Files = append(slices.Clone(s.Files), Item{Rel: sourceFile + "/b", path: s.Files[0].path})
	to := filepath.Join(dir, "to")
	for _, s := range []Found{gone, clash, note} {
		if f.Install(s, []string{to}) == nil {
			t.Error("installed it")
		}
	}
	if ents, _ := os.ReadDir(to); len(ents) != 0 {
		t.Error("left ", ents)
	}
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		os.Chmod(to, 0o500)
		defer os.Chmod(to, 0o755)
		if f.Install(s, []string{to}) == nil {
			t.Error("a folder it can't write in")
		}
	}
	t.Setenv("TMPDIR", filepath.Join(dir, "none"))
	t.Setenv("TMP", filepath.Join(dir, "none"))
	if _, err := Fetch(Ref{URL: "https://example.com/o/r"}); err == nil {
		t.Error("no temporary folder")
	}
}

// TestReadLong: a file too long to show says how much is missing.
func TestReadLong(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, File), []byte(strings.Repeat("a", textMax)+"hid"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := Inspect(dir, dir)
	if got := d.Read(File); err != nil || !strings.HasSuffix(got, "a\n\n[3 more bytes, not shown here]") {
		t.Fatalf("%v, ends %q", err, got[max(0, len(got)-50):])
	}
}

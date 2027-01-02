package skills

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/lfdominguez/desk/internal/gitw"
)

// File is what makes a folder a skill.
const File = "SKILL.md"

// sourceFile is desk's own note in a skill it installed: where from, and how
// it was then, so an update can tell what changed.
const sourceFile = ".desk.json"

// Source is where an installed skill came from.
type Source struct {
	From   string    `json:"from"`             // the repository or folder, as desk fetched it
	Path   string    `json:"path"`             // the skill's folder in it
	Branch string    `json:"branch,omitempty"` // "" its default one
	Commit string    `json:"commit,omitempty"` // "" a folder
	At     time.Time `json:"at"`
	Hash   string    `json:"hash"` // of its files as installed: differs once edited
}

func readSource(dir string) *Source {
	raw, err := os.ReadFile(filepath.Join(dir, sourceFile))
	var s Source
	if err != nil || json.Unmarshal(raw, &s) != nil {
		return nil
	}
	return &s
}

// Head is what desk reads of a SKILL.md.
type Head struct {
	Desc  string
	Tools []string // allowed-tools: what it may use without asking
	Hooks bool     // it runs commands around Claude's tools
	Body  string   // past the frontmatter
}

// Parse reads a SKILL.md. Frontmatter that isn't YAML (a description with a
// bare ": " in it is common) is read line by line, so what it can run is
// still told.
func Parse(raw []byte) Head {
	s := strings.ReplaceAll(strings.TrimPrefix(string(raw), "\ufeff"), "\r\n", "\n")
	rest, ok := strings.CutPrefix(s, "---\n")
	if !ok {
		return Head{Body: s}
	}
	head, body, ok := strings.Cut("\n"+rest, "\n---")
	if !ok {
		return Head{Body: s}
	}
	if _, after, ok := strings.Cut(body, "\n"); ok { // past the fence's own line
		body = after
	} else {
		body = ""
	}
	h := Head{Body: strings.TrimSpace(body)}
	m := map[string]any{}
	if yaml.Unmarshal([]byte(head), &m) != nil {
		m = map[string]any{}
		for _, l := range strings.Split(head, "\n") {
			if k, v, ok := strings.Cut(l, ":"); ok && k == strings.TrimSpace(k) {
				m[k] = strings.Trim(strings.TrimSpace(v), `"'`)
			}
		}
	}
	h.Desc, _ = m["description"].(string)
	h.Desc = strings.Join(strings.Fields(h.Desc), " ")
	_, h.Hooks = m["hooks"]
	switch t := m["allowed-tools"].(type) {
	case string:
		h.Tools = []string{t} // comma or space separated, with both inside Bash(…): shown as written
	case []any:
		for _, x := range t {
			h.Tools = append(h.Tools, fmt.Sprint(x))
		}
	}
	return h
}

// Item is one file of a skill.
type Item struct {
	Rel  string // from the skill's folder, with slashes
	path string // where its bytes are, past a link
	exec bool
	size int64
}

// Detail is a skill read whole: its files and what they can run.
type Detail struct {
	Head
	Raw      string
	Files    []Item
	Scripts  []string // files that are programs
	Commands []string // shell commands its text runs as it loads
}

// Read is the text of its file rel, at most textMax; "" when it isn't text.
func (d Detail) Read(rel string) string {
	for _, f := range d.Files {
		if f.Rel == rel {
			raw, err := os.ReadFile(f.path)
			if err != nil || bytes.IndexByte(raw[:min(len(raw), 8000)], 0) >= 0 {
				return ""
			}
			if more := len(raw) - textMax; more > 0 { // told: what isn't shown would still reach Claude
				return fmt.Sprintf("%s\n\n[%d more bytes, not shown here]", raw[:textMax], more)
			}
			return string(raw)
		}
	}
	return ""
}

const (
	textMax  = 256 << 10
	filesMax = 2000     // a skill's files
	bytesMax = 50 << 20 // and their size
)

var (
	inline = regexp.MustCompile("!`([^`\n]+)`")
	block  = regexp.MustCompile("(?s)```!\\s*\n(.*?)```")
	named  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	progs  = []string{".sh", ".bash", ".zsh", ".fish", ".py", ".js", ".mjs", ".cjs", ".ts", ".rb", ".pl", ".php", ".lua", ".ps1", ".bat", ".cmd", ".exe"}
)

// Inspect reads the skill in dir, a folder inside root. A link in it is read
// as the file it points to, and refused when that is outside root (someone
// else's repository could point it at the user's keys) or a folder.
func Inspect(root, dir string) (Detail, error) {
	var d Detail
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return d, err
	}
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		return d, err
	}
	var total int64
	err = filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			if e.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if rel == sourceFile || rel == ".git" {
			return nil
		}
		real := p
		if e.Type()&fs.ModeSymlink != 0 {
			if real, err = filepath.EvalSymlinks(p); err != nil {
				return fmt.Errorf("%s is a broken link", rel)
			}
			if r, err := filepath.Rel(root, real); err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
				return fmt.Errorf("%s links outside what was fetched", rel)
			}
		}
		fi, err := os.Stat(real)
		if err != nil {
			return err
		}
		if !fi.Mode().IsRegular() {
			return fmt.Errorf("%s isn't a file", rel)
		}
		if total += fi.Size(); total > bytesMax || len(d.Files) == filesMax {
			return fmt.Errorf("too big for a skill: over %d files or %d MB", filesMax, bytesMax>>20)
		}
		f := Item{rel, real, fi.Mode()&0o111 != 0, fi.Size()}
		d.Files = append(d.Files, f)
		if f.exec || slices.Contains(progs, strings.ToLower(path.Ext(rel))) {
			d.Scripts = append(d.Scripts, rel)
		}
		return nil
	})
	if err != nil {
		return Detail{}, err
	}
	slices.SortStableFunc(d.Files, func(a, b Item) int { // SKILL.md first, then what can run: the dialog shows only so many
		return cmp.Or(-cmp.Compare(b2i(a.Rel == File), b2i(b.Rel == File)),
			-cmp.Compare(b2i(slices.Contains(d.Scripts, a.Rel)), b2i(slices.Contains(d.Scripts, b.Rel))), cmp.Compare(a.Rel, b.Rel))
	})
	d.Raw = d.Read(File)
	d.Head = Parse([]byte(d.Raw))
	for _, re := range []*regexp.Regexp{inline, block} {
		for _, m := range re.FindAllStringSubmatch(d.Raw, -1) {
			d.Commands = append(d.Commands, strings.TrimSpace(m[1]))
		}
	}
	return d, nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Ref is what the user pasted, understood.
type Ref struct {
	Local  string // a folder on this machine, else
	URL    string // a repository
	Branch string // "" its default one
	Sub    string // the folder in it to look in
}

// github is where owner/repo is; a var tests point at a local folder.
var github = "https://github.com/"

var (
	short = regexp.MustCompile(`^[\w.-]+/[\w.-]+(/[\w./-]+)?$`)
	scp   = regexp.MustCompile(`^[\w.-]+@[\w.-]+:[^:]+$`)
)

// ParseRef reads a folder (~/ or a full path), owner/repo[/folder] on
// GitHub, a GitHub or GitLab page of a folder or file, or a git address.
func ParseRef(s, home string) (Ref, error) {
	s = strings.TrimSpace(s)
	if rest, ok := strings.CutPrefix(s, "~/"); ok {
		s = filepath.Join(home, rest)
	}
	switch {
	case s == "":
		return Ref{}, errors.New("paste a repository or a folder first")
	case filepath.IsAbs(s):
		if fi, err := os.Stat(s); err != nil || !fi.IsDir() {
			return Ref{}, fmt.Errorf("%s isn't a folder", s)
		}
		return Ref{Local: s}, nil
	case scp.MatchString(s):
		return Ref{URL: s}, nil
	case strings.HasPrefix(s, "ssh://"):
		return Ref{URL: s}, nil
	case strings.HasPrefix(s, "https://"):
		u, err := url.Parse(s)
		if err != nil {
			return Ref{}, err
		}
		u.RawQuery, u.Fragment = "", ""
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		// …/tree/<branch>/<folder>, GitLab's with a /-/ before. ponytail: a
		// branch with a slash in its name reads as its first part
		if i := slices.IndexFunc(parts, func(p string) bool { return p == "tree" || p == "blob" }); i >= 2 && len(parts) > i+1 {
			r := Ref{Branch: parts[i+1], Sub: strings.Join(parts[i+2:], "/")}
			if parts[i] == "blob" {
				r.Sub = path.Dir(r.Sub)
			}
			u.Path = "/" + strings.Join(slices.DeleteFunc(parts[:i], func(p string) bool { return p == "-" }), "/")
			r.URL = u.String()
			return r, nil
		}
		u.Path = "/" + strings.Join(parts, "/")
		return Ref{URL: u.String()}, nil
	case short.MatchString(s):
		p := strings.SplitN(s, "/", 3)
		r := Ref{URL: github + p[0] + "/" + p[1]}
		if len(p) == 3 {
			r.Sub = p[2]
		}
		return r, nil
	}
	return Ref{}, errors.New("not a repository or a folder: paste a link, owner/repo or a folder's path")
}

// Found is a skill a fetch brought.
type Found struct {
	Name string
	Dir  string // in the fetched folder
	Detail
	Err error // why it can't be installed
}

// Fetched is a repository or folder read for skills; Close drops its copy.
type Fetched struct {
	Ref
	Commit string
	Skills []Found
	root   string
	tmp    string
}

// Close removes the copy Fetch made.
func (f *Fetched) Close() {
	if f != nil && f.tmp != "" {
		os.RemoveAll(f.tmp)
	}
}

// Fetch reads what r points at: a repository's latest commit, copied to a
// temporary folder, or a local folder where it is. Nothing of it runs.
func Fetch(r Ref) (*Fetched, error) {
	f := &Fetched{Ref: r, root: r.Local}
	if r.URL != "" {
		tmp, err := os.MkdirTemp("", "desk-skill-")
		if err != nil {
			return nil, err
		}
		f.tmp, f.root = tmp, filepath.Join(tmp, "repo")
		if f.Commit, err = gitw.Clone(r.URL, r.Branch, f.root); err != nil {
			f.Close()
			return nil, err
		}
	}
	at := f.root
	if r.Sub != "" {
		at = filepath.Join(f.root, filepath.FromSlash(path.Clean("/"+r.Sub))) // cleaned as absolute: never above it
		if fi, err := os.Stat(at); err != nil || !fi.IsDir() {
			f.Close()
			return nil, fmt.Errorf("no folder %s in it", r.Sub)
		}
	}
	f.find(at)
	if len(f.Skills) == 0 {
		f.Close()
		return nil, errors.New("no skills in it: no folder there has a " + File)
	}
	return f, nil
}

// find lists the skills under at, one per name: the one nearest the top, as
// repositories keep copies for each agent (.claude/skills, .agents/skills).
func (f *Fetched) find(at string) {
	at, _ = filepath.EvalSymlinks(at) // a linked folder: WalkDir wouldn't go in
	var dirs []string
	filepath.WalkDir(at, func(p string, e fs.DirEntry, err error) error {
		if err != nil || !e.IsDir() {
			return nil
		}
		if e.Name() == ".git" || e.Name() == "node_modules" {
			return filepath.SkipDir
		}
		if _, err := os.Stat(filepath.Join(p, File)); err == nil {
			dirs = append(dirs, p)
			if p != at { // what is inside a skill is its own; a repository that is one may hold more
				return filepath.SkipDir
			}
		}
		return nil
	})
	slices.SortStableFunc(dirs, func(a, b string) int {
		return strings.Count(a, string(filepath.Separator)) - strings.Count(b, string(filepath.Separator))
	})
	root, _ := filepath.EvalSymlinks(f.root)
	for _, d := range dirs {
		name := filepath.Base(d)
		if d == root && f.URL != "" { // the whole repository: by its name, not the temporary folder's
			name = strings.TrimSuffix(path.Base(strings.ReplaceAll(f.URL, ":", "/")), ".git")
		}
		if slices.ContainsFunc(f.Skills, func(s Found) bool { return s.Name == name }) {
			continue
		}
		s := Found{Name: name, Dir: d}
		s.Detail, s.Err = Inspect(f.root, d)
		if s.Err == nil && !named.MatchString(name) {
			s.Err = fmt.Errorf("%q can't name a skill", name)
		}
		f.Skills = append(f.Skills, s)
	}
	slices.SortFunc(f.Skills, func(a, b Found) int { return cmp.Compare(a.Name, b.Name) })
}

// Install copies s into each of dirs (skills folders) as its own files, no
// links. Nothing is written when one of them already has a skill of its name.
func (f *Fetched) Install(s Found, dirs []string) error {
	if s.Err != nil {
		return s.Err
	}
	for _, d := range dirs {
		if _, err := os.Lstat(filepath.Join(d, s.Name)); err == nil {
			return fmt.Errorf("%s is already in %s", s.Name, d)
		}
	}
	root, _ := filepath.EvalSymlinks(f.root)
	rel, _ := filepath.Rel(root, s.Dir)
	src := Source{From: cmp.Or(f.URL, f.Local), Path: filepath.ToSlash(rel), Branch: f.Branch, Commit: f.Commit}
	if f.Local != "" { // a copy of one desk installed still comes from there
		if was := readSource(s.Dir); was != nil {
			src = *was
		}
	}
	src.At = time.Now().UTC()
	for _, d := range dirs {
		if err := s.copyTo(filepath.Join(d, s.Name), src); err != nil {
			return err
		}
	}
	return nil
}

// copyTo writes s as the folder to, beside it first so a failure leaves
// nothing half there.
func (s Found) copyTo(to string, src Source) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(to), ".desk-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	os.Chmod(tmp, 0o755) // MkdirTemp's is 0700: a repository's other users read it too
	sum := sha256.New()
	for _, f := range s.Files {
		raw, err := os.ReadFile(f.path)
		if err != nil {
			return err
		}
		fmt.Fprintf(sum, "%s\x00%d\x00", f.Rel, len(raw))
		sum.Write(raw)
		dst, mode := filepath.Join(tmp, filepath.FromSlash(f.Rel)), fs.FileMode(0o644)
		if f.exec {
			mode = 0o755
		}
		if err := errors.Join(os.MkdirAll(filepath.Dir(dst), 0o755), os.WriteFile(dst, raw, mode)); err != nil {
			return err
		}
	}
	src.Hash = hex.EncodeToString(sum.Sum(nil))
	raw, _ := json.MarshalIndent(src, "", "  ")
	if err := os.WriteFile(filepath.Join(tmp, sourceFile), append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, to)
}

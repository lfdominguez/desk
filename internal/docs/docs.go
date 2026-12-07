// Package docs is desk's own documentation, the docs site's pages compiled
// into one embedded file, for the Desk agent to read and search.
package docs

//go:generate go run gen.go

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// Max caps one answer, so a tool result never floods a Claude's context.
const Max = 40 << 10

//go:embed pages.md.gz
var packed []byte

// Entry is one page as the index lists it.
type Entry struct{ Path, Title, Description string }

// Hit is one section a search found: Ref is path#heading, Title its
// heading trail, Snippet its sentences that matter most, URL its place on
// the docs site.
type Hit struct{ Ref, Title, Snippet, URL string }

type doc struct {
	Entry
	text string // the page as compiled, its title line first
}

// section is a heading's part of a page: its text runs to the next heading
// of its level or above (whole), or to the next heading at all (own).
type section struct {
	slug, heading string
	whole, own    string
	level         int // 0 for the intro, 2 for ##…
}

var pages = sync.OnceValue(func() []doc { return parse(unpack(packed)) })

// unpack is the embedded file's text.
func unpack(b []byte) string {
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return ""
	}
	t, _ := io.ReadAll(r)
	return string(t)
}

// parse splits Compile's output into its pages.
func parse(s string) []doc {
	var ds []doc
	for _, part := range strings.Split(s, sep)[1:] {
		p, text, _ := strings.Cut(part, " -->\n")
		title, rest, _ := strings.Cut(strings.TrimPrefix(text, "# "), "\n")
		desc, _, _ := strings.Cut(strings.TrimPrefix(rest, "> "), "\n")
		ds = append(ds, doc{Entry{p, title, desc}, "# " + strings.TrimSpace(text)})
	}
	return ds
}

// Index lists every page.
func Index() []Entry {
	var es []Entry
	for _, d := range pages() {
		es = append(es, d.Entry)
	}
	return es
}

// IndexText is Index one page a line: "path — title: description".
func IndexText() string {
	var b strings.Builder
	for _, e := range Index() {
		fmt.Fprintf(&b, "%s — %s: %s\n", e.Path, e.Title, e.Description)
	}
	return b.String()
}

// Page is a page by its path (sessions/desk-agent, or a site link like
// /sessions/desk-agent/), or one of its sections with path#heading (the
// heading's link slug or its words), capped at Max.
func Page(ref string) (string, error) {
	p, head, _ := strings.Cut(ref, "#")
	p = strings.TrimSuffix(strings.Trim(strings.TrimSpace(p), "/"), ".mdx")
	if p == "" {
		p = "index"
	}
	i := slices.IndexFunc(pages(), func(d doc) bool { return d.Path == p })
	if i < 0 {
		return "", fmt.Errorf("no page %q: docs_search finds the right one", p)
	}
	d := pages()[i]
	if head == "" {
		return clip(d.text), nil
	}
	want := slug(head)
	var heads []string
	for _, s := range sections(d.text) {
		if s.slug == want {
			return clip(fmt.Sprintf("From %s (%s):\n\n%s", d.Path, d.Title, s.whole)), nil
		}
		heads = append(heads, s.slug)
	}
	return "", fmt.Errorf("no section %q in %s; it has: %s", head, d.Path, strings.Join(heads, ", "))
}

// sections are a page's parts: the intro (no slug) and one per heading.
func sections(text string) []section {
	type head struct {
		level, line int
		text        string
	}
	lines := strings.Split(text, "\n")
	heads := []head{{0, 0, ""}}
	fence := false
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if n := len(l) - len(strings.TrimLeft(l, "#")); !fence && i > 0 && n >= 2 && n <= 6 && strings.HasPrefix(l[n:], " ") {
			heads = append(heads, head{n, i, strings.TrimSpace(l[n:])})
		}
	}
	var ss []section
	for i, h := range heads {
		own, whole := len(lines), len(lines)
		if i+1 < len(heads) {
			own = heads[i+1].line
		}
		for _, n := range heads[i+1:] {
			if h.level > 0 && n.level <= h.level {
				whole = n.line
				break
			}
		}
		if h.level == 0 {
			whole = own
		}
		ss = append(ss, section{slug(h.text), h.text, strings.Join(lines[h.line:whole], "\n"), strings.Join(lines[h.line:own], "\n"), h.level})
	}
	return ss
}

// slug is a heading's link anchor, as the docs site makes it: lower case,
// punctuation dropped, spaces as hyphens.
func slug(h string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(h)) {
		switch {
		case r == ' ' || r == '-':
			b.WriteRune('-')
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// clip cuts text over Max at a line, saying so.
func clip(text string) string {
	if len(text) <= Max {
		return text
	}
	cut := strings.LastIndexByte(text[:Max], '\n')
	if cut < 0 {
		cut = Max
	}
	return text[:cut] + fmt.Sprintf("\n\n[cut at %d KB of %d KB: read one section with path#heading]", Max>>10, len(text)>>10)
}

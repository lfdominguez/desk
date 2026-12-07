package docs

import (
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

const sample = `---
title: Desk agent
description: "desk's own Claude: the board and settings."
---

import { Steps } from '@astrojs/starlight/components';

The **Desk agent** acts for you. Press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>A</kbd>.

<figure class="cut">

![The floating card over the board](../../../assets/shots/float.png)

<figcaption>The card, open.</figcaption>
</figure>

<Steps>
1. Open it.
</Steps>

<Tabs>
<TabItem label="Linux">
Run it.
</TabItem>
</Tabs>

  <LinkCard title="Keys" href="/reference/keys/" description="Every shortcut." />

## Opening it

Click **Desk**, at \<top\>.

` + "```toml\n<keep>\n## not a heading\n```" + `

### From the phone

Telegram's General chat.

## Worktrees

Worktrees keep each card's branch.
`

// use points the package at pages compiled from files, for one test.
func use(t *testing.T, files map[string]string) {
	m := fstest.MapFS{}
	for p, s := range files {
		m[p] = &fstest.MapFile{Data: []byte(s)}
	}
	md, err := Compile(m)
	if err != nil {
		t.Fatal(err)
	}
	old := pages
	pages = func() []doc { return parse(string(md)) }
	t.Cleanup(func() { pages = old })
}

// TestCompile: frontmatter, imports, components, figures and screenshots
// become plain Markdown; code blocks stay as they are.
func TestCompile(t *testing.T) {
	use(t, map[string]string{"sessions/desk-agent.mdx": sample, "notes.txt": "no"})
	es := Index()
	if len(es) != 1 || es[0] != (Entry{"sessions/desk-agent", "Desk agent", "desk's own Claude: the board and settings."}) {
		t.Fatalf("index %+v", es)
	}
	p, err := Page("/sessions/desk-agent/")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# Desk agent\n", "Press Ctrl+Shift+A.", "[Screenshot: The floating card over the board]", "The card, open.",
		"1. Open it.", "**Linux**", "- [Keys](/reference/keys/): Every shortcut.", "at <top>.", "<keep>\n## not a heading"} {
		if !strings.Contains(p, want) {
			t.Errorf("no %q in:\n%s", want, p)
		}
	}
	for _, not := range []string{"import", "<figure", "<Steps", "<TabItem", "</Tabs", "<kbd", "png", "\n\n\n"} {
		if strings.Contains(p, not) {
			t.Errorf("%q left in:\n%s", not, p)
		}
	}
	if got := IndexText(); got != "sessions/desk-agent — Desk agent: desk's own Claude: the board and settings.\n" {
		t.Errorf("index text %q", got)
	}
}

// TestUnquote: single-quoted and bare frontmatter values.
func TestUnquote(t *testing.T) {
	for in, want := range map[string]string{` 'it''s' `: "it's", ` plain `: "plain", ` "a\"b" `: `a"b`, `'`: `'`} {
		if got := unquote(in); got != want {
			t.Errorf("unquote(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestPageSection: path#heading is that heading's part with its
// subheadings, by slug or words; unknown ones say what there is.
func TestPageSection(t *testing.T) {
	use(t, map[string]string{"sessions/desk-agent.mdx": sample, "index.mdx": "---\ntitle: desk\n---\nHome."})
	s, err := Page("sessions/desk-agent#Opening it")
	if err != nil || !strings.HasPrefix(s, "From sessions/desk-agent (Desk agent):\n\n## Opening it") || !strings.Contains(s, "General chat") || strings.Contains(s, "Worktrees") {
		t.Errorf("section %q, %v", s, err)
	}
	if s, err := Page("sessions/desk-agent#from-the-phone"); err != nil || strings.Contains(s, "Click") {
		t.Errorf("subsection %q, %v", s, err)
	}
	if _, err := Page("sessions/desk-agent#nope"); err == nil || !strings.Contains(err.Error(), "opening-it, from-the-phone, worktrees") {
		t.Errorf("unknown section: %v", err)
	}
	if _, err := Page("nope"); err == nil {
		t.Error("unknown page found")
	}
	if s, _ := Page("/"); !strings.Contains(s, "Home.") {
		t.Errorf("root %q", s)
	}
}

// TestSearch: more of the words first, then more matches with headings
// counting more; a snippet around the match; max honored.
func TestSearch(t *testing.T) {
	use(t, map[string]string{
		"a.mdx": "---\ntitle: A\n---\nintro\n\n## Branches\n\nworktree worktree worktree\n\n## Both\n\nA worktree on the phone.",
		"b.mdx": "---\ntitle: B\n---\n## Worktree\n\nOne.",
	})
	hits := Search("Worktree PHONE", 10)
	if len(hits) != 3 || hits[0].Ref != "a#both" || hits[1].Ref != "b#worktree" || hits[2].Ref != "a#branches" {
		t.Fatalf("hits %+v", hits)
	}
	if hits[0].Title != "A › Both" || !strings.Contains(hits[0].Snippet, "worktree on the phone") {
		t.Errorf("hit %+v", hits[0])
	}
	if h := Search("intro", 10); len(h) != 1 || h[0].Ref != "a" || h[0].Title != "A" {
		t.Errorf("intro %+v", h)
	}
	if len(Search("worktree", 1)) != 1 || Search("  ", 5) != nil || Search("zzz", 5) != nil {
		t.Error("max, blank or no match")
	}
}

// TestSnippet: long text is cut around the match, on rune boundaries.
func TestSnippet(t *testing.T) {
	text := strings.Repeat("é", 200) + " needle " + strings.Repeat("ü", 200)
	s := snippet(text, []string{"needle"})
	if !strings.HasPrefix(s, "…") || !strings.HasSuffix(s, "…") || !strings.Contains(s, "needle") {
		t.Errorf("snippet %q", s)
	}
	if strings.ToValidUTF8(s, "?") != s {
		t.Errorf("snippet cut a rune: %q", s)
	}
}

// TestClip: answers over Max are cut at a line and say so.
func TestClip(t *testing.T) {
	use(t, map[string]string{"big.mdx": "---\ntitle: Big\n---\n" + strings.Repeat("a line of the page\n", 4000)})
	s, _ := Page("big")
	if len(s) > Max+200 || !strings.HasSuffix(s, "[cut at 40 KB of 74 KB: read one section with path#heading]") || !strings.Contains(s, "page\n\n[cut") {
		t.Errorf("clipped to %d: %q", len(s), s[len(s)-100:])
	}
	if clip(strings.Repeat("x", Max+1)) != strings.Repeat("x", Max)+"\n\n[cut at 40 KB of 40 KB: read one section with path#heading]" {
		t.Error("no newline to cut at")
	}
}

// TestFresh: the embedded pages are the docs site's as they are now.
func TestFresh(t *testing.T) {
	site := os.DirFS("../../site/src/content/docs")
	if _, err := os.Stat("../../site/src/content/docs"); err != nil {
		t.Skip("no docs site here")
	}
	want, err := Compile(site)
	if err != nil {
		t.Fatal(err)
	}
	if unpack(packed) != string(want) {
		t.Fatal("pages.md.gz is stale: run go generate ./internal/docs")
	}
	if len(Index()) < 50 {
		t.Errorf("only %d pages embedded", len(Index()))
	}
}

// TestPack: what Pack writes unpacks to Compile's text; a bad file is none.
func TestPack(t *testing.T) {
	m := fstest.MapFS{"x.mdx": {Data: []byte("---\ntitle: X\n---\nBody.")}}
	b, err := Pack(m)
	md, _ := Compile(m)
	if err != nil || unpack(b) != string(md) || unpack([]byte("no")) != "" {
		t.Errorf("pack %v", err)
	}
	if _, err := Pack(badFS{m}); err == nil {
		t.Error("a page that can't be read packed")
	}
}

// badFS lists its files but can't read them.
type badFS struct{ fstest.MapFS }

func (badFS) ReadFile(string) ([]byte, error) { return nil, errors.New("unreadable") }

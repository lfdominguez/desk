package docs

import (
	"strings"
	"testing"
)

// TestStem: Porter2's own examples, each step's cases.
func TestStem(t *testing.T) {
	for w, want := range map[string]string{
		"consign": "consign", "consigned": "consign", "consigning": "consign", "consignment": "consign",
		"consistency": "consist", "consistently": "consist", "consolation": "consol", "consolatory": "consolatori",
		"consolidate": "consolid", "consolingly": "consol", "conspicuously": "conspicu", "constancy": "constanc",
		"knackeries": "knackeri", "knaves": "knave", "kneaded": "knead", "kneels": "kneel", "knightly": "knight",
		"knitting": "knit", "knives": "knive", "knocker": "knocker", "knopp": "knopp",
		"organizations": "organ", "organize": "organ", "generously": "generous", "communication": "communic",
		"arsenal": "arsenal", "caresses": "caress", "ponies": "poni", "ties": "tie", "cries": "cri", "gas": "gas",
		"gaps": "gap", "us": "us", "bus": "bus", "kiss": "kiss", "agreed": "agre", "feed": "feed", "hoping": "hope",
		"hopping": "hop", "luxuriating": "luxuri", "fizzed": "fizz", "happy": "happi", "say": "say", "by": "by",
		"enjoy": "enjoy", "relational": "relat", "conditional": "condit", "valenci": "valenc", "hesitanci": "hesit",
		"digitizer": "digit", "conformabli": "conform", "radicalli": "radic", "differentli": "differ",
		"vileli": "vile", "analogousli": "analog", "vietnamization": "vietnam", "predication": "predic",
		"operator": "oper", "feudalism": "feudal", "decisiveness": "decis", "hopefulness": "hope",
		"callousness": "callous", "formaliti": "formal", "sensitiviti": "sensit", "sensibiliti": "sensibl",
		"geology": "geolog", "fully": "fulli", "carelessli": "careless", "electrical": "electr", "triplicate": "triplic",
		"formalize": "formal", "electriciti": "electr", "hopeful": "hope", "goodness": "good", "demonstrative": "demonstr",
		"revival": "reviv", "allowance": "allow", "inference": "infer", "airliner": "airlin", "gyroscopic": "gyroscop",
		"adjustable": "adjust", "defensible": "defens", "irritant": "irrit", "replacement": "replac",
		"adjustment": "adjust", "dependent": "depend", "adoption": "adopt", "communism": "communism",
		"activate": "activ", "angulariti": "angular", "homologous": "homolog", "effective": "effect",
		"bowdlerize": "bowdler", "probate": "probat", "rate": "rate", "cease": "ceas", "controll": "control",
		"roll": "roll", "skies": "sky", "news": "news", "inning": "inning", "proceeding": "proceed",
		"'tis": "tis", "dog's": "dog", "a": "a", "yes": "yes", "ions": "ion", "'ab": "ab", "ee": "ee",
		"eyes": "eye", "toy": "toy", "anion": "anion", "ogi": "ogi", "abled": "abl", "opinion": "opinion",
	} {
		if got := Stem(w); got != want {
			t.Errorf("Stem(%q) = %q, want %q", w, got, want)
		}
	}
}

const corpus = `---
title: Organizations
description: Folders of work.
---

Each organization is a folder.

## Add an organization

Click **Add organization** in the sidebar, or give its ` + "`desk.toml`" + `. See [accounts](/orgs/accounts/#tokens) and [below](#keys).

## Keys

| Keys | What they do |
|---|---|
| <kbd>Ctrl</kbd>+<kbd>N</kbd> | New card. |
| <kbd>Ctrl</kbd>+<kbd>K</kbd> | Opens the palette. |
| | empty |
| ` + "`only_toml`" + ` | A setting, not a key. |

| Dot | Means |
|---|---|
| green | fine |
`

const accounts = `---
title: Accounts
---

## Tokens

A personal access token signs an account in. Tokens come from a vault.

| Tool | What it does |
|---|---|
| ` + "`ticket_read`" + ` | Reads a ticket. |

| Command | What it does |
|---|---|
| ` + "`desk peer`" + ` | Talks to the infra Claude. |

| You type | What you get |
|---|---|
| ` + "`/board`" + ` | The board. |

| Path | What's in it |
|---|---|
| ` + "`board.json`" + ` | The board. |

| ` + "`on`" + ` | When |
|---|---|
| ` + "`ticket`" + ` | a ticket shows up |

| Key | Type |
|---|---|
| ` + "`a \\| b`" + ` | either |
`

const glossary = `---
title: Glossary
---

### Organization

*Also:* org, company, client folder

See [Organizations](/orgs/organizations/) and [adding one](/orgs/organizations/#add-an-organization).

### Token

*Also:* PAT, api key

[Tokens](/orgs/accounts/#tokens), [home](/).
`

func useCorpus(t *testing.T) {
	use(t, map[string]string{"orgs/organizations.mdx": corpus, "orgs/accounts.mdx": accounts, "reference/glossary.mdx": glossary,
		"index.mdx": "---\ntitle: desk\n---\nThe start."})
}

// TestBuild: sections become chunks with their heading trail, table rows of
// known kinds their own, the glossary's aliases words of what it links to.
func TestBuild(t *testing.T) {
	useCorpus(t)
	ix := idx()
	byKind := map[string]string{}
	for _, c := range ix.chunks {
		if c.Kind != "" {
			byKind[c.Kind] += c.Name + ";"
		}
	}
	want := map[string]string{"key": "Ctrl+N;Ctrl+K;", "setting": "`ticket`;`a | b`;`only_toml`;", "tool": "`ticket_read`;",
		"command": "`desk peer`;", "telegram": "`/board`;", "file": "`board.json`;"}
	for k, v := range want {
		if byKind[k] != v {
			t.Errorf("%s rows %q, want %q", k, byKind[k], v)
		}
	}
	c := ix.chunks[ix.byRef["orgs/organizations#add-an-organization"]]
	if c.Trail != "Organizations › Add an organization" || c.tf[fLabel]["toml"] == 0 || c.tf[fAlias]["compani"] == 0 {
		t.Errorf("chunk %+v", c)
	}
	if strings.Join(c.links, " ") != "orgs/accounts#tokens orgs/organizations#keys" {
		t.Errorf("links %q", c.links)
	}
	if g := ix.chunks[ix.byRef["reference/glossary#token"]]; !g.hidden || strings.Join(g.links, " ") != "orgs/accounts#tokens index" {
		t.Errorf("glossary %+v", g)
	}
	if strings.Join(ix.syn["pat"], " ") != "token" || strings.Join(ix.syn["client folder"], " ") != "organ" {
		t.Errorf("synonyms %q", ix.syn)
	}
}

// TestSearchRanks: BM25F's order, a typo fixed, a synonym expanded, the
// glossary left out, one hit per section with its URL.
func TestSearchRanks(t *testing.T) {
	useCorpus(t)
	hits := Search("organization folder", 10)
	if len(hits) == 0 || hits[0].Ref != "orgs/organizations" || hits[0].URL != Site+"orgs/organizations/" {
		t.Fatalf("hits %+v", hits)
	}
	for _, h := range hits {
		if strings.HasPrefix(h.Ref, "reference/glossary") {
			t.Errorf("glossary returned: %+v", h)
		}
	}
	if h := Search("tokns", 1); len(h) != 1 || h[0].Ref != "orgs/accounts#tokens" {
		t.Errorf("typo %+v", h)
	}
	if h := Search("api key", 1); len(h) != 1 || h[0].Ref != "orgs/accounts#tokens" {
		t.Errorf("synonym %+v", h)
	}
	if h := Search("new card ctrl", 5); len(h) == 0 || h[0].Ref != "orgs/organizations#keys" || h[0].Title != "Organizations › Keys › Ctrl+N" {
		t.Errorf("row %+v", h)
	}
	if Search("the of", 5) != nil || Search("zzzzzzzz", 5) != nil {
		t.Error("stopwords or nothing matched")
	}
}

// TestLinkBoost: a section a top hit links to gains on one it doesn't.
func TestLinkBoost(t *testing.T) {
	use(t, map[string]string{
		"a.mdx": "---\ntitle: A\n---\n## Vault\n\nvault vault vault, see [B](/b/#one).",
		"b.mdx": "---\ntitle: B\n---\n## One\n\nA vault.\n\n## Two\n\nA vault.",
	})
	if h := Search("vault", 3); len(h) != 3 || h[0].Ref != "a#vault" || h[1].Ref != "b#one" {
		t.Errorf("hits %+v", h)
	}
}

// TestFix: the nearest word, closer first then commoner; short words take
// one edit, longer two; a transposition is one.
func TestFix(t *testing.T) {
	ix := &index{words: map[string]string{"token": "token", "tokens": "token", "taken": "taken", "workflow": "workflow"},
		df: map[string]int{"token": 5, "taken": 1, "workflow": 1}}
	for w, want := range map[string]string{"tokn": "token", "tkoen": "token", "wrokfolw": "workflow", "tkn": "", "workflw": "workflow", "zzzzz": ""} {
		if got := ix.fix(w); got != want {
			t.Errorf("fix(%q) = %q, want %q", w, got, want)
		}
	}
	ix.df["taken"] = 5
	if got := ix.fix("toaken"); got != "taken" {
		t.Errorf("tie by name: %q", got)
	}
}

// TestSnippet: the sentences with the most of the terms, in order; the
// first two without any; Markdown made plain.
func TestSnippet(t *testing.T) {
	ix := &index{chunks: make([]chunk, 10), df: map[string]int{"vault": 1, "token": 3}}
	text := "First line here. Second one.\n\n| `a` | **Vault** [link](/x/) |\n|---|---|\n- A token. Another token and vault. " +
		strings.Repeat("long ", 60) + "\n```\ncode\n"
	got := ix.snippet(text, []term{{"vault", 1}, {"token", 0.4}})
	if !strings.HasPrefix(got, "`a` · Vault link … A token. … Another token and vault. long") || !strings.HasSuffix(got, "…") {
		t.Errorf("snippet %q", got)
	}
	if got := ix.snippet(text, []term{{"zzz", 1}}); got != "First line here. … Second one." {
		t.Errorf("no match %q", got)
	}
	if got := ix.snippet("", nil); got != "" {
		t.Errorf("empty %q", got)
	}
}

// TestLookup: a kind's rows by name, exact before containing before close,
// then by words; an unknown kind names the kinds.
func TestLookup(t *testing.T) {
	useCorpus(t)
	if h, err := Lookup("key", "ctrl + n", 5); err != nil || len(h) != 2 || h[0].Ref != "orgs/organizations#keys" ||
		h[0].Snippet != "Keys: Ctrl+N · What they do: New card." || h[0].URL != Site+"orgs/organizations/#keys" {
		t.Errorf("exact %+v %v", h, err)
	}
	if h, _ := Lookup("key", "ctrl", 5); len(h) != 2 {
		t.Errorf("two %+v", h)
	}
	if h, _ := Lookup("setting", "toml", 5); len(h) != 1 || !strings.Contains(h[0].Title, "only_toml") {
		t.Errorf("contains %+v", h)
	}
	if h, _ := Lookup("tool", "ticket_reed", 5); len(h) != 1 {
		t.Errorf("close %+v", h)
	}
	if h, _ := Lookup("command", "infra claude", 5); len(h) != 1 || !strings.Contains(h[0].Title, "desk peer") {
		t.Errorf("words %+v", h)
	}
	if h, _ := Lookup("file", "", 5); h != nil {
		t.Errorf("blank %+v", h)
	}
	if h, _ := Lookup("telegram", "/nothing-like-it", 5); h != nil {
		t.Errorf("none %+v", h)
	}
	if _, err := Lookup("button", "x", 5); err == nil || !strings.Contains(err.Error(), "key, setting, file, command, tool, telegram") {
		t.Errorf("kind: %v", err)
	}
}

// TestURL: the docs site's address of a ref.
func TestURL(t *testing.T) {
	for ref, want := range map[string]string{"index": Site, "index#a": Site + "#a", "orgs/ci": Site + "orgs/ci/", "orgs/ci#x": Site + "orgs/ci/#x"} {
		if got := URL(ref); got != want {
			t.Errorf("URL(%q) = %q, want %q", ref, got, want)
		}
	}
}

// TestCells: an escaped pipe stays in its cell.
func TestCells(t *testing.T) {
	if got := strings.Join(cells(`| a \| b | c |`), ";"); got != "a | b;c" {
		t.Errorf("cells %q", got)
	}
}

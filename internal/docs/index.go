package docs

import (
	"regexp"
	"strings"
	"sync"
	"unicode"
)

// A chunk's fields, each weighted in BM25F by fieldWeight.
const (
	fTitle = iota // page title, heading trail, the page's description
	fLabel        // bold UI names and code spans
	fAlias        // the glossary's everyday words for what links here
	fBody
	nFields
)

// glossaryPage is the page whose entries give the synonyms.
const glossaryPage = "reference/glossary"

// Kinds are the reference tables' row kinds docs_lookup takes.
var Kinds = []string{"key", "setting", "file", "command", "tool", "telegram"}

var (
	boldRe = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	codeRe = regexp.MustCompile("`([^`\n]+)`")
	linkRe = regexp.MustCompile(`\[([^\]\n]*)\]\(([^)\s]+)\)`)
	alsoRe = regexp.MustCompile(`^\*Also:\*\s*(.+)$`)
)

// chunk is what search ranks: a section's own text, or a row of a
// reference table (Kind and Name set; Ref is its section's).
type chunk struct {
	Ref, Trail, Kind, Name string
	text                   string // what snippets come from
	tf                     [nFields]map[string]int
	n                      [nFields]int
	links                  []string // refs this chunk links to
	hidden                 bool     // a glossary entry: read for synonyms, not returned
}

// index is every chunk with what BM25F and the typo fix need.
type index struct {
	chunks []chunk
	df     map[string]int
	avg    [nFields]float64
	words  map[string]string   // each word as written (lower case) → its stem
	syn    map[string][]string // an alias's stems, joined by " " → its term's stems
	byRef  map[string]int      // a section's chunk by its ref
}

var idx = sync.OnceValue(func() *index { return build(pages()) })

// build indexes the pages: each section and table row a chunk, the
// glossary's aliases onto what its entries link to.
func build(ds []doc) *index {
	ix := &index{df: map[string]int{}, words: map[string]string{}, syn: map[string][]string{}, byRef: map[string]int{}}
	aliases := map[string][]string{} // ref → alias text
	for _, d := range ds {
		var trail []section // the headings above
		for _, s := range sections(d.text) {
			ref := d.Path
			if s.slug != "" {
				ref += "#" + s.slug
			}
			for len(trail) > 0 && trail[len(trail)-1].level >= s.level {
				trail = trail[:len(trail)-1]
			}
			if s.level > 0 {
				trail = append(trail, s)
			}
			title := d.Title
			for _, h := range trail {
				title += " › " + h.heading
			}
			_, body, _ := strings.Cut(s.own, "\n") // past its heading (the intro's: the page title)
			c := chunk{Ref: ref, Trail: title, text: body, hidden: d.Path == glossaryPage}
			head := title
			if s.level == 0 {
				head += " " + d.Description
			}
			c.links = links(d.Path, body)
			if c.hidden && s.level == 3 {
				for l := range strings.SplitSeq(body, "\n") {
					if m := alsoRe.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
						ix.glossary(s.heading, m[1], c.links, aliases)
					}
				}
			}
			ix.add(c, head, labels(body), body)
			for _, r := range rows(body) {
				ix.add(chunk{Ref: ref, Trail: title + " › " + r.name, Kind: r.kind, Name: r.name, text: r.text}, title+" "+r.name, r.name+" "+labels(r.text), r.text)
			}
		}
	}
	for i := range ix.chunks {
		c := &ix.chunks[i]
		if c.Kind == "" {
			ix.byRef[c.Ref] = i
			if a := aliases[c.Ref]; a != nil {
				ix.field(c, fAlias, strings.Join(a, " "))
			}
		}
		for t := range termSet(c) {
			ix.df[t]++
		}
	}
	for f := range nFields {
		total := 0
		for _, c := range ix.chunks {
			total += c.n[f]
		}
		ix.avg[f] = max(float64(total)/float64(max(len(ix.chunks), 1)), 1)
	}
	return ix
}

// add indexes c with its title, label and body text.
func (ix *index) add(c chunk, title, label, body string) {
	ix.field(&c, fTitle, title)
	ix.field(&c, fLabel, label)
	ix.field(&c, fBody, body)
	for _, w := range words(title + " " + body) {
		if !stopword[w] {
			ix.words[w] = Stem(w)
		}
	}
	ix.chunks = append(ix.chunks, c)
}

func (ix *index) field(c *chunk, f int, text string) {
	if c.tf[f] == nil {
		c.tf[f] = map[string]int{}
	}
	for _, t := range analyze(text) {
		c.tf[f][t]++
		c.n[f]++
	}
}

// glossary takes an entry: its aliases mean its term, and what it links
// to gets them as words of its own.
func (ix *index) glossary(term, also string, to []string, aliases map[string][]string) {
	stems := analyze(term)
	for _, a := range strings.Split(also, ",") {
		a = strings.Trim(strings.TrimSpace(a), ".")
		if k := strings.Join(analyze(a), " "); k != "" && a != "" {
			ix.syn[k] = stems
		}
	}
	for _, r := range to {
		aliases[r] = append(aliases[r], term+", "+also)
	}
}

func termSet(c *chunk) map[string]bool {
	s := map[string]bool{}
	for _, m := range c.tf {
		for t := range m {
			s[t] = true
		}
	}
	return s
}

// links are the refs a page's text links to inside the docs.
func links(page, text string) []string {
	var out []string
	for _, m := range linkRe.FindAllStringSubmatch(text, -1) {
		u := m[2]
		switch {
		case strings.HasPrefix(u, "#"):
			out = append(out, page+u)
		case strings.HasPrefix(u, "/"):
			p, a, _ := strings.Cut(u, "#")
			p = strings.Trim(p, "/")
			if p == "" {
				p = "index"
			}
			if a != "" {
				p += "#" + a
			}
			out = append(out, p)
		}
	}
	return out
}

// labels are text's bold names and code spans, as words.
func labels(text string) string {
	var b strings.Builder
	for _, re := range []*regexp.Regexp{boldRe, codeRe} {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			b.WriteString(m[1] + " ")
		}
	}
	return b.String()
}

// row is a reference table's line.
type row struct{ kind, name, text string }

// rows are the lines of text's reference tables: those whose header
// says what kind of thing each line names.
func rows(text string) []row {
	var out []row
	lines := strings.Split(text, "\n")
	for i := 0; i+1 < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "|") || !strings.HasPrefix(lines[i+1], "|-") {
			continue
		}
		head := cells(lines[i])
		j := i + 2
		for ; j < len(lines) && strings.HasPrefix(lines[j], "|"); j++ {
			cs := cells(lines[j])
			kind, col := rowKind(head, cs)
			if kind == "" || col >= len(cs) || cs[col] == "" {
				continue
			}
			var parts []string
			for k, c := range cs {
				if c != "" && k < len(head) && head[k] != "" {
					parts = append(parts, head[k]+": "+c)
				} else if c != "" {
					parts = append(parts, c)
				}
			}
			out = append(out, row{kind, cs[col], strings.Join(parts, " · ")})
		}
		i = j - 1
	}
	return out
}

// rowKind is the kind of a table's row by its header, and which column
// names it.
func rowKind(head, cs []string) (string, int) {
	for k, h := range head {
		if h = strings.ToLower(h); (h == "key" || h == "keys") && k < len(cs) {
			if strings.HasPrefix(cs[k], "`") {
				return "setting", k
			}
			return "key", k
		}
	}
	switch strings.ToLower(head[0]) {
	case "tool":
		return "tool", 0
	case "command", "subcommand":
		return "command", 0
	case "you type":
		return "telegram", 0
	case "path", "folder":
		return "file", 0
	case "variable", "`on`":
		return "setting", 0
	}
	return "", 0
}

// cells splits a table line, keeping an escaped \| in its cell.
func cells(l string) []string {
	l = strings.ReplaceAll(strings.Trim(strings.TrimSpace(l), "|"), `\|`, "\x00")
	var out []string
	for c := range strings.SplitSeq(l, "|") {
		out = append(out, strings.ReplaceAll(strings.TrimSpace(c), "\x00", "|"))
	}
	return out
}

// words are text's runs of letters and digits, lower case.
func words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// analyze is text as search terms: words without stopwords, stemmed.
func analyze(text string) []string {
	var out []string
	for _, w := range words(text) {
		if !stopword[w] {
			out = append(out, Stem(w))
		}
	}
	return out
}

var stopword = func() map[string]bool {
	m := map[string]bool{}
	for w := range strings.FieldsSeq(`a about above after again all also am an and any are as at be because been before being
		below between both but by can could did do does doing done down during each few for from further had has have having
		he her here hers him his how i if in into is it its itself just me more most my myself no nor not of off on once only
		or other our ours out over own same she should so some such than that the their theirs them then there these they
		this those through to too under until up very was we were what when where which while who whom why will with would
		you your yours yourself s t don can't won't isn't get got want wanna need let lets please way thing things`) {
		m[w] = true
	}
	return m
}()

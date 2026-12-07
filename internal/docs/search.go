package docs

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

// Site is the docs site, where a Hit's URL points.
const Site = "https://desk.domivega.com/"

// BM25F's settings, tuned on testdata/golden.tsv. A proximity bonus for
// query words side by side only lowered it, so there is none.
//
// ponytail: no word vectors. Model2Vec's potion-base-8M (256 dims, 4-bit,
// 3.3 MB gzipped) fused by Reciprocal Rank Fusion took the 82 golden
// questions from Recall@3 0.878 / MRR 0.776 to 0.915 / 0.813, short of the
// +5 points that would pay for it; try again if the glossary stops
// covering the words people use.
const (
	k1, b    = 1.2, 0.6
	wSyn     = 0.4 // a glossary term the query's everyday words stand for
	wPRF     = 0.1 // the first pass's top chunks' own words, the most a term gets
	wLink    = 0.1 // a section a top hit links to, times that hit's score
	wGlossLk = 0.6 // the same for a glossary entry's links
	prfDocs  = 3   // chunks pseudo-relevance feedback reads
	prfTerms = 5   // the words it adds
	linkTop  = 5   // top hits whose links get boosted
)

var fieldWeight = [nFields]float64{fTitle: 3, fLabel: 3, fAlias: 2, fBody: 1}

// term is a search term and how much it counts.
type term struct {
	t string
	w float64
}

// Search ranks desk's documentation for a question in anyone's words: BM25F
// over each section and reference table row, a typo fixed to the docs'
// nearest word, the glossary's everyday words standing for desk's,
// pseudo-relevance feedback, and the top hits' links. At most max hits, one
// per section (a row counts as its section), each with its best sentences.
func Search(query string, max int) []Hit {
	ix := idx()
	ts := ix.terms(query)
	var hits []Hit
	seen := map[string]bool{}
	for _, i := range ix.best(ix.lexical(ts), false) {
		c := ix.chunks[i]
		if seen[c.Ref] || len(hits) >= max {
			continue
		}
		seen[c.Ref] = true
		hits = append(hits, Hit{c.Ref, c.Trail, ix.snippet(c.text, ts), URL(c.Ref)})
	}
	return hits
}

// best are the chunks scoring above 0, best first; glossary entries only
// with hidden (as results they'd only point elsewhere).
func (ix *index) best(sc []float64, hidden bool) []int {
	var r []int
	for i, s := range sc {
		if s > 0 && (hidden || !ix.chunks[i].hidden) {
			r = append(r, i)
		}
	}
	slices.SortFunc(r, func(a, b int) int { return cmp.Or(cmp.Compare(sc[b], sc[a]), cmp.Compare(a, b)) })
	return r
}

// terms are the query's search terms (a word the docs don't have fixed to
// the nearest one they do), plus the glossary terms its words stand for.
func (ix *index) terms(query string) []term {
	var orig []string
	for _, w := range words(query) {
		if stopword[w] {
			continue
		}
		s := Stem(w)
		if ix.df[s] == 0 {
			if f := ix.fix(w); f != "" {
				s = f
			}
		}
		orig = append(orig, s)
	}
	var ts []term
	add := func(s string, w float64) {
		if i := slices.IndexFunc(ts, func(t term) bool { return t.t == s }); i >= 0 {
			ts[i].w = max(ts[i].w, w)
			return
		}
		ts = append(ts, term{s, w})
	}
	for _, s := range orig {
		add(s, 1)
	}
	for n := 3; n >= 1; n-- {
		for i := 0; i+n <= len(orig); i++ {
			for _, s := range ix.syn[strings.Join(orig[i:i+n], " ")] {
				add(s, wSyn)
			}
		}
	}
	return ts
}

// fix is the stem of the docs' word nearest w (Damerau-Levenshtein 1, or
// 2 past five letters), the commonest of the nearest; "" when none.
func (ix *index) fix(w string) string {
	limit := 1
	if utf8.RuneCountInString(w) > 5 {
		limit = 2
	}
	best, bestD, bestDF := "", limit+1, 0
	for cand, s := range ix.words {
		if abs(len(cand)-len(w)) > limit {
			continue
		}
		d := damerau(w, cand)
		if d < bestD || d == bestD && (ix.df[s] > bestDF || ix.df[s] == bestDF && s < best) {
			best, bestD, bestDF = s, d, ix.df[s]
		}
	}
	return best
}

func abs(x int) int { return max(x, -x) }

// damerau is the optimal string alignment distance between two words.
func damerau(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	d := make([][]int, len(ra)+1)
	for i := range d {
		d[i] = make([]int, len(rb)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(ra); i++ {
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(ra)][len(rb)]
}

func (ix *index) idf(t string) float64 {
	n, df := float64(len(ix.chunks)), float64(ix.df[t])
	return math.Log(1 + (n-df+0.5)/(df+0.5))
}

// lexical scores every chunk: BM25F, again with the first pass's feedback
// terms, then the top hits' links boosted.
func (ix *index) lexical(ts []term) []float64 {
	sc := ix.bm25(ts)
	top := ix.top(sc, prfDocs)
	weight := map[string]float64{}
	for _, i := range top {
		for _, f := range []int{fTitle, fBody} {
			for t, n := range ix.chunks[i].tf[f] {
				weight[t] += float64(n) * ix.idf(t)
			}
		}
	}
	for _, t := range ts {
		delete(weight, t.t)
	}
	var fb []string
	for t := range weight {
		fb = append(fb, t)
	}
	slices.SortFunc(fb, func(a, b string) int { return cmp.Or(cmp.Compare(weight[b], weight[a]), strings.Compare(a, b)) })
	if len(fb) > 0 {
		most := weight[fb[0]]
		all := slices.Clone(ts)
		for _, t := range fb[:min(prfTerms, len(fb))] {
			all = append(all, term{t, wPRF * weight[t] / most})
		}
		sc = ix.bm25(all)
	}
	boost := make([]float64, len(sc))
	for _, i := range ix.top(sc, linkTop) {
		w := wLink
		if ix.chunks[i].hidden {
			w = wGlossLk
		}
		for _, l := range ix.chunks[i].links {
			if j, ok := ix.byRef[l]; ok {
				boost[j] += w * sc[i]
			}
		}
	}
	for i := range sc {
		sc[i] += boost[i]
	}
	return sc
}

// top are the n best-scoring chunks, glossary entries included.
func (ix *index) top(sc []float64, n int) []int {
	r := ix.best(sc, true)
	return r[:min(n, len(r))]
}

// bm25 is BM25F over the chunks' fields.
func (ix *index) bm25(ts []term) []float64 {
	sc := make([]float64, len(ix.chunks))
	for _, t := range ts {
		if ix.df[t.t] == 0 {
			continue
		}
		idf := ix.idf(t.t)
		for i := range ix.chunks {
			c := &ix.chunks[i]
			tf := 0.0
			for f := range nFields {
				if n := c.tf[f][t.t]; n > 0 {
					tf += fieldWeight[f] * float64(n) / (1 - b + b*float64(c.n[f])/ix.avg[f])
				}
			}
			if tf > 0 {
				sc[i] += t.w * idf * tf / (k1 + tf)
			}
		}
	}
	return sc
}

// snippet is text's (up to) three sentences that have the most of the
// terms, in their order; the first two when none has any.
func (ix *index) snippet(text string, ts []term) string {
	ss := sentences(text)
	score := make([]float64, len(ss))
	var best []int
	for i, s := range ss {
		have := map[string]bool{}
		for _, w := range analyze(s) {
			have[w] = true
		}
		for _, t := range ts {
			if have[t.t] {
				score[i] += t.w * ix.idf(t.t)
			}
		}
		if score[i] > 0 {
			best = append(best, i)
		}
	}
	slices.SortStableFunc(best, func(a, b int) int { return cmp.Compare(score[b], score[a]) })
	best = best[:min(3, len(best))]
	if len(best) == 0 {
		best = []int{0, 1}[:min(2, len(ss))]
	}
	slices.Sort(best)
	var out []string
	for _, i := range best {
		out = append(out, clipRunes(ss[i], 240))
	}
	return strings.Join(out, " … ")
}

// sentences are text's sentences and lines, Markdown made plain: a table
// row as its cells, a link as its words.
func sentences(text string) []string {
	var out []string
	for l := range strings.SplitSeq(text, "\n") {
		l = plain(l)
		start := 0
		for i := 0; i+2 < len(l); i++ {
			if strings.IndexByte(".?!", l[i]) >= 0 && l[i+1] == ' ' && l[i+2] >= 'A' && l[i+2] <= 'Z' {
				out = append(out, l[start:i+1])
				start = i + 2
			}
		}
		if s := strings.TrimSpace(l[start:]); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// plain is a Markdown line as text.
func plain(l string) string {
	l = strings.TrimSpace(l)
	if strings.HasPrefix(l, "|-") || strings.HasPrefix(l, "```") {
		return ""
	}
	if strings.HasPrefix(l, "|") {
		var cs []string
		for _, c := range cells(l) {
			if c != "" {
				cs = append(cs, c)
			}
		}
		l = strings.Join(cs, " · ")
	}
	l = strings.TrimLeft(l, "#>-* ")
	l = linkRe.ReplaceAllString(l, "$1")
	return strings.ReplaceAll(l, "**", "")
}

// clipRunes cuts s past n runes, with an ellipsis.
func clipRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// URL is a ref (path#anchor) on the docs site.
func URL(ref string) string {
	p, a, _ := strings.Cut(ref, "#")
	u := Site
	if p != "index" {
		u += p + "/"
	}
	if a != "" {
		u += "#" + a
	}
	return u
}

// Lookup finds a reference table's rows of a kind (one of Kinds) by name,
// forgiving case, spaces and small typos: the exact name first, then names
// holding it, then rows sharing its words. At most max.
func Lookup(kind, name string, max int) ([]Hit, error) {
	if !slices.Contains(Kinds, kind) {
		return nil, fmt.Errorf("no kind %q: one of %s", kind, strings.Join(Kinds, ", "))
	}
	ix := idx()
	q, qts := squash(name), analyze(name)
	type scored struct {
		i int
		s float64
	}
	var all []scored
	for i, c := range ix.chunks {
		if c.Kind != kind {
			continue
		}
		n, s := squash(c.Name), 0.0
		switch {
		case q == "":
		case n == q:
			s = 100
		case strings.Contains(n, q) || strings.Contains(q, n):
			s = 50
		case len(q) > 3 && damerau(n, q) <= 2:
			s = 30
		}
		for _, t := range qts {
			s += 10*float64(c.tf[fLabel][t]) + float64(c.tf[fBody][t])
		}
		if s > 0 {
			all = append(all, scored{i, s})
		}
	}
	slices.SortStableFunc(all, func(a, b scored) int { return cmp.Compare(b.s, a.s) })
	var hits []Hit
	for _, s := range all[:min(max, len(all))] {
		c := ix.chunks[s.i]
		hits = append(hits, Hit{c.Ref, c.Trail, plain(c.text), URL(c.Ref)})
	}
	return hits, nil
}

// squash is a name for comparing: lower case, without spaces, backticks or
// asterisks.
func squash(s string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(" `*\t", r) {
			return -1
		}
		return r
	}, strings.ToLower(s))
}

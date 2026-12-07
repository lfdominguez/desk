package ui

import (
	"fmt"
	"strings"

	"github.com/lfdominguez/desk/internal/docs"
)

// docsHits is how many sections docs_search answers with unless asked;
// docsMax the most it gives.
const docsHits, docsMax = 6, 20

// deskDocs is what the Desk agent's prompt says of desk's documentation:
// its tools, then every page, so it knows what there is to read.
func deskDocs() string {
	return "\n\ndesk's documentation, through docs_search, docs_lookup and docs_read (path, or path#section), one page a line (path — title: description):\n" + docs.IndexText()
}

// docsSearch answers docs_search: each section's trail, ref and URL, then
// its sentences that answer.
func docsSearch(query string, max int) string {
	if max <= 0 {
		max = docsHits
	}
	hits := docs.Search(query, min(max, docsMax))
	if len(hits) == 0 {
		return fmt.Sprintf("Nothing in desk's documentation matches %q: try desk's own words (reference/glossary lists them), or docs_read with no path for the index.", query)
	}
	return docsList(hits) + "\ndocs_read a path#section for the whole of it."
}

// docsLookup answers docs_lookup.
func docsLookup(kind, name string) (string, error) {
	hits, err := docs.Lookup(kind, name, 5)
	if err != nil {
		return "", err
	}
	if len(hits) == 0 {
		return fmt.Sprintf("No %s named like %q in desk's reference tables: try docs_search.", kind, name), nil
	}
	return docsList(hits), nil
}

// docsList is hits as a numbered list.
func docsList(hits []docs.Hit) string {
	var b strings.Builder
	for i, h := range hits {
		fmt.Fprintf(&b, "%d. %s — %s (%s)\n   %s\n", i+1, h.Title, h.Ref, h.URL, h.Snippet)
	}
	return b.String()
}

// docsRead answers docs_read: the index without a path.
func docsRead(path, section string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return docs.IndexText(), nil
	}
	if section != "" {
		path, _, _ = strings.Cut(path, "#")
		path += "#" + section
	}
	return docs.Page(path)
}

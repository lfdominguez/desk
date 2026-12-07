package ui

import (
	"fmt"
	"strings"

	"github.com/lfdominguez/desk/internal/docs"
)

// docsHits is how many sections docs_search answers with.
const docsHits = 8

// deskDocs is what the Desk agent's prompt says of desk's documentation:
// its tools, then every page, so it knows what there is to read.
func deskDocs() string {
	return "\n\ndesk's documentation, through docs_search and docs_read (path, or path#section), one page a line (path — title: description):\n" + docs.IndexText()
}

// docsSearch answers docs_search.
func docsSearch(query string) string {
	hits := docs.Search(query, docsHits)
	if len(hits) == 0 {
		return fmt.Sprintf("Nothing in desk's documentation matches %q: try other words, or docs_read with no path for the index.", query)
	}
	var b strings.Builder
	for _, h := range hits {
		fmt.Fprintf(&b, "- %s (%s): %s\n", h.Ref, h.Title, h.Snippet)
	}
	return b.String() + "\ndocs_read a path#section for the whole of it."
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

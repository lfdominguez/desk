package docs

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// sep starts each page in the compiled file, followed by its path.
const sep = "<!-- desk-doc: "

var (
	// dropTag is a line that is only an MDX wrapper: nothing to read in it.
	dropTag = regexp.MustCompile(`^</?(figure|Steps|Tabs|CardGrid|div|TabItem|Card)\b[^>]*>$`)
	// titled is a component whose title (or label) reads as a bold line.
	titled  = regexp.MustCompile(`^<(?:TabItem|Card)\b[^>]*\b(?:label|title)="([^"]*)"[^>]*>$`)
	attr    = regexp.MustCompile(`(\w+)="([^"]*)"`)
	shot    = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	inline  = regexp.MustCompile(`</?(kbd|figcaption)>`)
	blanks  = regexp.MustCompile(`\n{3,}`)
)

// Compile turns the docs site's pages (site/src/content/docs, as an fs.FS)
// into the one Markdown file desk embeds: each page's path, title and
// description, then its body without the MDX around it.
func Compile(site fs.FS) ([]byte, error) {
	var out bytes.Buffer
	err := fs.WalkDir(site, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".mdx" {
			return err
		}
		b, err := fs.ReadFile(site, p)
		if err != nil {
			return err
		}
		title, desc, body := page(string(b))
		out.WriteString(sep + strings.TrimSuffix(p, ".mdx") + " -->\n# " + title + "\n> " + desc + "\n\n" + body + "\n\n")
		return nil
	})
	return out.Bytes(), err
}

// Pack is Compile gzipped: the embedded pages.md.gz.
func Pack(site fs.FS) ([]byte, error) {
	md, err := Compile(site)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	z, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
	z.Write(md)
	z.Close()
	return b.Bytes(), nil
}

// page splits an .mdx file into its frontmatter's title and description and
// its body made plain Markdown.
func page(src string) (title, desc, body string) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if rest, ok := strings.CutPrefix(src, "---\n"); ok {
		if front, b, ok := strings.Cut(rest, "\n---\n"); ok {
			src = b
			for l := range strings.SplitSeq(front, "\n") {
				if v, ok := strings.CutPrefix(l, "title:"); ok {
					title = unquote(v)
				} else if v, ok := strings.CutPrefix(l, "description:"); ok {
					desc = unquote(v)
				}
			}
		}
	}
	var lines []string
	fence := false
	for l := range strings.SplitSeq(src, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") {
			fence = !fence
		}
		if fence || strings.HasPrefix(t, "```") {
			lines = append(lines, l)
			continue
		}
		if m := titled.FindStringSubmatch(t); m != nil {
			lines = append(lines, "**"+m[1]+"**", "")
			continue
		}
		if strings.HasPrefix(t, "<LinkCard ") {
			at := map[string]string{}
			for _, m := range attr.FindAllStringSubmatch(t, -1) {
				at[m[1]] = m[2]
			}
			lines = append(lines, "- ["+at["title"]+"]("+at["href"]+"): "+at["description"])
			continue
		}
		if strings.HasPrefix(t, "import ") || dropTag.MatchString(t) {
			continue
		}
		l = shot.ReplaceAllString(l, "[Screenshot: $1]")
		l = strings.NewReplacer(`\<`, "<", `\>`, ">").Replace(l)
		lines = append(lines, inline.ReplaceAllString(l, ""))
	}
	return title, desc, strings.TrimSpace(blanks.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
}

// unquote is a frontmatter value without its YAML quotes.
func unquote(v string) string {
	v = strings.TrimSpace(v)
	if s, err := strconv.Unquote(v); err == nil && strings.HasPrefix(v, `"`) {
		return s
	}
	if len(v) > 1 && v[0] == '\'' && v[len(v)-1] == '\'' {
		return strings.ReplaceAll(v[1:len(v)-1], "''", "'")
	}
	return v
}

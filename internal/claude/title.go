package claude

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"github.com/lfdominguez/desk/internal/nowin"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// htmlTitle is a page's <title>.
var htmlTitle = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// fileTitle is what a published file is called: an HTML page's <title>, a
// Markdown file's first heading, else its name without the extension; ""
// without a path.
func fileTitle(path string) string {
	if path == "" {
		return ""
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	f, err := os.Open(path)
	if err != nil {
		return name
	}
	defer f.Close()
	head, _ := io.ReadAll(io.LimitReader(f, 64<<10)) // a title is near the top
	if m := htmlTitle.FindSubmatch(head); m != nil {
		return cmp.Or(strings.Join(strings.Fields(html.UnescapeString(string(m[1]))), " "), name)
	}
	for line := range strings.Lines(string(head)) {
		if h, ok := strings.CutPrefix(line, "# "); ok && strings.TrimSpace(h) != "" {
			return strings.TrimSpace(h)
		}
	}
	return name
}

// titleBrief is what Haiku is asked for: a card's name from its work.
const titleBrief = `You name a work card on a Kanban board of coding sessions. Below are the card's current title, what was asked, and the latest of the conversation with the Claude doing the work. Write the title a person scanning the board needs: what is being done now, in at most 8 words, specific (the thing, the place), in the language the request is written in. No ticket key, no quotes, no trailing period, no "WIP". When the current title still says it, give it back unchanged.

`

const titleSchema = `{"type":"object","properties":{"title":{"type":"string"}},"required":["title"],"additionalProperties":false}`

// Title asks Haiku (in dir, under account's login, no tools) for the title
// of the card about is; env is more environment (ProviderEnv).
func Title(ctx context.Context, home, account, dir, about string, env ...string) (string, error) {
	c, err := Command(home, account, "-p", "--model", "haiku", "--output-format", "json", "--json-schema", titleSchema,
		"--no-session-persistence", "--permission-mode", "dontAsk", "--tools", "", "--strict-mcp-config", titleBrief+about)
	if err != nil {
		return "", err
	}
	cc := nowin.CommandContext(ctx, c.Path, c.Args[1:]...)
	cc.Dir, cc.Env = dir, append(append(c.Env, env...), "CLAUDE_CODE_DISABLE_CLAUDE_MDS=1")
	out, err := cc.Output()
	if t, perr := parseTitle(out); perr == nil {
		return t, nil
	} else if err == nil {
		err = perr
	}
	return "", err
}

func parseTitle(out []byte) (string, error) {
	var r struct {
		IsError bool   `json:"is_error"`
		Result  string `json:"result"`
		T       *struct {
			Title string `json:"title"`
		} `json:"structured_output"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return "", err
	}
	if r.IsError || r.T == nil || strings.TrimSpace(r.T.Title) == "" {
		return "", errors.New(cmp.Or(r.Result, "Haiku said nothing"))
	}
	return strings.Trim(strings.Join(strings.Fields(r.T.Title), " "), `"'. `), nil
}

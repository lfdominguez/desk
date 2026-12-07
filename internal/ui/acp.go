package ui

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lfdominguez/desk/internal/acp"
	"github.com/lfdominguez/desk/internal/claude"
	"github.com/lfdominguez/desk/internal/kanban"
	"github.com/lfdominguez/desk/internal/orgs"
)

// acpClient is an editor connected over ACP (Zed's agent panel): each of
// its sessions is a card (the session id is the card's id), whose turns
// it sees as they come. UI goroutine only.
type acpClient struct {
	c     *acp.Conn
	cards map[string]bool        // the cards it has open
	turns map[string]chan string // a prompt waiting for its card's turn to end: the stop reason
	stops map[string]bool        // a turn it cancelled
}

// acpServe answers one editor on rw until it goes (infra.ServeACP's).
func (u *ui) acpServe(rw io.ReadWriteCloser) {
	defer rw.Close()
	cl := &acpClient{cards: map[string]bool{}, turns: map[string]chan string{}, stops: map[string]bool{}}
	acp.Serve(rw, rw, func(ctx context.Context, c *acp.Conn, method string, params json.RawMessage) (any, error) {
		return u.acpHandle(ctx, cl, c, method, params)
	})
	u.later(func() { u.acps = slices.DeleteFunc(u.acps, func(x *acpClient) bool { return x == cl }) })
}

type acpSession struct {
	SessionID string            `json:"sessionId"`
	Cwd       string            `json:"cwd"`
	Cursor    string            `json:"cursor"`
	Prompt    []json.RawMessage `json:"prompt"`
}

func (u *ui) acpHandle(ctx context.Context, cl *acpClient, c *acp.Conn, method string, params json.RawMessage) (any, error) {
	var p acpSession
	if len(params) > 0 && json.Unmarshal(params, &p) != nil {
		return nil, acp.Errorf(acp.CodeParams, "bad params")
	}
	board := func(f func() (any, error)) (any, error) {
		return onBoard(u, func() (any, error) {
			if cl.c == nil {
				cl.c = c
				u.acps = append(u.acps, cl)
			}
			return f()
		})
	}
	if !u.zedOn.Load() { // off in Settings: every call, so turning it off ends a connected editor's work too
		return nil, acp.Errorf(acp.CodeInvalid, "Zed is off in desk: turn it on in Settings → IDE")
	}
	switch method {
	case "initialize":
		return map[string]any{
			"protocolVersion": acp.Version,
			"agentCapabilities": map[string]any{
				"loadSession":         true,
				"promptCapabilities":  map[string]bool{"image": true, "embeddedContext": true},
				"sessionCapabilities": map[string]any{"list": map[string]any{}},
			},
			"authMethods": []any{},
			"agentInfo":   map[string]string{"name": "desk", "title": "desk", "version": Version},
		}, nil
	case "session/list":
		return board(func() (any, error) { return map[string]any{"sessions": u.acpList(p.Cwd)}, nil })
	case "session/new":
		return board(func() (any, error) {
			org, dir, ok := u.acpOrg(p.Cwd)
			if !ok {
				return nil, acp.Errorf(acp.CodeParams, p.Cwd+" is in none of desk's organizations: open a folder inside one")
			}
			id := u.adhoc(org, dir)
			cl.cards[id] = true
			return map[string]string{"sessionId": id}, nil
		})
	case "session/load":
		return board(func() (any, error) {
			if u.acpCard(p.SessionID) == nil {
				return nil, &acp.Error{Code: acp.CodeNoResource, Message: "no such card", Data: map[string]string{"sessionId": p.SessionID}}
			}
			cl.cards[p.SessionID] = true
			u.acpReplay(c, p.SessionID)
			return map[string]any{}, nil
		})
	case "session/prompt":
		v, err := board(func() (any, error) { return u.acpPrompt(cl, p) })
		if err != nil {
			return nil, err
		}
		select {
		case why := <-v.(chan string):
			return map[string]string{"stopReason": why}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	case "session/cancel":
		u.later(func() {
			if cl.turns[p.SessionID] != nil {
				cl.stops[p.SessionID] = true
				u.stop(p.SessionID)
			}
		})
		return nil, nil
	}
	return nil, acp.Errorf(acp.CodeNoMethod, "desk has no "+method)
}

// acpCard is the board's card id, nil when it's gone or archived.
func (u *ui) acpCard(id string) *kanban.Card {
	if c := u.b.Card(id); c != nil && c.Archived.IsZero() {
		return c
	}
	return nil
}

// acpList is the cards with a conversation, newest first, whose folder is
// cwd, inside it or around it: an editor's threads for the project it has
// open. cwd "" lists them all.
func (u *ui) acpList(cwd string) []map[string]any {
	type row struct {
		c   *kanban.Card
		dir string
	}
	var rows []row
	for _, col := range u.b.Columns {
		for i := range col.Cards {
			c := &col.Cards[i]
			if c.Session.ID == "" || c.Desk { // archived ones aren't in the columns; the Desk agent has no folder
				continue
			}
			if cwd == "" || slices.ContainsFunc(u.projects(c), func(d string) bool { return within(d, cwd) || within(cwd, d) }) {
				rows = append(rows, row{c, u.cardDir(c)})
			}
		}
	}
	slices.SortStableFunc(rows, func(a, b row) int {
		switch u.zedLast { // the card desk last opened Zed on goes first
		case a.c.ID:
			return -1
		case b.c.ID:
			return 1
		}
		return b.c.Updated.Compare(a.c.Updated)
	})
	out := []map[string]any{}
	for _, r := range rows {
		out = append(out, map[string]any{"sessionId": r.c.ID, "cwd": r.dir,
			"title": r.c.Key() + " · " + cardTitle(r.c), "updatedAt": r.c.Updated.UTC().Format(time.RFC3339)})
	}
	return out
}

// within says dir is root or inside it.
func within(dir, root string) bool {
	rel, err := filepath.Rel(root, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// acpOrg is the organization whose folder holds cwd (the innermost), and
// cwd inside it: a new session's card.
func (u *ui) acpOrg(cwd string) (org, dir string, ok bool) {
	best := ""
	for _, o := range u.orgList {
		d := orgs.Dir(u.root, o, "")
		if filepath.IsAbs(cwd) && within(cwd, d) && len(d) > len(best) {
			best, org = d, o
		}
	}
	if best == "" {
		return "", "", false
	}
	dir, _ = filepath.Rel(best, cwd)
	if dir == "." {
		dir = ""
	}
	return org, dir, true
}

// acpPrompt sends an editor's prompt to its card as the user's message, and
// is the channel its turn's end comes on.
func (u *ui) acpPrompt(cl *acpClient, p acpSession) (chan string, error) {
	c := u.acpCard(p.SessionID)
	if c == nil {
		return nil, &acp.Error{Code: acp.CodeNoResource, Message: "no such card", Data: map[string]string{"sessionId": p.SessionID}}
	}
	running := func() bool { return u.procs[p.SessionID] != nil && !u.turnAt[p.SessionID].IsZero() }
	if running() || cl.turns[p.SessionID] != nil { // its end would answer this prompt
		return nil, acp.Errorf(acp.CodeInvalid, c.Key()+" is busy: wait for its turn to end")
	}
	text, images, err := u.acpText(p.Prompt)
	if err != nil {
		return nil, acp.Errorf(acp.CodeParams, err.Error())
	}
	cl.cards[p.SessionID] = true
	tried := u.wtTried[p.SessionID]
	u.deliver(p.SessionID, text, false, images...)
	if !running() && (tried || !u.wtTried[p.SessionID]) { // refused (a "!" command or its terminal holds it: desk says which), else started or making its worktree first
		return nil, acp.Errorf(acp.CodeInvalid, "desk didn't take the message: see the card in desk")
	}
	ch := make(chan string, 1)
	cl.turns[p.SessionID] = ch
	return ch, nil
}

// acpText is a prompt's content blocks as one message: text as it is, an
// image saved and tagged as a pasted one ([Image 1]), a file or a selection
// the editor sent named by its path and lines, with its text when it came.
func (u *ui) acpText(blocks []json.RawMessage) (string, []string, error) {
	var parts, images []string
	for _, raw := range blocks {
		var b struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			Data     string `json:"data"`
			MimeType string `json:"mimeType"`
			URI      string `json:"uri"`
			Name     string `json:"name"`
			Resource struct {
				URI  string `json:"uri"`
				Text string `json:"text"`
			} `json:"resource"`
		}
		if err := json.Unmarshal(raw, &b); err != nil {
			return "", nil, err
		}
		switch b.Type {
		case "text":
			parts = append(parts, b.Text)
		case "image":
			data, err := base64.StdEncoding.DecodeString(b.Data)
			if err != nil {
				return "", nil, errors.New("image: " + err.Error())
			}
			path, err := u.saveImage(data, b.MimeType)
			if err != nil {
				return "", nil, err
			}
			images = append(images, path)
			parts = append(parts, imgTag(len(images)))
		case "resource_link":
			parts = append(parts, "@"+filePath(b.URI))
		case "resource":
			parts = append(parts, "@"+filePath(b.Resource.URI)+":\n```\n"+strings.TrimSuffix(b.Resource.Text, "\n")+"\n```")
		}
	}
	return strings.Join(parts, "\n"), images, nil
}

// filePath is a file: URI as a path, its #L10:20 selection as :10-20;
// another URI as it is.
func filePath(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "file" {
		return s
	}
	p := u.Path
	if l, ok := strings.CutPrefix(u.Fragment, "L"); ok {
		p += ":" + strings.Replace(l, ":", "-", 1)
	}
	return p
}

// acpReplay sends card id's conversation to an editor that opened it.
func (u *ui) acpReplay(c *acp.Conn, id string) {
	for i, m := range u.chat(id) {
		switch m.Who {
		case "you":
			acpUpdate(c, id, map[string]any{"sessionUpdate": "user_message_chunk", "content": acpTextBlock(m.Text)})
		case "claude", "error":
			acpUpdate(c, id, map[string]any{"sessionUpdate": "agent_message_chunk", "content": acpTextBlock(m.Text)})
		case "tool":
			e := claude.Event{ToolID: "h" + strconv.Itoa(i), Text: m.Text, Cmd: m.Cmd, Detail: m.Detail, Path: m.Path}
			for _, x := range m.Edits {
				e.Edits = append(e.Edits, claude.Edit(x))
			}
			t := acpTool(e)
			t["status"] = "completed"
			acpUpdate(c, id, t)
		}
	}
}

// acpEvent tells the editors with card id open what its Claude just did
// (onEvent's): its text, tools and their ends, a permission it asks, the
// turn's end that a prompt waits for. A subagent's stay in desk.
func (u *ui) acpEvent(id string, e claude.Event) {
	for _, cl := range u.acps {
		if !cl.cards[id] || e.Parent != "" {
			continue
		}
		switch e.Kind {
		case claude.KindText:
			if clean, _ := claude.Take(e.Text); clean != "" {
				acpUpdate(cl.c, id, map[string]any{"sessionUpdate": "agent_message_chunk", "content": acpTextBlock(clean)})
			}
		case claude.KindTool:
			if e.ToolID != "" {
				acpUpdate(cl.c, id, acpTool(e))
			}
		case claude.KindToolDone:
			acpUpdate(cl.c, id, map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": e.ToolID,
				"status": map[bool]string{false: "completed", true: "failed"}[e.Error]})
		case claude.KindAsk:
			if len(e.Ask.Questions) == 0 && !u.allowed[id][e.Ask.Tool] { // an interview is answered in desk
				go u.acpAsk(cl.c, id, e.Ask)
			}
		case claude.KindResult, claude.KindExit:
			if (e.Error || e.Kind == claude.KindExit) && e.Text != "" { // why the turn failed, or Claude exited

				acpUpdate(cl.c, id, map[string]any{"sessionUpdate": "agent_message_chunk", "content": acpTextBlock(e.Text)})
			}
			if ch := cl.turns[id]; ch != nil {
				why := "end_turn"
				if cl.stops[id] || (e.Kind == claude.KindResult && e.Error && e.Text == "") {
					why = "cancelled"
				}
				ch <- why
				delete(cl.turns, id)
				delete(cl.stops, id)
			}
		}
	}
}

// acpAsk asks the editor the permission card id's Claude asks; desk asks it
// too, and the first answer counts: one that comes after is dropped.
// ponytail: desk's answer leaves the editor's question up until it's
// answered there; ACP v1 has no way to take it back.
func (u *ui) acpAsk(c *acp.Conn, id string, r *claude.Request) {
	var res struct {
		Outcome struct {
			Outcome  string `json:"outcome"`
			OptionID string `json:"optionId"`
		} `json:"outcome"`
	}
	t := acpTool(claude.Event{ToolID: r.ID, Tool: r.Tool, Text: r.Line})
	delete(t, "sessionUpdate")
	err := c.Call(context.Background(), "session/request_permission", map[string]any{"sessionId": id, "toolCall": t,
		"options": []map[string]string{
			{"optionId": "allow", "name": "Allow once", "kind": "allow_once"},
			{"optionId": "always", "name": "Allow every " + r.Tool, "kind": "allow_always"},
			{"optionId": "deny", "name": "Deny", "kind": "reject_once"},
		}}, &res)
	if err != nil || res.Outcome.Outcome != "selected" {
		return
	}
	u.later(func() {
		if a := u.asks[id]; a == nil || a.r.ID != r.ID {
			return // answered in desk, or the turn moved on
		}
		switch res.Outcome.OptionID {
		case "always":
			u.allowAll(id)
		case "allow":
			u.answerAsk(id, true)
		default:
			u.answerAsk(id, false)
		}
	})
}

// acpTool is tool use e as an ACP tool call: its line as the title, a
// shell command's description, an edit's diffs, the file it touched.
func acpTool(e claude.Event) map[string]any {
	t := map[string]any{"sessionUpdate": "tool_call", "toolCallId": e.ToolID, "title": e.Text, "status": "in_progress", "kind": toolKind(e.Tool)}
	var content []map[string]any
	if e.Detail != "" {
		content = append(content, map[string]any{"type": "content", "content": acpTextBlock(e.Detail)})
	}
	for _, x := range e.Edits {
		content = append(content, map[string]any{"type": "diff", "path": e.Path, "oldText": x.Old, "newText": x.New})
	}
	if content != nil {
		t["content"] = content
	}
	if e.Path != "" {
		t["locations"] = []map[string]string{{"path": e.Path}}
	}
	return t
}

// toolKind is Claude Code's tool as ACP's kind, which picks the editor's icon.
func toolKind(tool string) string {
	switch tool {
	case "Read":
		return "read"
	case "Edit", "MultiEdit", "Write", "NotebookEdit":
		return "edit"
	case "Bash":
		return "execute"
	case "Grep", "Glob":
		return "search"
	case "WebFetch", "WebSearch":
		return "fetch"
	}
	return "other"
}

func acpTextBlock(s string) map[string]string { return map[string]string{"type": "text", "text": s} }

func acpUpdate(c *acp.Conn, id string, update map[string]any) {
	c.Notify("session/update", map[string]any{"sessionId": id, "update": update})
}

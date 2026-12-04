package infra

import (
	"maps"
	"slices"
)

// TicketTools are the ticket and pull request tools' names.
var TicketTools = []string{"ticket_read", "ticket_search", "ticket_move", "ticket_edit", "ticket_comment", "pr_read", "pr_diff", "pr_comment", "pr_review", "pr_merge"}

// TicketWrites are the tools that change a ticket or a pull request: Claude
// Code asks the user before each (CardMCP and DeskMCP leave them out of the
// allowed).
var TicketWrites = []string{"ticket_move", "ticket_edit", "ticket_comment", "pr_comment", "pr_review", "pr_merge"}

// ticketToolDefs let a Claude read and work any ticket of the
// organization's trackers (Jira, Linear, GitHub and GitLab issues), not only
// its card's, through the organization's accounts.
var ticketToolDefs = []map[string]any{
	{
		"name": "ticket_read",
		"description": "One ticket (a Jira or Linear issue, a GitHub or GitLab issue) by its URL or key: title, status, labels, " +
			"description, the statuses it can move to, who it is assigned to and its latest comments.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"ticket": ticketArg}, "required": []string{"ticket"}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "ticket_search",
		"description": "Find tickets in the organization's Jira and Linear accounts, whatever their status or assignee: by text (in " +
			"titles, descriptions and comments), or by a JQL query for Jira. The first 25 of each account, with their URLs for ticket_read.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"text": map[string]any{"type": "string", "description": "What to look for."},
			"jql":  map[string]any{"type": "string", "description": "A Jira JQL query, in place of text (Jira only)."}}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "ticket_move",
		"description": "Move a ticket to a status by its name (ticket_read lists where it can go; a GitHub or GitLab issue is open " +
			"or closed), when the user asks. A card linked to it follows to that status's column. The user approves it first.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"ticket": ticketArg,
			"status": map[string]any{"type": "string", "description": "The status's name, as the tracker spells it."}},
			"required": []string{"ticket", "status"}},
	},
	{
		"name": "ticket_edit",
		"description": "Change a ticket's title or description, and a Jira or Linear ticket's assignee, priority or labels, when the " +
			"user asks; what's left out stays. The user approves it first.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"ticket":        ticketArg,
			"title":         map[string]any{"type": "string", "description": "The new title."},
			"description":   map[string]any{"type": "string", "description": "The new description, Markdown, whole."},
			"assignee":      map[string]any{"type": "string", "description": "\"me\", \"none\" to unassign, or a person's name or email."},
			"priority":      map[string]any{"type": "string", "description": "The priority's name: Jira's (Highest, High, Medium…), Linear's (Urgent, High, Medium, Low, None)."},
			"add_labels":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Labels to add."},
			"remove_labels": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Labels to take off."}},
			"required": []string{"ticket"}},
	},
	{
		"name":        "ticket_comment",
		"description": "Add a comment (Markdown) to a ticket, when the user asks. The user approves it first.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"ticket": ticketArg,
			"text":   map[string]any{"type": "string"}}, "required": []string{"ticket", "text"}},
	},
}

var ticketArg = map[string]any{"type": "string", "description": "Its URL, or a Jira or Linear key (ABC-123)."}

// prToolDefs work a pull request (GitHub) or merge request (GitLab) of the
// organization's repositories, any of them, through its accounts.
var prToolDefs = []map[string]any{
	{
		"name": "pr_read",
		"description": "A GitHub pull request or GitLab merge request by its URL: title, author, branches, size, whether it can merge, " +
			"its reviews and CI now, and its description.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"url": prArg}, "required": []string{"url"}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "pr_diff",
		"description": "A pull or merge request's change, every file's hunks with each line numbered before and after the change: " +
			"what pr_review's line comments name. A long change lists the files it leaves out; ask for those by path.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"url":  prArg,
			"path": map[string]any{"type": "string", "description": "Only this file's change."}}, "required": []string{"url"}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name":        "pr_comment",
		"description": "Add a comment (Markdown) to a pull or merge request, when the user asks. The user approves it first.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"url": prArg, "text": map[string]any{"type": "string"}}, "required": []string{"url", "text"}},
	},
	{
		"name": "pr_review",
		"description": "Review a pull or merge request, when the user asks: approve, ask for changes, or comment, with body saying what " +
			"and comments on lines of its change (read them with pr_diff first; a body or a comment is needed but to approve). Every " +
			"comment's line is checked against the change before anything is sent. On GitLab the comments go as one review, " +
			"published together with the body as its summary (changes marks it as requesting changes), then approve approves; " +
			"without comments its changes and comments go as a comment. The user approves it first.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"url":     prArg,
			"verdict": map[string]any{"type": "string", "enum": []string{"approve", "changes", "comment"}},
			"body":    map[string]any{"type": "string", "description": "The review's text, Markdown."},
			"comments": map[string]any{"type": "array", "description": "Comments on lines of the change.", "items": map[string]any{
				"type": "object", "required": []string{"path", "line", "body"}, "properties": map[string]any{
					"path": map[string]any{"type": "string", "description": "The file, as pr_diff names it."},
					"line": map[string]any{"type": "integer", "description": "Its line number on side's column of pr_diff."},
					"side": map[string]any{"type": "string", "enum": []string{"new", "old"}, "description": "new (default): an added or unchanged line, by its number after; old: a removed line, by its number before."},
					"body": map[string]any{"type": "string", "description": "The comment, Markdown (a ```suggestion block proposes a change)."}}}}},
			"required": []string{"url", "verdict"}},
	},
	{
		"name": "pr_merge",
		"description": "Merge a pull or merge request, when the user asks: by merge (the default), squash or, on GitHub, rebase. " +
			"Read it first (pr_read): it must be mergeable. The user approves it first.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"url":    prArg,
			"method": map[string]any{"type": "string", "enum": []string{"merge", "squash", "rebase"}}},
			"required": []string{"url"}},
	},
}

var prArg = map[string]any{"type": "string", "description": "The pull or merge request's URL."}

// withOrg is tools with an org argument, required: the desk Claude's, which
// reach every organization's trackers.
func withOrg(tools []map[string]any) []map[string]any {
	var out []map[string]any
	for _, t := range tools {
		t = maps.Clone(t)
		s := maps.Clone(t["inputSchema"].(map[string]any))
		props := maps.Clone(s["properties"].(map[string]any))
		props["org"] = map[string]any{"type": "string", "description": "The organization whose accounts reach the ticket."}
		req, _ := s["required"].([]string) // ticket_search has none
		s["properties"], s["required"] = props, append([]string{"org"}, req...)
		t["inputSchema"] = s
		out = append(out, t)
	}
	return out
}

func init() {
	cardTools = slices.Concat(cardTools, ticketToolDefs, prToolDefs)
	deskTools = slices.Concat(deskTools, withOrg(slices.Concat(ticketToolDefs, prToolDefs)))
}

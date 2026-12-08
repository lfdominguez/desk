package infra

// deskTools are the desk Claude's, the Desk agent of desk's window and
// Desk Control's General chat: the whole board, every organization's,
// through the same card tools' socket (its Owner.Card is "desk:"). It
// works cards, reads and changes desk's and the organizations' settings,
// and works tickets (tickettools.go); it never edits files or runs commands.
var deskTools = []map[string]any{
	{
		"name": "cards",
		"description": "The cards on desk's board: key, organization, column, status, title and ticket. " +
			"Look before making a card, so the same work isn't made twice.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"org":    map[string]any{"type": "string", "description": "Only this organization's."},
			"query":  map[string]any{"type": "string", "description": "Fuzzy words to match titles, notes and tickets."},
			"column": map[string]any{"type": "string", "description": "Only this column (Backlog, To do, In progress, Blocked, Review, Done)."}}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name":        "card_read",
		"description": "One card by its key (DESK-n): column, status and its note, notes, links and its last messages.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"key": map[string]any{"type": "string"}}, "required": []string{"key"}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "digest",
		"description": "What was done and what is in flight since a day, by organization, as a standup reads it.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"since": map[string]any{"type": "string", "enum": []string{"today", "yesterday", "week"}}}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "time_report",
		"description": "Where the time went, as desk's Time view shows it: the user's active time in desk and the Claudes' turn time, " +
			"by organization, card and label; cards finished, median cycle and lead time, and time per column.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"range": map[string]any{"type": "string", "enum": []string{"today", "week", "7days", "month"}, "description": "week: since Monday; default today."},
			"org":   map[string]any{"type": "string", "description": "One organization; none: all."}}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "card_create",
		"description": "Make a card in an organization, when the user asks for one. It waits in To do unless start, " +
			"which starts its Claude on it at once. Returns its key.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"org":   map[string]any{"type": "string"},
			"title": map[string]any{"type": "string", "description": "What the card is to do, one line."},
			"notes": map[string]any{"type": "string", "description": "The brief: context, steps, what done means."},
			"start": map[string]any{"type": "boolean"}},
			"required": []string{"org", "title"}},
	},
	{
		"name":        "card_message",
		"description": "Send a message to a card's Claude as the user's own, when the user asks to tell a card something.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"key":  map[string]any{"type": "string"},
			"text": map[string]any{"type": "string"}}, "required": []string{"key", "text"}},
	},
	{
		"name":        "card_move",
		"description": "Move a card to a column of the board (Backlog, To do, In progress, Blocked, Review, Done), as dragging it does. The user can undo it.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"key":    map[string]any{"type": "string"},
			"column": map[string]any{"type": "string"}}, "required": []string{"key", "column"}},
	},
	{
		"name": "card_edit",
		"description": "Change a card's fields; only those given change. labels replaces the list. The user can undo it.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"key":      map[string]any{"type": "string"},
			"title":    map[string]any{"type": "string"},
			"notes":    map[string]any{"type": "string", "description": "The brief its Claude reads."},
			"labels":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"priority": map[string]any{"type": "string", "enum": []string{"none", "low", "medium", "high"}},
			"due":      map[string]any{"type": "string", "description": "YYYY-MM-DD, or \"\" for none."},
			"org":      map[string]any{"type": "string", "description": "Another organization (its session, if any, stays where it ran)."},
			"folder":   map[string]any{"type": "string", "description": "A subfolder of the organization's folder its Claude runs in, \"\" the folder itself."}},
			"required": []string{"key"}},
	},
	{
		"name":        "card_archive",
		"description": "Archive a card (its session ends), or with restore put an archived one back on the board. The user can undo an archive.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"key":     map[string]any{"type": "string"},
			"restore": map[string]any{"type": "boolean"}}, "required": []string{"key"}},
	},
	{
		"name":        "card_start",
		"description": "Start a card's Claude on its work, as its Start working button does.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"key": map[string]any{"type": "string"}}, "required": []string{"key"}},
	},
	{
		"name":        "card_stop",
		"description": "Stop a card's Claude's turn, as its Stop button does.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"key": map[string]any{"type": "string"}}, "required": []string{"key"}},
	},
	{
		"name":        "card_delete",
		"description": "Delete a card for good (archive it instead unless the user says delete). The user approves it first.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"key": map[string]any{"type": "string"}}, "required": []string{"key"}},
		"annotations": map[string]any{"destructiveHint": true},
	},
	{
		"name":        "orgs",
		"description": "desk's organizations: each one's folder and the Claude account its cards run on.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "org_add",
		"description": "Make a folder an organization, when the user asks: a subfolder of one of desk's search folders (by its name, " +
			"or its full path), or a new one by a name no folder has, made in the first search folder. desk gives it a .desk/desk.toml. " +
			"The user approves it first.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"path": map[string]any{"type": "string", "description": "The folder's name, or its full path (~ allowed)."}},
			"required": []string{"path"}},
	},
	{
		"name": "config_read",
		"description": "An organization's desk.toml (accounts, [git], [approvals], [company], [workflow], [[trigger]]s, [servers]…), " +
			"or without org desk's own settings.toml (search folders, [telegram], [ide], languages…), as TOML. Secrets' values are hidden.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"org": map[string]any{"type": "string", "description": "The organization; none: desk's settings.toml."}}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "config_set",
		"description": "Change one key of an organization's desk.toml, or without org of desk's settings.toml, when the user asks. " +
			"key is a dotted path: git.worktrees, company.day_budget, jira.0.url (the first [[jira]]; one past the last adds an entry). " +
			"value is any JSON (a table as an object); null removes the key. Other keys stay as they are. Never a secret's value: " +
			"point at it with token_env, token_cmd or a vault item. The user approves the change, shown as a diff, first.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"org":   map[string]any{"type": "string", "description": "The organization; none: desk's settings.toml."},
			"key":   map[string]any{"type": "string"},
			"value": map[string]any{"description": "The new value, or null to remove the key."}},
			"required": []string{"key"}},
	},
	{
		"name": "setup_status",
		"description": "What of desk is set up and what is missing, in short: the Claude login of each profile, the search folders and the " +
			"organizations they find (and skip), each organization's accounts (token there or not), servers, workflow and worktrees, " +
			"Telegram and the IDE switch, and how many cards there are. Read it before a wizard, and after, to check it worked.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "wizard",
		"description": "A setup wizard's script, to follow step by step: what to ask (with the choices to offer through AskUserQuestion), " +
			"which tool and config key each answer becomes, how to check it, the docs to cite. No name: the wizards, one line each.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"name": map[string]any{"type": "string", "description": "quick_start, organization, github, gitlab, jira, linear, telegram, servers, workflow, worktrees, ide."}}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "secret_ask",
		"description": "Have the user type a secret (a token, an API key, a password) into a masked box in desk's window, which desk " +
			"saves where it belongs itself: it never passes through you, and you get back only whether it was saved. key is the table that " +
			"holds the secret, as config_set's paths: an account (github.0, jira.1, nagios.0), a vault's password (vault.0.password), or, " +
			"without org, telegram (the bot token) or telegram.api_hash. Make the account's entry (config_set) first. Never ask for a secret in chat.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"org":   map[string]any{"type": "string", "description": "The organization; none: desk's settings.toml."},
			"key":   map[string]any{"type": "string"},
			"label": map[string]any{"type": "string", "description": "What to type, as the box names it, e.g. \"Acme's GitHub token\"."}},
			"required": []string{"key", "label"}},
	},
	{
		"name":        "tickets",
		"description": "The tickets assigned to the user, by organization (as desk's Tickets views show them).",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"org": map[string]any{"type": "string"}}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name":        "alerts",
		"description": "The organizations' Nagios alerts that aren't OK.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"org": map[string]any{"type": "string"}}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name":        "ci",
		"description": "CI that failed or is running for the cards' pull requests and commits, by organization.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"org": map[string]any{"type": "string"}}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name":        "usage",
		"description": "Each Claude account's plan limits, with the organizations that use it.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "docs_search",
		"description": "Search desk's own documentation in plain words (typos and everyday words are fine): the best sections first, " +
			"each with its heading trail, path#section, docs URL and the sentences that answer, often enough without docs_read. " +
			"Use it before answering how desk works, where a button is, or what a feature does.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"query": map[string]any{"type": "string", "description": "The question in the user's words, e.g. \"how do I log in to claude\"."},
			"max":   map[string]any{"type": "integer", "description": "How many sections, 1–20 (default 6)."}},
			"required": []string{"query"}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name": "docs_lookup",
		"description": "Look up one exact fact in desk's reference tables by its name: a keyboard shortcut, a setting " +
			"(a desk.toml or servers file key, a trigger), a file or environment variable, a command line command, a Claude tool, " +
			"a Telegram command. The closest rows first, each with where it is documented.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"kind": map[string]any{"type": "string", "enum": []string{"key", "setting", "file", "command", "tool", "telegram"}},
			"name": map[string]any{"type": "string", "description": "Its name or words of it, e.g. \"ctrl+k\", \"worktrees\", \"board.json\", \"card_create\", \"/inbox\"."}},
			"required": []string{"kind", "name"}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
	{
		"name":        "docs_read",
		"description": "Read a page of desk's documentation by its path (sessions/desk-agent), or one section of it. No path: the index of pages.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"path":    map[string]any{"type": "string", "description": "The page, or path#section as docs_search gives it."},
			"section": map[string]any{"type": "string", "description": "Only this section (its heading or slug)."}}},
		"annotations": map[string]any{"readOnlyHint": true},
	},
}

// DeskWrites are the desk Claude's own tools Claude Code asks the user
// about (DeskMCP leaves them out of the allowed): what doesn't undo.
var DeskWrites = []string{"card_delete", "config_set", "org_add", "secret_ask"}

// DeskMCP is claude's --mcp-config giving the desk Claude deskTools
// through sock (ServeCards'), and the tools to allow without asking: all
// but TicketWrites and DeskWrites, which desk asks about.
func DeskMCP(sock string) (string, []string) {
	mcp, allow := toolsMCP(sock, "desk", deskTools)
	return mcp, asking(allow, TicketWrites, DeskWrites)
}

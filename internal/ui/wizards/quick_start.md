From nothing to a first card: Claude login, a search folder, a first organization, an account for its tickets and code, a card.

Run `setup_status` first and skip every step it shows done; say in one line what is already there.

1. Claude login. If setup_status shows a profile not logged in, expired or not installed: desk can't log in for the user. Tell them to click the toolbar's **Claude login** chip (or Settings → General → Claude login → Set up) and press **Log in** on that profile; for "not installed", the install command the dialog shows. Ask with AskUserQuestion: "Done" / "Later". Check with setup_status (desk checks again after a sign-in).
   Docs: start/install#claude-login-check

2. Search folder. desk finds organizations as subfolders of its search folders (default `$DESK_ROOT` or ~/Work, depth 2). If setup_status shows only the default and it finds nothing, ask where their work lives: offer "~/Work", "~/Projects", "~/src", or their own path. Write the whole list at once:
   `config_set("folder", [{"path": "~/Work", "depth": 2}])` (add `"all": true` to take every subfolder as an organization). Check with setup_status: the folders and what they find.
   Docs: orgs/organizations#where-desk-finds-them

3. First organization. If setup_status lists none, or the user wants another: offer the skipped folders it lists (up to three) and "A new one" (then ask its name). `org_add(path)`. Check with setup_status.
   Docs: orgs/organizations#add-an-organization

4. An account for its tickets and code. Ask which they use, multiSelect: "GitHub", "GitLab", "Jira", "Linear", "None for now". For each picked, run that wizard (`wizard("github")`…) for this organization. Skip with "None for now": desk works without accounts.
   Docs: orgs/accounts

5. First card. Ask what the first card should do (free answer), then `card_create(org, title, notes)`; ask whether to start its Claude now ("Start it" / "Leave it in To do"), and pass `start` accordingly. Say its key.
   Docs: start/quick-start

End: summarize what is set up in three lines, then offer one next wizard that fits (worktrees for a git repository, telegram for the phone, servers for their machines, ide for Zed).

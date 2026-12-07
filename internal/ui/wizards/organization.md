Add an organization and set it up: its folder, Claude account, accounts, worktrees, servers.

1. Which folder. Run `setup_status`: offer up to three of the skipped folders it lists, and "A new one" (then ask its name). `org_add(path)` (the user approves it). Check with setup_status that it is listed.
   Docs: orgs/organizations#add-an-organization

2. Its Claude account. Ask: "My own Claude login" (nothing to do) / "Its own account". For its own: desk can't make a profile; tell them to make the folder `~/Secure/Claudes/<Org>/` and log in to it from the Set up Claude dialog (the toolbar's Claude login chip) once desk sees it.
   Docs: orgs/organizations#a-claude-account-per-organization

3. Who they are there (optional, one free question): their role and what they care about in this organization. `config_set(org, "me.about", "…")`.
   Docs: orgs/settings#about-me

4. Accounts. Ask, multiSelect: "GitHub", "GitLab", "Jira", "Linear", "None for now", and run each picked wizard for this organization.
   Docs: orgs/accounts

5. Offer the worktrees wizard when its folders are git repositories, and the servers wizard when they run servers. One question: "Worktrees" / "Servers" / "Both" / "Neither".

End: `setup_status` and a three-line summary.

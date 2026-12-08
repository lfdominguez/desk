A Linear account for an organization: issues assigned to the user, issues that follow their card, new cards' issues.

1. Which organization (AskUserQuestion with the organizations, unless known). `config_read(org)` to see its `[[linear]]` entries: N is the next one's number (0 for the first).

2. Where. Ask the workspace's URL key (globex for linear.app/globex) and its team keys (like ENG; bare keys link here, new cards' issues go in the first team; empty: all teams).
   `config_set(org, "linear.N", {"workspace": "globex", "teams": ["ENG"]})`.
   Ask whether a card's work time goes on its issue as a comment at Done ("Yes" / "No"); yes: `config_set(org, "linear.N.worklog", true)`.

3. The API key. `secret_ask(org, "linear.N")`, label "<Org>'s Linear API key". The box offers Create token (Linear's Settings → Security & access → Personal API keys). Linear has no sign-in. Never ask for the key in chat. Or `config_set(org, "linear.N.token_env", "LINEAR_API_KEY")`.
   Docs: orgs/accounts#making-a-token

4. Check: `setup_status` shows the account with a token. With Jira too, say to list Linear's teams so its keys don't go to Jira.
   Docs: orgs/accounts#which-account-a-link-uses

A Jira account for an organization: tickets assigned to the user, tickets that follow their card, new cards' tickets.

1. Which organization (AskUserQuestion with the organizations, unless known). `config_read(org)` to see its `[[jira]]` entries: N is the next one's number (0 for the first).

2. Where. Ask its site (free answer: `https://<site>.atlassian.net`), the email of the Atlassian account the token belongs to, and its project keys (like ABC; bare keys like ABC-12 then link here, new cards' tickets go in the first).
   `config_set(org, "jira.N", {"url": "https://globex.atlassian.net", "email": "me@globex.com", "projects": ["ABC"]})`.
   Ask whether to log a card's work time on its issue at Done ("Yes" / "No"); yes: `config_set(org, "jira.N.worklog", true)`.

3. The API token. `secret_ask(org, "jira.N")`, label "<Org>'s Jira API token". The box offers Create token (the Atlassian account's API tokens page). Jira has no sign-in. Never ask for the token in chat. Or `config_set(org, "jira.N.token_env", "JIRA_TOKEN")`.
   Docs: orgs/accounts#making-a-token

4. Check: `setup_status` shows the account with a token; `tickets(org)` lists their tickets once the next refresh comes (every 3 minutes). Offer the workflow wizard when their statuses mean something of their own.
   Docs: orgs/accounts#the-kinds

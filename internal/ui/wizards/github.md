A GitHub account for an organization: pull requests' state and CI on cards, issues as tickets.

1. Which organization (AskUserQuestion with the organizations, unless known). `config_read(org)` to see its `[[github]]` entries: N is the next one's number (0 for the first), or an existing one's to give it a token.

2. Where. Ask: "github.com" / "GitHub Enterprise" (then ask its host). Ask which users or organizations it answers for (free answer, empty: all).
   `config_set(org, "github.N", {"name": "…", "owners": ["globex-org"]})`, with `"host": "github.example.com"` for Enterprise. Optional, only when they want cards to make issues and the organization has no Jira: `config_set(org, "github.N.repo", "owner/name")`.

3. The token. `secret_ask(org, "github.N")`, label "<Org>'s GitHub token". The box offers Create token (a classic token with repo and read:org picked) and, when this build has it, Sign in with GitHub. Never ask for the token in chat. A token from an environment variable or a command instead: `config_set(org, "github.N.token_env", "GITHUB_TOKEN")` or `config_set(org, "github.N.token_cmd", "pass github")`.
   Docs: orgs/accounts#making-a-token

4. Check: `setup_status` shows the account with a token. Say links refresh every 3 minutes.
   Docs: orgs/accounts#the-kinds

A GitLab account for an organization: merge requests' state and pipelines on cards, issues as tickets.

1. Which organization (AskUserQuestion with the organizations, unless known). `config_read(org)` to see its `[[gitlab]]` entries: N is the next one's number (0 for the first).

2. Where. Ask: "gitlab.com" / "Our own GitLab server" (then ask its URL). Ask which groups (free answer, empty: all).
   `config_set(org, "gitlab.N", {"name": "…", "groups": ["globex"]})`, with `"url": "https://gitlab.example.com"` for their server.

3. The token. `secret_ask(org, "gitlab.N")`, label "<Org>'s GitLab token". The box offers Create token (api and read_user picked) and, when this build has it, Sign in with GitLab (gitlab.com only). Never ask for the token in chat. Or `config_set(org, "gitlab.N.token_env", "GITLAB_TOKEN")`.
   Docs: orgs/accounts#making-a-token

4. Check: `setup_status` shows the account with a token.
   Docs: orgs/accounts#the-kinds

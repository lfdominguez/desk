An organization's ticket workflow: how its tickets move, so cards, tickets and the cards' Claudes follow it.

Needs a Jira or Linear account in the organization (setup_status shows them); without one, offer the jira or linear wizard first.

1. Which organization (AskUserQuestion with the organizations, unless known).

2. Ask how its tickets move, or where that is written (free answer): what each status means there, who moves tickets where. Paths start at the organization's folder. `config_set(org, "workflow.instructions", "…")`.
   Docs: orgs/workflow#learning-it

3. Learning it is theirs to click: Settings → the organization → Ticket workflow → Learn, check what Haiku understood, then Save. Nothing applies before Save.

4. Rules for the cards' Claudes, when they know them already (free answer: when Claude moves a ticket itself, what it must never do): `config_set(org, "workflow.rules", "…")`. A status a column moves tickets to: `config_set(org, "workflow.status.Review", "Code Review")`.
   Docs: orgs/workflow#in-desktoml

End: `setup_status` shows the workflow on.

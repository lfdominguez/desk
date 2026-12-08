Each new card of an organization on its own git worktree and branch, with a Review that merges, pushes or opens a pull request.

1. Which organization (AskUserQuestion with the organizations, unless known). It helps only when its cards' folders are git repositories.

2. Ask: "Turn it on" / "Not now". On: `config_set(org, "git.worktrees", true)`. Say what changes: a new card whose folder is in a git repository gets a branch named after it (desk-12) and a worktree at `<repo>/.worktrees/desk-12` before its first turn; cards that already had a session stay where they are.
   Docs: sessions/review#turning-it-on

3. Check: `setup_status` shows worktrees on. Point at the session header's Review button (an eye).
   Docs: sessions/review#the-review

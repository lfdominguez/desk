---
name: release-maker
description: Make a desk release - check and update the whole documentation against what changed, write the CHANGELOG section, tag and push. Use when the user asks to release, cut a release, tag a version or publish desk.
---

# Making a desk release

A release is a dated tag whose `CHANGELOG.md` section becomes the GitHub release notes; the
`release.yml` workflow builds and publishes it (and fails without that section). Releases are only
made when the user asks. Never restart the user's running desk as part of a release.

Work in the main checkout on `main` (a release commits there; that's the one exception to the
worktree rule, and only because the user asked for the release). Everything to release must
already be merged into `main`.

## 1. Where things stand

```sh
git fetch origin --tags
git status -sb                       # clean, on main; note ahead/behind origin
git tag --sort=-creatordate | head -3
date +%F
```

- The tag is today's date (`2026.12.06`), or `.1`, `.2`… after one already made today.
- `LAST` is the newest tag. Read every commit since it: `git log --oneline LAST..HEAD --no-merges`,
  and the diff (`git show`) wherever a subject doesn't say what a user sees.

## 2. The documentation check (mandatory, every release)

No release goes out with documentation that doesn't match it. The docs are
`site/src/content/docs/**/*.mdx` (the site) and `README.md`. Do the check in a worktree
(`.worktrees/docs-<tag>` off `main`), merge it into `main` before step 3.

1. **What changed since `LAST`.** For each user-visible change (feature, behavior, UI text, key,
   setting, file, tool, command, environment variable, removal), find every page and README part
   that describes it and make it describe the change as it is now: new features documented,
   changed ones rewritten, removed ones deleted. Grep the docs for the old words too: a change
   often leaves a stale sentence on a page nobody thought of (an "only when…" that no longer
   holds, a list missing the new item).
2. **The exhaustive reference pages against the code**, every release, not only when something
   obviously touched them:
   - `reference/keys.mdx`: every key handler (`internal/ui/keys.go`, ask, archive, menu, drawing,
     workspace views, `internal/keys`, infra's key shortcuts and boxes).
   - `reference/cli.mdx`: `cmd/desk` subcommands and flags, and help texts quoted verbatim
     (`desk peer`'s is `peerHelp` in `internal/infra/peer.go`).
   - `reference/files.mdx`: every file desk reads or writes, their modes, and every environment
     variable read (`grep -rn 'Getenv\|LookupEnv' internal cmd`).
   - `reference/desk-toml.mdx`: the `toml` tags in `internal/orgs` (desk.toml and settings.toml).
   - `orgs/settings.mdx`: the Settings pages and fields (`internal/ui/config*.go`).
   - `orgs/card-tools.mdx`: the MCP tools each Claude gets and their arguments.
   - `sessions/desk-control.mdx`: the Telegram commands (`gnCommands`, `rmCommands`).
   - `orgs/triggers.mdx`: trigger kinds and fields.
3. **The rest of the site**: skim the CHANGELOG entries of the last few releases too and check
   each is described as it behaves now. Later changes can make an older page wrong.
4. **Screenshots**: a changed view needs its docshots scene and alt text updated
   (`internal/ui/docshots_*_test.go`); a shot no page uses any more is removed.
5. **The site builds**: from `site/`, `npx astro build` must finish with `Complete!`. Frontmatter
   is YAML: a `description` containing `: ` needs quotes. Shots aren't committed; link or copy them
   in from the main checkout's `site/src/assets/shots/` (placeholders for missing ones are fine
   for this check, removed after).
6. Keep everything generic (made-up orgs Acme/Globex, `ABC-123`, `*.example.com`, no personal
   paths), as CLAUDE.md requires.
7. **The Desk agent's copy**: run `nix develop -c go generate ./internal/docs` after the docs are
   fixed and commit `internal/docs/pages.md.gz`; `TestFresh` fails while it's stale.

The check is large: hand its parts to read-only subagents in parallel (recent changes, older
changes, reference pages vs code), each reporting only what's missing or stale with `file:line`,
then fix and verify what they report yourself before trusting it.

## 3. Tests

```sh
XDG_DATA_HOME=<scratch dir> nix develop -c go build ./...
XDG_DATA_HOME=<scratch dir> nix develop -c go test ./...
```

Never point `XDG_DATA_HOME` at the real board. A failure that also fails on `LAST` is
pre-existing: say so, don't hide it. A new failure stops the release.

## 4. The CHANGELOG section

Rewrite `## [Unreleased]` as `## [<tag>] - <YYYY-MM-DD>`, written for users, not a commit list:

- `### Added` (new features), `### Changed`, `### Fixed`, `### Removed`, `### Security` when
  there's one, in that order.
- Leave out tests, refactors, CI and docs-only commits unless a user notices them.
- Lead a big entry with the feature in bold: `- **This machine in the infra workspace.** …`.
- Add above it a new empty `## [Unreleased]`.
- Update the compare links at the bottom:
  `[Unreleased]: …/compare/<tag>...HEAD` and `[<tag>]: …/compare/LAST...<tag>`.

## 5. Commit, tag, push

```sh
git add CHANGELOG.md
git commit -m "Release <tag>"          # with the session's Co-Authored-By line
git tag <tag>
git push origin main <tag>
```

## 6. After

```sh
gh run list --limit 3 --json name,headBranch,status,url
```

Report the tag, the notes in short, and the release run's link. Say whether it finished; don't
claim it passed while it is still running. Mention anything the user should do (restart desk on
the new build, remove merged worktrees) without doing it.

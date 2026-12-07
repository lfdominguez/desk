<div align="center">

<img src="packaging/desk.svg" width="96" alt="desk logo">

# desk

<img src="docs/desk.gif" width="820" alt="desk: a card typed in plain words becomes a prompt, its Claude session works, and the infra Claude fixes a server">

**A Kanban board where every card is a Claude Code session.**<br>
Say what to do; Claude works on it in the right organization, under its own account, and asks you when it needs you.<br>
Pull requests, tickets, CI, alerts and the org's servers sit next to the work. `desk demo` shows it all with nothing to set up.

▶ [The 85-second demo, narrated](docs/desk-demo.mp4) · 📖 [**Documentation**](https://desk.domivega.com/)

[![Build](https://github.com/lfdominguez/desk/actions/workflows/release.yml/badge.svg)](https://github.com/lfdominguez/desk/actions/workflows/release.yml)
[![Release](https://img.shields.io/github/v/release/lfdominguez/desk?sort=date)](https://github.com/lfdominguez/desk/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Go](https://img.shields.io/github/go-mod/go-version/lfdominguez/desk)
![Platform](https://img.shields.io/badge/platform-Linux%20%C2%B7%20Wayland%20%C2%B7%20macOS%20%C2%B7%20Windows-informational)
[![Nix](https://img.shields.io/badge/nix-run-5277C3?logo=nixos&logoColor=white)](#nix)
[![Docs](https://img.shields.io/badge/docs-desk.domivega.com-0a84ff)](https://desk.domivega.com/)

[Features](#features) · [Install](#install) · [Getting started](#getting-started) ·
[Guide](#guide) · [Keys](#keys) · [Development](#development)

</div>

---

## Features

| | |
|---|---|
| 🗂️ **Board of sessions** | Backlog, To do, In progress, Blocked, Review, Done. Sessions move their own card: a message sends it to In progress, Claude reporting blocked to Blocked, done to Review. No session moves its card to Done on its own: you do, or you tell its Claude it's done. |
| 🏢 **Organizations** | Each org is a folder with its own `desk.toml`: its accounts, its Claude profile (sandboxed with bwrap on Linux, `CLAUDE_CONFIG_DIR` on macOS and Windows), its skills, its agents. Its sessions are walled into it: other orgs' folders and desk's own data stay out of reach. |
| 👥 **The company** | Every card's Claude can hand work to desk's roles: a tech lead, an architect, a senior developer, QA, DevOps, security, and the org's CTO, CISO and CFO, with briefs and verdicts; each org's Engineering, Security and Finance leads remember its decisions; budgets pause a session that spends too much. The org's own agents, skills and workflows come first. The **Company** view draws it all as a solar system around you. |
| ✨ **Prompt optimization** | A new card's request is worked out by Haiku in the org's folder into a real brief: context, steps, acceptance criteria, labels, links and the skills to use. |
| 🔗 **Live links** | GitHub, GitLab and Bitbucket PRs/MRs and Jira and Linear issues on each card, with their state and CI. Tickets follow their card's column. |
| 🎫 **My tickets, CI, alerts** | Per org: tickets assigned to you, failing pipelines, and Nagios alerts. One click turns any of them into a card. |
| 🛩️ **Autopilot** | Check several tickets and one Claude runs a card for each: it starts them, answers their questions and permissions, and brings you only what it can't decide. Changes outside the cards' folders always ask you, unless you allowed them. |
| 🖥️ **Infra workspace** | Live SSH panes of the org's servers and a shell on this machine (for aws, kubectl, terraform…), from a plain OpenSSH config (or imported from Ásbrú), shared with an infrastructure Claude that asks before every change. |
| 💬 **Rich conversation** | Markdown with highlighted code, diffs of every edit, explained shell commands, subagents and background shells, permission prompts and interviews inline. |
| 🧑‍💻 **Full TUI too** | Any card opens in the real Claude Code TUI, inside desk, on the same session. |
| 🪄 **Your editor** | Keep Zed: `desk acp` puts your cards in its agent panel as threads of the same sessions, live in both. |
| 🚢 **Review & ship** | Per org, each new card works on its own git branch and worktree. Its Review shows the branch's commits and every changed file as a diff, then pushes it, opens a GitHub PR or GitLab MR, or fast-forwards main and takes the card to Done. |
| 📝 **Digest & work time** | The sidebar's Digest writes your standup from the board (done, in review, blocked, in progress, by org) to copy, or to your phone each morning. Each card's Claude's work time is kept and, per account, logged on its Jira or Linear ticket at Done. |
| ⚡ **Triggers** | Per org rules in `desk.toml` that act by themselves: a new assigned ticket makes its card, failed CI tells the card's Claude to fix it, a long monitoring alert opens an investigation, a schedule makes a card every Monday at 9. |
| 🛎️ **Desk agent** | desk's own Claude, floating over any view like a support chat (**Ctrl+Shift+A** or the round green button next to **New card**): ask it to move, edit, make or archive cards across every organization, or to change desk's settings and an organization's `desk.toml` (shown as a diff, done once you allow it). New to desk? Ask it *how do I…*: it has desk's documentation built in, searched in your own words (typos too) with no AI model or network, walks you through step by step and asks when a choice is yours. **Set up desk** runs its setup wizards (quick start, an organization, GitHub, GitLab, Jira, Linear, Telegram, servers, workflow, worktrees, Zed) one question at a time; tokens go into a masked box desk saves itself, never through Claude. Your own Claude profile, no organization's; the same conversation as the desk Claude on your phone. |
| 📱 **Your phone** | A Telegram bot brings cards that need you to your phone while you're away: Allow or Deny a command, pick an answer, or reply to a card's Claude. No port opened. |
| 🧭 **Workspace** | Each card's editor view: its projects' files in an editor beside a second Claude that reads them with you (never writes), answers the card's Claude, and opens any diff from the chat on the change. |
| ✏️ **Drawings** | Excalidraw diagrams per organization and per card, in desk's own editor. Every Claude can read and draw in them: edits show live and undo, and what you didn't ask for comes as a suggestion to approve. |
| 🔀 **Model providers** | Per org, any of desk's Claudes (card sessions, Improve, Explain, workspace, leads, drawings, infra) can run on OpenRouter or another Anthropic-compatible endpoint instead of your Claude subscription, each tier mapped to a near model or your own, and each company role on the model you pick. |
| 🧭 **pihelm** | Every Claude desk starts is pihelm, desk's agent, with a SOUL it answers "who are you" from: its model, role, organization, card and what it can do there. Rewrite the SOUL in Settings, or per organization in `.desk/SOUL.md`. |
| 🙋 **Who am I** | Tell desk who you are, globally and per organization (adding to the global one or replacing it): the Claudes it starts for your work are told, so answers and choices fit you. |
| 🔐 **Vaults** | Tokens from Bitwarden/Vaultwarden, Passbolt, env vars or a command. Unlocked keys stay in memory only. |
| 🪶 **No CLIs needed** | Every provider and vault is spoken to in Go. No `gh`, `glab`, `bw` or `wl-paste`. |

## Screenshots

Taken from `desk demo`: the organizations, tickets and servers are made up.

| | |
|---|---|
| ![The board: every card a Claude Code session, grouped by organization in the sidebar](docs/screenshots/board.png) | ![A new card's request turned into a full prompt by Improve with Claude](docs/screenshots/improve.png) |
| **The board.** Every card is a session; Agent Sessions groups them by organization. | **Improve with Claude.** A one-line request becomes a brief: goal, context, steps, done when. |
| ![A session at work: explained commands, a subagent and the edit as a diff](docs/screenshots/session.png) | ![Claude asking to run git push, with Allow once and Deny](docs/screenshots/permission.png) |
| **The session.** Commands in plain words, subagents, every edit as a diff. | **Your turn.** Permission prompts and answers right in the conversation. |
| ![An organization's Nagios alerts: web-02 critical, db-01 warning](docs/screenshots/alerts.png) | ![The infra workspace: an SSH pane on web-02 shared with the infra Claude, which found the full disk and fixed it after approval](docs/screenshots/servers.png) |
| **Alerts.** Each organization's Nagios alerts, next to the work. | **Servers.** SSH panes and a local shell shared with an infra Claude that asks before every change. |
| ![Acme's drawings: New drawing, Import a file…, then Whiteboard and Login flow with their pictures](docs/screenshots/drawing-list.png) | ![A drawing with its Claude: asked for a cache, it drew one, marked as its own, and suggested an audit log to approve, rework or dismiss](docs/screenshots/drawing-claude.png) |
| **Drawings.** Excalidraw diagrams for each organization and card, as `.excalidraw` files. | **Claude in drawings.** It draws when you ask and suggests the rest; every edit undoes. |

## Install

desk runs on **Linux under Wayland** (Hyprland, Sway, KDE, GNOME…; the AppImage also opens under
X11, the other packages are on the [roadmap](#roadmap) for it), on **macOS 12+** (Apple silicon and Intel) and on **Windows 10/11** (x64).
It needs [Claude Code](https://docs.anthropic.com/en/docs/claude-code) (`claude`) on `PATH`, or where its native installer puts it (`~/.local/bin`, on Windows `%USERPROFILE%\.local\bin\claude.exe`).
Optional on Linux: `bwrap` ([bubblewrap](https://github.com/containers/bubblewrap)) for
per-organization Claude profiles (macOS and Windows hand the profile to Claude Code as
`CLAUDE_CONFIG_DIR` instead). The infra workspace speaks SSH itself (no `ssh` program needed).

> [!WARNING]
> **macOS and Windows are new and not fully tested.** desk is developed on Linux.
> - **Windows** was tested under Wine on Linux, not on a real Windows machine: the test suite
>   passes there, but some of it (PowerShell, console resizing, sockets) can't run under Wine.
>   The window was seen running under Proton (Steam's Wine, drawing through DXVK), until the
>   mouse moves over it: Proton's pointer input is incomplete and Gio, the UI toolkit, stops on
>   it. Plain Wine can't open the window at all. Real Windows has both.
> - **macOS** was tested in a QEMU macOS VM without a GPU: it builds and the test suite passes,
>   but desk's window needs Metal, so the GUI has never been seen running. It should work on a
>   real Mac.
>
> If something breaks on either, please [open an issue](https://github.com/lfdominguez/desk/issues).

### Windows

Download `desk-<version>-windows-amd64.msi` from the [latest release](https://github.com/lfdominguez/desk/releases/latest)
and run it: a wizard installs desk for you alone (`%LOCALAPPDATA%\Apps\desk`, no administrator
rights) or, under **Advanced**, for everyone (`Program Files\desk`), adds it to `PATH` (sessions
run `desk peer`), puts desk in the Start Menu and on the desktop, and can launch it when it's done;
a newer MSI replaces the old install. Or take the portable
`desk-<version>-windows-amd64.zip` and run `desk.exe` from anywhere. Neither is code-signed (see
[Roadmap](#roadmap)), so SmartScreen warns the first time: **More info → Run anyway**.

Terminals run on ConPTY; local shells are `pwsh`, else Windows PowerShell. Data lives where it does
on Linux, under `%USERPROFILE%` (`.config\desk`, `.local\share\desk`). Linux-only on Windows: the
infra workspace's virtual camera. From Linux, `packaging/windows/build.sh` cross-builds both files.

### macOS

Download `desk-<version>-macos.zip` from the [latest release](https://github.com/lfdominguez/desk/releases/latest)
(one universal `desk.app`), unzip it into Applications. It isn't signed with an Apple Developer ID
(see [Roadmap](#roadmap)), so open it the first time with right-click → **Open**, or clear the quarantine flag:

```sh
xattr -dr com.apple.quarantine /Applications/desk.app
```

From source, with Go and the Xcode command line tools: `packaging/macos/build-app.sh` builds
`dist/desk.app`. Run the app rather than a bare binary: macOS only shows an app bundle's
notifications. Data lives where it does on Linux (`~/.config/desk`, `~/.local/share/desk`).
Linux-only on macOS: the infra workspace's virtual camera (PipeWire / v4l2loopback).

#### Require review from Mac users

Each session is walled into its organization with macOS's own sandbox (`sandbox-exec`), and desk
knows which of its Claudes calls it by the process (`LOCAL_PEERPID`). Both were built and tested
on Linux only, and never ran on a Mac. On macOS, check:

1. Sessions start: a card's session, its workspace, a drawing's Claude, the card's terminal, and
   Improve with Claude in a new card.
2. The walls hold: an Acme card's Claude can't read Globex's folder or `~/.local/share/desk`, and
   still reads its own folder, a project added to the card and a pasted image.
3. An organization with its own account (`~/Secure/Claudes/<Org>`) still finds its login and
   settings.
4. With Claude Code's own sandbox on (`sandbox.enabled`), its Bash commands still run: macOS may
   refuse a sandbox inside desk's.
5. From an Acme card's Claude, `desk peer tell Globex --text x` is refused and `desk peer list`
   shows only Acme.

### Nix

```sh
nix run github:lfdominguez/desk
```

Or add it to a flake:

```nix
inputs.desk.url = "github:lfdominguez/desk";
# …
environment.systemPackages = [ inputs.desk.packages.${pkgs.system}.default ];
```

### AppImage

Download `desk-<version>-x86_64.AppImage` from the [latest release](https://github.com/lfdominguez/desk/releases/latest):

```sh
chmod +x desk-*-x86_64.AppImage
./desk-*-x86_64.AppImage
```

It brings its libraries, glibc too (used on distributions older than Ubuntu 22.04), and updates
with [AppImageUpdate](https://github.com/AppImageCommunity/AppImageUpdate) from the latest release.

### Debian / Ubuntu

```sh
sudo apt install ./desk_<version>_amd64.deb
```

### Arch Linux

desk isn't on the AUR yet (its registration is closed for now). Build the PKGBUILD from this repo,
set to the latest release:

```sh
git clone https://github.com/lfdominguez/desk && cd desk/packaging/aur
sed -i "s/^pkgver=.*/pkgver=$(git describe --tags --abbrev=0)/" PKGBUILD
makepkg -si
```

It builds that release from source and installs `desk` as the package `desk-kanban`. The AUR's
`desk` is another program (a shell workspace manager), so the two conflict. Claude Code itself is
the AUR's `claude-code`. Or use the AppImage above.

### From source

Go (the version in `go.mod`), cgo, and the Wayland, xkbcommon, EGL and PipeWire headers:

```sh
CGO_CFLAGS_ALLOW=-fno-strict-overflow go build -tags nox11 -o desk ./cmd/desk
```

## Getting started

1. **Lay out your work as organizations.** By default desk looks in `$DESK_ROOT` (`~/Work`), two
   levels down: a subfolder with desk's `.desk` folder is an organization (`~/Work/Acme`,
   `~/Work/Globex`…). **+** beside **Organizations** in the sidebar (or the palette's **Add
   organization**) makes one of a folder there, or of a new one by the name you type. Change the
   folders and depth (or take **Every subfolder**) in **Settings → Search folders**, and in **Settings → General** the languages
   cards are written in and Claude speaks with you in (English unless you change them; each new
   card can pick its own).
2. **Optionally give an org a Claude account.** A profile in `~/Secure/Claudes/<Org>/` makes that
   org's sessions run under it, sandboxed with bwrap (on macOS and Windows, with `CLAUDE_CONFIG_DIR` at it).
   Others use your own login. At start desk checks that each of these can run Claude Code; one
   that isn't installed, signed in or still logged in gets the **Set up Claude** dialog, which
   signs it in (`claude auth login`, as a subscription, Console or SSO account) in a terminal
   inside the dialog, or shows how to install Claude Code. **Later** leaves a **Claude login** chip
   in the toolbar, and **Settings → General** lists every account's state.
3. **Optionally connect its accounts** in **Settings** (or by hand in `<Org>/.desk/desk.toml`, see
   [Links and organizations](#links-and-organizations)).
4. **Ctrl+N** for a new card: say what to do, pick the organization, **Improve with Claude**,
   **Create card**. The card starts working right away.

Just looking? `desk demo` opens a made-up board (Acme, Globex, Initech) whose Claude sessions,
tickets, CI, alerts and Globex's servers (with their infra Claude) are scripted: no accounts, no
SSH, nothing of yours read or written.

Everything is saved as you go: the board in `~/.local/share/desk/board.json`, conversations in
`~/.local/share/desk/chats/<card>.jsonl`, settings in `~/.config/desk/settings.toml`. The board is
synced to disk on each save, with an earlier copy kept as `board.json.bak`; the folder is readable
by you alone, and one desk at a time runs on it. What to back up, and how to restore it: [Backup](https://desk.domivega.com/reference/backup/).

desk sends nothing about itself unless you ask it to. To get its crashes and errors
in your own Sentry project, give it the project's DSN (`[sentry] dsn` in `settings.toml`, or
`SENTRY_DSN`): [desk crashed](https://desk.domivega.com/reference/troubleshooting/#report-to-sentry).

## Guide

### The board

- **Sidebar views**: all cards; sessions by status (working, your turn, blocked, failed, review); each
  organization and label in use; links (waiting on review, ready to merge, changes requested, open
  tickets); due (overdue, this week); the Done archive. Each shows its count.
- **Header**: the view in words, e.g. "2 working · 4 blocked · 1 overdue".
- **Cards**: key (`DESK-12`), status dot, organization, age; title; the status line with its
  reason ("Blocked by agent: waiting for PR #609"); link chips with their live state ("PR #609 ·
  approved — merge", "ABC-1317 · In Review"); the last message; labels, due date, and the
  session's turns, tokens and cost.
- **Review and Done**: a card Claude finishes waits in **Review** ("Ready for review") until you
  move it to Done, or tell its Claude it's done ("you're done", "that's all"); nothing else does. No view shows the Done column; Done cards show in
  **Done archive** with the archived ones: in sections by date or organization, filtered by chips
  (Done, Archived, organizations, top labels) and the search, a click previews a card beside the
  list (notes, numbers, last messages; Open session, Restore or Archive, Delete), and checkboxes act on
  many at once with one undo. The box in the toolbar archives every Done card.
- **My tickets**: under each organization with a Jira, Linear, GitHub or GitLab account, **Tickets** lists
  the open issues assigned to you there, by project. Click one to open its card, or to make one
  linked to it; click its status to move it to another (Jira's transitions, Linear's states, a GitHub
  or GitLab issue open or closed) without a card, and a card linking it follows. Check several for an **autopilot**: a card each, run by one Claude (Supervised or
  Autopilot level, how many at once, what it may change outside without asking, a budget for the
  group) whose cards ask it
  instead of you; its card lists them and is the only one that notifies.
- **CI**: under each organization whose cards link pull or merge requests or commits, **CI** lists
  their GitHub Actions runs and GitLab pipelines; failed and running ones show their jobs. A PR or
  MR chip says its CI too ("approved — merge · CI failed" turns red).
- **Alerts**: under each organization with one or more `[[nagios]]`, **Alerts** lists hosts down
  or unreachable and services in warning or critical, errors first. Its count is the ones nobody
  acknowledged. desk reads Nagios Core's JSON CGI (`statusjson.cgi`, which XI serves too) with
  basic or digest auth, and falls back to a Nagios 3's `status.cgi` pages. An alert's
  **Investigate** makes it a card whose Claude has the infra Claude check the servers;
  **Snooze** (1 hour … 1 week, or your own `2h30m`) hides it until then.
- **Review & ship**: with `[git] worktrees = true` in an org's `desk.toml`, a new card in a git
  repository gets its own branch `desk-n` and worktree `<repo>/.worktrees/desk-n` before its first
  turn. The session header's eye opens its Review: ahead/behind, commits, each file's diff; Push,
  Open request (GitHub PR, GitLab MR, linked to the card) and Merge (fast-forward only, a second
  click to confirm; the card goes to Done). Archiving removes a clean worktree.
- **Digest**: the sidebar's Digest (under All cards) is what was done and what's moving, by org,
  for Today, Since yesterday or the Last 7 days, with Copy; a trigger with `on = "digest"` sends it
  to your phone. Each card keeps its Claude's work time; `worklog = true` on a `[[jira]]` logs it as
  a worklog when the card goes to Done (on `[[linear]]`, as a comment).
- **Time**: the sidebar's Time (under All cards) shows where the time went for Today, This week,
  the Last 7 days or This month: your active time in desk (WakaTime-style heartbeats while the
  window has the focus, 2 minutes idle ends a stretch) beside your Claudes' turn time, a bar per
  day, by organization, card and label, and the phases of the cards finished (median time per
  column, cycle and lead time). Kept in `time.jsonl` beside the board, on this machine only.
- **Triggers**: `[[trigger]]` tables in an org's `desk.toml` (`on = "ticket"`, `"ci_failed"`,
  `"alert"` or `"schedule"`, with `project`, `match`, `after`, `at`/`days`, `title`/`notes`,
  `column`, `start`) run after every check of links, tickets, CI and alerts. Each remembers what it
  handled in `.desk/triggers.json`, and its first run only notes what's already there. A failed
  CI tells a card's Claude at most 3 times a day.
- **Your phone**: put a Telegram bot's token under `[telegram]` in `~/.config/desk/settings.toml`
  (`token_env`, `token_cmd` or `token`; an older `[phone]` moves there) and send the bot `/start`
  within 10 minutes of starting desk to pair it. While no desk window has the focus (or always, with `always = true`), cards that
  turn to you come there: permission requests with Allow and Deny, a question's options as buttons,
  and the last message, which you answer by replying.
- **Desk Control**: **Settings → Telegram** also logs in as your own Telegram
  account (an app's `api_id`/`api_hash` from my.telegram.org; the code and 2FA password asked in
  desk, the session in `~/.local/state/desk/telegram.session`) to make a "Desk Control" folder and
  a private forum group per organization you turn on (Notify, Summary or Full), with the bot as
  their admin. Or make the group yourself and send `/link Acme` in it. Each card with a
  conversation gets a topic there, named short for a phone (`🟢 DESK-12 :: ABC-123`: state, key, ticket), with a pinned header (column, links,
  cost); the conversation follows (Summary: yours and Claude's words; Full: also its tools),
  requests come with Allow once / Deny / Allow every, what you write (pictures, files, and voice notes as Telegram Premium's transcription of them) goes to its Claude, `/stop`
  stops its turn, `/review` sends its branch and diff with Merge / Push / Open PR (each asked
  twice), `/drawings` its drawings as pictures, `/canvas` its canvas as a picture. A Claude's drawing
  suggestion comes as a picture with Approve / Rework (your next message goes back to that Claude) / Dismiss. Messages come as rich text: who said it in bold, dividers, tools folded away. Done or archived deletes the topic (the desk Claude still knows the card). Tokens are masked before anything leaves (plus your own
  `redact` pattern), and `quiet = "22:00-07:00"` makes messages arrive without a sound then.
  The bot's private chat is the General chat: `/board`, `/inbox`, `/find`, `/card DESK-12`,
  `/new @Acme fix the login !high`, `/tickets`, `/alerts`, `/ci`, `/digest week`, `/company`, `/usage`, `/drawings`, `/review DESK-12`, `/canvas DESK-12`, `/widget` (the board as a live HTML widget), `/always`,
  `/mirror Acme summary`; anything else goes to the desk Claude (the window's Desk agent, one
  conversation from either side), which reads the whole board and
  makes, moves, edits or messages cards when you ask, changes settings once you allow it, reads, moves, edits and comments on any organization's
  tickets, and reads, comments on, reviews and merges its pull and merge requests, each change with Allow / Deny in the chat (never edits files or runs commands; `/stop` stops its turn,
  `/forget` starts it afresh, in the window too). With topics on for the bot (BotFather), the private chat gets its own
  Board, Inbox, Digest and Settings topics. An organization with
  an open infra session also gets an Infra topic (pinned with General at the top, by your account): its infra sessions and what each terminal runs, its infra
  Claude's replies, approvals with Approve / Deny / Always, what you write going to that Claude,
  and `/screen` for a picture of a terminal (off until Settings allows it). A card's own infra
  session asks for its approvals in the card's topic.
- **Card tools**: every card's Claude has desk's read-only tools (`mcp__desk__*`): `alerts`,
  `tickets`, `link`, `ci` and `ci_log`, through the org's accounts. They add to the org's own
  workflow tools; Claude falls back to them when one of the workflow's fails. `add_project` and
  `ask_workspace` reach the card's workspace. `cards` and `card_read` show the org's board, and
  `card_create` and `ticket_create` add a card or the card's ticket, answering with its key.
  `ticket_read` (with its assignee and latest comments), `ticket_search` (text, or JQL for Jira),
  `ticket_move`, `ticket_edit` (title, description, and a Jira or Linear ticket's assignee,
  priority and labels) and `ticket_comment` read and work any ticket of the
  org's trackers (Jira, Linear, GitHub and GitLab issues), and `pr_read`, `pr_diff`, `pr_comment`,
  `pr_review` (with comments on lines of the change: one GitLab review, published together) and
  `pr_merge` its pull and merge requests (GitHub, GitLab), each change allowed by you first.
  `servers`, `add_server`, `edit_server` and
  `remove_server` read and change the org's servers file (a server's address, user, port, key,
  group, any ssh option), each change shown to you as a diff to allow first; `ask_lead` comes only
  with desk's roles. A card loads desk's tools alone, not
  your own MCP servers, unless **Cards use my MCP servers** is on (Settings → General), and
  compacts its conversation at about 400K tokens.
- **Right-click a card** for its menu: open its session, its full window or a window of its own, its terminal, its workspace, turn its
  Remote Control on or off, edit it, copy its key, move it to another column, archive it.
- **Desktop notifications** when a card turns to your turn, blocked, failed or ready for review, unless you're
  looking at it.

### Prompt optimization

The new-card dialog asks only **What to do** (as it comes, over as many lines as you like), the
organization, and **Improve with Claude** (Ctrl+J). The latest Haiku runs as Claude Code in the organization's
folder under its account, reading its CLAUDE.md files and code and changing nothing, and fills the
dialog as it streams: a title, the request worked out into the session's first message (context
found, steps, acceptance criteria, open questions), labels (the board's reused), priority, folder,
links and due date. It sees the skills, plugins, subagents and MCP tools that account's sessions
have, and has the session start with the ones that fit (a ticket → `/team-tools:work-ticket
ABC-510`). Tickets and PRs the request names are read first. The brief it follows is
[`internal/claude/optimizer.md`](internal/claude/optimizer.md).

Look it over, edit anything, then **Create**; **Ask again…** reruns it on what the dialog
holds now. What you wrote is kept: **Use mine** or **Discard suggestions** goes back to it.

- **Screenshots**: Ctrl+V of an image saves it beside the board and puts `![image](path)` in the
  notes; the session reads it. In a session's message box it goes in as `[Image 1]` with its
  thumbnail above the box, and reaches Claude as an image of the message. desk reads images from the compositor itself (the Wayland
  data-control protocol: Hyprland, Sway, other wlroots compositors, KDE), on macOS from the
  pasteboard (⌘V), on Windows from the clipboard (a PNG or a screenshot's bitmap), nothing to
  install.
- **Tickets**: when the organization has somewhere to create them (its first `[[jira]]` project,
  else its first `[[linear]]` team, else a `[[github]]` account's `repo`), the **Ticket** switch
  has the card's Claude create its ticket before any work, assigned to you, with the Markdown
  description (converted to Atlassian's format for Jira by
  [go-adf](https://github.com/nyactl/go-adf)).

### Sessions

Click a card (or Enter) to open its panel: the conversation, its links, and a box to message
Claude. Claude runs in `<Org>/<folder>` with `--permission-mode auto`, the organization's own
folder added with `--add-dir` so its `.claude/skills` load. Every Claude view names the account it
runs under.

- **Status lines**: Claude sets the card's state by ending a reply with `DESK-STATUS: blocked —
  <reason>` or `DESK-STATUS: done`, and attaches links with `DESK-LINK: <url>` (desk hides those
  lines). Done puts the card in Review, once nothing (subagent, background shell) is left running.
  `DESK-STATUS: closed`, which Claude writes when your own message says the card is done, puts it
  in Done; after desk's messages or a turn Claude takes by itself it goes to Review instead.
  `DESK-NEXT: <text>` is what Claude expects you to send next (a `!` command, a short answer):
  desk offers it above the message box as **Suggested next**, to Send, Edit or dismiss.
- **Questions and permissions**: Claude's interviews (AskUserQuestion) and tool permissions show
  as a box at the end of the conversation; the card goes to "your turn" meanwhile.
- **Shell commands**: a message starting with `!` runs it yourself with `bash` (PowerShell on
  Windows) in the card's folder, no Claude, no approval. Its output streams into the conversation, and when it ends
  Claude gets the command, output, exit code and time and carries on by itself.
- **Agent Sessions**: every card with a session is listed in the sidebar. Its full window shows
  the context meter and the account's plan limits (the 5-hour session, the week, a model's week).
- **A session in its own window** (the header's pop-out, the menu's Open in new window or
  **Ctrl+Shift+O**): just that card's session, its own message box and keyboard, while the board
  stays in the main window; closing it puts the session back, and it comes back when desk starts.
- **Subagents and background shells**: a bar under the header says what runs; **Show details**
  opens a rail with each one (model, task, tools, tokens, time) and their history. A held subagent
  says why: **Waiting on \<its shell\>**, **Running \<tool\>** over 30 s, **No activity** after 2
  minutes.
- **The canvas**: a card's full window draws its process as a node graph (Canvas | Conversation):
  the card, its tickets and the workspace Claude feed the session, the session hands work to its
  subagents and shells, its pull requests go to their CI and on to Done; each Claude shows where
  it is and what it's on. Pan, zoom, and click a node to open it.
- **File changes**: every Edit shows as a diff (unified, split or word diff, picked per block),
  over the code's highlighting. A Write shows its size.
- **Shell commands, explained**: Claude describes every command it runs in plain words;
  **Explain** has Haiku take it apart flag by flag.
- **Terminals**: **T** opens the card's session in the full Claude Code TUI inside desk (desk
  lets go of the chat's process first). It keeps running while you look at the board.
  **Remote** in its header (or **R** in the card menu) restarts it with Claude Code's Remote
  Control, to go on from claude.ai/code or the Claude app: the link and QR code show in the
  terminal. The chat's own process can't serve it (Claude Code offers it only in the TUI).
- **The workspace**: the header's **`</>`** (or the card menu's **W**) opens the card's projects
  (its folder, plus the ones its Claude adds with `add_project` or whose files it edits, with an Undo toast) in a tree,
  files in tabs of a code editor (highlighting, line numbers, undo, **Ctrl+S** saves, reloads
  when Claude edits an open file), and a workspace Claude that only reads: what you have open,
  selected or the change you're viewing goes with your message, it suggests changes as diffs, and
  the card's Claude can ask it things (`ask_workspace`). A diff's **`</>`** opens the file on that
  change, marked in the gutter.
- **Your editor (Zed, or any ACP client)**: turn it on in Settings → IDE (off by default; the page
  shows the command and a snippet for any Agent Client Protocol editor); then `desk acp` makes the
  running desk an Agent Client Protocol agent, and desk adds itself to Zed's `settings.json`
  (`agent_servers.desk`, comments kept, written only when it differs, checked at each start):
  Zed's agent panel lists the cards of the project you have
  open, replays their conversation and talks to the same session desk shows; a new thread is an
  ad-hoc session, permissions can be answered in either. A session's **Open in Zed** opens the
  card's workspace (its folder or worktree, and the projects added to it; not the whole organization's folder once it has projects) in a new Zed window,
  with its thread first in the list.
- **Artifacts** the session publishes are listed under the card's links, by their titles.
- **Selecting text**: drag or double-click, copied as you let go; Claude's replies select with
  formatting kept, and **Copy** takes a whole reply as Markdown. The keyboard stays in the message
  box meanwhile.

### Drawings

Each organization has **Drawings** under its name in the sidebar, and each card its own (the
panel header's shapes icon): `.excalidraw` files in `<Org>/.desk/drawings/`, which excalidraw.com
opens too. A drawing opens in desk's editor, with Excalidraw's tools, keys and style panel
(rectangles, diamonds, ellipses, arrows that stay attached, lines, free hand, text, eraser), hand-drawn
or clean, light or dark; frames and groups; images from a file or the clipboard; the
organization's library (`library.excalidrawlib`); and copy and paste that goes both ways with
excalidraw.com.

- **Its Claude**: a chat beside the canvas with a Claude of the drawing's own, which reads the
  organization's files and draws only through desk's drawing tools. What you select goes with
  your message.
- **Every Claude draws**: card sessions, the infra Claude and each drawing's Claude get
  `drawings`, `drawing_read` (a picture and the element list), `drawing_edit` and
  `drawing_suggest`; the workspace Claude only reads and suggests. An edit shows live, outlined
  and named as that Claude's, and **Ctrl+Z** takes it back.
- **Suggestions**: a change nobody asked for floats over the drawing as a ghost, with **Approve**,
  **Rework** (your comment goes back to that Claude) and **Dismiss**.
- **Export, import, share**: PNG, SVG or `.excalidraw` through the save dialog; **Import a file…**
  takes an `.excalidraw` (a new drawing) or an `.excalidrawlib` (into the library); **Share** has
  the drawing's Claude publish it as a claude.ai artifact, and keeps the link.

### Links and organizations

Add links in the card's sheet (E): GitHub PRs and issues, Bitbucket PRs, GitLab MRs, Jira and Linear issues,
or bare keys (`ABC-12`: a Linear account listing that team, else Jira, else the only Linear
account). Their state refreshes every 3 minutes through the organization's own accounts in
`<Org>/.desk/desk.toml`: any number of each kind. Edit them in **Settings** (the toolbar's gear) or by hand (the dialog keeps
keys it doesn't show, but not the file's comments; each token has **Create token**, and GitHub and
GitLab **Sign in** once the build has their OAuth apps). Each part's **?** opens its docs. The settings list desk's own pages (General, IDE,
Search folders, Telegram, Keyboard shortcuts, Diagnostics), then each organization with a page per
part: Accounts, Ticket workflow, Git & review, Triggers, Models, Company, Servers, About me; the
search box on top finds a page by what's on it. **+** (Add organization) makes a folder an
organization (its `.desk/desk.toml`), **Reload** looks for organizations again and
rechecks every link. desk keeps everything of its own in an org's `.desk/` (Claude Code's
`.claude/` and `CLAUDE.md` stay where they are); a `desk.toml` or `ssh_config` still at the org's
root from an older desk moves there by itself, and relative paths in them still start from the
org's folder.

A folder inside an organization can be one of its own: give it a `desk.toml` (e.g.
`~/Work/Acme/billing`). It is named after the folder, or by a top-level `org = "Billing"`, and its
sessions run under the outer org's Claude account.

**Tickets follow their card**: when a card moves column, its tickets you're assigned move to
match. A Jira issue takes the transition to the column's status category (Blocked: a status named
blocked; Review counts as in progress), a Linear issue goes to its team's state of the column's
type (backlog, unstarted, started, completed; Blocked: a state named blocked), a GitHub issue closes in Done and reopens out of it. Pull
and merge requests are left alone. At start and every 3 minutes, tickets that drifted are brought back in line.
An organization whose statuses mean something of their own (its "Test" is "deployed to the testing
environment") gets a **ticket workflow** in its settings: write how its tickets move, or where to
read it, and **Learn** has Haiku turn it, with the Jira projects' statuses and the Linear teams' states, into each column's
status, the statuses others move tickets to (the card follows them instead of pulling the ticket
back), and rules every card's Claude follows, moving tickets itself with its `ticket_status` tool.

desk only asks a provider through an account: a link whose organization has no account (with a
token) for its host and owner shows **no GitHub account** (or GitLab, Bitbucket, Linear) and is never
fetched, and its CI stays out of the CI view. Anonymous API calls would see no private repos and
run out fast (GitHub allows 60 an hour per address).

A token comes from a password vault item (`vault` + `item`, optionally `field`), an environment
variable (`token_env`) or a command (`token_cmd`). Vaults are Bitwarden, Vaultwarden and
Passbolt; desk asks for the master password the first time a link needs it and keeps it in memory
until it closes.

<details>
<summary><b>A full <code>desk.toml</code></b></summary>

```toml
agent = "planner"               # optional: the Claude Code agent new cards' sessions run as
agents = "meta/.claude/agents"  # where its agent files are, from this folder (default .claude/agents)

[[vault]]
name = "me"
kind = "bitwarden"              # Bitwarden or Vaultwarden
url = "https://vault.example.com"   # default https://vault.bitwarden.com
email = "me@example.com"
client_id = "user.1b2c…"        # optional: the account's API key, which skips 2FA
client_secret = { token_env = "BW_CLIENT_SECRET" }

[[vault]]
name = "globex"
kind = "passbolt"
config_file = "~/.config/passbolt/globex.toml"  # go-passbolt-cli's: server, key, passphrase, TOTP token

[[vault]]                       # or without a CLI config
name = "acme"
kind = "passbolt"
url = "https://passbolt.acme.com"
key_file = "~/.config/passbolt/acme.asc"   # your armored private key
# password = { token_env = "PASSBOLT_PASSPHRASE" }  # else desk asks

[[github]]                      # REST API; needs a token, like every account here
owners = ["globex-org"]
# repo = "globex-org/api"       # where cards create their issues (Ticket switch)
vault = "globex"
item = "GitHub token"

[[jira]]
url = "https://globex.atlassian.net"
email = "me@globex.com"
projects = ["ABC"]              # bare keys like ABC-12 link here; cards create their tickets in the first
# issue_type = "Story"          # what they're created as; default Task, else the first non-subtask
# sync = false                  # cards' column moves don't transition these issues
token_env = "JIRA_GLOBEX_TOKEN"
[jira.status]                   # optional: the status a column moves issues to, by name
Review = "In Review"            # cards waiting on your review put their issues there

[[linear]]
workspace = "globex"            # linear.app/globex: bare keys link there
teams = ["ENG"]                 # bare keys like ENG-12 link here; cards create their tickets in the first
# sync = false                  # cards' column moves don't move these issues
token_env = "LINEAR_API_KEY"    # a personal API key (Settings → Security & access)
[linear.status]                 # optional: the state a column moves issues to, by name
Done = "In Review"

[[bitbucket]]
workspace = "team"
user = "me"                     # app password; without user, token is a bearer token
token_cmd = "pass bitbucket/team"

[[gitlab]]
url = "https://gitlab.com"
groups = ["globex"]
token_env = "GITLAB_TOKEN"

[[nagios]]                      # as many as the org has: each one's alerts in its Alerts view
name = "prod"                   # what its alerts say they come from (default: its host)
url = "https://mon.globex.com/nagios"   # its web root, where cgi-bin/ is
user = "me"                     # the CGIs' login; the password is the token
vault = "globex"
item = "Nagios prod"

[servers]                       # optional: the org's servers file (below), from the org's folder
file = "infra/ssh_config"       # default .desk/ssh_config
```

</details>

### Servers

Under each organization, **Servers** opens its infra workspace: session tabs, live panes on its
servers (its servers file) and on this machine (the host `local`, a shell here for the cloud and
cluster CLIs: aws, kubectl, terraform…, which a card's Claude hands over instead of running), with numbered command blocks, and the org's infrastructure Claude beside them,
which runs commands in those panes and waits for your approve / always / edit / deny on every
change (`[approvals]` in `desk.toml`). **Ctrl+Shift+K** is its palette: runbooks, files, forwards,
notes, reports, the health check, the audit log, recordings, sharing, broadcast.

A card of such an org hands server work to it with `desk peer`; the card shows **⇄ \<org\> infra**,
and the infra Claude's questions and results come into the card's conversation. Each card gets an
infra session of its own (tab **\<org\> · DESK-12**, its own Claude), so two tickets' server work
never mixes; its panes are the servers that one ticket needs. It can also write
to a card unasked or put follow-up work in To do. Claude Code users outside desk get the same
through the bundled plugin ([`plugin/`](plugin)).

An organization's servers are one real OpenSSH config, `<Org>/.desk/ssh_config` (or `[servers] file`).
desk connects with its own SSH client (Go, no `ssh` program), reading that file the way
`ssh -F <that file> <alias>` would, so the same command works from any terminal. Panes, the files
split (SFTP, or `sh`/`tar` on servers without it), the `changes` tool and port forwards share one
connection per server; questions (passwords, passphrases, yes/no) go to desk's ask box, a
`#@ password` from the vault first (read only once the server asks for a password). A pane that opens a new connection shows each of its steps
with its time (name lookup, connect, vault, key exchange, host key, each auth method, the shell),
so a slow connect says where the time went; typing the server's password into a sudo prompt
(Ctrl+Shift+P) shows its steps the same way (the vault lookup, its unlock). Not supported: GSSAPI/Kerberos, host-based auth, PKCS#11 smart
cards, FIDO keys outside an agent, X11 forwarding, compression; the pane says so. desk's own data
are comment lines OpenSSH ignores, `#@ key value`:

<details>
<summary><b>An annotated <code>ssh_config</code></b></summary>

```sshconfig
# Before any "#@ group" or Host: the file's defaults.
#@ vault acme
#@ password "{user}@{host}"

# A section of the tree until the next "#@ group" ("/" nests); its #@ lines
# are the group's defaults (eu/web also takes eu's).
#@ group eu/web
#@ tags web, nginx
Host web1
    HostName 10.0.0.1
    User deploy
    # this host's own: host > group > parent groups > file
    #@ password "web1 root" password
    #@ wol 52:54:00:12:34:56 10.0.0.255:9
    #@ desc the public proxy
    # its name in Nagios (default: the alias and HostName)
    #@ nagios web1.example.com
    #@ pin
Host bastion
    # usable (ProxyJump), not listed
    #@ hidden
Host lab-pi
    # the password itself, no vault: your call (keep the file chmod 600)
    #@ password-raw "s3cret"
Host ha
    # reached from web1, with a key that lives there
    #@ on web1
    #@ via ssh -i /root/.ssh/ha_key admin@192.0.2.158

# Your own defaults last: ssh keeps the first value it finds.
Match all
    Include ~/.ssh/config
```

- Comments go on their own lines (`#@ desc a # b` keeps `a # b`).
- `password ITEM [FIELD]` fills `{host}`, `{user}` and `{group}` in ITEM and takes it from
  `vault`; `password-raw` is the password itself. The nearest level with either one wins.
- **A changed host key** (a reinstalled server, rotated keys) stops the connection. The pane's box
  then shows the key the server sent next to the one in `known_hosts`, by fingerprint. **Accept
  new key** (A) drops that line, saves the key shown and reconnects; it does nothing if the line
  no longer holds that key for that host.
- **Old algorithms**: a server offering only ones modern SSH turns off gets **Fix algorithms** (F),
  which writes `KexAlgorithms +…` (or `HostKeyAlgorithms`, `Ciphers`, `MACs`) into its Host block.
- **Servers reached from another one**: `#@ on` names the server and `#@ via` the command run
  there (`ssh -i /root/.ssh/key admin@host`), so a key that lives on that server stays there.
  Panes, the files panel and the infra Claude's file tools go through it. The infra Claude adds
  these with `add_host`, once you approve.
- **Ask Claude to change the servers file**: a card's Claude and the infra Claude add, change and
  remove servers with `add_server`, `edit_server` and `remove_server` ("add web4 and web5, user
  deploy, key ~/.ssh/acme"), and you approve each change as a diff.
- **Or do it yourself from the picker**: double-click Servers, then **New server** (its last row)
  or **Edit** (Ctrl+E) on the selected one: a form with address, port, user, key, group,
  description and vault password, saved to the servers file.
- **Includes** resolving inside the org folder count; ones outside it (like `~/.ssh/config`) are
  read when connecting but never listed, so your personal hosts never show as the org's servers.
- **Relative paths** (`IdentityFile`, `UserKnownHostsFile`, `Include`…) are from the folder of
  the file that holds them, not desk's working directory (nor `~/.ssh/` for `Include`, as `ssh -F`
  would take them).
- **Dynamic inventory**: `#@ hosts-cmd PATH` runs at start and on reload and keeps what it prints
  (ssh_config text or `name user@host:port` lines) in `<Org>/.desk/servers-dynamic.conf`
  (on Windows it runs through `cmd /C`: a `.bat`, `.cmd` or `.exe`).
- Every tab of the org works in `<Org>/.desk/infra/`: its Claude's cwd, with `runbooks/` and its
  `CLAUDE.md` (an older `<Org>/Infra-Claude/` moves there once). `[servers] instructions` in
  desk.toml (Settings → Servers) goes into every infra Claude's prompt as well. The servers file is the only
  source of servers: the old `Infra-Claude/<group>/` folders are no longer read.

</details>

#### Import from Ásbrú

Coming from [Ásbrú Connection Manager](https://www.asbru-cm.net/)? An organization's settings page
has **Import from Ásbrú** under its accounts: pick one of Ásbrú's top-level groups (the one that is
this organization's), or all of it, and its SSH connections are added to the org's servers file,
which is made if it has none. From a shell, the same is:

```sh
desk servers import-asbru -org ~/Work/Acme -group Prod   # add Prod's hosts to Acme's servers file
desk servers import-asbru > ssh_config                   # or just print the file
```

It reads `~/.config/asbru/asbru.yml` (or `$ASBRU_CFG`; give another file, such as an export, as the
last argument). Ásbrú writes that file when it closes cleanly, so close it before importing: while it runs, desk
refuses its file and says so (an export is read anyway).

- Groups become `#@ group` paths, relative to the group you picked.
- For each host it brings the address, user (the key's user for a key login), port and key.
- Jump hosts become hidden `Host` blocks behind `ProxyJump`, and a SOCKS proxy a `ProxyCommand`.
- The descriptions become `#@ desc`.
- Its ssh options (`-X`, `-A`, `-C`, `-o Key=Value`, `-L`/`-R`/`-D` forwards, `-p`, `-i`, `-l`, `-J`)
  become their config keywords. Anything else stays as a comment in the host's block.
- Algorithms desk's SSH client doesn't know (as OpenSSH 10, it has no `ssh-dss`) are left out of
  `HostKeyAlgorithms`, `KexAlgorithms`, `Ciphers`… with a comment, since one unknown name makes it
  refuse the whole file. `-` lists stay as they are.
- Passwords stay behind: an ssh_config can't hold them. Point `#@ password` at your vault instead.
- Connections that aren't SSH (RDP, VNC, Telnet…) are skipped, and so are hosts written with Ásbrú's
  variables (`<GV:…>`, `<ENV:…>`). The toast and the shell say which ones.
- A host the file already has (same address and port, under its name or the one it would get) is left
  as it is, so importing again only adds the new ones. A name the file gives another host gets the
  host's group in front (`acme-tracker`), even when you import one group at a time.

## Keys

| Do | How |
|---|---|
| Add a card | **Ctrl+N**, **New card**, or a column's **+** |
| Open a card's session | click it, or **Enter** on the selected card |
| Ask desk itself (the Desk agent) | **Ctrl+Shift+A** or the round green button next to **New card** (a floating card), or **Desk** at the top of Agent Sessions (full window) |
| Edit its fields | **E** |
| Its terminal | **T** |
| Move a card | drag it, or **Ctrl+arrows** |
| Select | **arrows** |
| Search | **/** or **Ctrl+F**: key, title, notes, org, links, `#labels` (fzf syntax) |
| Improve the request | **Ctrl+J** in the new-card dialog |
| Undo an archive or delete | **Ctrl+Z** |
| In the Done archive | **↑/↓** preview, **Space** check, **Ctrl+A** check all, **Enter** session, **Delete**, **Esc** uncheck |
| Back out | **Esc**: the dialog, the search, a field, the panel, then the selection |
| Text size | **Ctrl+=** bigger, **Ctrl+-** smaller, **Ctrl+0** back to 100%: the terminals and the session panel, anywhere |
| A new line in a message box | **Shift+Enter** or **Alt+Enter** (Enter sends) |
| Change a shortcut | **Settings → Keyboard shortcuts**, or **Keyboard shortcuts** in the palette (**Ctrl+K**) |

Board keys work on the board only, not while you type in a field or in a dialog. A terminal takes
every key, Esc included, for Claude Code, except the text size's. A drawing has Excalidraw's keys
(tool letters and digits, Ctrl+C/X/V, Ctrl+G, Ctrl+D…): see the docs' Keys page.

Every key with a modifier has Ctrl or Alt in it (⌘ on macOS): Shift alone types (Shift+2 is `@` on
many layouts), except with Insert, which neither types nor edits (a terminal's Shift+Insert
pastes). These are the defaults; what you change is kept in `settings.toml` under `[keys]`
and the buttons show it.

## Development

[CONTRIBUTING.md](CONTRIBUTING.md) says how to report bugs and send pull requests;
[SECURITY.md](SECURITY.md), how to report a vulnerability privately.

```sh
nix develop                     # Go, cgo and the Wayland headers; or install them yourself
go test ./...                   # the dev shell sets -tags nox11
go run ./cmd/qa cover           # every package's coverage against its floor
go run ./cmd/qa mutate -file internal/ui/smart.go ./internal/ui   # mutation testing
```

**Releases** are dated, not semver (desk is an app, not a library): `2026.11.03`, and another
the same day `2026.11.03.1`, `.2`… Pushing such a tag builds the `.deb` and the AppImage and
publishes them; `desk --version` and the Settings say which one runs (a build between releases says
`dev-<commit>`). Every push to `main` also replaces the
[`nightly` pre-release](https://github.com/lfdominguez/desk/releases/tag/nightly) with that
commit's `.deb` and AppImage.

```sh
git tag 2026.11.03 && git push origin 2026.11.03
```

Point `XDG_DATA_HOME` and `DESK_ROOT` at scratch directories when running checks, never at your
real board. For screenshots and videos, `desk demo` runs in a fresh temp folder (board, settings,
organizations and `HOME` all inside it) with every provider faked, in a window titled `desk demo`. [CLAUDE.md](CLAUDE.md) has the package map and the conventions (it's written for
Claude Code, which builds most of desk, but reads fine for people).

## Vendored dependencies

desk's terminals (card sessions and SSH panes) run on charmbracelet's
[`x/vt`](https://github.com/charmbracelet/x/tree/main/vt) emulator and
[`ultraviolet`](https://github.com/charmbracelet/ultraviolet) cell buffer. Their released versions
copy every cell of the screen on each scrolled line, and drop the bottom of the screen when a pane
shrinks. A busy pane (a build log, `journalctl -f`) then costs seconds of CPU, and resizing a split
hides the prompt. Until upstream releases fixes, [`third_party/`](third_party) holds both modules
as published, with only the changes below, wired in by the `replace` block in `go.mod`. Their MIT
licenses are kept.

| Module | Function | Before | After | Measured | Upstream |
|---|---|---|---|---|---|
| ultraviolet | `Buffer.InsertLineArea` / `DeleteLineArea` | every cell of every line below is copied: O(width × height) per scrolled line | full-width areas rotate the row slices: O(height) pointer moves | one line on a 200×1000 buffer: 2.0 ms → 3 µs; `seq 1 300000` through a pane: 7.0 s → 1.0 s (80 cols), 15.2 s → 1.8 s (200 cols) | not fixed: [issue #214](https://github.com/charmbracelet/ultraviolet/issues/214), open [PR #215](https://github.com/charmbracelet/ultraviolet/pull/215) |
| x/vt | `Scrollback.Push` | a full scrollback drops its oldest line with `slices.Delete`, shifting all 10,000 lines | drops it by reslicing | one line into a full scrollback: 5.3 µs → 1.9 µs | not fixed: open [PR #888](https://github.com/charmbracelet/x/pull/888) (a ring buffer) |
| x/vt | `Emulator.Resize` | a shorter main screen cuts its bottom rows, where the prompt is | the top rows scroll into the scrollback first, as xterm does | behaviour fix | not fixed: [issue #1013](https://github.com/charmbracelet/x/issues/1013), open [PR #1019](https://github.com/charmbracelet/x/pull/1019) |

Each copy goes away once upstream releases its fix. [`third_party/README.md`](third_party/README.md)
has the versions copied.

## Roadmap

Planned, not there yet:

- **X11 in every package.** The AppImage opens under X11 (and pastes images there), but the Nix,
  .deb and Arch (PKGBUILD) builds still use `-tags nox11`.
- **Apple signing and Homebrew.** macOS support is done (see [Install](#macos)), but the release's
  `desk.app` is only ad-hoc signed: signing it with a Developer ID and notarizing it needs an Apple
  Developer account, which the developer doesn't have and doesn't plan to get for now. The release
  workflow already has the signing steps, ready for when an account exists. No Homebrew cask yet
  either. The virtual camera stays Linux-only (PipeWire / v4l2loopback).
- **Windows code signing, winget and Scoop.** Windows support is done (see [Install](#windows)), but
  `desk.exe` and the MSI aren't Authenticode-signed, so SmartScreen warns: signing needs a code
  signing certificate, which the developer doesn't have and doesn't plan to get for now. The
  release workflow already has the signing steps (`WINDOWS_CERT_PFX`), ready for when one exists.
  No winget or Scoop package yet either.

## Acknowledgements

- [Gio](https://gioui.org) for the GUI, [charmbracelet](https://github.com/charmbracelet)'s
  `x/vt` and `ultraviolet` for the terminals (patched copies in [`third_party/`](third_party)),
  [goldmark](https://github.com/yuin/goldmark) and [chroma](https://github.com/alecthomas/chroma)
  for the conversation, [gvcode](https://github.com/oligo/gvcode) for the workspace's editor,
  [fzf](https://github.com/junegunn/fzf)'s matching algorithm for every
  search box, [go-adf](https://github.com/nyactl/go-adf) and
  [go-passbolt](https://github.com/passbolt/go-passbolt).
- Drawings follow [Excalidraw](https://github.com/excalidraw/excalidraw)'s file format and look:
  their hand-drawn strokes are a Go port of [rough.js](https://github.com/rough-stuff/rough)
  (MIT), and their outlines of [perfect-freehand](https://github.com/steveruizok/perfect-freehand)'s idea.
- Fonts: [Manrope](https://github.com/sharanda/manrope),
  [Geist Mono](https://github.com/vercel/geist-font) and
  [Excalifont](https://github.com/excalidraw/excalidraw), under the SIL Open Font License; the
  file icons are [Seti UI](https://github.com/jesseweed/seti-ui)'s font and colors, as VS Code
  ships them, under the MIT License.

## License

[MIT](LICENSE) © Luis Felipe Domínguez Vega

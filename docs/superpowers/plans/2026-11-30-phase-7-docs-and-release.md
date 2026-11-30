# Phase 7: Docs, Policy Check and Version 0.5.0 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The documents describe the program as it is after phases 1 to 6: one workspace screen, and the version is 0.5.0.

**Architecture:** No behaviour changes. `doc/tui.md` becomes the full reference of the one screen; `README.md` stays the product page for end users and is brought in line with it; the changelog, the roadmap, the provider policy's Known state and the version constant follow. Screen previews in the README are real captures of the built program.

**Tech Stack:** Markdown; one Go constant.

**Spec:** `docs/superpowers/specs/2026-11-30-one-workspace-design.md`. It is the description of the behaviour; the code is the final word where they differ (`internal/tui/keys.go` for the keys, `internal/tui/layout.go` for the sizes).

## Global Constraints

- Nothing in `internal/` changes. The only code change is the version string in `cmd/decsr-tui/main.go`.
- Every statement about a key, a size, a rule or a text on screen is checked against the code or the spec before it is written. Nothing is described that the program does not do.
- Nothing describes what was removed as if it were there: the Home, Git and Watch screens and their keys `H`, `G` (as a screen key) and `W`; the node graph and the node cards; the keys `v`, `n`/`p`; the old Agent panel with its `Activity | Changes` tabs; the text graph; panel numbers `1`-`5`.
- Plain, short sentences for people who use the program. No marketing claims that can not be checked. British spelling as the existing documents use it (`colour`, `licence`).
- The install, configuration, supported agents, privacy and uninstall parts of the README keep their meaning; they change only where a fact changed.
- No document names an AI tool or model as its author or as a contributor. (The names claude, codex and opencode as the watched CLIs are part of the product.)
- Relative links point to files that exist. Code blocks with screen previews are at most 96 columns wide.
- No worker runs a git command that changes this repository.
- Task 2 ends with `gofmt -l ./cmd ./internal` printing nothing, `go vet ./...` and `go test ./...` passing, and `go run ./cmd/decsr-tui --version` printing `0.5.0`.

## Changed during the build

- An independent check of the documents against the code found about twenty statements that were not exact; they are corrected in the four documents.
- That check also found a gap in the program: Stash and the Worktrees tab had no `enter`, so in a terminal that shows one window at a time the stash diff could not be seen. `enter` there now gives the focus to the main pane. This is the one behaviour change of this phase; the constraint "nothing in `internal/` changes" no longer holds for `internal/tui/stash.go`, `worktrees.go` and `keys.go`.
- The version is also set in `.Version`, which the Makefile reads.

## Review Focus

1. A key or a rule in a document that the program does not have, or has differently. (Each task's check step.)
2. Something that was removed and is still described. (The grep of each task.)
3. A claim about agents or privacy that is no longer exact: sessions are now read for every worktree of the repository. (Tasks 2 and 3.)
4. A preview that is not what the program draws. (Task 3 uses captures.)
5. A broken link or anchor after sections were renamed. (Tasks 1 and 3.)

---

### Task 1: `doc/tui.md`, the reference of the one screen

**Files:**
- Modify: `doc/tui.md` (rewritten)

**Interfaces:**
- Consumes: the spec; `internal/tui/keys.go` (`bindings`, `globalBindings`, `key`), `internal/tui/layout.go` (the size constants), `internal/tui/chrome.go` (header, status line, footer, help), `internal/tui/view.go` (panel titles, title rows, the strip, the too-small message), `internal/tui/status.go` (the dashboard).
- Produces: section names that Task 3 links to: `Screen`, `Layout`, `Panels` with one subsection per panel named `1 Status`, `2 Agents`, `3 Files`, `4 Branches`, `5 Commits`, `6 Stash`, then `Links between agent steps and git`, `Main pane`, `Popups`, `Mouse`, `Global keys`, `Theme`.

- [x] **Step 1: Write the document**, with these parts in this order:
  - **Screen**: one screen; the chrome (header, notice line, the panels and the main pane, status line, footer); the six panels in a table (number, name, what it lists, what the main pane shows for it); how the program starts (focus on Status; a live session moves it to Agents with follow on; `--session`).
  - **Layout**: the arrangements by size (side by side, stacked, a single window, the too-small message) with the exact limits; which panels are open and which are title rows; the one-line strip; the screen modes `+` and `_`; the command log `@`; where the tab bar and the filter line show.
  - **Header** and **Footer and status line**: the parts and what is dropped first when it gets narrow.
  - **Panels**: each of the six with its rows, its keys and its main pane. For Agents: the tree (sessions of every worktree, the branch chip, fold), follow and the pin of `--session`, the drill (Steps and Files tabs), the live view, `w`. For Branches: the tabs, the actions, and the commit list of a branch or tag. For Commits: the graph and its glyphs, the chips, `ctrl+g`, the commit actions, the refusal outside the current branch, the rebase todo.
  - **Links between agent steps and git**: the marks, when a file gets one and when not, when a commit gets one, `Y` in both directions, the notices, the limits a person will meet.
  - **Main pane**, **Popups**, **Mouse**, **Global keys**, **Theme**: as today, corrected.

- [x] **Step 2: Check it against the program**
  - Every key in the document is in `bindings()`, `globalBindings` or a key handler, with the same meaning; every key of `bindings()` and `globalBindings` is in the document.
  - Every number (columns, rows, cells, commits, seconds) is the constant in the code.
  - Run: `grep -n -i "home screen\|watch screen\|H Home\|W Watch\|G Git\|three screens\|node graph\|Activity | Changes\|1\`-\`5\|graph view" doc/tui.md`
    Expected: no line.
  - Every relative link resolves.

---

### Task 2: Changelog, roadmap, provider policy, version

**Files:**
- Modify: `CHANGELOG.md`, `doc/roadmap.md`, `doc/provider-policy.md` (the section `Known state` only), `cmd/decsr-tui/main.go` (the version), `docs/superpowers/specs/2026-11-30-one-workspace-design.md` (the status line and the provider policy section)

- [x] **Step 1: `CHANGELOG.md`**: a section `## [0.5.0] - 2026-11-30` above `0.4.0`, in the file's format, with:
  - **Added**: one workspace screen with six panels and one main pane; the layout that follows the terminal size, with screen modes `+` and `_` and a message under 30 x 8; the Status panel with its dashboard; the Agents panel (every session of every worktree, nodes, follow, steps and files of a node, `w` to switch to a session's worktree); the commit graph on the rows of Commits, branch and tag names on their commit, `ctrl+g` for all branches; the commit list of a branch or tag in Branches; marks on files and commits an agent step made, and `Y` to jump between a step and its file or commit; the mouse on every panel.
  - **Changed**: the program starts on Status, or on Agents when a session is live; `--session` opens the session in Agents and pins follow to it; panels are numbered `1` to `6`; `enter` on a branch or tag lists its commits; `ctrl+g` switches the Commits list to all branches (it showed a text graph); history-rewriting keys are refused for a commit outside the current branch; the header and the footer drop whole items when narrow.
  - **Removed**: the Home, Git and Watch screens and the keys `H`, `G` (as a screen key) and `W`; the node graph, the node cards and the detail overlay of Watch; the Activity and Changes tabs of the old Agent panel; the text graph in the main pane.
  - **Fixed**: escape sequences in session text and in commit rows no longer reach the terminal.

- [x] **Step 2: `doc/roadmap.md`**: "after 0.5.0". Remove `Mouse support in Watch`. Keep the other entries. Add under `Next`: listing the sessions of several directories in one pass (today every worktree costs one pass of each watcher); sessions started in a subdirectory of the repository. Add under `Git`: diffing mode, search inside the main pane, range select, copy to clipboard, the reflog as a list, custom patches. Add a section `Known rough edges` with: file, branch, tag and stash names are drawn as git gives them, without removing control characters; a session started in a subdirectory is not listed.

- [x] **Step 3: `doc/provider-policy.md`, `Known state`**: keep the section's form. The session watcher entry also says: the sessions of every worktree of the repository are listed (the open one about every 4 s, the others about every 20 s), and only live, unfolded or selected sessions are polled. Add an entry `Links between steps and git: pass`: marks and jumps use what the session files already record and local read-only git commands (`git log`, `git cat-file`, `git merge-base`); nothing is sent anywhere and no agent is started or messaged. The timers entry lists the three local polls.

- [x] **Step 4: version**: `var version = "0.5.0"` in `cmd/decsr-tui/main.go`.

- [x] **Step 5: the spec**: the status line at its top becomes `Status: built in seven phases, released as 0.5.0.`; in the section `Provider policy check (design)` the last line (`To be run again on the finished diff.`) is replaced by a short paragraph: the check was run again on the whole change since 0.4.0; every item passes; the change starts no process other than `git`, opens no network connection, reads no credential file and adds no timer; new git commands are read-only (`log`, `cat-file`, `merge-base`).

- [x] **Step 6: Check**
  Run: `gofmt -l ./cmd ./internal`, `go vet ./...`, `go test ./...`, `go run ./cmd/decsr-tui --version`
  Expected: clean, pass, pass, `0.5.0` in the output.

---

### Task 3: `README.md`

**Files:**
- Modify: `README.md`

**Interfaces:**
- Consumes: the section names of `doc/tui.md` (Task 1); the captures of the built program handed over with the task.

- [x] **Step 1: Rewrite the parts that changed**, keeping the page's order and tone:
  - The intro and **Why**: one screen for the agent, the changes and the history; the link between a step and what it changed.
  - **Get started**: the program opens on the one screen; what happens when a session is live; `--session`; `?` and `q`.
  - **Screens** becomes **The screen**: what the six panels are, with previews taken from the captures (the workspace with a live session; Files with the marks; Commits with the graph; a narrow pane). The nav link at the top follows the new name.
  - **Features**: Agents, Git, Links between agent steps and git, General.
  - **Keys**: the short table and the folded tables by panel, as the program has them now.
  - **Configuration**, **Supported agents**, **Privacy and safety**: only the facts that changed (the `agent` context is the Agents panel; sessions of every worktree of the repository are listed; the option table's `--session` row).
  - **Troubleshooting**: the text the Agents panel shows when it has no session; the glyph note names the graph glyphs.
  - **Upgrade**: the example tag is `v0.5.0`. **Roadmap**: the list follows `doc/roadmap.md`. **Contributing**: one screen in `internal/tui`.

- [x] **Step 2: Check it against the program and the reference**
  - Every key in the README is in `doc/tui.md` with the same meaning.
  - Run: `grep -n -i "home screen\|watch screen\|H Home\|W Watch\|G Git\|press \`W\`\|press \`G\`\|three screens\|node graph\|Activity or Changes\|1\`-\`5\|graph view\|v0\.4\.0" README.md`
    Expected: no line.
  - No preview line is wider than 96 columns; every relative link and every anchor of the nav resolves.

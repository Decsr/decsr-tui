# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- `icons` setting in `config.yml` and `--icons unicode|nerd|ascii` flag: `nerd` uses Codicons (needs a Nerd Font), `ascii` plain letters. The set drives the Activity Bar icons and the agent runner glyphs.
- Session sync: a new session appears within about one agent tick in every worktree, and sessions started in a subdirectory of the repo or a worktree are matched (all four runners).
- Inside tmux, the dock follows the session of the focused pane (read from the `claude-deck` / `agy-deck` hook files, else guessed from the pane's command and folder).
- The Agents icon shows the number of live sessions, highlighted when a session started since you last opened Agents.

### Changed
- A dock opened with `--session-file` lists every session of the repo, the bound session first with a `· bound` tag.
- Sessions that ended over 24 hours ago are hidden (the bound, pinned, and `--session` sessions are kept).
- New default Activity Bar icons (`≡ ◉ ± ⇄ ⊚ ⊞`) and brighter inactive icons.

## [0.7.1] - 2026-12-14

### Added
- Antigravity CLI dock (`integrations/agy`): the `agy-deck` script and a `/decsr-tui` skill open `decsr-tui --dock` in a tmux pane beside `agy`; its `PreInvocation` hook answers the typed command without model tokens and keeps `--session-file` on the active conversation, and a watcher closes the dock when `agy` exits.

## [0.7.0] - 2026-12-11

### Added
- Claude Code dock (`integrations/claude`): the `/decsr-tui` slash command and the `claude-deck` script open `decsr-tui --dock` in a tmux pane beside Claude, and its hooks keep `--session-file` on the active Claude session.

## [0.6.0] - 2026-12-11

### Added
- VS Code Right-Sidebar layout with collapsible sidebar (`Ctrl+B`) and 6 Activity Bar views (`1 Explorer`, `2 Search`, `3 Source Control`, `4 Compare`, `5 Agents`, `6 Plugins`).
- Antigravity CLI (`agy`) read-only watcher (`conversation_summaries.db` + `brain/*/transcript.jsonl`).
- `--dock` Flight Deck mode and `--session-file` live session tracking flag.
- Fuzzy Command Palette (`Ctrl+P` / `:`), global fuzzy branch checkout picker (`B`), fuzzy Compare ref picker (`b` / `t`), and `galaxy` theme.
- Conflict resolution menu (`r` on conflicted files: ours / theirs / both), Pull (`--rebase`) & Push (`--force-with-lease`) palette commands, Search case/regex toggles (`c` / `r`) & line-aware `$EDITOR` opening, clipboard copy (`y`), commit log pagination, and `pricing` validation + `cache_write_per_mtok`.

### Fixed & Improved
- Git wrapper argument validation (`--` and leading `-` guards), `BuildPatch` hunk start ranges, and `git grep -n -z` streaming search.
- Worktree-switch isolation for background async results, atomic agent store generation counter, persistent read-only SQLite handles in `agy`/`opencode`, and gated TUI sync on frame/motion ticks.
- Help popup scrolling, `Ctrl+C` immediate exit inside popups, stash keying by ref, `MM` file section stability, and MCP URL fragment/header redaction.

## [0.5.0] - 2026-11-30

### Added
- One workspace screen: six side panels (Status, Agents, Files, Branches,
  Commits, Stash) and one main pane.
- A layout that follows the terminal size, with the screen modes `+` and `_`,
  and a message when the terminal is under 30 x 8.
- Status panel with a dashboard in the main pane.
- Agents panel: every session of every worktree, with its nodes. Follow keeps
  the newest running node selected. `enter` opens the steps and the files of a
  node, and `w` switches to the worktree of a session.
- Commit graph on the rows of Commits, with branch and tag names on their
  commit.
- In Branches, `enter` on a branch or tag lists its commits.
- Marks on the files and commits that an agent step made, and `Y` to jump
  between a step and its file or commit.
- The mouse works on every panel.
- `enter` on a stash, and on a worktree, shows it in the main pane.

### Changed
- The program starts on Status, or on Agents when a session is live.
  `--session` opens that session in Agents and pins follow to it.
- Panels are numbered `1` to `6`.
- `ctrl+g` switches the Commits list to all branches. It used to show a text
  graph in the main pane.
- Keys that rewrite history are refused for a commit outside the current branch.
- The header and the footer drop whole items when the terminal is narrow.
- The command log box is drawn side by side on a terminal of 46 rows or more
  (it was shown from 33 rows). The status line still shows the last command.

### Removed
- The Home, Git and Watch screens, and the keys `H`, `G` (as a screen key) and
  `W`. With them went `v` (the live pane), `n`/`p` (changed files), `[`/`]`
  (steps of a node) and `←`/`→` (parent and child node) in Watch, and `w`/`g`
  on Home.
- The node graph, the node cards and the detail overlay of Watch.
- The Activity and Changes tabs of the old Agent panel, and its keys `c`
  (Activity or Changes) and `G` (newest).
- The text graph in the main pane.

### Fixed
- Escape sequences and control characters in session text and in text that
  comes from git (file, branch, tag, stash and worktree names, commit and tag
  subjects, diff headers, the command log) no longer reach the terminal.

## [0.4.0] - 2026-11-26

First public release.

### Added
- Three screens: Home (starfield logo, sessions, repo state, menu), Git and
  Watch, switched with `H`, `G` and `W`.
- Git screen: files with hunk and line staging, branches, remotes, tags and
  worktrees, commits with interactive rebase, reword, squash, fixup, drop,
  move, amend, reset, revert and cherry-pick, stash, fetch, pull and push,
  undo and redo through the reflog, filters, a command log and custom commands.
- Watch screen: the coding-agent session and its subagents as a node graph, node
  cards and a live pane with context meter, tokens, estimated cost, stall
  warning, live text and the changed files with their diffs. Follow mode keeps
  the newest running node selected.
- Read-only watchers for claude (verified on real session files), opencode 1.19.x
  (verified on a real run) and codex (built from the upstream format, not yet
  verified on a real run).
- Config file with `theme`, `refresh`, `agents`, `pricing` and `customCommands`;
  flags `--session`, `--theme`, `--config` and `--version`.
- Light and dark themes (`auto` asks the terminal), honouring `NO_COLOR`.
- One-line installers for Ubuntu and Windows that verify the release checksum,
  and release archives built by GoReleaser.

### Changed
- The program is a standalone terminal UI. It starts on Home, or on Watch when
  `--session` is given.

### Removed
- The decsr orchestrator: no agent is started, driven or messaged, and no
  provider API is called. decsr-tui only reads the session files agents write.

## Before 0.4.0

decsr-tui forked from [decsr](https://github.com/Decsr/Decsr-Code) with the
orchestrator removed. The older history lives in that repository.

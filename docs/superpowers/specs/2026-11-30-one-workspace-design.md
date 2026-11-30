# One workspace: a lazygit-style screen for git and agents

Date: 2026-11-30. Status: built in seven phases, as version 0.5.0.

Supersedes [2026-11-26-lazygit-layout-design.md](2026-11-26-lazygit-layout-design.md).
That draft kept three screens; this design has one. Its scaling rules are
carried over and repeated here, so this file stands alone.

## Intent

decsr-tui is run next to a coding agent, often in a split terminal pane. The
goal is one screen where three things are seen together: the code changes, the
git tree (the commit graph), and how each agent session works, node by node,
with a link between a node and the files and commits it produced.

Success: on a tall terminal the live nodes, the changed files and the graph are
visible at once without moving focus; in any pane down to 30 x 8 cells the tool
stays usable; from a changed file or a commit you can reach the agent step that
made it, and back.

## Goals

1. One lazygit-style workspace screen that replaces Home, Git and Watch.
2. One layout engine with lazygit's scaling rules and screen modes.
3. The Agents panel: every session of every worktree of the repository as a
   tree of nodes, with drill-down into steps and files.
4. A link between agent nodes and git, in both directions, built only from what
   the session files record.
5. The commit graph by default, drawn as lanes on selectable rows.
6. Drill-down on branches and tags: commits, then files, then the diff.

## Non-goals

- Cutting any existing git action. Staging by hunk or line, commit, amend, the
  rebase todo, cherry-pick, stash, tags, worktrees, undo and custom commands
  all stay.
- New config keys or command line flags.
- New dependencies, or a move off Bubble Tea v1.
- A change to the colour tokens, the panel group colours, the runner glyphs or
  the DECSR logo in `internal/ui/logo.go`.
- More lazygit features than the three in Goals 2, 5 and 6. Diffing mode,
  search inside the main pane, range select, copy to clipboard, the reflog,
  bisect, submodules, custom patches and the command palette stay on the
  roadmap.
- Sessions started in a subdirectory of the repository.
- New agent watchers.

## Anti-goals (a failure even if it technically works)

- A panel that vanishes with no title row and no place in the strip to show it
  exists.
- Text or key hints cut mid-word, or a line wider than the terminal.
- A floating overlay for content. Popups stay only for confirm, input, menu,
  help and error.
- A file mark or commit mark that is a guess (matched by time or by author).
- Follow moving the focus away from the panel the user is working in.
- Anything that starts, schedules or talks to an agent.

## Constraints

- Go, Bubble Tea v1, Lip Gloss and the existing `internal/ui` components.
- `internal/git` and `internal/agent` are kept. They get small additions where
  a phase needs them; nothing in them is redesigned. Only `internal/tui` is
  rebuilt, in place.
- The provider policy check (`doc/provider-policy.md`) passes on this design
  (see below) and is run again on the finished diff.
- No test starts an agent CLI or reads the real `~/.claude`, `~/.codex` or
  opencode directories.
- Roles during the build follow the model usage policy in `AGENTS.md`.

## Design

### 1. The screen

```text
◆ decsr · decsr-tui  [main] ↑1                    ✳ claude 41k ×12  ▖ Explore 3.1k ×4
┌ 1 Status ────────────────────┐┌ fix login › Explore · follow ─────────────────────┐
│ decsr-tui → main ↑1          ││ ◈ Explore · sonnet-5-5 · 1m12s · ~3.1k in 420 out │
┌ 2 Agents · follow ───────────┐│ ctx 18k / 200k ▰▰▱▱▱▱▱▱▱▱                         │
│▾ ● ✳ fix login      41k   2m ││                                                   │
│  ├ ▖ Explore       3.1k      ││ ◦ read   internal/auth/login.go                   │
│  └ ✓ Plan          1.2k      ││ ⌕ search "session token"                          │
│▸ ○ ⬡ add tests [feat/tests]1h││ ✎ edit   internal/auth/login.go            +3 −1  │
┌ 3 Files · 3 ─────────────────┐│ › The token check runs before the …               │
│ ▾ internal/auth              ││ ▖ thinking…                                       │
│    M login.go              ◈ ││                                                   │
│   M  token.go              ✳ ││ internal/auth/login.go                     +3 −1  │
│ ?? notes.txt                 ││  41   func check(t string) error {                │
┌ 4 Branches ──────────────────┐│  42 -     if t == "" {                            │
│ * main                ↑1     ││  42 +     if strings.TrimSpace(t) == "" {         │
│   feat/tests          ↑2     ││  43           return errEmpty                     │
┌ 5 Commits ───────────────────┐│                                                   │
│ ◯   eb3ae7a docs(readme): …✳ ││                                                   │
│ ◯─╮ 5684db6 feat(tui): Hom…  ││                                                   │
│ │ ◯ 72ba303 feat!: turn de…  ││                                                   │
┌ 6 Stash ─────────────────────┘└───────────────────────────────────────────────────┘
● ready  ▸ git fetch origin
j/k move · enter steps · space fold · f follow · + mode                      ? help
```

The sketch draws shared borders to save rows; the real panels keep their
`ui.Panel` frames.

A narrow pane (40 x 22), every row as the rules of section 2 place it:

```text
◆ decsr  [main] ↑1             ✳ 41k

─ 1 Status · decsr-tui → main ────────
┌ 2 Agents · follow ─────────────────┐
│▾ ● ✳ fix login          41k    2m  │
│  ├ ▖ Explore           3.1k        │
│  └ ✓ Plan              1.2k        │
│▸ ○ ⬡ add tests [feat/tests]    1h  │
└────────────────────────────────────┘
─ 3 Files · 3 ────────────────────────
─ 4 Branches · main ──────────────────
─ 5 Commits · eb3ae7a ────────────────
─ 6 Stash · 0 ────────────────────────
┌ fix login › Explore ───────────────┐
│ ◈ Explore · sonnet-5-5 · 1m12s     │
│ ◦ read   internal/auth/login.go    │
│ ✎ edit   login.go           +3 −1  │
│ › The token check runs before …    │
│ ▖ thinking…                        │
└────────────────────────────────────┘
● ready  ▸ git fetch origin
j/k · enter · f follow        ? help
```

Under 60 x 20 only the focused window shows, so a 40 x 18 pane has the title
rows and the Agents panel, and `enter` brings the main pane.

| Panel | Shows | Main pane |
|---|---|---|
| 1 Status | repo, branch, ahead and behind, state | logo, repo summary, session overview, key tips |
| 2 Agents | sessions and their nodes; one node's steps and files after `enter` | live view of the node; then the step in full, or the file diff |
| 3 Files | the working tree, with a mark for the node that last edited a file | diff, staging view |
| 4 Branches | local, remotes, tags, worktrees; a branch's commits after `enter` | log, then diff |
| 5 Commits | the lane graph, with a mark on agent commits | commit and diff |
| 6 Stash | as today | stash diff |

Panel colours when focused: Status `Accent`, Agents `GroupAgents`, Files
`GroupProject`, Branches `GroupRun`, Commits `GroupSession`, Stash
`GroupUsage`. The main pane takes the colour of the focused panel while it has
focus.

### 2. Layout engine

One function takes the terminal size, the focused window (a side panel or the
main pane) and the screen mode, and returns a rectangle per window plus a
collapsed flag per side panel. It replaces `layout()` in
`internal/tui/view.go` and `watchGeometry()` in `internal/tui/watch.go`.

**Arrangement**, from the terminal size w x h:

| Case | Rule | Arrangement |
|---|---|---|
| Too small | w < 30 or h < 8 | A centred message: `Terminal too small: 28 x 7 (need 30 x 8)` |
| Stacked | w < 80 and h >= 20 | Side panels on top, main pane below. The side section gets 40% of the height, at least the collapsed rows plus 6 rows for the focused panel |
| Side by side | w >= 80, or 60 <= w < 80 and h < 20 | Side column left, main pane right. Side width 35% of w, clamped to 30..56 |
| Single | w < 60 and h < 20 | Only the focused window. A focused panel keeps the other panels as one-line title rows; a focused main pane has the one-line panel strip above it |

**Side column, vertically:**

- **Shared** (tall): every panel is open. Status is 3 rows, and Stash is 3
  rows unless it has focus. Each other panel has at least 5 rows (3 content
  rows). The focused panel takes about half of the column and the others share
  the rest equally. Shared is used when it leaves the focused panel at least
  10 rows (8 when Stash has focus, so that moving focus never switches the
  column between shared and collapsed).
- **Collapsed** (when shared does not fit): the focused panel is open and each
  other panel is a one-line title row with its number, name and a short
  summary, dim: `─ 3 Files · 3 ─────`. Collapsed is used when it leaves the
  focused panel at least 5 rows.
- **Strip** (when collapsed does not fit, on a very short pane): one row names
  every panel, ` 1 Files · 2 · 3 · 4 · 5`, the focused one by name and the
  others by number when the names do not fit, and the focused panel takes the
  rest.
- A side panel always keeps a frame, a title row or its place in the strip.
- The command log (`@`) shows under the panels while the focused panel still
  keeps 16 rows.

**Screen modes**, `+` forward and `_` back:

- Normal: as above.
- Half: the focused window gets half the screen. A focused side panel takes
  half the width (side by side) or half the height (stacked); a focused main
  pane hides the side column and keeps the strip.
- Full: the focused window fills the body. A focused panel keeps the other
  panels as one-line title rows; a focused main pane has the strip above it.

Status is one row, so where only one window shows (the single arrangement and
full mode) a focused Status shows its dashboard in the main pane with the
strip above it. Elsewhere, while Status has focus, Agents takes the free rows
of the side column.

The mode is kept while the program runs.

**Depth** is the same in every arrangement: `enter` goes one level deeper
(deeper in the panel, then into the main pane), `esc` goes back one level.

### 3. Header, footer, status line

- **Header** items in priority order; the lowest are dropped whole when the
  width runs out, never cut: brand glyph and wordmark, branch chip, merge or
  rebase state chip, running network command, ahead and behind, repo name,
  agent strip. The screen tabs are gone. The agent strip shows the nodes of the
  session selected in Agents; it shrinks chip by chip, then disappears. Only a
  long branch name inside its chip is cut, with `…`.
- **Footer**: hints are added in order while they fit whole. `? help` is always
  shown at the end; its width is reserved. In the staging view, the rebase todo
  and scroll mode, where `?` does nothing, the `esc` hint takes that place.
- **Status line**: `● state  ▸ last command-log line`, cut with `…` at a word
  boundary. While Agents has focus it shows the tokens and cost of the selected
  session.

### 4. Status panel

One row: `repo → branch ↑n ↓n`, plus the state (`REBASING`, ...) when there is
one. In a narrow column the state is kept, ahead and behind go first, and a
long branch is cut with `…`. The panel is not a list: it has no cursor.

Main pane while focused, display only, drawn on the terminal's own background:

- The DECSR logo with the starfield and the tagline when the pane is at least
  62 x 24; the one-line wordmark below that; no logo when it does not fit.
- The repo summary: branch, ahead and behind, staged, unstaged and untracked
  counts, state.
- The session overview: live and idle counts (per runner when sessions come
  from more than one), then at most five sessions and `+ n more`.
- A few key tips in place of Home's Menu box, as many whole tips as fit.

When the pane is short the tips go first, then session rows from the bottom,
then the logo.

There is no painted dark block and no selectable list. Sessions are picked in
Agents.

### 5. Agents panel

**Level 0, the tree.**

- Every session of every worktree of the repository. Live sessions come first,
  the one that started last on top; the others follow, last updated first. The
  order of live sessions does not change while they work, so rows do not jump.
  A session row is that session's root node. Its subagents are nested under it
  with tree lines, nested ones deeper.
- Session row: fold mark (`▾`/`▸`), live dot (`●` live, `○` idle), runner
  glyph, title, branch chip when the session belongs to another worktree
  (`[feat/tests]`; the title gives way to it, never the chip), tokens, age.
- Node row: tree line, status glyph (a spinner while running), label, then its
  short description dim when there is room, tokens.
- A live session starts unfolded when it first appears; an idle one starts
  folded. A fold the user made sticks.
- `space` folds or unfolds, `enter` opens the selected node, `f` toggles
  follow, `/` filters by session title, node label and worktree branch. On a
  session of another worktree, `w` switches the screen to that worktree
  (today's worktree switch) and opens the session again there; the footer
  shows `w` only then.
- Main pane: the live view of the selected node. The running line (runner,
  model, duration, tokens in, out and cached; `~` marks estimates), the `ctx`
  meter when the model window is known, the cost when a price is configured,
  the stall warning, the newest steps with live text and the animated
  `thinking…`, then the diff of its newest edit.

**Level 1, one node.** Title `2 Agents › <label>`, tabs `Steps | Files`
(`[` and `]`).

- **Steps**: the node's own thread, newest at the bottom, in today's step rows;
  the cursor starts on the newest. A subagent step is one row; `enter` on it
  opens that node. Main pane, with follow off: the selected step in full (a
  message as Markdown, a command with its output, an edit as a diff, a subagent
  with its summary).
- **Files**: the files the node edited with `+n −n`, built from the transcript.
  A session row covers its subagents; a subagent lists only its own. Main pane:
  the node's diff of the selected file.
- `enter` on a step or a file moves focus into the main pane to scroll; `esc`
  goes back one level.

**Follow.**

- `f` in Agents turns it on or off. Any move the user makes turns it off, and
  so does folding a session.
- While on, the selection stays on the newest running node across every live
  session, other worktrees included, and unfolds its session.
- Inside a node's Steps the newest step stays selected and the main pane shows
  the node's live view, which tails the live text. Follow stays on that node;
  it does not leave it for a newer one.
- Follow never moves focus. Only the Agents selection and the header strip
  move.

**Session tracking.**

- One session store in the model: the session list, the open trackers and the
  fold state.
- A tracker is open for every live session, every unfolded session and the
  selected one. It is closed when a session leaves all three sets. A moved
  cursor opens the tracker of the newly selected session at the next poll;
  `space` and `enter` open it at once.
- A session missing from one refresh of the list keeps its place and its state
  until the next refresh, and a refresh that fails keeps the list as it is, so
  a read error does not undo a fold or close a drill.
- A notice about a session (`subagent Explore started`, `claude finished`)
  names the session.
- Trackers are polled every `refresh.agentMillis`, whatever panel has focus.
- The session list is refreshed on today's schedule. The open worktree is
  listed on every refresh, the other worktrees of the repository on every
  fifth (about 20 seconds) and at once at startup, after a worktree switch and
  on `R`. Listings never run side by side. A worktree git marks prunable is
  left out. A session listed under two worktree directories belongs to the one
  its own working directory names.
- The throwaway node-count reads (`counts`, `countsCmd`) are removed.

### 6. Files panel

Unchanged in its actions and its two status letters. One addition: a mark at
the right of a file row, the runner glyph for a session's own edit and `◈` for
a subagent's, in the runner's colour (rule in section 9).

### 7. Branches panel

Tabs and actions unchanged. `enter` on a local branch, a remote branch or a tag
lists its commits in the panel (title `4 Branches › feat/tests`); `enter` on a
commit lists its files; `enter` on a file focuses the diff in the main pane;
`esc` goes back one level. The listed commits are read-only, except that `C`
copies one for cherry-pick.

- The rows are those of the Commits panel: graph, hash, chips, subject. Commits
  copied there are pasted oldest first, whatever the order they were copied in.
- The list is read again on every full refresh, so it follows a branch or tag
  that moves. When the branch or tag is gone the list closes and the notice
  line says so.
- Git is asked for the full ref name (`refs/heads/…`, `refs/remotes/…`,
  `refs/tags/…`), so a branch and a tag that share a name stay apart.
- Inside the list the keys of the branch or tag do nothing (`P` does not push
  in a tag's list), `R` is the refresh, and the custom-command context is
  `commits` with the row on screen as the selected commit.
- The tab bar of a panel is drawn only when it fits whole. In a narrow panel
  the title names the active tab instead (`4 Branches · Local`). A commit list
  has no tab bar.

### 8. Commits panel

- An own lane renderer built from each commit's parents: one row per commit,
  lane glyphs in colours that cycle through the group colours, then the short
  hash, branch and tag names as chips, the subject, and the runner glyph at
  the right for an agent's commit.
- Glyphs: `◯` a commit, `│` a lane, `─ ╮ ╯` a branch that starts or ends,
  and `┬ ┴ ┤ ├ ┼` for an octopus merge and for a line that ends in a lane
  that goes on. A lane that passes wins over a line that crosses it
  (`◯─│─┤`). A lane takes the colour of its column: `GroupSession`,
  `GroupRun`, `GroupAgents`, `GroupUsage`, `GroupProject`, then again.
- The graph column has one width for the whole list: the widest row, at most
  `max(3, (w-8)/3)` cells of a row `w` cells wide. A wider row is cut and ends
  with `…`; the full-screen mode shows more lanes.
- Chips: `[*main]` the checked-out branch (`[*HEAD]` when detached), `[name]`
  a branch (a remote branch dim), `(name)` a tag. A name is cut at 20 cells.
  The first chip is always shown, cut to the room when it must be; further
  chips take at most half of the room after the hash; the rest is counted as
  `+N`.
- Both views are in topological order (no parent before its children), 300
  commits at most. While a filter is set the rows have no graph.
- Every row is a commit, so every commit action works on the graph.
- The current branch by default. `ctrl+g` toggles all branches: `HEAD`, every
  local branch, every remote branch and every tag. The stash is left out. The
  title says `5 Commits · all` for the rows it holds, and the selection is
  kept.
- Actions that rewrite history (reword, squash, fixup, drop, move, edit, the
  rebase todo, amend) are refused with a notice for a commit that is not in
  the current branch's history, and those keys are left out of the footer,
  the help and the action menu for it. The check follows the rows on screen,
  and git refuses such a commit as well.
- After a move the cursor stays on the moved commit: its new hash is read from
  git. A second move waits for the first.
- The text graph in the main pane (`GraphLog`, the old `ctrl+g`) is removed.

### 9. The link between nodes and git

Built only from recorded activities of tracked sessions. Nothing is matched by
time or by author.

- **File mark.** Among the tracked sessions of the open worktree, the node with
  the latest successful edit, write or patch activity on that path is the
  candidate; "latest" is the time the step finished. The file gets the mark
  when the uncommitted change holds text of that step: a line of the text it
  added, with the space at both ends taken off, that occurs in the working
  file and nowhere in the file at `HEAD`; or a line of the text it removed
  that occurs in the file at `HEAD` and nowhere in the working file. Lines
  that are in both the old and the new text of the step, and empty lines, do
  not count. A step that recorded no text (a patch that deletes a file) marks
  a file that `HEAD` has and the working tree has not. The file at `HEAD` is
  read as the working tree would hold it (content filters, line endings); a
  file over 4 MiB, or one that can not be read, gets no mark. A file changed
  by a shell command or by hand has no mark, and neither has a file whose
  agent edit is already committed.
- **Paths.** An absolute path is taken as it is. A relative path is taken from
  the directory the session file records for that step: the turn directory of
  a codex patch, the working directory of the shell call that ran it (also
  after one leading `cd <path> &&` with a literal path), the session directory
  for opencode. When that directory is not recorded exactly, the step gives no
  mark and no jump.
- **Commit mark.** A command step that ran `git commit` and whose recorded
  output holds the commit line (`[main eb3ae7a] subject`) gives the hash. The
  sources record where the output starts inside the step's text, so a line
  quoted in the command (a commit message) is never read as one. The mark is
  set only when that hash resolves to exactly one commit of the repository
  and the full hash starts with the one printed. Commit marks use every
  tracked session, since all worktrees share one commit store. A hash that
  does not resolve is asked again after `R` and after a fetch, pull or push.
- **Jumps.** `Y`, the same key in both directions:
  - from a marked file to its step (Agents, that node, Steps, that step
    selected, follow off);
  - from a done edit step, or a row of a node's Files tab, to the file in
    Files, when it is among the working tree changes; the folders above it are
    opened and a filter of the list is cleared;
  - from a marked commit to its step (in Commits and in a branch's commit
    list), and from a `git commit` step to the commit in Commits (the last
    commit line of the step that is listed).
- A jump lands or says why not in the notice line, and then changes nothing
  else: the file has no change in the working tree, the file is not in this
  worktree, the hash is not a commit of this repository, the commit is not
  listed (`ctrl+g` shows all branches) or is older than the commits listed.
  The footer lists `Y` only when it lands.
- Marks come from tracked sessions (live, unfolded or selected) and go when a
  session is no longer tracked.

### 10. Keys

- A key that lazygit has keeps lazygit's meaning in the same panel.
- Agent keys work only inside Agents. `f` is follow there and fetch everywhere
  else.
- `H`, `G` and `W` are removed. `1` to `6`, `tab` and `shift+tab` move between
  panels.
- `ctrl+g` in Commits switches between the current branch and all branches.
- `Y` follows a mark to its agent step, and goes from a step to its file or
  commit (section 9).
- `enter` on a row that has nothing to open (a stash, a worktree, a file of a
  commit) gives the focus to the main pane, so that it can be read in a
  terminal that shows one window at a time.
- `enter` deeper, `esc` back, `+` and `_` screen mode, `/` filter, `?` help,
  `@` command log, `ctrl+d`/`ctrl+u` and `pgdn`/`pgup` scroll the main pane
  from anywhere.
- Mouse: a click focuses a panel and selects the row; the wheel moves a list or
  scrolls the main pane. It works on every panel.

### 11. Startup, config, flags

- The focus starts on Status. The first session list that arrives decides:
  `--session <id>` opens that session in Agents, with follow on when it is
  live; else a live session moves the focus to Agents with follow on, unless
  the user has already left Status or a popup is open. No later list moves the
  focus. A `--session` prefix that matches no session says so in the notice
  line and is then forgotten.
- `--session` pins follow to that session: the Agents title says
  `follow · pinned`, and follow ignores other live sessions until `f` is
  pressed.
- No new config key and no new flag. The `customCommands` contexts keep
  working; `agent` means the Agents panel.

### 12. Removed

- The Home screen: its Menu box, its session picker and the painted background.
- The Watch screen: the node graph canvas, the node cards, the detail overlay,
  and the keys `v`, `n`/`p` and `[`/`]` as step keys.
- The old Agent panel: the Activity and Changes tabs. The files a session
  edited are now the node's Files tab (what it wrote) and the marks in Files
  (the real git state).
- The screen keys `H`, `G`, `W` and the header tabs.

## Facts the design rests on (code at v0.4.0)

- Session matching is by exact directory in all three sources
  (`claude.go` `projectDir`, `codex.go` and `opencode.go` `SameDir`), against
  the top level of the open worktree. Worktrees are already loaded
  (`Model.worktrees`).
- A node's changes come from edit, write and patch activities (`OldText`,
  `NewText`; `nodeDiffs` in `internal/tui/nodes.go`). Command activities carry
  no file.
- A command activity keeps the command and its output in `Detail`, capped. No
  code reads a commit hash from it today.
- `git.Commit` already holds `Parents` and `Refs`. The graph today is the text
  of `git log --graph --all` (`GraphLog`).
- One tracker is held today (`agentPanel.tracker`), polled every 500 ms.
- Tests under `internal/tui` and `internal/ui` are behaviour and fit checks
  with no snapshot files. `TestHomeNavigationOpensWatch` and `TestHeader` pin
  literal text.

## Build phases

Each phase ends with `go test ./...` passing and a working binary. The user
commits after each phase.

1. **Layout engine** on today's panels: arrangements by size, collapsed title
   rows, shared heights, screen modes, header and footer rules, the too-small
   message. Verify: size-matrix render tests and engine unit tests.
2. **Agents panel**: the session store with several trackers, the tree,
   drill-down, the live view, follow. The old Agent panel, Watch, the canvas
   and the cards are removed. Verify: model tests with fake sources for fold,
   follow across sessions and the tracker set.
3. **Status panel** replaces Home, with the startup rule. `H`, `G` and `W` are
   removed, which leaves one screen. Verify: startup tests for the three cases;
   the size matrix on the single screen.
4. **Worktree sessions**. Verify: a temporary repo with two worktrees and a
   fake source; the branch chip; the switch key.
5. **Commits and Branches**: the lane renderer, the all-branches toggle,
   drill-down on branches and tags. Verify: lane tests for linear, branch and
   merge histories; refused actions outside the current branch.
6. **Links**: file marks, commit marks and the jumps. Verify: fake transcripts
   with edit steps and a `git commit` step against a temporary repo; no mark
   for a shell-made change or an unknown hash.
7. **Docs and policy**: `README.md`, `doc/tui.md`, `CHANGELOG.md`,
   `doc/roadmap.md`, the Known state section of `doc/provider-policy.md`, and
   the provider policy check on the whole diff. Version 0.5.0.

## Tests

- Render tests over a size matrix (at least 200x50, 120x40, 100x30, 80x24,
  70x45, 60x20, 45x18, 30x10, 29x7), in both themes, asserting: exactly h
  lines, no line wider than w, every panel's number and name visible (except
  too-small), footer hints never cut and `? help` present, header items whole.
- Unit tests for the arrangement table, shared and collapsed columns and the
  screen modes.
- The model tests named per phase above. All agent data comes from fake
  sources and fixtures.

## Provider policy check (design)

| Check | Result |
|---|---|
| 1 Person present | Pass: nothing runs an agent |
| 2 Official binary only | Pass: no agent binary is run |
| 3 Login tokens untouched | Pass: the same session files as today, in more directories of the same repository; no credential file is opened |
| 4 Limits respected | Pass: no agent run, no retry |
| 5 Ordinary, individual usage | Pass: local polls only, bounded to the live, unfolded and selected sessions of one repository |
| 6 No account sharing | Pass |
| 7 Visible and documented | Pass: no automatic action; the README, `doc/tui.md` and the Known state section are updated |
| Tests | Guard: every new test uses fake sources and temporary repos |

The check was run again on the whole change since 0.4.0, and every item
passes. The change starts no process other than `git`, opens no network
connection, reads no credential file and adds no timer. The new git commands
are read-only (`log`, `cat-file`, `merge-base`).

## Known limits

- A change made by a shell command or by hand has no file mark.
- An edit whose text the file at `HEAD` already holds somewhere, or that
  changes only empty lines, gives no file mark: nothing of it shows in the
  change. Several part-of-line edits of one multi-edit call are glued together
  in the session data and can prove nothing either.
- A file a step wrote whole keeps its mark while any line of what the step
  wrote, that `HEAD` does not have, is still in the file; that can be a line
  that was already uncommitted before the step.
- Two codex patches of the same relative file name in different directories
  share one row of a node's Files tab; `Y` there goes to the file of the later
  one. A step of a worktree that lies inside the open one is told its file has
  no change, not that it is in another worktree.
- A relative path gives no mark when its directory is not recorded exactly,
  for example a codex patch run through a shell line other than `apply_patch`
  or `cd <path> && apply_patch`.
- On macOS and Windows a session whose directory differs from the worktree's
  only in the case of its letters gets no file marks.
- An agent commit has no mark when the recorded output was cut before the
  commit line, or when the commit was made in a way that prints no such line.
  `git cherry-pick`, `revert` and `merge` run by a step are not read as
  commits made.
- A commit that is rewritten later (amended, rebased) has a new hash and no
  mark.
- A jump to a commit that is not listed does not change the view.
- A session started in a subdirectory of the repository is not listed.
- A session that starts in another worktree can take about 20 seconds to
  appear. Listing costs one pass of the session source per worktree; the codex
  and opencode sources scan their whole history on each pass. A source that
  lists several directories in one pass is future work in `internal/agent`.
- A session of another worktree shows its steps and its own files, but the git
  panels and the file marks describe the open worktree only.
- A drill into a node with thousands of steps draws every step row on each
  update, as the old Agent panel did; it is slower there than elsewhere.
- The graph covers the 300 commits that are listed. A lane whose next commit
  lies beyond them runs to the bottom of the list.
- In the all-branches view the checked-out commit is not always the first row.
- Moving a commit keeps the cursor on it in a linear history. With merge
  commits between, the cursor can land one row off, as before this design.
- A panel title that is too long for its panel is cut with `…`; in the
  narrowest panel that leaves about nine cells of a branch name in
  `4 Branches › name`.
- A click on the panel strip does nothing. From the strip, a panel is reached
  with its number key, and `esc` leaves a zoomed main pane.
- `+` and `_` are built-in keys now. A custom command bound to one of them
  still wins on a focused panel, as it does over every other panel key.

## Decisions

| # | Decision |
|---|---|
| 1 | One workspace screen replaces Home, Git and Watch; the earlier draft is input only |
| 2 | "The git tree" is the commit graph, on by default |
| 3 | Nodes link to git in both directions |
| 4 | No git action is cut |
| 5 | Stack, read-only rule, colours and glyphs are fixed; only `internal/tui` is rebuilt |
| 6 | The logo in `internal/ui/logo.go` is kept as it is |
| 7 | Home becomes the Status panel; start in Agents when a session is live, else in Status |
| 8 | Order: Status, Agents, Files, Branches, Commits, Stash |
| 9 | Agents is one panel with drill-down |
| 10 | The node graph canvas and the node cards are removed |
| 11 | The four key rules of section 10 |
| 12 | Lazygit additions: graph by default, screen modes, drill-down on branches and tags |
| 13 | Sessions of every worktree are listed; subdirectory sessions are not |
| 14 | File marks come from recorded edits of tracked sessions only |
| 15 | Commit marks need a hash in the step output that exists in the repository |
| 16 | Own lane renderer; current branch by default; a toggle for all branches |
| 17 | Built in place, in phases |
| 18 | All panels open on a tall terminal; one-line title rows on a short one |
| 19 | The row formats of sections 5, 6 and 8 |
| 20 | Follow covers every live session and never takes focus |
| 21 | The Status main pane is display only, on the terminal's background |
| 22 | No new config key or flag; the mouse works on every panel |
| 23 | Seven phases, one release 0.5.0 |
| 24 | This file; the earlier draft is marked superseded and kept |

## Left to the builder

- The summary text in the title rows of the Status and Agents panels.
- The jump key is `Y`: neither lazygit nor this program binds it in any
  panel, and every lowercase letter is taken by one of the two. (The
  all-branches key is `ctrl+g`: it was the key of the old text graph, which
  also showed every branch.)
- How the Steps list keeps its scroll position while new steps arrive.
- The commit-line parsing lives in `internal/agent` (`CommitHashes`).

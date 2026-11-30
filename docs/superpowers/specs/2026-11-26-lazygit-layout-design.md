# Lazygit-style layout for every screen, and a lazygit-style Watch

> Superseded on 2026-11-30 by [2026-11-30-one-workspace-design.md](2026-11-30-one-workspace-design.md). Kept for history.

Date: 2026-11-26. Status: draft for approval.

## Intent

decsr-tui is often run in a split terminal pane next to a coding agent. Today
its screens do not adapt well to a small pane, and the Watch screen is hard to
read: one node is shown three times (graph card, node card, live pane), and
`enter` floats a detail box over everything with its text printed twice. The
user wants the tool to feel like lazygit: one list per job, the focused list
grows, one main pane always shows the selection, `enter` goes deeper and `esc`
comes back, and the layout scales with the pane the way lazygit's does.

Success: in any pane from a full screen down to about 30 x 8 cells, every
screen stays usable, nothing disappears without a trace, no key hint is cut
mid-word, and on Watch each fact about a node appears in one place.

## Goals

1. One shared layout engine for the side-panels-plus-main-pane screens (Git and
   Watch), with lazygit's scaling rules (below).
2. Watch rebuilt in the lazygit model: panels `1 Nodes`, `2 Steps`, `3 Files`
   on the side, one main pane. Every session of the repository is listed in
   the Nodes panel with its subagents nested under it; there is no separate
   "pick a session first" step.
3. Header and footer that degrade by dropping whole items, never by cutting
   text mid-word.
4. Home keeps its look but uses the same header and footer rules and the
   too-small message.
5. Mouse click and wheel on Watch panels (comes almost free from the shared
   engine; Git already has it).

## Non-goals

- New config options for the layout (no `portraitMode`, no panel weights). The
  thresholds below are fixed defaults.
- Mouse support on Home.
- New agent watchers (Antigravity stays on the roadmap).
- Changes to the Git panels' own features and keys beyond layout and the Agent
  panel change described below.
- The Home logo. The user said the current logo is an old version; which design
  replaces it is still open and is tracked separately (see Open items).

## Anti-goals (a failure even if it technically works)

- A panel that vanishes with no title row left to show it exists.
- Text or key hints cut mid-word, or lines wider than the terminal.
- The same node fact (tokens, ctx meter, timeline) in two boxes at once.
- A floating overlay for content. Popups stay only for confirm, input, menu,
  help and error.

## Constraints

- Go, Bubble Tea v1, Lip Gloss, the existing `internal/ui` components
  (`ui.Panel`, tokens, glyphs). No new dependencies.
- Provider policy (`doc/provider-policy.md`) must pass before building and on
  the finished diff. No test may start an agent CLI or read the real
  `~/.claude`, `~/.codex` or opencode directories.
- Per AGENTS.md: Opus designs and reviews, Sonnet implements.

## Approaches considered

- **A. Rebuild Watch in lazygit's model on a shared layout engine (picked).**
  Watch and Git share one engine, so scaling is written once; Watch loses its
  duplicate boxes and the floating overlay.
- **B. Keep Watch's three columns and declutter them.** Less work, but Watch
  keeps its own scaling code and the same node still shows in several places.
- **C. Drop Watch and keep only Git's Agent panel.** Simplest, but loses the
  graph and a full-screen watcher.

The user picked A, with the change that sessions are listed directly in the
Nodes panel.

## Design

### 1. Shared layout engine (Git and Watch)

A function that takes the body size, the list of side panels, the focused
window (a side panel or the main pane) and the screen mode, and returns a
rectangle per window plus a "collapsed" flag per side panel. Today's Git
`layout()` in `internal/tui/view.go` and Watch's `watchGeometry()` in
`internal/tui/watch.go` are replaced by it.

**Arrangement**, decided from the body size (w x h, the rows between header and
status line):

| Case | Rule (defaults) | Arrangement |
|---|---|---|
| Too small | w < 30 or h < 8 | A centred message: `Terminal too small: 28 x 7 (need 30 x 8)` |
| Portrait | w < 80 and h >= 20 | Side panels stacked on top, main pane below. Side section gets 40% of the height, at least enough for the collapsed rows plus 6 rows for the focused panel |
| Landscape | w >= 80, or 60 <= w < 80 and h < 20 | Side column left, main pane right. Side width 35% of w, clamped to 30..56 (today's rule) |
| Single | w < 60 and h < 20 | Only the focused window, with the other side panels kept as one-line title rows above it; `enter` moves into the main pane, `esc` back |

**Side column, vertically** (in landscape and portrait):

- Normal: the focused panel is open; each other panel is 3 rows (border + one
  content row), as today.
- When that does not fit, the other panels collapse to a **one-line title
  row** (lazygit's squashed panel): the number, name and a short summary, dim,
  e.g. `─ 2 Branches · Local · main ─────`. The focused panel takes the rest.
- A side panel is never removed entirely, in any mode.
- Git keeps its command log (`@`) under the panels when the side column is
  tall enough (today: 30 rows).

**Screen modes**, lazygit's `+` and `_` (cycle forward and back), on Git and
Watch:

- Normal: as above.
- Half: the focused window gets half the screen. A focused side panel takes
  half the width (landscape) or half the height (portrait); a focused main pane
  hides the side column.
- Full: the focused window fills the body; the other side panels still show as
  one-line title rows.

The mode is per screen and kept while the program runs. Today's Watch `v`
(hide live pane) is replaced by these modes.

### 2. Header and footer

- **Header** items in priority order; the lowest-priority items are dropped
  whole when the width runs out, never cut: brand glyph and wordmark, screen
  tabs, branch chip, merge/rebase state chip, running network command, ahead
  and behind, repo name, agent strip. Tabs keep their labels (`H Home G Git
  W Watch`) while they fit, then become `H · G · W` with the active one
  filled and even spacing. The agent strip shrinks chip by chip (whole chips
  only), then disappears.
- **Footer** (key hints): hints are added in order while they fit whole;
  `? help` is always shown at the end (its width is reserved), so a narrow
  pane shows fewer hints, not a cut one.
- **Status line**: unchanged in content, cut with `…` at a word boundary.

### 3. Watch screen

**Panels.**

1. **Nodes.** Every session of the repository, newest first. A session row is
   also that session's root node: fold glyph (`▾`/`▸`), live dot (`●` live,
   `○` idle), runner glyph, title, tokens, age. Under an open session its
   subagents are nested as a tree (`├ └`), each with status glyph (spinner
   while running), label and tokens. Live sessions start open, idle ones
   folded. `space` folds or unfolds a session. `enter` on a row focuses Steps.
   (Builder's note: the user approved a sketch that showed the root node as its
   own row under the session row; merging them is my call to save a row and a
   keypress, see "Calls made".)
2. **Steps.** The timeline of the selected node, newest at the bottom: today's
   step rows (glyph per kind, text, dim meta at the right, spinner while
   running). `enter` focuses the main pane to read and scroll the step.
3. **Files.** The files the selected node changed, with `+n −n`. `enter`
   focuses the main pane on the diff.

**Main pane**, always the selection of the focused side panel:

| Focused | Main pane |
|---|---|
| Nodes | Node summary: running line (runner, model, duration), `ctx` meter, tokens in, out and cached, `est.` cost when priced, the stall warning; below it, when there is room, the graph of that session's nodes (today's canvas) |
| Steps | Full detail of the selected step, as today's overlay showed it but printed once: a message as Markdown, a command with its output, an edit as a diff, a subagent with its steps. In follow mode it tails the live text and shows the animated `thinking…` line |
| Files | The diff of the selected file |

**Keys** (Watch). `1`-`3` or `tab`/`shift+tab` focus a panel; `j`/`k`,
arrows, `home`/`end` move; `enter` deeper, `esc` back; `space` fold a session;
`f` follow (the newest running node across all open sessions and its newest
step; any move turns it off); `+`/`_` screen mode; `ctrl+d`/`ctrl+u`,
`pgdn`/`pgup` scroll the main pane from anywhere; `/` filter the focused list;
`R` refresh; `?` help. Removed: the overlay, `v`, `[` `]` and `n` `p` (the
Steps and Files panels replace them). Mouse: click selects a row and focuses
its panel; wheel moves a list or scrolls the main pane.

**Status line** (Watch): tokens and cost of the selected session, as today.

**Header agent strip**: the nodes of the selected session, as today.

**Opening Watch.** From Home's Sessions box or Git's Agent panel, Watch opens
with that session unfolded and selected. `--session <id>` does the same.

### 4. Session tracking

Today one tracker (the opened session) is polled every `refresh.agentMillis`.
With every session in the tree, the watcher keeps **one tracker per unfolded
session**, opened on first unfold and closed when the session is folded. Folded
sessions are not polled; their row uses the session list metadata (title,
runner, age, live flag). The session list itself is refreshed on the existing
schedule. This reads the same files as today and nothing new.

### 5. Git screen

- Uses the shared engine: portrait, collapsed title rows, single mode, screen
  modes and the too-small message all apply. The five panels and their keys do
  not change.
- **5 Agent** becomes the same session and node tree as Watch's Nodes panel
  (no Activity or Changes tabs). Its main pane shows the node summary. `enter`
  opens Watch with that node selected.

### 6. Home

Keeps its boxes and its logo. Uses the shared header, footer and too-small
rules. `enter` on a session opens Watch with it selected (as today, now landing
on the tree).

### 7. Tests and docs

- Render tests over a size matrix (at least 200x50, 120x40, 100x30, 80x24,
  70x45, 60x20, 45x18, 30x10, 29x7) for Home, Git and Watch, asserting: exactly
  h lines, no line wider than w, every side panel's number and name visible
  (except too-small), footer hints never cut and `? help` present, header items
  whole. Unit tests for the engine's arrangement table and screen modes; model
  tests for the Nodes tree (fold, follow across sessions, one tracker per
  unfolded session with fake sources).
- Update `README.md` (screen previews, Watch keys), `doc/tui.md` (layout and
  Watch sections) and `CHANGELOG.md` (an Unreleased entry).

## Provider policy check (design)

| Check | Result |
|---|---|
| 1 Person present | Pass: nothing runs an agent |
| 2 Official binary only | Pass: no agent binary is run |
| 3 Login tokens untouched | Pass: same session files as today; no credential file is opened |
| 4 Limits respected | Pass: no agent run, no retry |
| 5 Ordinary, individual usage | Pass: local polls only, bounded to the unfolded sessions |
| 6 No account sharing | Pass |
| 7 Visible and documented | Pass: no automatic action; README and doc/tui.md updated |
| Tests | Guard: the new multi-tracker tests use fake sources only |

To be run again on the finished diff.

## Calls made (not asked)

- Session row doubles as its root node (no separate root row).
- Thresholds: 80 columns for portrait, 60 x 20 for single, 30 x 8 minimum, side
  section 40% of the height in portrait.
- `+`/`_` for screen modes (lazygit's keys; both are free today).
- Watch's `v`, `[` `]`, `n` `p` and the detail overlay are removed.
- Git's Agent panel loses its Activity and Changes tabs.
- Mouse on Watch is added; Home stays keyboard-only.

## Details settled after review (my calls)

1. **Sizes are terminal cells.** Every threshold above (30 x 8, 60 x 20, 80
   columns, the test matrix) is the terminal size, not the body.
2. **Tracked sessions** are the unfolded ones plus the selected one. Selecting a
   folded session opens a tracker for it while it stays selected, so Steps,
   Files, the main pane, the status line and the agent strip always have a
   snapshot. Moving off a folded session closes its tracker.
3. **One shared session store** in the model: the session list, the tracker
   map and the fold state, used by Watch's Nodes panel and Git's Agent panel.
   Trackers are polled on every screen, as the single tracker is today. Each
   panel keeps its own cursor; `enter` in Git's Agent panel sets Watch's
   selection and switches screen.
4. **Single mode** follows the same chain as the other modes: `enter` on Nodes
   shows Steps, `enter` on Steps or Files shows the main pane; `esc` goes back
   one level.
5. **Steps of a node** are that node's own thread. A subagent's steps live under
   its own node; in the parent's Steps a subagent step is one row, and the main
   pane shows that subagent's node summary with "`enter` jumps to the node".
   **Files of a session row** are everything the session changed, its
   subagents included; a subagent row lists only its own files.
6. **Session list** is not capped: all sessions of the repository, newest
   first, scrolled like any list. Folded rows cost nothing to draw. `/` matches
   session titles and node labels.
7. **Follow** looks at every live session, folded or not, and unfolds the
   session of its target. Live sessions start unfolded only when they first
   appear; after that a fold the user made sticks.
8. **Git's Agent panel keys** are a subset of Nodes: `j`/`k` move, `space`
   folds, `enter` opens the node in Watch. No `f` there (it stays fetch on Git).
9. **Old Agent panel code** (Activity and Changes tabs, `changes`, `chSel`,
   `chView`) is removed. Rendering helpers for activity rows, step detail and
   diffs are reused where they fit.

## Left to the builder

- Package and type names for the engine; how collapsed rows are drawn with
  `ui.Panel` or a small sibling component.
- Exact summary text in collapsed title rows.
- How the Steps list keeps its scroll position while new steps arrive.

## Open items

- **Logo.** The user says the logo is an old version and the one designed in
  decsr code should be used. decsr_code's `internal/ui/logo.go` (commit
  `990e801`) is identical to decsr-tui's; the README banners differ. Waiting
  for the user to point at the newer design. Not part of this build until then.

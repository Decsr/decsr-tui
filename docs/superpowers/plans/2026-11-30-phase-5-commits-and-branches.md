# Phase 5: Commits Graph and Branch Drill-Down Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The Commits panel draws the history as a lane graph on selectable rows, with one key for all branches, and `enter` on a branch or a tag lists its commits inside the Branches panel.

**Architecture:** `internal/git` gets one log function that returns commits in topological order with full ref names. A pure function in `internal/tui` turns that list into one graph row per commit; the Commits panel and the new Branches drill-down share one row builder. The old text graph in the main pane is removed.

**Tech Stack:** Go 1.26, Bubble Tea v1, Lip Gloss, the `git` command line.

**Spec:** `docs/superpowers/specs/2026-11-30-one-workspace-design.md`, sections 7 (Branches panel), 8 (Commits panel) and 10 (Keys). The runner glyph on an agent's commit is phase 6 and is not built here.

## Global Constraints

- No new dependency, config key or command line flag.
- Only files under `internal/tui` and `internal/git` change. Nothing under `internal/agent`, `internal/ui`, `internal/config`, `cmd` or `doc` changes.
- No git action is cut. Every commit action of the Commits panel keeps its key and its behaviour on a commit of the current branch.
- Colours, the runner glyphs and the logo are unchanged. Lane colours come from the existing group colours only.
- Nothing starts, schedules or talks to an agent. No test starts an agent CLI or reads the real `~/.claude`, `~/.codex` or opencode directories; tests use `fakeSource` and temporary repositories.
- No row of a panel is wider than the room it is given, and a subject or a name that is cut ends with `…`.
- Text that comes from git and is drawn in the new rows (subjects, branch and tag names) goes through `oneLine(sanitizeText(...))`.
- No worker runs a git command that changes this repository (`git add`, `commit`, `stash`, `checkout`, `reset`, `rm`). Tests create their own temporary repositories.
- Nothing written (comments, test names, messages, reports) names an AI tool or model as its author.
- Style of the package: a short doc comment on every function and type; tests name panels through `pk` and `pn` and reuse one model where the state allows.
- A task ends with all three clean from the repository root: `gofmt -l ./cmd ./internal` prints nothing, `go vet ./...` passes, `go test ./...` passes. `go test ./internal/tui/ -count=1` stays under 45 s.

## Decisions this plan makes (the spec left them open)

| # | Decision |
|---|---|
| 1 | The all-branches key is `ctrl+g`. It was the key of the old text graph, which also showed every branch. |
| 2 | "All branches" is `HEAD`, every local branch, every remote branch and every tag. The stash and other ref namespaces are left out. |
| 3 | Both views are in topological order (no parent before its children), as a graph needs. |
| 4 | Glyphs: `◯ │ ─ ╮ ╯`, and `┬ ┴ ┤ ├ ┼` for octopus merges and for a line that ends in a lane that goes on. A passing lane wins over a line that crosses it (`◯─│─┤`). |
| 5 | A lane takes the colour of its column: `GroupSession`, `GroupRun`, `GroupAgents`, `GroupUsage`, `GroupProject`, then again. |
| 6 | The graph column has one width for the whole list: the widest row, at most `max(3, (w-8)/3)` cells. A wider row is cut and ends with `…`. |
| 7 | Ref chips sit between the hash and the subject: `[*main]` the checked-out branch (`[*HEAD]` when detached), `[name]` a branch, `(name)` a tag. They take at most half of the room after the hash; the rest is counted as `+N`. |
| 8 | While a filter is set, the rows have no graph. |
| 9 | A history-rewriting key on a commit outside the current branch is refused with a notice, and those keys are left out of the footer, the help and the action menu for such a commit. |
| 10 | `enter` on a branch or tag opens its commits in the panel; it no longer moves the focus to the main pane. The open list is read again on every full refresh; when the branch or tag is gone it closes with a notice. |
| 11 | The tab bar of a panel is drawn only when it fits whole; otherwise the title names the active tab. |

### Changed during the build

The tasks below are kept as they were written. These points were decided later, after runs of the real program and the whole-phase review, and the code follows them:

- Chips (decision 7): the first chip is always shown, cut to the room when it must be; further chips take at most half of the room after the hash; the rest is counted as `+N`. At 80 columns a row has 11 cells after the hash, and the first rule dropped every ordinary branch name.
- The title says `5 Commits · all`, not `· all branches`: the long form was cut in the middle of a word in a 30-cell panel. The title names the view of the rows it holds; the footer names what `ctrl+g` will do.
- The refusal of decision 9 follows the rows on screen in both views, not the requested view. `git.FixupInto` and the rebase todo also refuse a commit that is not an ancestor of `HEAD` (`Repo.InHead`).
- After a move (`ctrl+j`, `ctrl+k`) the new hash of the commit is read from git and the cursor goes to it; a second move waits for the first.
- Git is asked for the full ref name of a branch or tag (`Branch.Ref`, `Tag.Ref`), for a tag too. Task 4 was planned without a change in `internal/git`; that was a defect of this plan.
- Commits copied in a branch's commit list are ordered by that list, so they are pasted oldest first.
- Inside a branch's commit list the custom-command context is `commits`, and `P` does nothing in a tag's list.
- File names in the file rows of a commit are sanitized.

## Review Focus

1. Many open branches in a narrow panel: ten lanes in a 30-cell side column. The row keeps its hash and subject, the graph is cut with `…`, nothing overflows. (Task 2 `TestDrawLanes`, Task 3 `TestCommitRowFits`.)
2. Octopus merges, criss-cross merges and a merge into a branch that is still open: no line ends in nothing and none starts from nothing. (Task 2 `TestLanesConnect`.)
3. A detached HEAD, a repository with no commit, an orphan branch, a stash: no error popup, and no stash commit in the graph. (Task 1 `TestLogGraphEdges`, Task 3 `TestGraphWithoutCommits`.)
4. A toggle while a load is in flight: the panel never shows the current-branch list under the title `all branches`. (Task 3 `TestStaleViewResultIsDropped`.)
5. A branch or tag that is moved or deleted while its commit list is open; a branch and a tag with the same name. (Task 4 `TestDrillReloadsAfterAChange`, `TestDrillSameNameBranchAndTag`.)

---

### Task 1: The graph log in `internal/git`

**Files:**
- Create: `internal/git/log.go`
- Modify: `internal/git/ops.go` (share the log format and the record parser with `Log`; `Log` keeps its behaviour)
- Test: `internal/git/log_test.go`

**Interfaces:**
- Consumes: `(*Repo).read`, `(*Repo).hasCommits`, `Commit`.
- Produces:

```go
// LogGraph returns up to limit commits (limit <= 0: all) in topological order:
// no parent before all of its children. ref is where the walk starts (HEAD when
// empty); all adds every branch, remote branch and tag. Refs holds full ref
// names, as Decorations reads them.
func (r *Repo) LogGraph(ref string, all bool, limit int) ([]Commit, error)

type RefKind int

const (
	RefBranch RefKind = iota // a local branch
	RefRemote                // a remote branch
	RefTag
	RefHead // a detached HEAD
)

// Ref is one decoration of a commit.
type Ref struct {
	Name    string
	Kind    RefKind
	Current bool // the checked-out branch, or the detached HEAD
}

// Decorations parses the Refs of a commit that LogGraph returned.
func Decorations(refs string) []Ref
```

- [x] **Step 1: Write the failing tests** in `internal/git/log_test.go`, with the helpers of `git_test.go` (`newRepo`, `write`, `commitAll`, `gitCmd`).

  Fixture `graphRepo(t) *Repo`: commits `A`, `B` on `main`; branch `feat` with `F1`; `C` on `main`; `git merge --no-ff -m M feat`; lightweight tag `v1` on `M`; annotated tag `v2` on `C`; `git update-ref refs/remotes/origin/main <C>` and `git symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/main`; a stash (change `A`'s file, `git stash`); branch `side` from `B` with `S`; back on `main`.

  `TestLogGraph`:
  - `LogGraph("", false, 0)`: the subjects are exactly the set `M F1 C B A`; every commit comes before each of its parents that is listed; the first is `M`.
  - `Decorations` of `M`'s `Refs` is `[{main RefBranch true} {v1 RefTag false}]`; of `C`'s: `[{v2 RefTag false} {origin/main RefRemote false}]`.
  - `LogGraph("", true, 0)`: the set is `M F1 C B A S`, parents after children, and no subject starts with `WIP on` or `index on`.
  - `LogGraph("", false, 2)` has 2 commits.
  - `LogGraph("refs/heads/side", false, 0)`: subjects `S B A`, in that order.

  `TestLogGraphEdges`:
  - a new repository with no commit: `LogGraph("", false, 0)` and `LogGraph("", true, 0)` both return no commit and no error;
  - in `graphRepo`, after `git checkout --orphan fresh`: `LogGraph("", false, 0)` returns none without error, and `LogGraph("", true, 0)` returns the six commits without error;
  - in `graphRepo`, after `git checkout --detach`: the first decoration of the first commit of `LogGraph("", false, 1)` is `{HEAD RefHead true}`.

  `TestDecorations`:
  - `"HEAD -> refs/heads/main, tag: refs/tags/v1, refs/remotes/origin/main, refs/remotes/origin/HEAD, refs/stash, refs/heads/feat"` gives `[{main RefBranch true} {feat RefBranch false} {v1 RefTag false} {origin/main RefRemote false}]`;
  - `"HEAD, refs/heads/x"` gives `[{HEAD RefHead true} {x RefBranch false}]`;
  - `""` gives none.

- [x] **Step 2: Run them to see them fail**

  Run: `go test ./internal/git/ -run 'TestLogGraph|TestDecorations'`
  Expected: build failure, `LogGraph` and `Decorations` undefined.

- [x] **Step 3: Implement `LogGraph` and `Decorations` in `internal/git/log.go`**

  - The command is `git log --topo-order --no-color --decorate=full --format=<the format of Log> [-n limit] <revisions> --`.
  - Revisions: `ref`, or `HEAD` when `ref` is empty and the repository has a commit on `HEAD`; with `all` also `--branches --remotes --tags`. With an empty `ref`, no commit on `HEAD` and `all` false, the result is `nil, nil` without running git.
  - `Log` and `LogGraph` share one format constant and one record parser, moved out of `Log`.
  - `Decorations`: entries are separated by `, `. `HEAD -> refs/heads/X` is `{X RefBranch true}`; `HEAD` alone is `{HEAD RefHead true}`; `tag: refs/tags/X` is `{X RefTag}`; `refs/heads/X` is `{X RefBranch}`; `refs/remotes/X` is `{X RefRemote}` unless `X` ends with `/HEAD`; every other entry is dropped. Order of the result: the current one, then local branches, tags, remote branches; git's order inside a kind.

- [x] **Step 4: Run the tests and the gate**

  Run: `go test ./internal/git/ -run 'TestLogGraph|TestDecorations' -v`, then the three gate commands.
  Expected: PASS.

---

### Task 2: The lane renderer

**Files:**
- Create: `internal/tui/lanes.go`
- Test: `internal/tui/lanes_test.go`

**Interfaces:**
- Consumes: `git.Commit` (`Hash`, `Parents`), the `ui.Group*` colours, `sDim`, `lenW`.
- Produces:

```go
// laneCell is one cell of the graph of a commit row: a glyph and the column of
// the lane that owns it, which gives its colour (-1 for a blank).
type laneCell struct {
	glyph string
	lane  int
}

// laneRow is the graph of one commit row; col is the column of the commit.
type laneRow struct {
	col   int
	cells []laneCell
}

// text is the row's glyphs as one string.
func (r laneRow) text() string

// buildLanes is the graph of commits, one row each. The commits must be in
// topological order: no parent before its children.
func buildLanes(commits []git.Commit) []laneRow

// lanesWidth is the width of the graph column of a list w cells wide: the
// widest row, at most max(3, (w-8)/3) cells; 0 without rows.
func lanesWidth(rows []laneRow, w int) int

// drawLanes draws r in exactly w cells, each cell in the colour of its lane:
// padded with spaces, or cut with a dim … in the last cell.
func drawLanes(r laneRow, w int) string
```

**The rule.** State: per column, the hash that column waits for, or free. Trailing free columns are dropped after every row. For each commit `c`, in order:

1. `before` is a copy of the columns.
2. `col` is the lowest column that waits for `c.Hash`; if none, the lowest free column; if none, a new column at the end.
3. `joins` are all other columns that wait for `c.Hash`. They end at this row.
4. Column `col` now waits for `c.Parents[0]`, or becomes free when `c` has no parent.
5. For each further parent `p` (one that repeats an earlier parent of `c` is skipped): when another column waits for `p`, that column is a `link` and goes on; otherwise `p` takes the lowest free column right of `col` that is not one of this row's joins, or a new column at the end: a `fork`.
6. The join columns become free. `after` is the columns now.

Drawing a row: columns `0..n-1`, where `n` covers `before`, `after` and `col`. A column is a glyph cell followed by a filler cell; the last column has no filler; trailing blanks are dropped. `E` is joins, links and forks together; `L` and `R` are the lowest and highest of `E` and `col`.

- The glyph at `col` is `◯`.
- The glyph at a column `x` of `E` follows four directions. Up: `before[x]` is taken. Down: `after[x]` is taken. Left: `x > col`, or `x > L`. Right: `x < col`, or `x < R`.

  | up | down | left | right | glyph |
  |---|---|---|---|---|
  | yes | | yes | | `╯` |
  | yes | | yes | yes | `┴` |
  | | yes | yes | | `╮` |
  | | yes | yes | yes | `┬` |
  | yes | yes | yes | | `┤` |
  | yes | yes | | yes | `├` |
  | yes | yes | yes | yes | `┼` |

- Any other column: `│` when a lane passes (taken before and after); else `─` when `L < x < R`; else a blank.
- The filler after column `x` is `─` when `L <= x < R`, else a blank.
- Owner of a cell: `◯`, `│` and the glyphs of the table belong to their own column. A `─` belongs to the column it leads to: right of `col`, the nearest column of `E` to its right; left of `col`, the nearest column of `E` at or left of it. A blank has owner -1.

Colours: `laneColors = {ui.GroupSession, ui.GroupRun, ui.GroupAgents, ui.GroupUsage, ui.GroupProject}`; a cell of owner `k` is drawn in `laneColors[k % 5]`. `drawLanes` renders neighbouring cells of one owner in one style call.

- [x] **Step 1: Write the failing tests** in `internal/tui/lanes_test.go`.

  A helper `hist(specs ...string) []git.Commit` reads `"M:C,F2"` as hash `M` with parents `C` and `F2` (`"A:"` has none).

  `TestBuildLanes`, a table. For each case, `text()` of every row equals `rows`, and the owners of its cells, written as one digit per cell with `.` for -1, equal `owners`:

  | case | history | rows | owners |
  |---|---|---|---|
  | linear | `C:B B:A A:` | `◯` `◯` `◯` | `0` `0` `0` |
  | branch | `C1:P C2:P P:R R:` | `◯` `│ ◯` `◯─╯` `◯` | `0` `0.1` `011` `0` |
  | merge | `M:C,F2 F2:F1 F1:B C:B B:A A:` | `◯─╮` `│ ◯` `│ ◯` `◯ │` `◯─╯` `◯` | `011` `0.1` `0.1` `0.1` `011` `0` |
  | all branches | `M:C,F2 F2:F1 F1:B C:B S:B B:A A:` | `◯─╮` `│ ◯` `│ ◯` `◯ │` `│ │ ◯` `◯─┴─╯` `◯` | `011` `0.1` `0.1` `0.1` `0.1.2` `01122` `0` |
  | octopus | `O:P1,P2,P3 P1:R P2:R P3:R R:` | `◯─┬─╮` `◯ │ │` `│ ◯ │` `│ │ ◯` `◯─┴─╯` | `01122` `0.1.2` `0.1.2` `0.1.2` `01122` |
  | crossing | `T1:X T2:Y T3:Z X:W,Z Y:W Z:W W:` | `◯` `│ ◯` `│ │ ◯` `◯─│─┤` `│ ◯ │` `│ │ ◯` `◯─┴─╯` | `0` `0.1` `0.1.2` `02122` `0.1.2` `0.1.2` `01122` |
  | link to the left | `A1:X M2:Y,X X:R Y:R R:` | `◯` `├─◯` `◯ │` `│ ◯` `◯─╯` | `0` `001` `0.1` `0.1` `011` |
  | link to the right | `T1:X T2:Y X:R,Y Y:R R:` | `◯` `│ ◯` `◯─┤` `│ ◯` `◯─╯` | `0` `0.1` `011` `0.1` `011` |
  | two roots | `A2:A1 B2:B1 A1: B1: T:U` | `◯` `│ ◯` `◯ │` `  ◯` `◯` | `0` `0.1` `0.1` `..1` `0` |
  | cut by the limit | `C:B D:E B:A` | `◯` `│ ◯` `◯ │` | `0` `0.1` `0.1` |
  | join then fork | `K1:M K2:M M:P,Q Q:P P:` | `◯` `│ ◯` `◯─┴─╮` `│   ◯` `◯───╯` | `0` `0.1` `01122` `0...2` `02222` |
  | repeated parent | `M:P,P P:` | `◯` `◯` | `0` `0` |

  Also: `buildLanes(nil)` has no rows, and in every case `cells[2*col].glyph == "◯"`.

  `TestLanesConnect`: 300 random histories from `rand.New(rand.NewSource(seed))`, seeds 0 to 299: 1 to 40 commits `h0..`, commit `i` has 0 to 3 distinct parents picked among `h(i+1)..h(n+2)` (so some parents are not listed), the last commit has none. For every pair of rows `i`, `i+1` and every column `x`, these two are equal:
  - a line leaves row `i` downwards at `x`: its glyph at cell `2x` is one of `│ ╮ ┬ ┤ ├ ┼`, or `x` is the commit's column and the commit has a parent;
  - a line arrives in row `i+1` from above at `x`: its glyph at cell `2x` is one of `│ ╯ ┴ ┤ ├ ┼`, or `x` is the commit's column and an earlier commit names it as a parent.

  And for every row: exactly one `◯`, no trailing blank, a blank cell has owner -1 and no other cell has.

  `TestDrawLanes` (rows of the `all branches` case):
  - `lanesWidth(rows, 40)` is 5; `lanesWidth(rows, 14)` is 3; `lanesWidth(nil, 40)` is 0; for a linear history it is 1;
  - `ansi.Strip(drawLanes(rows[5], 5))` is `◯─┴─╯`; at width 3 it is `◯─…`; `ansi.Strip(drawLanes(rows[0], 5))` is `◯─╮` followed by two spaces; `drawLanes(rows[0], 0)` is empty;
  - for widths 1 to 8, `lenW(drawLanes(r, w)) == w` for every row;
  - ten lanes: a history of ten tips `t0:p0 … t9:p9`; `lanesWidth` at `w` 25 is 5, and the last row drawn at 5 cells ends with `…`.

- [x] **Step 2: Run them to see them fail**

  Run: `go test ./internal/tui/ -run 'TestBuildLanes|TestLanesConnect|TestDrawLanes'`
  Expected: build failure, `buildLanes` undefined.

- [x] **Step 3: Implement `internal/tui/lanes.go`** by the rule above.

- [x] **Step 4: Run the tests and the gate**

  Run: `go test ./internal/tui/ -run 'TestBuildLanes|TestLanesConnect|TestDrawLanes' -v`, then the three gate commands.
  Expected: PASS.

---

### Task 3: The Commits panel: graph rows, all branches, refused rewrites

**Files:**
- Create: `internal/tui/commit_rows.go`, `internal/tui/commits_graph_test.go`
- Modify: `internal/tui/commits.go`, `internal/tui/model.go` (`dataMsg`, `loadCmd`, `applyData`), `internal/tui/view.go` (`panelTitle`, `panelSummary`), `internal/tui/mainview.go` (`wantCommit`), `internal/tui/keys.go` (`bindings`), `internal/git/ops.go` and `internal/git/git_test.go` (remove `GraphLog` and its assertion)

**Interfaces:**
- Consumes: `(*Repo).LogGraph`, `git.Decorations` (Task 1); `buildLanes`, `lanesWidth`, `drawLanes` (Task 2).
- Produces:

```go
// commitLimit is how many commits a list reads.
const commitLimit = 300

// commitRows are the list rows of commits at w cells: graph, clipboard mark,
// short hash, ref chips, subject. lanes is buildLanes(commits); without one
// row per commit the rows have no graph.
func (m *Model) commitRows(commits []git.Commit, lanes []laneRow, w int) []item

// commitFileItems are the rows of the files of one commit.
func commitFileItems(sub *commitSub) []item

// historyOf is the set of listed commits in the history of head: head, and
// every listed commit reached from it through parents.
func historyOf(commits []git.Commit, head string) map[string]bool
```

  `commitsPanel` loses `graph` and gains `lanes []laneRow`, `all bool` and `inHead map[string]bool`. `dataMsg` gains `all bool`.

**The row** in `w` cells, left to right:

1. With a graph: `drawLanes(lanes[i], lanesWidth(lanes, w))` and a space.
2. While the clipboard holds a commit: `+ ` in `sGreen` for a copied commit, two spaces for the others (as today).
3. The short hash in `sYellow`, and a space.
4. The chips of `git.Decorations(c.Refs)`, in that order. A name is `oneLine(sanitizeText(name))`, cut to 20 cells with `…`. Form and style: `[*name]` for the current one, bold in `ui.GroupProject`; `[name]` for a local branch in `ui.GroupProject`; `(name)` for a tag in `sYellow`; `[name]` for a remote branch in `sDim`. `room` is `w` less the cells of parts 1 to 3; the chips may take `room/2` cells, one space between two. Chips are taken in order while they fit; the first that does not fit ends them. When chips are left out and ` +N` (N of them, in `sDim`) still fits in `room/2`, it is added. Chips are followed by a space.
5. The subject, `oneLine(sanitizeText(c.Subject))`, cut with `…` to the cells that are left; dropped when none is left.

`key` is the hash. `plain` is the mark, the short hash, a space, the subject, then a space and the uncut name of every decoration.

**Behaviour.**

- `commitItems(w)`: the file rows when a commit is open; else `commitRows` with the panel's lanes, or without a graph while the list has a filter.
- `loadCmd` captures `m.commits.all`, reads `repo.LogGraph("", all, commitLimit)` and puts `all` in the message.
- `applyData`: a full result whose `all` is not the panel's `all` is dropped, and `loadCmd(true)` is returned. When commits are stored, `lanes` and `inHead` (from `d.headHash`) are stored with them.
- `ctrl+g` at the commit list flips `m.commits.all` and returns `m.loadCmd(true)`. The selection is kept by hash.
- The title is `5 Commits · all branches` while `all` is on. Nothing names the old graph any more.
- The summary of the collapsed title row is the short hash of the commit `m.headHash`: the `Short` of the listed commit with that hash, else `shortHash(m.headHash)`, else nothing.
- In the all-branches view, the keys `s f d r ctrl+j ctrl+k e F i A` on a selected commit that is not in `inHead` do nothing but `m.say(ui.ResultInfo, c.Short+" is not in the history of "+m.branchName())`. In the current-branch view the check does not run.
- `bindings()` of the commit list: `enter files`, then `ctrl+g all branches` (`ctrl+g current branch` while `all` is on), then the keys of today in today's order without the old `ctrl+g`. For a selected commit outside `inHead` in the all-branches view the list is only `enter files`, the toggle, `g reset`, `C copy`, `V paste`, `t revert`, `esc clear copied`.
- Removed: `commitsPanel.graph`, the graph branch of `wantCommit`, `(*Repo).GraphLog` and its assertion in `TestCommitAmendLog`.

- [x] **Step 1: Write the failing tests** in `internal/tui/commits_graph_test.go`.

  Fixture `graphModel(t) *Model`: `newTestModel(t, nil)` (one commit, `init`), then with `commitFile` and `gitIn`: `B` on `main`; `git checkout -q -b feat`, `F1`; `git checkout -q main`, `C`; `git merge -q --no-ff -m M feat`; `git tag v1`; `git checkout -q -b side HEAD~2`, `S`; `git checkout -q main`; `press(m, "R")`. Helpers: `rowOf(m, subject string) string` is the stripped `styled` of the row of `m.items(pCommits, 60)` whose commit has that subject (empty when there is none); `shortOf(m, subject)` its short hash.

  `TestCommitRowsShowTheGraph`: `rowOf(M)` is exactly `◯─╮ <short> [*main] (v1) M`; `rowOf(F1)` is `│ ◯ <short> [feat] F1`; `rowOf(C)` starts with `◯ │ `; `rowOf(B)` starts with `◯─╯ `; `rowOf(init)` starts with `◯   `; `rowOf(S)` is empty. With the panel focused at 120x40 the view holds `◯─╮` and no `all branches`.

  `TestAllBranchesToggle`: `press(m, pk(pCommits), "ctrl+g")`: `m.commits.all`; the view holds `5 Commits · all branches`; `rowOf(S)` holds `◯` and `[side]`; the footer (last line of the view) holds `current branch`; resized to 80x24 with Files focused, the view holds `pn(pCommits) + " · " + shortOf(M)`. Back at 120x40, `press(m, pk(pCommits), "ctrl+g")` again: `rowOf(S)` is empty and the footer holds `all branches`.

  `TestRewriteRefusedOutsideTheCurrentBranch`: all-branches view, `selectCommit(t, m, "S")`. For each key of `s f d r ctrl+j ctrl+k e F i A`: after `press`, `m.popup == nil`, `m.todo == nil`, the stripped notice line (`m.noticeLine()`) holds `is not in the history of main`, and `git log --all --format=%H` of the repository is what it was before. Then `C` copies it (`len(m.clip) == 1`), `g` opens a menu popup (`esc`), `enter` opens its files (`m.commits.sub != nil`, `esc`). Then `selectCommit(t, m, "C")`, `r`: the reword popup opens.

  `TestRewriteKeysHiddenOutsideTheCurrentBranch`: all-branches view. With `S` selected, the keys of `m.bindings()` are exactly `enter ctrl+g g C V t esc`. With `C` selected they include `r`, `s` and `i`. In the current-branch view they include `r`, and the toggle's text is `all branches`.

  `TestStaleViewResultIsDropped`: `msg := m.loadCmd(true)()`; `m.commits.all = true`; `pump(m, msg)`: `m.commits.all` is still true and `rowOf(S)` is not empty.

  `TestFilterHidesTheGraph`: `press(m, pk(pCommits), "/")`, `typeText(m, "init")`, `press(m, "enter")` (a filter of hex letters could match a hash): one row, it holds `init` and no `◯`. Clearing the filter (`m.commits.list.filter = ""`) brings `◯` back.

  `TestHistoryOf`: on `hist("M:C,F2", "F2:F1", "F1:B", "C:B", "S:B", "B:A", "A:")` with head `M` the set is `M F2 F1 C B A`; with head `S` it is `S B A`; with head `""` or an unlisted hash it is empty.

  `TestCommitRowFits`: a hand-made commit `{Hash: "h0", Short: "abc1234", Subject: strings.Repeat("word ", 20), Refs: "HEAD -> refs/heads/main, refs/heads/a-very-long-branch-name-that-goes-on, tag: refs/tags/v1, refs/remotes/origin/main"}` with `buildLanes` of it. For `w` in 25, 30, 36, 60, 120: `lenW(styled) <= w` and the stripped row ends with `…`. At 36 the row holds `[*main] +3`. At 120 it holds `[*main]`, `(v1)`, `[origin/main]` and a chip that starts with `[a-very-long-branch` and ends with `…]`, at most 22 cells wide. Then ten tips (`hist("t0:p0", … "t9:p9")`, subjects `s0..s9`) at `w` 25: every row is at most 25 cells, holds its short hash, and the last row's graph ends with `…`.

  `TestHostileSubjectIsSanitized`: a hand-made commit with subject `"\x1b[31mred\x1b]0;title\x07 end"` and refs `"refs/heads/ok"`: the `styled` row holds none of `"\x1b[31m"`, `"\x1b]0;"` and `"\x07"`, and holds `red` and `end`.

  `TestGraphWithoutCommits`: a model on a repository made with `git init` only (as `startup_test.go` builds a model by hand: `New`, a window size, `drain(m, m.startup())`): `press(m, pk(pCommits), "ctrl+g")`: no popup, no rows, the view holds `no commits`. In `graphModel`, after `gitIn(... "checkout", "-q", "--detach")` and `R`: `rowOf(M)` holds `[*HEAD]`.

- [x] **Step 2: Run them to see them fail**

  Run: `go test ./internal/tui/ -run 'TestCommitRows|TestAllBranches|TestRewrite|TestStaleView|TestFilterHides|TestHistoryOf|TestCommitRowFits|TestHostileSubject|TestGraphWithout'`
  Expected: build failure (`commitRows`, `historyOf` undefined).

- [x] **Step 3: Implement** the row builder in `commit_rows.go`, then the panel changes listed under Behaviour.

- [x] **Step 4: Run the tests, the package and the gate**

  Run: the command of Step 2 with `-v`; `go test ./internal/tui/ -count=1` (note the time); the three gate commands.
  Expected: PASS. The tests that existed before (`TestCherryPickClipboard`, `TestTitleRows`, the size matrix) pass without a change to their assertions.

---

### Task 4: Drill-down on branches and tags, and a tab bar that fits

**Files:**
- Create: `internal/tui/branch_drill.go`, `internal/tui/branch_drill_test.go`
- Modify: `internal/tui/branches.go`, `internal/tui/tags.go`, `internal/tui/model.go` (the message, `listOf`, `applyData`, the `commitFilesMsg` handler), `internal/tui/view.go` (`panelTabs`, `panelTitle`, `emptyText`), `internal/tui/mainview.go` (`want`), `internal/tui/keys.go` (`bindings`), `internal/tui/layout_view_test.go` (two states in the size checks)

**Interfaces:**
- Consumes: `(*Repo).LogGraph` (Task 1); `buildLanes` (Task 2); `commitRows`, `commitFileItems`, `commitLimit`, `commitSub`, `m.inClip`, `m.clipAdd` (Task 3).
- Produces:

```go
// branchDrill is the commit list of one branch or tag, opened with enter in
// the Branches panel.
type branchDrill struct {
	name    string       // as the title shows it
	ref     string       // what git is asked for: a full ref name, or the commit of a tag
	commits []git.Commit
	lanes   []laneRow
	list    list
	sub     *commitSub // the files of one commit
}

// branchLogMsg is the log read for an open branchDrill.
type branchLogMsg struct {
	ref     string
	commits []git.Commit
	err     error
}

// branchRef is the full ref name of b.
func branchRef(b git.Branch) string

// tabsWidth is the width of a panel's tab bar.
func tabsWidth(tabs []string) int
```

  `branchesPanel` gains `drill *branchDrill`. `panelTabs` becomes `panelTabs(id panelID, w, h int)`.

**Behaviour.**

- `enter` on a branch of the Local or Remotes tab, or on a tag, opens a drill and returns its load. The ref is `refs/heads/<Name>`, `refs/remotes/<Name>`, or the tag's commit hash; the name is the branch or tag name. The load is `repo.LogGraph(ref, false, commitLimit)`.
- `branchLogMsg` for the open drill (same `ref`): with an error the drill closes and `m.say(ui.ResultError, name+": "+firstLine(err.Error()))`; else the commits and their lanes are stored. A message for another ref is dropped.
- Every full `dataMsg` that is stored also returns the drill's load while a drill is open.
- Rows: `commitRows` of the drill (without a graph while its list has a filter); with a commit open, `commitFileItems`. `listOf(pBranches)` is the list of the level shown.
- Keys in a drill, before the keys of the tab:
  - commit level: the list keys; `enter` opens the files of the selected commit (the load and the message of the Commits panel; the handler also serves the drill); `C` copies the commit or takes it back, as in Commits; `esc` closes the drill and leaves the cursor of the branch list where it was; `[` and `]` do nothing;
  - file level: the list keys; `enter` gives the focus to the main pane; `esc` goes back to the commits;
  - every other key is not handled by the panel, so the keys of a branch (`space`, `n`, `d`, `M`, `r`, `u`) do nothing there and `R` is the global refresh.
- Main pane: for a selected commit of the drill, what the Commits panel shows for a commit; for a selected file, that file's diff in that commit. Without a drill, the log of the selected branch is read with `branchRef(b)`.
- Title: `4 Branches › <name>`, and `4 Branches › <name> › <short hash>` with a commit open; the name is `truncateOneLine(oneLine(sanitizeText(name)), 24)`. In a drill there is no tab bar and the title does not name the tab. Empty text: `no commits`, and `no files` at the file level.
- `bindings()`: `enter commits` replaces `enter log` (Local, Remotes) and `enter scroll` (Tags). In a drill: `enter files`, `C copy`, `esc back`; at the file level `enter scroll diff`, `esc back`.
- `panelTabs` returns no tabs when `tabsWidth(tabs) > w-4`. `tabsWidth` is the sum over the tabs of their width plus 2, plus one cell between two tabs.

- [x] **Step 1: Write the failing tests** in `internal/tui/branch_drill_test.go`, on `graphModel` (Task 3). Helpers: `selBranchRow(m, key)` sets `m.branches.list.key` and calls `m.syncLists()`; `drillSubjects(m)` are the subjects of `m.branches.drill.commits`.

  `TestBranchDrillDown`: `press(m, pk(pBranches))`, select `feat`, `enter`: a drill is open with subjects `F1 B init`; the view holds `4 Branches › feat` and not `Remotes`; the footer holds `files` and `copy`; the main pane title is `Commit <short of F1>`. `enter`: the rows are the files of `F1` (its file name), the view holds `› feat › <short of F1>`. `enter`: `m.mainFocus`. `esc`, `esc`: commit level. `esc`: no drill, and `m.branches.list.key == "feat"`.

  `TestTagDrillDown`: `]`, `]`, `enter` on `v1`: subjects start with `M`, the view holds `4 Branches › v1`.

  `TestRemoteBranchDrillDown`: `git update-ref refs/remotes/origin/feat <hash of F1>`, `R`, `]`, `enter` on `origin/feat`: subjects `F1 B init`.

  `TestDrillIsReadOnly`: drill into `side`. For each key of `" "`, `n`, `d`, `M`, `r`, `u`, `s`, `e`, `i`, `A`, `V`, `t`, `g`, `[`, `]`: no popup, no todo, the drill is still open on `side`, and `git log --all --format=%H` and `git branch --list` print what they printed before. `R`: no popup (it refreshes; it does not rename). `C` on `S`: `len(m.clip) == 1` and the row of `S` has the `+ ` mark. `press(m, pk(pCommits), "V", "y")`: the first subject of `main` is `S`.

  `TestDrillReloadsAfterAChange`: drill into `side`; `git branch -f side <hash of C>`; `R`: the subjects start with `C`. `git branch -D side`; `R`: no drill, and the notice line holds `side`.

  `TestDrillSameNameBranchAndTag`: `git branch v1 <hash of B>`, `R`. In the Local tab, `enter` on `v1`: subjects `B init`. `esc`, `]`, `]`, `enter` on the tag `v1`: subjects start with `M`. With the branch `v1` selected and no drill, after an update the text of the loaded main pane sections holds `" B ("` and not `" M ("`.

  `TestDrillFilter`: in the drill of `feat`, `/`, `typeText(m, "init")`, `enter`: one row, without `◯`.

  `TestBranchTabsFitOrGo`: for every width `W` from 30 to 56, `box := ansi.Strip(m.panelBox(panelRect{id: pBranches, rect: rect{w: W, h: 12}}))`: either all of `Local`, `Remotes`, `Tags` and `Worktrees` are in it and its tab row holds no `…`, or `Remotes` is not in it and its first line holds `· Local`. At 56 the first holds; at 30 the second.

  In `layout_view_test.go`, `TestResizeKeepsModalUsable` gets two more states that are checked over the same sizes: `"branch drill"` (`pk(pBranches)`, `enter`; open while `m.branches.drill != nil`) and `"branch drill files"` (`pk(pBranches)`, `enter`, `enter`; open while `m.branches.drill != nil && m.branches.drill.sub != nil`).

- [x] **Step 2: Run them to see them fail**

  Run: `go test ./internal/tui/ -run 'TestBranchDrill|TestTagDrill|TestRemoteBranchDrill|TestDrill|TestBranchTabs|TestResizeKeepsModalUsable'`
  Expected: build failure (`branchDrill` undefined).

- [x] **Step 3: Implement** `branch_drill.go` and the changes listed under Behaviour.

- [x] **Step 4: Run the tests, the package and the gate**

  Run: the command of Step 2 with `-v`; `go test ./internal/tui/ -count=1` (note the time); the three gate commands.
  Expected: PASS.

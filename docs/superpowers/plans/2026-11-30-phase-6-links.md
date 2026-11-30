# Phase 6: Links Between Agent Steps and Git Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A changed file and a commit show which agent step made them, and one key jumps between the step and the file or commit, in both directions.

**Architecture:** The session sources record where a tool result starts inside a step's text, so the commit line git printed can be read from the output of a `git commit` command and from nowhere else. `internal/tui` keeps one small index per tracked session (its latest successful edit per path, its commit lines), merges them into the marks of the open worktree, and resolves short hashes through git off the UI goroutine. The marks are drawn at the right edge of file rows and commit rows; `Y` follows a mark and goes back from a step.

**Tech Stack:** Go 1.26, Bubble Tea v1, Lip Gloss, the `git` command line.

**Spec:** `docs/superpowers/specs/2026-11-30-one-workspace-design.md`, sections 6 (Files panel), 8 (Commits panel, the mark), 9 (the link between nodes and git), Anti-goals and Known limits.

## Global Constraints

- No new dependency, config key or command line flag.
- Only files under `internal/agent`, `internal/git` and `internal/tui` change.
- A mark is never a guess. A file mark comes from a recorded edit, write or patch step on that path. A commit mark comes from a commit line in the recorded output of a command that ran `git commit`, and only when its hash resolves to exactly one commit of the repository. Nothing is matched by author, and no step is matched to a commit by time.
- Nothing starts, schedules or talks to an agent, and no new agent file is read: the sources record one more number from data they already read. No test starts an agent CLI or reads the real `~/.claude`, `~/.codex` or opencode directories; tests use fixtures in temporary directories, `fakeSource` and temporary repositories.
- No git action is cut and no existing key changes its meaning.
- Colours, the runner glyphs and the logo are unchanged.
- No row is wider than the room it is given; a name or subject that is cut ends with `…`.
- Text from a session or from git that reaches a row or the notice line goes through `oneLine(sanitizeText(...))`.
- The work that grows with the size of a session is done only for the session whose snapshot changed.
- No worker runs a git command that changes this repository (`git add`, `commit`, `stash`, `checkout`, `reset`, `rm`). Tests create their own temporary repositories.
- Nothing written (comments, test names, messages, reports) names an AI tool or model as its author.
- Style of each package: a short doc comment on every function and type; tui tests name panels through `pk` and `pn` and reuse one model where the state allows.
- A task ends with all three clean from the repository root: `gofmt -l ./cmd ./internal` prints nothing, `go vet ./...` passes, `go test ./...` passes. `go test ./internal/tui/ -count=1` stays under 45 s (it takes 26 s now).

## Decisions this plan makes (the spec left them open)

| # | Decision |
|---|---|
| 1 | The jump key is `Y`. Neither lazygit nor this program binds it in any panel; every lowercase letter is taken by one of the two. |
| 2 | The commit-line parsing lives in `internal/agent` (`CommitHashes`). The sources record where the tool result starts (`Activity.OutAt`), so the command and its output are told apart exactly. |
| 3 | A file mark is the latest step with state done among the edit and write steps on that path, by the time the step recorded. The path is taken relative to the open worktree; a path outside it gives no mark. |
| 4 | Short hashes are resolved with one `git cat-file --batch-check` per batch, off the UI goroutine. A hash that does not resolve is remembered as such and not asked again. |
| 5 | The mark is the runner glyph for a session's own step and `◈` for a subagent's, in the runner's colour, at the right edge of the row. On a commit row the subject gives way to it. |
| 6 | A jump lands or says why not in the notice line; the focus then stays. The footer lists `Y` only when it lands. |
| 7 | A jump into Files opens the folders above the file and clears the filter of the list. A jump into Commits clears its filter and closes an open file list. |
| 8 | Marks come from tracked sessions (live, unfolded or selected) and go when a session is no longer tracked. |
| 9 | `Y` also works on a marked commit inside a branch's commit list, and on a row of the Files tab of a node. |

### Changed during the build

The tasks below are kept as they were written. These points were decided later, after two independent reviews and runs of the real program, and the code follows them:

- Decision 3 is replaced. The latest successful edit of a path is only the candidate. The file gets the mark when the uncommitted change holds text of that step: a line of its new text, trimmed, that occurs in the working file and nowhere in the file at `HEAD`, or the mirror for text it removed; a step with no text marks a file that `HEAD` has and the working tree has not. The proof is read in a command (`git cat-file --filters <the HEAD hash>:<path>` and the file) and remembered per step, `HEAD` and file state. The first rule marked a change made by hand after the agent's edit had been committed.
- "Latest" is the time the step finished, not the time it was asked for.
- A relative path is taken from the directory the session file records for its step (`Activity.Dir`), never from the session's directory. A codex patch run through a shell call in a subdirectory would otherwise have marked the file of the same name in the root. Without a recorded directory the step gives no mark and no jump.
- `ResolveCommits` keeps an answer only when the full hash starts with the short one. A hash that did not resolve is asked again after `R` and after a fetch, pull or push.
- The jump from a step needs a done step with a path; the recorded path decides, whatever worktree the session belongs to; a commit that is an ancestor of `HEAD` but not listed is told so. Git is asked for that only when `Y` is pressed.
- Task 2's fixture gives its steps the texts of what the files really hold, since a mark now needs them.

## Review Focus

1. A command whose own text holds a line that looks like a commit line (a heredoc message that quotes `[main abc1234] …`), and a command that is not `git commit` whose output holds one: no mark. (Task 1 `TestCommitHashes`.)
2. An output cut at the cap before the commit line, a quiet commit, a command that still runs, a hash that is not in this repository: no mark and no error. (Task 1 `TestCommitHashes`, Task 2 `TestCommitMarks`.)
3. Paths: absolute, relative to the session's directory, with `..`, outside the worktree, the same relative path in another worktree, a file in a folder. (Task 2 `TestRepoPath`, `TestFileMarksOnlyFromTheOpenWorktree`.)
4. A long session: the scan of a session runs again only when its snapshot changed, not for every poll of every session. (Task 2 `TestScanOnlyWhenChanged`.)
5. A jump whose target is gone or hidden: the file was committed meanwhile, lies in a folded folder or is filtered out; the commit is on another branch; the hash is not a commit. (Task 3 `TestJumpFromAStepToItsFile`, `TestJumpThatCanNotLand`.)

---

### Task 1: The recorded data: where the output starts, the commit lines, exact hashes

**Files:**
- Create: `internal/agent/commit.go`, `internal/agent/commit_test.go`
- Modify: `internal/agent/agent.go` (`Activity`), `internal/agent/claude/stream.go` (`finishTool`), `internal/agent/codex/stream.go` (`finish`), `internal/agent/opencode/tracker.go` (`addTool`), `internal/git/log.go`
- Test: the tracker tests of the three sources (`claude_test.go`, `codex_test.go`, `opencode_test.go`), `internal/git/log_test.go`

**Interfaces:**
- Consumes: `agent.Activity`, `agent.KindCommand`; `(*git.Repo).execEnv` (it takes the text for standard input).
- Produces:

```go
// in agent.Activity:
OutAt int // where the tool result starts in Detail; 0 while there is none

// CommitHashes are the abbreviated hashes of the commits a command step made:
// the commit lines ("[main eb3ae7a] subject") in the recorded output of a
// command that ran git commit, in order, each once. None for any other step.
func CommitHashes(a Activity) []string

// ResolveCommits maps each abbreviated hash to the full hash of the one commit
// it names. A hash that names no commit, or more than one object, is left out.
func (r *Repo) ResolveCommits(short []string) (map[string]string, error)
```

**Rules.**

- `OutAt`: each source sets it at the moment it appends a tool result to `Detail` (`Detail + "\n\n" + result`): the index of the first byte of the result in the final `Detail`. It stays 0 when no result was appended or when the cap cut `Detail` before that index. In the codex source a result that replaces an earlier one sets it again. In the opencode source `Detail` is trimmed after the join; `OutAt` is the index in the trimmed text.
- `CommitHashes`: none unless `a.Kind == KindCommand` and `a.OutAt > 0` and `a.OutAt <= len(a.Detail)`. The command is `a.Detail[:a.OutAt]`, the output `a.Detail[a.OutAt:]`. The command must match `(?m)\bgit\b[^\n]*\bcommit\b`. Each match of `(?m)^\[[^\n]*? ([0-9a-f]{7,40})\](?: |$)` in the output gives one hash.
- `ResolveCommits`: nothing is run for an empty list. Otherwise one `git cat-file --batch-check` with one line `<hash>^{commit}` per hash on standard input; the answers come in the same order; an answer whose second field is `commit` gives the full hash (its first field). Only strings that match `^[0-9a-f]{4,40}$` are asked.

- [x] **Step 1: Write the failing tests**

  `internal/agent/commit_test.go`, `TestCommitHashes`, a table. `cmd(command, output string) Activity` builds `{Kind: KindCommand, State: StateDone, Detail: command + "\n\n" + output, OutAt: len(command) + 2}`.

  | case | command | output | hashes |
  |---|---|---|---|
  | plain | `git commit -m "x"` | `[main eb3ae7a] x\n 1 file changed, 1 insertion(+)` | `eb3ae7a` |
  | root commit | `git add -A && git commit -m first` | `[main (root-commit) d4cd0a3] first` | `d4cd0a3` |
  | branch with a slash | `git commit -m third` | `[feat/x-y 17fef0c] third` | `17fef0c` |
  | detached | `git commit -m fourth` | `[detached HEAD 9aa817c] fourth` | `9aa817c` |
  | brackets in the subject | `git commit -m "fix [JIRA-1] thing"` | `[main 2ed6536] fix [JIRA-1] thing` | `2ed6536` |
  | two commits | `git commit -m a && git commit --amend -m b` | `[main 1111111] a\n 1 file changed\n[main 2222222] b` | `1111111 2222222` |
  | git with options | `git -C sub -c user.name=x commit -m y` | `[main abcdef1] y` | `abcdef1` |
  | output after other text | `git commit -m z` | `Exit code: 0\nOutput:\n[main abc1234] z` | `abc1234` |
  | a long hash | `git commit -m z` | `[main 0123456789abcdef0123456789abcdef01234567] z` | that hash |
  | quoted in the message | `git commit -F - <<'EOF'\nfix\n\n[main abc1234] was wrong\nEOF` | `[main def5678] fix` | `def5678` |
  | not git commit | `echo "[main abc1234] x"` | `[main abc1234] x` | none |
  | cherry-pick | `git cherry-pick 17fef0c` | `[main 3827607] third` | none |
  | quiet | `git commit -q -m x` | `` (empty, and `OutAt` 0) | none |
  | no commit line | `git commit -m x` | `nothing to commit, working tree clean` | none |
  | line does not start it | `git commit -m x` | `created [main abc1234] x` | none |
  | too short a hash | `git commit -m x` | `[main abc12] x` | none |

  Also: a step that still runs (`Detail` is the command, `OutAt` 0), an edit step with the same `Detail`, an `OutAt` larger than `len(Detail)`, and an empty `Activity` all give none.

  Each source: in its tracker test, for a command step whose fixture has a result, `a.Detail[a.OutAt:]` is exactly the result text of the fixture and `a.Detail[:a.OutAt]` ends with `"\n\n"`; for a step without a result `OutAt` is 0. Where a fixture has no command step with a result, one is added to it: the command `git commit -m "x"` with the output `[main eb3ae7a] x`, and `agent.CommitHashes` of that step is `[eb3ae7a]`. For the codex source also: a call whose result arrives twice (the event text, then the output item) has `OutAt` at the start of the text that stays.

  `internal/git/log_test.go`, `TestResolveCommits` (in `graphRepo`): the short hash of `HEAD` (`git rev-parse --short HEAD`) maps to its full hash; a full hash maps to itself; `deadbee` and `zz` are absent; the first 7 characters of a tree's hash (`git rev-parse HEAD^{tree}`) are absent; `ResolveCommits(nil)` is an empty map without error.

- [x] **Step 2: Run them to see them fail**

  Run: `go test ./internal/agent/... ./internal/git/ -run 'TestCommitHashes|TestTrackerSnapshot|TestResolveCommits'`
  Expected: build failure (`OutAt`, `CommitHashes`, `ResolveCommits` undefined).

- [x] **Step 3: Implement** the field, its three writers, `CommitHashes` and `ResolveCommits`.

- [x] **Step 4: Run the tests and the gate**

  Run: `go test ./internal/agent/... ./internal/git/ -count=1`, then the three gate commands.
  Expected: PASS, with the existing tests of the sources unchanged.

---

### Task 2: The marks on file rows and commit rows

**Files:**
- Create: `internal/tui/links.go`, `internal/tui/links_test.go`
- Modify: `internal/tui/model.go` (the fields, the message, `applyAgent`, `applySessions`, `switchRepo`), `internal/tui/agents.go` (`syncAgents`), `internal/tui/files.go` (`filesItems`), `internal/tui/commit_rows.go` (`commitRows`)

**Interfaces:**
- Consumes: `agent.CommitHashes`, `(*git.Repo).ResolveCommits` (Task 1); `buildNodes`, `wnode`, `rootID`, `m.sessionHome`, `runnerGlyph`, `runnerColor`, `splitRow`.
- Produces:

```go
// stepRef names the step a mark points to.
type stepRef struct {
	sid, node, act string    // the session, the node (rootID or a subagent), the step
	runner         string    // the runner of the session
	sub            bool      // a subagent's step
	at             time.Time // when the step ran
}

// sessionLinks is what one session recorded: its latest successful edit per
// path of the worktree, and the step of each commit line.
type sessionLinks struct {
	files   map[string]stepRef // by path relative to the worktree, slash separated
	commits map[string]stepRef // by abbreviated hash
}

// links are the marks on screen.
type links struct {
	files   map[string]stepRef // by path in the open worktree
	commits map[string]stepRef // by full commit hash
}

// repoPath is file as a slash-separated path relative to repoDir; a relative
// file is taken from cwd (from repoDir when cwd is empty). ok is false for an
// empty path, for repoDir itself and for a path outside repoDir.
func repoPath(file, cwd, repoDir string) (path string, ok bool)

// scanLinks reads the links of one session from its snapshot.
func scanLinks(snap agent.Snapshot, nodes []wnode, repoDir string) sessionLinks

// relink rebuilds the marks from the scans of the tracked sessions and returns
// the command that resolves the hashes it does not know yet, or nil.
func (m *Model) relink() tea.Cmd

// markOf is the mark of a step: the runner glyph, or ◈ for a subagent's step,
// in the runner's colour.
func markOf(r stepRef) string
```

  `Model` gains `links links`, `scans map[string]sessionLinks` (by session id), `hashes map[string]string` (abbreviated hash to full hash; an empty value means it does not resolve) and `resolving bool`. A new message carries the answer of `ResolveCommits` with the directory it was asked for and the hashes that were asked.

**Rules.**

- `scanLinks`: for every node and every step of it, in order. An edit or write step with state done whose `File` gives a `repoPath` (with the session's `Cwd`): it becomes the path's step unless the step already there is later (`at`). A command step: each hash of `agent.CommitHashes` gets this step unless it already has one.
- A session is scanned again when its poll result is its first or says the snapshot changed. A poll that says nothing changed keeps the scan as it is.
- `relink`: `links.files` takes, from the scans of the tracked sessions whose worktree is the open one (`m.sessionHome`), the latest step per path. `links.commits` takes, from the scans of every tracked session, each hash that `m.hashes` resolves; the first session in list order keeps a hash that two name. Scans of sessions that are no longer tracked are dropped. Hashes that are not in `m.hashes` are asked for with one command, unless one is running.
- The answer: when its directory is still the open one, every hash that was asked gets its full hash, or an empty value; `resolving` is cleared; `relink` runs again.
- `relink` runs after a poll result changed a scan, after a session list is stored, and when `syncAgents` changed the set of tracked sessions. `switchRepo` clears the marks, the scans and the hashes.
- File rows (`filesItems(w)` now uses `w`): a file row whose path has a mark is `splitRow(row, mark, w)`. Folder rows and rows without a mark are as today.
- Commit rows (`commitRows`): for a commit with a mark the row is built two cells narrower and the mark is put at the right edge with `splitRow`. This holds in the Commits panel and in a branch's commit list.

- [x] **Step 1: Write the failing tests** in `internal/tui/links_test.go`.

  Fixture `linkModel(t) (*Model, *fakeSource)`: `twoSessions()` as the source, `newTestModel` on it; in the repository: commit `K` (a file `k.txt`), then change `a.txt`, write `b.txt`, `c.txt`, `d.txt` and `dir/e.txt` without committing. `short` is `git rev-parse --short HEAD`. With `editSnap`, the snapshot of `live1` (runner `claude`) gets, after its three steps: `e1` edit, done, `File` the absolute path of `a.txt`, `At` `t0+1s`; `e3` edit, failed, `File` `c.txt`; `x1` command, done, `Detail` `sed -i s/a/b/ d.txt` with an empty output; `g1` command, done, `Detail` `git commit -m K` + two newlines + `[main <short>] K`, `OutAt` at the output; `g2` command, done, the same shape with the hash `deadbee`. Its subagent `sa1` gets `e2` write, done, `File` `b.txt` (relative), `At` `t0+2s`, and `e5` edit, done, `File` `dir/e.txt`. The sessions' `Cwd` is the repository directory. Then `press(m, "R")` and `tick(m)`.

  `TestRepoPath`, a table with `repoDir` `/r/p`: `/r/p/a.txt` gives `a.txt`; `/r/p/d/e.txt` gives `d/e.txt`; `b.txt` with cwd `/r/p` gives `b.txt`; `b.txt` with an empty cwd gives `b.txt`; `d/../b.txt` with cwd `/r/p` gives `b.txt`; `/r/p` gives not ok; `/r/q/a.txt`, `../x` with cwd `/r/p`, `a.txt` with cwd `/r/q`, and an empty file give not ok.

  `TestScanLinks`: on the snapshot of `live1` above, with its nodes and the repository directory: `files` has exactly `a.txt` (step `e1`, node `rootID`, not sub), `b.txt` (step `e2`, node `sa1`, sub) and `dir/e.txt`; `commits` has exactly `<short>` (step `g1`) and `deadbee` (step `g2`).

  `TestFileMarks` (rows of `m.items(pFiles, 40)`, stripped, in the flat list): the row of `a.txt` ends with `runnerGlyph("claude", iconsUnicode)`; the rows of `b.txt` and `dir/e.txt` end with `◈`; the rows of `c.txt` (a failed edit) and `d.txt` (changed by a shell command) hold neither glyph; `k.txt` is committed and not listed; every row is at most 40 cells. In the tree (the default) the row of `e.txt` under `dir/` ends with `◈` and the folder row has no mark.

  `TestFileMarkIsTheLatestEdit`: `old1` gets runner `codex`, is unfolded, and gets an edit of `a.txt` at `t0+5s`: after a tick the row of `a.txt` ends with `runnerGlyph("codex", iconsUnicode)`. With that edit at `t0` instead it ends with the claude glyph.

  `TestFileMarksOnlyFromTheOpenWorktree` (the fixture `twoWorktrees` of `worktree_sessions_test.go`): the session of the second worktree, unfolded, has a done edit with `File` `a.txt` and `Cwd` the second worktree, and one with the absolute path of `a.txt` there; `a.txt` is changed in the open worktree: its row has no mark.

  `TestCommitMarks`: the row of `K` in `m.items(pCommits, 60)` ends with the claude glyph; the row of `init` holds no glyph of a runner; `m.hashes["deadbee"]` is present and empty; no popup is open. In `twoWorktrees`, after a commit made in the second worktree (so its tip is not on `main`): the session of the second worktree, unfolded, has a `git commit` step with the short hash of that tip: after `ctrl+g` in Commits the row of that commit ends with the glyph.

  `TestMarkedCommitRowFits`: a hand-made commit with a long subject and a mark (`m.links.commits[hash]` set by hand), at `w` 25, 36 and 60: `lenW(styled) <= w`, the stripped row ends with a space and the glyph, and holds `…`.

  `TestMarksGoWhenTheSessionIsNoLongerTracked`: `old1`, unfolded and not live, has a done edit of `d.txt`, which no step of `live1` edited: the row of `d.txt` has the mark. Fold `old1` with the cursor on `live1` and tick: the row has no mark and `m.scans` has no entry for `old1`.

  `TestScanOnlyWhenChanged`: with `t := m.store.tracked["live1"]`, `before := reflect.ValueOf(m.scans["live1"].files).Pointer()`; `pump(m, agentMsg{id: "live1", gen: t.gen, changed: false, snap: t.snap})`: the pointer is the same. After a poll that says changed it differs.

  `TestHashesAreAskedOnce`: after the fixture's ticks, `m.resolving` is false and `m.hashes` holds `<short>` and `deadbee`; `m.relink()` then returns nil.

- [x] **Step 2: Run them to see them fail**

  Run: `go test ./internal/tui/ -run 'TestRepoPath|TestScanLinks|TestFileMark|TestCommitMarks|TestMarked|TestMarksGo|TestScanOnly|TestHashesAre'`
  Expected: build failure (`repoPath`, `scanLinks` undefined).

- [x] **Step 3: Implement** `links.go`, then the calls and the two row changes.

- [x] **Step 4: Run the tests, the package and the gate**

  Run: the command of Step 2 with `-v`; `go test ./internal/tui/ -count=1` (note the time); the three gate commands.
  Expected: PASS, with the tests that existed before unchanged.

---

### Task 3: The jumps

**Files:**
- Create: `internal/tui/jump.go`, `internal/tui/jump_test.go`
- Modify: `internal/tui/files.go` (`filesKey`), `internal/tui/commits.go` (`commitsKey`), `internal/tui/branch_drill.go` (`branchDrillKey`), `internal/tui/agents.go` (`drillKey`), `internal/tui/keys.go` (`bindings`)

**Interfaces:**
- Consumes: `links`, `stepRef`, `repoPath`, `m.hashes` (Task 2); `agent.CommitHashes` (Task 1); `m.openDrill`, `m.syncAgents`, `m.selFile`, `m.selCommit`, `m.selDrillCommit`, `m.drillNode`, `editPath`.
- Produces:

```go
// jumpToStep shows the step of a mark: Agents focused, drilled into its node
// on the Steps tab, the cursor on the step, follow off.
func (m *Model) jumpToStep(r stepRef) tea.Cmd

// stepTarget is where Y goes from the selected row of a drilled node: the
// panel and the key of the row there; or note, the reason it can not land.
// ok is false for a row that links to nothing.
func (m *Model) stepTarget() (panel panelID, key, note string, ok bool)

// jumpFromStep follows stepTarget: it selects the row there, or says the note.
func (m *Model) jumpFromStep() tea.Cmd
```

**Rules.**

- `Y` on a file row with a mark (Files), on a commit with a mark (Commits, and the commit level of a branch's commit list): `jumpToStep`. On a row without a mark the key is not handled.
- `jumpToStep`: the focus goes to Agents and leaves the main pane; the session is unfolded; the panel is drilled into the node (`openDrill`) on the Steps tab with the cursor on the step; follow is off. It returns `m.syncAgents()`.
- `Y` in a drilled node (`drillKey`): `jumpFromStep`.
- `stepTarget` for the selected step of the Steps tab:
  - an edit or write step that did not fail: its `repoPath` (with the session's `Cwd`), when the session's worktree is the open one. Among the changed files: Files and that path. Not among them: the note `<path> has no change in the working tree` (the path cut with `tailPath` to 40 cells). Outside the worktree, or a session of another worktree: the note `that file is not in this worktree`.
  - a command step with commit hashes: the last hash of the step that resolves and is listed in Commits: Commits and its full hash. When none is listed, for the last hash of the step: not looked up yet (absent from `m.hashes`): the note `<hash> is still being looked up`; it does not resolve: `<hash> is not a commit of this repository`; resolved: `<hash> is not listed: ctrl+g shows all branches` in the current-branch view, `<hash> is not among the listed commits` in the all-branches view.
  - any other step: not ok.
- `stepTarget` for the selected row of the Files tab: as for an edit step, with the path of the row (the newest successful edit of that path among the steps the tab covers gives the `File`).
- `jumpFromStep`: with a target, the focus goes to that panel and leaves the main pane. In Files the folders above the path are opened (`collapsed`), the filter of the list is cleared and the cursor goes to the path. In Commits an open file list is closed, the filter is cleared and the cursor goes to the hash. With a note, `m.say(ui.ResultInfo, note)` and nothing else changes. Not ok: nothing happens.
- `bindings()`: `{"Y", "agent step"}` is the second entry for Files, for Commits (both lists) and for the commit level of a branch's commit list, while the selected row has a mark. In a drilled node `{"Y", "its file"}` or `{"Y", "its commit"}` follows `enter open` while `stepTarget` has a target.

- [x] **Step 1: Write the failing tests** in `internal/tui/jump_test.go`, on `linkModel` (Task 2). `selFileRow(m, path)` sets `m.files.list.key` and calls `m.syncLists()`; `drillTo(m, sid, node, act)` opens the drill on that step by hand (`openDrill`, the Steps key).

  `TestJumpFromAFileToItsStep`: `press(m, pk(pFiles))`, select `a.txt`, `Y`: the focus is Agents, the main pane has no focus, the drill is on `live1`, node `rootID`, tab Steps, `steps.key == "e1"`, follow is off, `live1` is unfolded. From `b.txt`: the node is `sa1` and the step `e2`.

  `TestJumpFromACommitToItsStep`: `press(m, pk(pCommits))`, `selectCommit(t, m, "K")`, `Y`: the drill is on `live1`, `rootID`, step `g1`. On `init`: nothing changes (focus Commits, no drill, no popup).

  `TestJumpInABranchCommitList`: `press(m, pk(pBranches), "enter")` (the list of `main`), the cursor on `K`, `Y`: the drill is on step `g1`.

  `TestJumpFromAStepToItsFile`: `drillTo(m, "live1", rootID, "e1")`, `press(m, pk(pAgent), "Y")`: the focus is Files and `m.files.list.key == "a.txt"`. With step `e5` of `sa1` after `m.files.collapsed["dir"] = true` and `m.files.list.filter = "zzz"`: the focus is Files, the key is `dir/e.txt`, `collapsed["dir"]` is false and the filter is empty. On the Files tab of the drill (`]`) with the cursor on the row of `a.txt`, `Y` does the same as from `e1`.

  `TestJumpFromAStepToItsCommit`: `drillTo(m, "live1", rootID, "g1")`, `Y`: the focus is Commits and `m.commits.list.key` is the full hash of `K`. With `m.commits.sub` open and a filter set before the key: the file list is closed and the filter empty.

  `TestJumpThatCanNotLand` (after each key the focus is still Agents and the drill unchanged; the note is read from `ansi.Strip(m.noticeLine())`):
  - step `g2`: the note holds `deadbee is not a commit of this repository`;
  - a done edit step of `live1` on `k.txt` (committed, no change): the note holds `k.txt has no change in the working tree`;
  - a done edit step with `File` `/elsewhere/z.txt`: the note holds `that file is not in this worktree`;
  - step `x1` (the `sed` command) and step `u1` (the user message): no note is set (`m.note.text` is what it was) and nothing changes;
  - in `twoWorktrees`, after a commit made in the second worktree, a `git commit` step of the open worktree's session that names the tip of the other branch: in the current-branch view the note holds `is not listed: ctrl+g shows all branches`; after `ctrl+g` the same key lands on that commit.

  `TestJumpKeyInTheFooterOnlyWhenItLands`: `bindingKeys(m)` (commits_graph_test.go) holds `Y` as its second key with Files focused on `a.txt` and with Commits focused on `K`; it holds no `Y` on `d.txt`, on `init`, and in the drill on steps `x1`, `u1` and `g2`; in the drill on `e1` the binding after `enter` is `Y` with the text `its file`, on `g1` `its commit`.

  `TestJumpKeepsOtherKeys`: on a file without a mark and on a commit without one, `Y` changes nothing (focus, drill, popup, notice), and `TestOldScreenKeysDoNothing` passes unchanged.

- [x] **Step 2: Run them to see them fail**

  Run: `go test ./internal/tui/ -run 'TestJump'`
  Expected: build failure (`jumpToStep` undefined).

- [x] **Step 3: Implement** `jump.go`, the four key cases and the bindings.

- [x] **Step 4: Run the tests, the package and the gate**

  Run: `go test ./internal/tui/ -run 'TestJump' -v`; `go test ./internal/tui/ -count=1` (note the time); the three gate commands.
  Expected: PASS.

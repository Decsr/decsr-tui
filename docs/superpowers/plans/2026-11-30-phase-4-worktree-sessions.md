# Phase 4: Sessions of Every Worktree Implementation Plan

Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** List the agent sessions of every worktree of the repository in the
Agents panel, mark the ones that run in another worktree with its branch, and
give one key that switches the screen to that worktree.

**Architecture:** The session listing command asks git for the worktrees and
asks the source once per worktree directory; the message carries, per session,
the worktree it runs in. The model keeps that map beside the session store.
Rows read it to draw a chip. The switch reuses the worktree switch the Branches
panel already has, and reopens the session once the new lists arrive.

**Tech Stack:** Go 1.26, Bubble Tea v1, Lip Gloss, `internal/ui`.

**Spec:** `docs/superpowers/specs/2026-11-30-one-workspace-design.md`, section 5
(Agents panel: level 0 and session tracking) and Known limits. This plan is
phase 4 of its Build phases.

Out of this phase: sessions started in a subdirectory of a worktree; file marks
and commit marks (phase 6); the docs (phase 7).

## Global Constraints

- No new dependency. Only `internal/tui` changes. `internal/agent`,
  `internal/git`, `internal/ui` and `internal/config` are not touched:
  `Repo.Worktrees`, `git.Worktree` and `agent.SameDir` already exist.
- The decsr-tui program never starts or talks to an agent. It only reads what
  `agent.Source` and `agent.Tracker` return, now for more directories.
- The git panels keep describing the open worktree only. No git action, key or
  popup of theirs changes. The only new key is `w` in the Agents panel.
- No config key and no command line flag is added.
- No worker runs `git add`, `git commit`, `git stash`, `git checkout`,
  `git reset` or any other command that changes the repository. The owner
  commits after the phase.
- No test starts an agent CLI or reads the real `~/.claude`, `~/.codex` or
  opencode directories. Tests use `fakeSource` and temporary repos.
- Nothing written (code comments, test names, messages) names an AI tool or
  model as its author.
- Match the existing style of `internal/tui`. Tests name panels through `pk`
  and `pn` and reuse one model where the state allows.
  `go test ./internal/tui/ -count=1` stays under 45 s.
- Every task ends with all three clean: `gofmt -l ./cmd ./internal` prints
  nothing, `go vet ./...` and `go test ./...` pass.

## Review Focus

Five conditions the spec implies and a user will hit. Each has its test in the
task that owns the code.

1. **A worktree whose directory is gone.** Git still lists it. Listing skips
   it without an error; `w` on a session of it shows an error and changes
   nothing. Tests `TestListingSkipsABrokenWorktree`, Task 1, and
   `TestSwitchToAMissingWorktree`, Task 2.
2. **A worktree on a detached HEAD.** Its chip shows the short hash, never
   empty brackets. Test `TestWorktreeChip`, Task 1.
3. **The same session listed under two worktree directories** (claude names a
   project folder after the path, and two paths can give one name). The
   session belongs to the worktree its own `Cwd` names. Test
   `TestSessionListedTwiceBelongsToItsCwd`, Task 1.
4. **A listing slower than the refresh.** Listings never run side by side, and
   the result for a repository the screen has left is dropped. Test
   `TestListingsDoNotOverlap`, Task 1.
5. **Switching while drilled into a session.** The drill and the follow pin
   are reset and the session is open again in the new worktree. Test
   `TestSwitchFromADrill`, Task 2.

---

### Task 1: List the sessions of every worktree

**Files:**
- Modify: `internal/tui/model.go` (`sessionsMsg`, `sessionsCmd`, its handler,
  `applySessions`, `switchRepo`, two fields)
- Modify: `internal/tui/agents.go` (`sessionHome`, `homeChip`, `sessionItem`)
- Modify: `internal/tui/status.go` (`dashSessionRows`)
- Modify: `internal/tui/model_test.go` (`fakeSource`)
- Create: `internal/tui/worktree_sessions_test.go`

**Interfaces:**
- Consumes: `Repo.Worktrees() ([]git.Worktree, error)`; `git.Worktree{Path,
  Branch, Head string; Main, Bare, Detached, Locked, Prunable bool}`;
  `agent.SameDir(a, b string) bool`.
- Produces:

```go
// model.go: sessionsMsg gains
dir   string                  // the open directory the listing was made for
where map[string]git.Worktree // by session id: the worktree the session runs in

// model.go: Model gains
where   map[string]git.Worktree // by session id, from the session lists
listing bool                    // a session listing is in flight

// agents.go
func (m *Model) sessionHome(sid string) (wt git.Worktree, other bool) // the worktree of a session; other: it is not the open one
func (m *Model) homeChip(sid string) string                           // "[feat/tests]" for a session of another worktree, else ""

// model_test.go: fakeSource gains
byDir  map[string][]agent.Session // per directory; when nil, sessions answers for every directory
dirErr map[string]error           // per directory: the error Sessions returns
called []string                   // the directories Sessions was called with, in order
gate   chan struct{}              // when set, Sessions waits to receive from it first
```

**Rules:**

- **One listing at a time.** `sessionsCmd` returns nil while `m.listing` is
  set, and sets it otherwise. The handler of `sessionsMsg` drops a message
  whose `dir` is not `m.repo.Dir`; for any other message it clears `m.listing`
  first.
- **The command** (off the UI goroutine; it reads only what it captured):
  1. `repo.Worktrees()`. When that fails or returns nothing, the open
     directory alone stands in. Bare entries are skipped.
  2. For each worktree, in list order: `src.Sessions(path)`.
     - An error for the open directory: the message carries the error and no
       sessions (the handler then keeps its list, as today).
     - An error for another directory: that directory is skipped.
  3. A session id seen again is not added twice.
  4. The worktree of a session is the one whose path is the session's `Cwd`
     (`agent.SameDir`), when there is one; otherwise the first worktree it was
     listed under.
  5. The sessions are sorted last updated first (stable) and sent with the
     map.
- **`where`.** On a good list `m.where` becomes the message's map, plus the
  old entry of every session the store still lists that the new map lacks (the
  store keeps a missing session for one refresh).
- **`sessionHome(sid)`** returns `m.where[sid]`; `other` is true when the
  entry exists and its path is not `m.repo.Dir` (`agent.SameDir`).
- **`homeChip(sid)`** is `""` unless `other`. Else `[<name>]` in
  `ui.GroupProject`, where the name is the worktree's branch; for a detached
  worktree the first 7 characters of its head; when both are empty the base
  name of its path. The name is cut to 20 cells with `…`.
- **Rows.** In the tree a session row draws the chip after the title, one
  space apart, and its `plain` (what `/` filters on) gains the name. The
  session rows of the Status dashboard draw the same chip after the title.
- **`switchRepo`** clears `m.where` and `m.listing`.

- [x] **Step 1: Extend the fake** in `model_test.go`: `Sessions(dir)` appends
`dir` to `called`, waits on `gate` when it is set, returns `dirErr[dir]` when
there is one, and answers from `byDir[dir]` when `byDir` is not nil (keys are
compared with `agent.SameDir`), else from `sessions`. Every existing test keeps
passing.

- [x] **Step 2: Write the failing tests** in `worktree_sessions_test.go`.

Fixture `twoWorktrees(t)`: `newStartupModel` over a source whose `byDir` is
filled after the repository exists: add a second worktree with
`git worktree add -q -b feat/tests <dir>/../wt-tests` (a sibling temporary
directory), then `byDir[main] = {live1}` and `byDir[wt] = {old1}`, with the
sessions and snapshots of `twoSessions()`; then `press(m, "R")` and a tick. It
returns the model, the source and the two paths.

`TestSessionsOfEveryWorktree`: `src.called` contains both directories; the
store lists `live1` and `old1`; `m.sessionHome("old1")` has `Branch ==
"feat/tests"` and `other` true; `m.sessionHome("live1")` has `other` false.
With `press(m, pk(pAgent))` at 120x40 the stripped line of `Add tests`
contains `[feat/tests]` and the line of `Fix login` contains no `[`. With
`press(m, pk(pStatus))` the dashboard line of `Add tests` contains
`[feat/tests]`.

`TestWorktreeChip` (Review Focus 2): `m.where` set by hand for a session id:
a worktree on branch `b` gives `[b]`; one with `Detached` and head
`0123456789abcdef` gives `[0123456]`; one with neither and path
`/x/y/wt-name` gives `[wt-name]`; a 40-character branch gives a chip whose
stripped form ends with `…]` and is at most 22 cells; a session of the open
worktree gives `""`.

`TestFilterFindsASessionByItsWorktree`: `press(m, pk(pAgent), "/")`, type
`feat/tests`, `enter`: the tree shows `old1` and not `live1`.

`TestSessionListedTwiceBelongsToItsCwd` (Review Focus 3): `byDir[main]` and
`byDir[wt]` both hold `old1`, whose `Cwd` is the second worktree's path:
`m.sessionHome("old1")` is the second worktree, and the store lists `old1`
once.

`TestListingSkipsABrokenWorktree` (Review Focus 1): with
`dirErr[wt] = errors.New("gone")`, a refresh keeps `live1` listed, drops
nothing at once (`old1` stays for one refresh, with its chip), and shows no
popup. With `dirErr[main]` set instead, the store's list does not change.

`TestListingsDoNotOverlap` (Review Focus 4): with `gate` set, the first
`m.sessionsCmd()` returns a command and the second returns nil; after the gate
is released and the message applied, `m.sessionsCmd()` returns a command
again. A `sessionsMsg{dir: "/elsewhere", sessions: nil}` pumped into the model
changes neither `m.store.sessions` nor `m.listing`.

`TestStartupOnAgentsForALiveSessionElsewhere`: a source whose only live
session is in the second worktree: `m.focus == pAgent` after startup.

- [x] **Step 3: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestSessionsOfEveryWorktree|TestWorktreeChip|TestFilterFindsASessionByItsWorktree|TestSessionListedTwiceBelongsToItsCwd|TestListingSkipsABrokenWorktree|TestListingsDoNotOverlap|TestStartupOnAgentsForALiveSessionElsewhere'`
Expected: build failure (`sessionHome`, `m.where`, `m.listing` undefined).

- [x] **Step 4: Implement** the command, the handler, `where`, `sessionHome`,
`homeChip` and the chip in both kinds of row.

- [x] **Step 5: Run them and see them pass**, then the whole package, then the
task gate.

---

### Task 2: Switch to the worktree of a session

**Files:**
- Modify: `internal/tui/agents.go` (`agentsKey`, `drillKey`)
- Modify: `internal/tui/keys.go` (`bindings`)
- Modify: `internal/tui/model.go` (one field, `applySessions`, `switchRepo`)
- Modify: `internal/tui/worktree_sessions_test.go`

**Interfaces:**
- Consumes: `sessionHome`, `m.where` from Task 1; `switchRepo(dir)`;
  `openAgents(s)`.
- Produces:

```go
// model.go: Model gains
reopen string // the session to open when the lists of a switched worktree arrive
```

**Behaviour:**

- `w` in the Agents panel, at the tree and inside a drill, acts on the
  session of the selected row (the drilled session inside a drill):
  - its worktree is another one: `m.reopen` is set to the session id and
    `m.switchRepo(<worktree path>)` runs. When the switch fails (it shows its
    error popup and leaves the repository as it was), `m.reopen` is cleared;
  - otherwise nothing happens.
- After a switch, the first session list that arrives for the new directory:
  when it holds a session with exactly that id, `openAgents` opens it; either
  way `m.reopen` is cleared. This is apart from the startup rule, which does
  not run again.
- `bindings` of the Agents panel gain `{"w", "its worktree"}`, after
  `f follow`, only while the session `w` would act on is in another worktree.

- [x] **Step 1: Write the failing tests** in `worktree_sessions_test.go`, on
`twoWorktrees(t)`.

`TestSwitchToTheWorktreeOfASession`: select `old1` (the tree row, then a
tick), `w`: `agent.SameDir(m.repo.Dir, wt)`. After the startup commands of the
switch are drained and a tick: `m.focus == pAgent`, the selected row is
`old1`, `m.homeChip("old1") == ""` and `m.homeChip("live1")` contains `main`;
`m.reopen == ""`; the command log holds `switched to worktree`.

`TestSwitchKeyOnlyForAnotherWorktree`: with `live1` selected, `w` leaves
`m.repo.Dir` and `m.popup` (nil) unchanged, and no binding of the panel has
the key `w`; with `old1` selected one has.

`TestSwitchFromADrill` (Review Focus 5): drill into `old1`, `w`: the
repository is the second worktree, `m.agents.drill == nil`, and the selected
row is `old1`.

`TestSwitchToAMissingWorktree` (Review Focus 1): remove the second worktree's
directory with `os.RemoveAll`, select `old1`, `w`: `m.popup` is an error
popup, `m.repo.Dir` is still the main worktree, `m.reopen == ""`.

- [x] **Step 2: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestSwitch'`
Expected: build failure (`m.reopen` undefined).

- [x] **Step 3: Implement** the key at both levels, the reopen, the binding.

- [x] **Step 4: Run them and see them pass**, then the whole package, then the
task gate.

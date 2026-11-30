# Phase 2: Agents Panel Implementation Plan

Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the Watch screen and the old Agent panel with one Agents
panel: every session of the repository as a tree of nodes, several sessions
tracked at once, follow across sessions, a live view per node, and drill-down
into a node's steps and files.

**Architecture:** A session store owns the session list, the open trackers and
the fold state, and knows nothing about drawing. The Agents panel is a cursor
over rows built from the store; the main pane asks the panel what is selected
and draws it. Watch, its canvas and its cards are deleted first, so the new
panel replaces one consumer of the old state, not two.

**Tech Stack:** Go 1.26, Bubble Tea v1, Lip Gloss, `internal/ui`.

**Spec:** `docs/superpowers/specs/2026-11-30-one-workspace-design.md`, sections
5 (Agents panel), 3 (agent strip, status line), 11 (`--session`) and 12
(Removed). This plan is phase 2 of its Build phases.

Out of this phase: the Status panel and the removal of Home (phase 3), sessions
of other worktrees (phase 4), file marks, commit marks and jumps (phase 6). The
panel stays number 5 until phase 3 reorders the panels.

## Global Constraints

- No new dependency. Only `internal/tui` changes. `internal/agent`,
  `internal/git`, `internal/ui` and `internal/config` are not touched.
- The decsr-tui program never starts or talks to an agent. It only reads what
  `agent.Source` and `agent.Tracker` return.
- No git action, key or popup of the Files, Branches, Commits and Stash panels
  changes.
- No worker runs `git add`, `git commit`, `git stash`, `git checkout`,
  `git reset` or any other command that changes the repository. The owner
  commits after the phase.
- No test starts an agent CLI or reads the real `~/.claude`, `~/.codex` or
  opencode directories. Tests use `fakeSource` and temporary repos.
- Nothing written (code comments, test names, messages) names an AI tool or
  model as its author.
- Match the existing style of `internal/tui`: a short doc comment on every
  function and type, the existing helpers before new ones.
- A test reuses one model where the state allows; building a model creates a
  git repo. `go test ./internal/tui/ -count=1` stays under 45 s.
- Anti-goals from the spec, which every task must hold:
  - content never floats in an overlay;
  - follow never moves the focus away from the panel the user is in;
  - no line is wider than the terminal, and no row shows a raw escape sequence
    from a session title, a label or a step.
- Every task ends with all three clean: `gofmt -l ./cmd ./internal` prints
  nothing, `go vet ./...` and `go test ./...` pass.

## Review Focus

Five conditions the spec implies and a user will hit. Each has its test in the
task that owns the code.

1. **A poll that fails, or a session that vanishes, while it is selected or
   drilled into.** The error shows once in the notice line, nothing panics, and
   a drill into a vanished session closes. Tests `TestAgentsPollErrorNotice`,
   Task 3, and `TestDrillLeavesWhenSessionVanishes`, Task 5.
2. **Sixty idle sessions.** Only the selected one is tracked, and walking the
   whole list never leaves more than one tracker open. Test
   `TestAgentsManyIdleSessions`, Task 3.
3. **A hostile or huge title** (escape sequences, newlines, 300 cells) on a
   session, a subagent or a step. Rows, the pane title and the header strip
   fit and show no raw escape. Tests `TestAgentsHostileTitles`, Task 3, and
   `TestDrillHostileStep`, Task 5.
4. **A snapshot that arrives while a popup is open or another panel has
   focus, with follow on.** The focus and the popup stay as they are. Test
   `TestFollowKeepsFocusAndPopup`, Task 3.
5. **An empty node**: a session with no activity yet, or a subagent without
   steps. Its row and its live view draw, and drilling into it shows
   `no activity yet`. Tests `TestNodeLiveEmpty`, Task 4, and
   `TestDrillEmptyNode`, Task 5.

---

### Task 1: The session store

**Files:**
- Create: `internal/tui/agentstore.go`
- Create: `internal/tui/agentstore_test.go`
- Modify: `internal/tui/model.go` (one field on `agentMsg`)
- Modify: `internal/tui/model_test.go` (`fakeSource`, `fakeTracker`)

Nothing uses the store yet; Task 3 wires it in.

**Interfaces:**
- Consumes: `agent.Source`, `agent.Tracker`, `agent.Snapshot`; `wnode` and
  `buildNodes` from `nodes.go`; `agentMsg` from `model.go`.
- Produces:

```go
// model.go: agentMsg gains the number of the open that produced it
gen int

// agentstore.go
type trackedSession struct {
	tracker agent.Tracker
	gen     int            // the number of this open; a poll result carries it
	snap    agent.Snapshot
	nodes   []wnode        // buildNodes(snap), kept with it
	loaded  bool           // the first snapshot has arrived
	polling bool           // a poll is in flight
	err     string         // the last poll error on one line, "" after a good poll
}

type agentStore struct {
	src      agent.Source
	sessions []agent.Session            // newest first, as the source lists them
	tracked  map[string]*trackedSession // by session id
	unfolded map[string]bool            // by session id
	seen     map[string]bool            // sessions that already got their first fold state
	opens    int                        // counts opens, for gen
}

func newAgentStore(src agent.Source) *agentStore
func (s *agentStore) setSessions(ss []agent.Session)
func (s *agentStore) session(id string) (agent.Session, bool)
func (s *agentStore) sync(keep ...string)
func (s *agentStore) pollCmds() []tea.Cmd
func (s *agentStore) apply(msg agentMsg) (prev agent.Snapshot, wasLoaded, ok bool)
func (s *agentStore) nodes(id string) []wnode
func (s *agentStore) running() bool

// model_test.go
type fakeSource struct {
	sessions []agent.Session
	snap     agent.Snapshot            // the snapshot of a session that has none of its own
	snaps    map[string]agent.Snapshot // per session id
	opened   []string                  // the ids Open was called with, in order
	pollErr  map[string]error          // per session id: what Poll returns
}
```

**Rules:**

- `setSessions` replaces the list. A session id seen for the first time gets
  `unfolded[id] = session.Live`; later calls never change `unfolded`. Entries
  of `tracked`, `unfolded` and `seen` whose id is no longer listed are deleted.
- `session(id)` is the snapshot's session when the session is tracked and
  loaded (it is fresher), else the listed one; `false` for an unknown id.
- `sync(keep...)` computes the wanted ids: every listed session that is live
  (by `session(id).Live`) or unfolded, plus every id in `keep` that is listed.
  It opens a tracker (`src.Open` with the listed session, `gen` = the next
  number) for each wanted id that is not tracked, and deletes every tracked
  entry that is not wanted.
- `pollCmds` returns, in list order, one command per tracked session whose
  `polling` is false, and sets `polling`. The command runs `Poll` then
  `Snapshot` and returns `agentMsg{id, gen, changed, snap, err}`.
- `apply` ignores a message (`ok == false`) whose id is not tracked or whose
  `gen` differs from the tracked entry's. Otherwise it returns the previous
  snapshot and `loaded`, then stores the snapshot, rebuilds `nodes` with
  `buildNodes(snap, src.Name())`, sets `loaded`, clears `polling`, and sets
  `err` (one line) or clears it.
- `nodes(id)` is the tracked nodes when loaded; for a listed session without a
  loaded snapshot, the root alone,
  `buildNodes(agent.Snapshot{Session: s}, src.Name())`; `nil` for an unknown
  id.
- `running` reports whether any tracked snapshot has an activity in state
  running, in the main thread or in a subagent.

- [x] **Step 1: Extend the fakes** in `model_test.go`: `Open` appends the id to
`opened` and returns a tracker bound to that id; `Snapshot` returns
`snaps[id]` when present, else `snap`; `Poll` returns `(true, pollErr[id])`.
Every existing test keeps passing.

- [x] **Step 2: Write the failing tests** in `agentstore_test.go`. Sessions are
built with `agent.Session{ID: ..., Live: ...}`.

`TestStoreFoldStateOnFirstSight`: after `setSessions(A live, B idle)`,
`unfolded["A"]` is true and `unfolded["B"]` false. Set `unfolded["A"] = false`
and call `setSessions` again with the same list: it stays false. Add C live:
`unfolded["C"]` is true.

`TestStoreTracksLiveUnfoldedAndKept`: sessions A live, B, C, D idle.

| Step | Tracked ids afterwards |
|---|---|
| `sync()` | A |
| `unfolded["B"] = true`, `sync("C")` | A, B, C |
| `sync("D")` | A, B, D |
| `unfolded["B"] = false`, `sync()` | A |
| `sync("zzz")` | A |

At the end `src.opened` is `A B C D`.

`TestStoreDropsVanishedSessions`: with A and B tracked and B unfolded,
`setSessions(A)` removes B from `tracked`, `unfolded` and `seen`.

`TestStorePollAndApply`: after `sync`, `pollCmds()` has one command per tracked
session and a second call returns none. Running a command gives an `agentMsg`;
`apply` returns `ok` true and `wasLoaded` false, and `nodes(id)` then has the
root and the subagent of the fake snapshot. `pollCmds()` returns a command
again. `apply` with an unknown id returns `ok` false.

`TestStoreIgnoresAStalePoll`: with A idle, `sync("A")`, then
`msg := pollCmds()[0]()`. `sync()` closes A, `sync("A")` opens it again, and
`pollCmds()` starts its poll. `apply(msg)` of the old message returns `ok`
false, and the new entry still has `polling` true and `loaded` false.

`TestStoreNodesWithoutTracker`: `nodes("B")` for a listed, untracked session is
one node whose `title` is the session title; `nodes("zzz")` is nil.

`TestStoreRunning`: false with nothing tracked; true once a tracked snapshot
has a running activity inside a subagent.

`TestStorePollError`: with `pollErr["A"]` set, `apply` stores the error on one
line in `err`; after the error is removed and the session polled again, `err`
is empty.

- [x] **Step 3: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestStore'`
Expected: build failure, `newAgentStore` undefined.

- [x] **Step 4: Implement `agentstore.go`** from the rules.

- [x] **Step 5: Run them and see them pass**, then the task gate.

---

### Task 2: Remove the Watch screen

**Files:**
- Delete: `internal/tui/watch.go`, `internal/tui/watch_cards.go`,
  `internal/tui/canvas.go`
- Modify: `internal/tui/chrome.go`, `keys.go`, `view.go`, `model.go`,
  `home.go`, `agentpanel.go`, `nodes.go`, `live_render.go`, `text_util.go`
- Modify tests: `screens_test.go`, `chrome_test.go`, `layout_view_test.go`

**Interfaces:**
- Consumes: nothing from Task 1.
- Produces (moved unchanged unless noted, for Tasks 3 to 5):

| Function | From | To |
|---|---|---|
| `exact` | `watch.go` | `text_util.go` |
| `findNode` | `watch.go` | `nodes.go` |
| `nodeStatus` | `canvas.go` | `nodes.go` |
| `(m *Model) ctxRow`, `(m *Model) runLine` | `watch.go` | `live_render.go` |
| `(m *Model) watchSteps`, renamed `nodeSteps` | `watch.go` | `live_render.go` |
| `(m *Model) watchStatusLine`, renamed `agentsStatusLine`, not called yet | `watch.go` | `chrome.go` |
| `(m *Model) wnodes`: `buildNodes(m.agent.snap, m.src.Name())`, nil when `m.agent.cur == ""` | `watch.go` | `agentpanel.go` |

New in `agentpanel.go`:

```go
// openAgent shows session s in the Agent panel of the Git screen.
func (m *Model) openAgent(s agent.Session) tea.Cmd
```

**Behaviour after this task:**

- Two screens, Home and Git. `scWatch`, `watchState`, the `watch` field, the
  detail overlay, `goWatch`, `openWatch` and every function only they used are
  gone, with the node graph canvas and the node cards. `pollErr` moves from the
  watch state to `agentPanel`.
- Header tabs are `H Home` and `G Git`. `W` is no longer a screen key.
- Home: `enter` or `space` on a session calls `openAgent`: the Git screen, the
  Agent panel focused and open on that session, pinned, follow on when the
  session is live. The menu row `Watch` becomes `Agents`
  (`{"◉", "Agents", "sessions and what they do", "a", ...}`): the Git screen
  with the Agent panel focused. The Home key `w` becomes `a`. The footer of
  Home loses `W watch`; its help says `a g` for `Agents, Git` and `open the
  session in Agents / run the menu row`.
- `--session` starts on the Git screen (`New` sets `scGit`); the existing code
  then opens the session in the Agent panel.
- Nothing else changes: the old Agent panel works as before.

- [x] **Step 1: Change the tests first.**

`screens_test.go`:
- `TestHomeNavigationOpensWatch` becomes `TestHomeOpensTheSessionInAgents`: the
  Home assertions stay; after `press(m, "down", "enter")`:
  `m.screen == scGit`, `m.focus == pAgent`, `m.agent.open`,
  `m.agent.cur == "sess0"`. `H` goes Home, the menu's Git row goes to Git.
  `press(m, "H", "W")` leaves `m.screen == scHome`. The stripped header does
  not contain `Watch`.
- `TestSessionFlagOpensWatchDirectly` becomes
  `TestSessionFlagOpensTheAgentPanel`: `m.screen == scGit` at once; after a
  tick `m.focus == pAgent`, `m.agent.open`, `m.agent.cur == "sess1"`, the view
  contains `Explore`. The two start-screen assertions at its end stay.
- Delete `watchModel`, `TestWatchGraphAndFeedStayInSync`,
  `TestWatchLivePaneToggle`, `TestFollowSelectsNewSubagent`,
  `TestWatchOverlayAndSteps`, `TestWatchEmptyAndLoadingStates`.
- `TestScreensFitBothThemes` loops over `H` and `G` only and loses its Watch
  block.

`chrome_test.go`: `TestFooterEndsWithItsAnchor` loses the Watch and overlay
states; `TestHeaderDropsWholeItems` looks for the tabs with `H` instead of `W`.

`layout_view_test.go`: `TestTooSmall` loops over `scGit` and `scHome`.

- [x] **Step 2: Run the package and see it fail to build** (`m.openAgent`
undefined, or the old assertions failing).

Run: `go test ./internal/tui/`

- [x] **Step 3: Delete and move** as the Interfaces table says, and make the
behaviour changes above. Delete `cardMeta` and `currentAction` in `nodes.go`
and any other function that has no caller left outside tests of deleted code.

- [x] **Step 4: Run the package and see it pass**, then the task gate.

---

### Task 3: The Agents tree on the store

**Files:**
- Create: `internal/tui/agents.go`, `internal/tui/agents_test.go`
- Delete: `internal/tui/agentpanel.go`
- Modify: `internal/tui/model.go`, `view.go`, `keys.go`, `chrome.go`,
  `mainview.go`, `home.go`, `live_render.go`, `diff_render.go`
- Modify tests: `model_test.go`, `view_test.go`, `screens_test.go`,
  `render_test.go`, `layout_view_test.go`, `chrome_test.go`

**Interfaces:**
- Consumes: everything Task 1 produces; `findNode`, `nodeStatus`, `wnode`.
- Produces:

```go
// model.go: fields on Model, replacing agent, counts and counting
store  *agentStore
agents agentsPanel

// agents.go
type agentsPanel struct {
	list   list // the cursor of the tree
	follow bool // keep the newest running node selected
}

type agentRow struct {
	key  string // the list key: the session id, or id + "\x1f" + node id for a subagent
	sid  string // the session id
	node wnode  // the node of the row; the root for a session row
}

func (m *Model) agentRows() []agentRow              // the tree, top to bottom
func (m *Model) agentSel() (agentRow, bool)         // the selected row
func (m *Model) agentItems(w int) []item            // the rows as list items
func (m *Model) agentsKey(k string) (tea.Cmd, bool) // the keys of the panel
func (m *Model) syncAgents() tea.Cmd                // reconcile the trackers, return their poll commands
func (m *Model) followAgents()                      // with follow on, select the newest running node
func (m *Model) openAgents(s agent.Session) tea.Cmd // Git screen, Agents on s, unfolded
func (m *Model) stripNodes() []wnode                // the nodes of the selected session
func (m *Model) spinFrame() string                  // moved here from agentpanel.go
```

`panelNames[pAgent]` becomes `"Agents"`. `mainKind` loses `mkChanges`; `mkLive`
and `mkSession` stay.

**Rows.**

- For each session in list order: one session row. When the session is
  unfolded and its snapshot is loaded: one row per subagent node
  (`store.nodes(id)[1:]`), in tree order.
- Session row, left: fold mark (`▾` unfolded, `▸` folded, dim), live dot (`●`
  in `ui.OK` when `store.session(id).Live`, else `○` dim), `runnerBadge`, the
  title (`oneLine(sanitizeText(title))`, the id when empty). Right: the tokens
  of the session (prompt plus output over all its nodes, `tokCompact`, left out
  when zero) and `ago(Updated)`. Example: `▾ ● ✳ Fix login      41k 2m`.
- Node row, left: `strings.Repeat("  ", depth)` then `├ ` or `└ ` (the last
  node with that parent gets `└ `), dim; the status glyph (`m.spinFrame()` in
  `ui.Accent` while the node runs, else the `nodeStatus` glyph in its colour);
  the label; then ` · ` and the node title, dim, when the title differs from
  the label. Right: the tokens of the node, left out when zero. Example:
  `  ├ ▖ Explore · map the auth code   3.1k`.
- `plain` (what `/` filters on): runner and title for a session row, label and
  title for a node row.
- Left and right are joined with `splitRow`, so the left side gives way.

**Keys of the panel.**

| Key | Action |
|---|---|
| `j k up down home end G J K` | move (`list.navKey`); follow off |
| `space` | fold or unfold the session of the row; from a subagent row the selection moves to its session row; follow off; then `syncAgents` |
| `f` | toggle follow, with the notice `follow on: the newest running node stays selected` or `follow off`; on: `followAgents` |
| `enter` | nothing yet (Task 5) |

A click or a wheel that moves the selection of the Agents panel turns follow
off (in `mouse`).

**Trackers.** `syncAgents` calls `m.store.sync(<session id of the selected
row>)` and returns the batch of `m.store.pollCmds()`. It is called when a
session list arrives, on every `agentTickMsg` (the tick handler returns
`tea.Batch(m.syncAgents(), m.tickAgent())`), after `space`, and from
`openAgents`. A cursor move alone waits for the next tick.

**Follow.** `followAgents` does nothing when follow is off. Otherwise the
target is, among the nodes of sessions that are live and loaded, the running
node with the latest `started`; on a tie the later one in row order. With a
target: its session is unfolded and its row selected. It is called after every
applied snapshot and when `f` turns follow on. `agentsPanel.follow` starts
true.

**Snapshots** (`agentMsg` handling, replacing `applyAgent`):
`prev, wasLoaded, ok := m.store.apply(msg)`; nothing more when `!ok`.
- A poll error is announced once per session,
  `m.say(ui.ResultError, "cannot read the session: "+err)`, when the entry's
  `err` was empty before.
- With `wasLoaded`: `logAgentEvents(prev, cur)` as today, and the notice
  `<runner> finished` when `prev` had a running activity and `cur` has none.
- Then `followAgents`, and the spinner tick starts when `m.store.running()` and
  it is not running. `spinTickMsg` keeps ticking while `m.store.running()`.

**Main pane.** `wantAgent` reads the selected row:
- no row: `want{}`;
- snapshot loaded: `want{ident: "live:" + sid, kind: mkLive, title: <session
  title>}`, plus ` · follow` in the title while follow is on; `mainLines`
  draws `m.liveLines(snap, snap.Session, w, h)`;
- not loaded: `want{ident: "session:" + sid, kind: mkSession, title:
  "Session"}`; `mainLines` draws `m.sessionMeta(session, w)`, which loses its
  last line (`enter opens the activity tree`).

**Header strip.** `stripChips` reads `m.stripNodes()`: the nodes of the
selected session (`m.store.nodes(sid)`), none when there is no session, which
gives `no agent session`. `agentsStatusLine` reads `m.stripNodes()` too (it is
still not called).

**Panel chrome.** Title `5 Agents`, plus ` · follow` while follow is on. No
tabs. Empty text as today (`no agent sessions for this repo yet`, or
`no <runner> sessions for this repo yet`). The title-row summary keeps its
rule (`● live`, else the count). Footer bindings: `{" ", "fold"}`,
`{"f", "follow"}`. `globalBindings`: `fetch (not in Commits/Agents)`.

**Home.** The Sessions box lists `m.store.sessions`. `nodesOf(s)` is the node
count when the session is tracked and loaded, else 0, and the row then shows
only the age. `countsCmd`, `countsMsg`, `applyCounts` and `nodeCount` are
deleted. `enter` on a session and the `Agents` menu row call `openAgents`
(the menu row with the selected session of the panel left as it is: Git
screen, Agents focused).

**`openAgents(s)`:** `m.screen = scGit`; `m.focus, m.mainFocus = pAgent,
false`; `m.store.unfolded[s.ID] = true`; the selection is the session row;
`m.agents.follow = <s is live>`; returns `m.syncAgents()`. `--session` calls
it for the first session whose id has the prefix, once.

**Deleted with the old panel:** `agentPanel` and its methods, `arow`,
`agentKey`, `openAgent`, `wnodes`, `wantChanges`, `changeFiles`, `syncChanges`,
`stepChanges`, the `mkChanges` branch of `scrollKey`, `outChangesPane`,
`mergeOutDiff`, `diffFileList`, and every other function left without a
caller.

- [x] **Step 1: Write the failing tests** in `agents_test.go`.

Fixture `twoSessions()` returns a `*fakeSource` with `sessions` in this order
and one snapshot each in `snaps` (each snapshot's `Session` is the session):

| Session | Snapshot |
|---|---|
| `live1`: runner `claude`, title `Fix login`, live, updated now | activities `u1` user `do it`; `t1` subagent, running, `Explore: map`, `SubagentID: "sa1"`; `t2` subagent, done, `Plan: steps`, `SubagentID: "sa2"`. Subagents `sa1` (type `Explore`, description `map the auth code`, activities `c1` search done `Grep main`, `c2` read running `Read x.go`) and `sa2` (type `Plan`, finished, activity `p1` message done with title and detail `The plan`) |
| `old1`: runner `claude`, title `Add tests`, idle, updated an hour ago | activity `o1` message done `All done` |

Helper `agentsModel(t, src)`: `newTestModel(t, src)`, `pump(m, agentTickMsg{})`.
`key(sid, node)` builds a subagent row key.

`TestAgentsTreeRows`: the row keys are `live1`, `live1`+`sa1`, `live1`+`sa2`,
`old1`. After `press(m, "5")` the stripped view contains `▾ ● ✳ Fix login`,
`├`, `Explore · map the auth code`, `└`, `Plan`, `▸ ○ ✳ Add tests` and the
panel title `5 Agents · follow`.

`TestAgentsFoldAndTrackers` (follow off first, `press(m, "5", "f")`):

| Step | Assert |
|---|---|
| start | tracked ids are `live1` |
| `G` (select `old1`), no tick | still `live1` only |
| tick | `live1`, `old1` |
| `k`, tick | `live1` |
| `G`, `space` | `old1` unfolded and tracked at once, without a tick |
| `k`, tick | `live1`, `old1` |
| `G`, `space`, `k`, tick | `live1` |

`TestAgentsFoldFromSubagentRow`: with the selection on `live1`+`sa1`, `space`
folds `live1`, selects the row `live1` and turns follow off.

`TestAgentsFollow`: follow is on at the start and the selection is
`live1`+`sa1` after the first tick, with `m.focus == pFiles`. Add a running
subagent `sa3` to the `live1` snapshot (an activity and a subagent) and tick:
the selection is `live1`+`sa3` and the focus is still `pFiles`. `press(m, "5",
"k")` turns follow off; add `sa4` and tick: the selection has not moved. `f`
turns follow on and selects `live1`+`sa4`.

`TestAgentsFollowAcrossSessions`: two live sessions `a` and `b` without
subagents, listed in that order; the snapshot session of `a` has `Started`
ten minutes ago and that of `b` nine minutes ago. After the first tick the
selection is `b`. Then `press(m, "5", "f")` (follow off), `space` on `b`
(folded), `home`, and `f` (follow on): the selection is `b` again and
`m.store.unfolded["b"]` is true.

`TestFollowKeepsFocusAndPopup`: with follow on and `m.focus == pFiles`,
`press(m, "/")` opens the filter input; add a running subagent and tick: the
popup is still open, `m.focus == pFiles`, and the selection moved.

`TestAgentsMainPane`: before any key `m.main.title` is
`Fix login · follow`. After `press(m, "5", "f", "home")` it is `Fix login` and
the stripped view contains `Explore: map` (a step of the session). After `G`
and no tick the view contains `old1` and `updated` (the session facts); after
a tick it contains `All done`.

`TestAgentsHeaderStrip`: with the selection on `live1` the stripped header
contains `claude` and `Explore`; with `old1` selected and a tick it contains
`claude` and not `Explore`. With a source without sessions it contains
`no agent session`.

`TestMouseSelectionStopsFollow`: at 120x40 with `press(m, "5")`, a left press
on the first content row of the Agents panel selects `live1` and turns follow
off.

`TestAgentsPollErrorNotice`: with `pollErr["live1"]` set, a tick puts
`cannot read the session` in `m.noticeLine()`; a second tick does not renew
the notice (compare `m.note.at`); the view still has exactly `m.h` lines.

`TestAgentsManyIdleSessions`: sixty idle sessions `s00` to `s59`, follow off,
`press(m, "5")`. For each of 59 times: `press(m, "j")`, tick, and assert
`len(m.store.tracked) <= 1`. At the end `len(src.opened) == 60`, the selected
row is `s59`, and the view at 80x24 has exactly 24 lines of at most 80 cells.

`TestAgentsHostileTitles`: `hostile` is
`"\x1b[31mred\x1b[0m\x1b]0;pwned\x07\nline two " + strings.Repeat("x", 300)`.
A live session has it as its title, with a subagent that has it as its type
and its description. Under `useTheme` (true colour, so the renderer itself
never writes `\x1b[31m`), for each size of `matrix` with `press(m, "5")`: the
view has exactly `h` lines of at most `w` cells, and the raw `m.View()`
contains none of `"\x1b[31m"`, `"\x1b]0;"` and `"\x07"`.

`TestFinishedNotice`: with `live1` loaded, mark every running activity of its
snapshot done and tick: `m.noticeLine()` contains `claude finished`.

`TestSessionFlagOpensAgents` and `TestHomeOpensAgents` (in `screens_test.go`,
replacing the two tests Task 2 left there): `Options{Session: "old"}` gives
`m.screen == scGit`, `m.focus == pAgent`, the selected row `old1`,
`m.store.unfolded["old1"]`, follow off. On Home, `down` then `enter` gives the
same. The Home view lists both titles.

Older tests: delete `openAgent`, `TestFollowTracksNewActivity`,
`TestSubagentExpands`, `TestEditShowsDiff` and `TestOutChangesPane` (Task 5
brings the step tests back); in `TestAgentEmptyAndHeader`,
`TestSpinnerOnlyWhileRunning`, `TestViewFitsAllSizes`, `TestHeaderAndStatusFit`
and `TestViewFitsBothThemes` replace `openAgent(t, m)` by a tick and
`press(m, "5")`, and in `TestViewFitsBothThemes` replace the old panel's
states by `agents tree` and, after `press(m, "f", "home", " ")`,
`agents folded`. `TestTitleRows` expects `5 Agents · ● live`.

- [x] **Step 2: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestAgents|TestFollowKeepsFocusAndPopup|TestMouseSelectionStopsFollow|TestFinishedNotice|TestSessionFlagOpensAgents|TestHomeOpensAgents'`
Expected: build failure (`twoSessions`, `m.store`, `m.agents` undefined).

- [x] **Step 3: Wire the store into the model**: the fields, `New`,
`switchRepo`, the session-list handler, the tick handler, the snapshot
handler, the spinner.

- [x] **Step 4: Write `agents.go`**: rows, items, selection, keys, follow,
`syncAgents`, `openAgents`, `stripNodes`; delete `agentpanel.go`.

- [x] **Step 5: Re-point the consumers**: `view.go` (`panelTitle`, `panelTabs`,
`emptyText`, `panelSummary`, `mouse`), `keys.go` (`bindings`, `panelKey`,
`globalBindings`), `model.go` (`listOf`, `items`, `syncLists`), `mainview.go`
(`wantAgent`, `mainLines`, `scrollKey`, the deletions), `chrome.go`
(`stripChips`, `agentsStatusLine`), `home.go`.

- [x] **Step 6: Run the new tests and see them pass**, then the whole package,
then the task gate.

---

### Task 4: The live view of a node, and the Agents status line

**Files:**
- Create: `internal/tui/agents_main.go` (move `wantAgent` here from
  `mainview.go`)
- Modify: `internal/tui/mainview.go`, `live_render.go`, `chrome.go`
- Modify tests: `agents_test.go`, `render_test.go`

**Interfaces:**
- Consumes: `agentSel`, `agentRow`, `stripNodes`, `agentsStatusLine` from
  Task 3; `runLine`, `ctxRow`, `nodeSteps` from Task 2.
- Produces:

```go
// agents_main.go
func (m *Model) wantAgent() want
func (m *Model) nodeLive(n wnode, w, h int) []string // at most h rows of at most w cells
```

`mainKind`: `mkLive` becomes `mkNode` (the live view of the selected node).

**Rules:**

- `wantAgent` with a loaded snapshot: `want{ident: "node:" + row.key, kind:
  mkNode}`. The title is the session title for a session row and
  `<session title> › <label>` for a subagent row, plus ` · follow` while
  follow is on. The not-loaded case is as in Task 3.
- `mainLines` for `mkNode` draws `m.nodeLive(row.node, w, h)`.
- `nodeLive`, rows in order:
  1. `m.runLine(n, w)`;
  2. `m.ctxRow(n, w)` when it is not empty;
  3. `stallText(n, m.now())` in `ui.Warn` when it is not empty;
  4. a blank row;
  5. the steps, `m.nodeSteps(n, w, rows, "")`;
  6. when `h >= 14` and the node has a successful edit or write: a blank row,
     then the newest one drawn with
     `diffLines(linediff.Unified(old, new, 3), path, w, false)` (`path` is the
     activity's `File`, its `Title` when that is empty), cut to `h/2` rows.
     Nothing is drawn for an edit whose unified diff is empty.
  The steps take the rows that rows 1 to 4 and 6 leave. When `h` is too small
  for a step row, the head rows alone are returned, cut to `h`.
- `liveLines` and `liveFileRows` are deleted, with their part of
  `TestLiveRenderers`. `sessionMeta` and `liveRunOf` stay.
- `ctxLabel` has no caller left but its test: it is deleted, and its three
  assertions in `TestCtxLabelAndMeter` are made on `ctxRow` instead
  (`ctx 18k / 200k`, no window for an unknown model, `/ 1M` past 200k).
- `statusLine`: on the Git screen, while `m.focus == pAgent` and a row is
  selected, it returns `m.agentsStatusLine()`. That line keeps its segments
  (runner and tokens, node count, running count, cost) but is built from whole
  segments: a segment that does not fit ends the line, and nothing is cut with
  `…`.

- [x] **Step 1: Write the failing tests** in `agents_test.go`.

`TestNodeLive`: give `sa1` of `twoSessions()` usage
`{Input: 1200, Output: 300, CacheRead: 20000, Context: 21000}`, model
`claude-opus-4`, and an edit `e1` (`Title: "Edit x.go"`, `File: "x.go"`,
`OldText: "a\nb"`, `NewText: "a\nc"`, `Added: 1`, `Removed: 1`, done) after
`c2`. With the
selection on `live1`+`sa1` at 120x40, the stripped view contains, in this
order from top to bottom of the main pane: `claude-opus-4`, `ctx 21k / 200k`,
`Grep main`, `x.go`, `- b`, `+ c`; and the pane title `Fix login › Explore`.
`nodeLive` called directly for `h` from 1 to 40 and `w` in 20, 50, 100 never
returns more than `h` rows nor a row wider than `w`.

`TestNodeLiveStall`: with `m.clock` two minutes after the node's last
activity time and the node running, the pane contains `no activity for 2m`.

`TestNodeLiveEmpty`: a live session with no activity and a subagent without
activities, both selected in turn: the pane contains
`waiting for the first output…` and the view fits.

`TestAgentsStatusLine`: with `press(m, "5")` the stripped status line contains
`claude`, `tok`, `3 nodes` and `running`; with `press(m, "1")` it contains
`● idle`. For every width from 30 to 120 with Agents focused: at most `w`
cells and no `…`.

- [x] **Step 2: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestNodeLive|TestAgentsStatusLine'`
Expected: build failure (`nodeLive` undefined).

- [x] **Step 3: Implement** `nodeLive`, the `mkNode` kind, the new
`wantAgent`, the status line; delete what the rules name.

- [x] **Step 4: Run them and see them pass**, then the whole package, then the
task gate.

---

### Task 5: Drill-down into a node

**Files:**
- Modify: `internal/tui/agents.go`, `agents_main.go`, `view.go`, `keys.go`,
  `model.go`, `nodes.go`
- Modify tests: `agents_test.go`, `view_test.go`

**Interfaces:**
- Consumes: Tasks 1 to 4.
- Produces:

```go
// agents.go
const (
	drillSteps = iota
	drillFiles
)

// agentDrill is level 1 of the panel: one node's steps and files.
type agentDrill struct {
	sid, node string // the session and the node
	tab       int    // drillSteps or drillFiles
	steps     list
	files     list
}

// agentsPanel gains
drill *agentDrill

func (m *Model) drillNode() (wnode, bool)     // the drilled node; false when it is gone
func (m *Model) drillActs() []agent.Activity  // the activities its Files tab covers
```

**Rules:**

- `enter` on a tree row sets `drill` to that session and node, on the Steps
  tab. With follow on, the Steps cursor sits on the newest step.
- Panel title: `5 Agents › <name>`, where the name is the session title for a
  root node and the label for a subagent, plus ` · follow` while follow is on.
  Tabs `Steps` and `Files` when the panel is tall enough for a tab bar
  (`panelTabsH`); otherwise the title names the tab the way Branches does
  (` · Files`). `[` and `]` switch the tab.
- Steps tab: one row per activity of the node's own thread, oldest first:
  `activityLine(act, now, w)`, its glyph replaced by `m.spinFrame()` in
  `ui.Accent` while the step runs. Key: the activity id. `plain`: the title.
  Empty text: `no activity yet`.
- Files tab: `liveFiles(m.drillActs())`, one row per file: the path
  (`tailPath`) left, `diffCounts` right. Key: the path. Empty text:
  `no file changes`. `drillActs` is the node's activities for a subagent; for
  a root node, the root's activities followed by every subagent's, in subagent
  order.
- Keys at level 1:

| Key | Action |
|---|---|
| `j k up down home end G J K` | move in the tab's list; follow off |
| `[` `]` | previous, next tab |
| `enter` on a subagent step whose node exists | drill into that node, Steps tab; its session is unfolded |
| `enter` on any other step, or on a file | `m.mainFocus = true` |
| `enter` on an empty list | nothing |
| `f` | toggle follow, as at level 0 |
| `esc` | `drill = nil`; the tree selection is the row of the node that was drilled |

- Follow at level 1: after every applied snapshot the Steps cursor moves to
  the newest step. The drill never changes node by itself; `followAgents`
  leaves the tree selection alone while a drill is open.
- The drill closes (`drill = nil`) when its session is no longer listed or its
  node is no longer among the session's nodes.
- For as long as a drill is open, the tree selection is the row of the drilled
  node: it is set on `enter`, and again when `enter` on a subagent step
  changes the node. So `syncAgents` needs no change to keep the drilled
  session tracked.
- `listOf(pAgent)` and `items(pAgent, w)` return the list and the rows of what
  shows: the tree, the steps or the files. A click or wheel that moves a list
  of the panel turns follow off.
- Main pane while drilled:

| State | Main pane |
|---|---|
| Steps tab, follow on | the live view of the node (`mkNode`), title as in Task 4 |
| Steps tab, follow off | `activitySections(act, snap)` of the selected step; ident `"step:" + sid + ":" + act.ID`; title the step's kind |
| Files tab | one section, `diff: true`, `path` the file: the `linediff.Unified(old, new, 3)` texts of the successful edits and writes of that file among `drillActs`, in order, joined; ident `"nfile:" + sid + ":" + node + ":" + path`, ver the number of activities; title `Diff <path>` |
| nothing selected | `want{}` |

- A file is named the way `liveFiles` names it (the activity's `File`, its
  `Title` when that is empty, on one line), so the rows of the Files tab and
  the edits of the section match.
- Footer bindings: level 0 `{"enter", "steps"}`, `{" ", "fold"}`,
  `{"f", "follow"}`; level 1 `{"enter", "open"}`, `{"[", "prev tab"}`,
  `{"]", "next tab"}`, `{"f", "follow"}`, `{"esc", "back"}`.
- The header strip and the status line follow the drilled session while a
  drill is open.

- [x] **Step 1: Write the failing tests** in `agents_test.go`, on
`twoSessions()` with the edit `e1` of Task 4 added to `sa1` and an edit `e0`
(`File: "root.go"`, `OldText: "x"`, `NewText: "y"`, done) added to the main
thread of `live1`.

`TestDrillIntoSteps`: select `live1`+`sa1`, `enter`: `m.agents.drill` is set
to `live1`, `sa1`, `drillSteps`; the row keys are `c1`, `c2`, `e1`; at 120x40
the stripped view contains `5 Agents › Explore`, `Steps` and `Files`.

`TestDrillFollow`: with follow on, the Steps cursor is on `e1` and the main
pane is the live view (`m.main.kind == mkNode`). Add a step `c9` to `sa1` and
tick: the cursor is on `c9`. `k` turns follow off and the main pane shows the
selected step (`m.main.kind == mkSections`). Add `c10` and tick: the cursor has not
moved. A new running subagent `sa3` in `live1` plus a tick leaves
`m.agents.drill.node == "sa1"`.

`TestDrillStepDetail`: follow off. With `e1` selected, `m.main.secs` has one
section with `diff` set whose text contains `-b\n+c`, and the view contains
`x.go` and `+ c`. With a message step selected (`p1` of `sa2`), the view
contains `The plan`.

`TestDrillSubagentStepOpensItsNode`: drill into the root of `live1`, select
the step `t1`, `enter`: `m.agents.drill.node == "sa1"` and the tab is Steps.
`esc` selects the row `live1`+`sa1` in the tree.

`TestDrillFilesTab`: drill into `sa1`, `]`: the row keys are `x.go`; the main
pane contains `x.go`, `- b` and `+ c`. Drill into the root of `live1`, `]`:
the row keys contain `root.go` and `x.go`. `[` goes back to Steps.

`TestDrillEnterAndEsc`: in `sa1`'s Steps with `c1` selected, `enter` sets
`m.mainFocus`; `esc` clears it and the drill is still open; `esc` again closes
the drill and the tree selection is `live1`+`sa1`.

`TestDrillKeepsItsTracker`: follow off, drill into `old1`, then ticks: `old1`
stays tracked while the drill is open, though it is idle and folded. After
`esc`, `k` and a tick it is no longer tracked.

`TestDrillLeavesWhenSessionVanishes`: drill into `old1`, remove `old1` from
`src.sessions`, deliver a new session list (`press(m, "R")`): the drill is
nil, the view has exactly `m.h` lines.

`TestDrillEmptyNode`: a subagent without activities: `enter` on its row opens
the drill, the view contains `no activity yet`, and `enter` there changes
nothing (`m.mainFocus` false, the drill unchanged). Its Files tab says
`no file changes`.

`TestDrillHostileStep`: a command step whose title and detail are the
`hostile` string of Task 3. Under `useTheme`, for each size of `matrix`,
drilled, with Agents focused and that step selected with follow off: the view
has exactly `h` lines of at most `w` cells, and the raw `m.View()` contains
none of `"\x1b[31m"`, `"\x1b]0;"` and `"\x07"`.

`TestMouseInDrillStopsFollow`: a left press on a step row selects it and
turns follow off.

In `view_test.go`, `TestViewFitsBothThemes` gains the states `drill steps`,
`drill step detail` (follow off), `drill files` and `drill main focus`.
`TestFooterEndsWithItsAnchor` gains the drilled panel (anchor `help`).

- [x] **Step 2: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestDrill|TestMouseInDrillStopsFollow'`
Expected: build failure (`m.agents.drill` undefined).

- [x] **Step 3: Implement the drill**: the state, the rows of both tabs, the
keys, `listOf` and `items`, the title and tabs, the bindings.

- [x] **Step 4: Implement the main pane of the drill.**

- [x] **Step 5: Run them and see them pass**, then the whole package, then the
task gate.

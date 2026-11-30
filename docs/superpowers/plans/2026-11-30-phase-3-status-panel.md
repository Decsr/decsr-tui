# Phase 3: Status Panel and One Screen Implementation Plan

Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the workspace the only screen: a Status panel takes the place
of Home, the panels get their final order (Status, Agents, Files, Branches,
Commits, Stash), and the program picks its starting focus from what is running.

**Architecture:** The layout engine learns a third kind of panel, one that is
always three rows, and which panel takes the free rows when the focused one is
of that kind. The Status panel is one row; while it has focus the main pane
draws a display-only dashboard from the parts Home is made of. Then Home and
the screen switch are deleted, and the first session list decides the focus.

**Tech Stack:** Go 1.26, Bubble Tea v1, Lip Gloss, `internal/ui`.

**Spec:** `docs/superpowers/specs/2026-11-30-one-workspace-design.md`, sections
1 (The screen), 2 (Layout engine), 3 (Header, footer), 4 (Status panel), 10
(Keys), 11 (Startup) and 12 (Removed). This plan is phase 3 of its Build
phases.

Out of this phase: sessions of other worktrees (phase 4), the lane graph and
branch drill-down (phase 5), file marks, commit marks and jumps (phase 6), the
docs (phase 7).

## Global Constraints

- No new dependency. Only `internal/tui` changes. `internal/agent`,
  `internal/git`, `internal/ui` and `internal/config` are not touched.
- The decsr-tui program never starts or talks to an agent.
- No git action or popup changes. The only key changes are the panel numbers
  (`1` to `6`) and the removal of `H`, of `G` as a screen key, and of Home's
  own keys.
- No config key and no command line flag is added.
- No worker runs `git add`, `git commit`, `git stash`, `git checkout`,
  `git reset` or any other command that changes the repository. The owner
  commits after the phase.
- No test starts an agent CLI or reads the real `~/.claude`, `~/.codex` or
  opencode directories. Tests use `fakeSource` and temporary repos.
- Nothing written (code comments, test names, messages) names an AI tool or
  model as its author.
- Match the existing style of `internal/tui`: a short doc comment on every
  function and type, the existing helpers before new ones.
- A test names a panel through the helpers `pk` and `pn` (Task 2), never by a
  literal number. A test reuses one model where the state allows.
  `go test ./internal/tui/ -count=1` stays under 45 s.
- Anti-goals from the spec, which every task must hold:
  - a side panel never vanishes without a title row or a place in the strip;
  - no line is wider than the terminal, no key hint or header item is cut;
  - follow, and the startup rule, never move the focus away from a panel the
    user chose.
- Every task ends with all three clean: `gofmt -l ./cmd ./internal` prints
  nothing, `go vet ./...` and `go test ./...` pass.

## Review Focus

Five conditions the spec implies and a user will hit. Each has its test in the
task that owns the code.

1. **Keys from the old screens** (`H`, `W` and `G`). `H` and `W` do nothing at
   all on any panel; `G` only goes to the bottom of a list. Test
   `TestOldScreenKeysDoNothing`, Task 3.
2. **The Status dashboard in every pane size**, with and without sessions: the
   logo with stars only when the pane is at least 62 x 24, the wordmark below
   that, sections dropped whole when it is short. Test `TestStatusDashboard`,
   Task 2.
3. **The startup rule acting late.** A session that goes live after startup
   does not move the focus, and a first list that arrives after the user has
   already chosen a panel does not either. Test
   `TestStartupDoesNotStealFocusLater`, Task 3.
4. **A custom command while Status has focus.** Only global ones apply; a
   `files` command does not run from there. Test `TestStatusCustomContext`,
   Task 2.
5. **An odd repository state**: detached HEAD in the middle of a rebase. The
   Status row and the dashboard say so and fit. Test
   `TestStatusOddRepoStates`, Task 2.

---

### Task 1: Panel kinds in the layout engine

**Files:**
- Modify: `internal/tui/layout.go`, `internal/tui/layout_test.go`
- Modify: `internal/tui/view.go` (`panelSmall` becomes `panelKinds`; the call
  in `layout`)

**Interfaces:**
- Consumes: the engine of phase 1.
- Produces:

```go
// layout.go
type panelKind int

const (
	kindRegular panelKind = iota // openMin rows when open without focus
	kindSmall                    // smallH rows unless it has focus
	kindFixed                    // smallH rows whenever it is open
)

// layoutIn: this field replaces small []bool
kinds []panelKind // one per side panel, in panel order

// view.go
var panelKinds = [numPanels]panelKind{pStash: kindSmall}
```

**Rules** (everything not named here stays as it is):

- `base(i)` is `smallH` for a small or a fixed panel, `openMin` for a regular
  one. `need` keeps its formula.
- The **grow panel** is the focused panel, unless that one is fixed: then it is
  the first regular panel in panel order, or the focused one when there is no
  regular panel.
- **Shared:** a fixed panel gets `smallH`; a small panel gets `smallH` unless
  it is the grow panel; every regular panel other than the grow panel gets
  `u = max(openMin, (rem/2 - smallH*s) / r)`, where `s` counts the small and
  fixed panels other than the grow panel and `r` the regular panels other than
  it; the grow panel gets what is left.
- **Collapsed** with a fixed panel focused: that panel gets `smallH`, the grow
  panel gets `rem - smallH - (n-2)`, every other panel one row. With any other
  focus it is as today.
- **Strip:** as today; the focused panel takes `rem-1` rows whatever its kind.
- **One window only** (added after the final review): where the panels would
  be alone (no main focus, and the single arrangement or `modeFull`), a focused
  fixed panel gives what main focus gives: the strip row and the main pane
  under it, no panels. Its content is the main pane's.
- With no fixed panel in `kinds`, every result is what it is today.

- [x] **Step 1: Change the tests first.** In `layout_test.go` the fixture
becomes `kinds` (`regular, regular, regular, small, regular`) and every
existing case keeps its expected values. Add:

`TestLayoutRectsSixPanels`, with
`kinds = fixed, regular, regular, regular, regular, small` (ids 0 to 5, here
St, Ag, Fi, Br, Co, Sh):

| Case | Input | side | panels (id: x,y,w,h) | strip | log | main |
|---|---|---|---|---|---|---|
| a | 120x40 focus Ag, log on | shared | St 0,0,42,3 · Ag 0,3,42,15 · Fi 0,18,42,5 · Br 0,23,42,5 · Co 0,28,42,5 · Sh 0,33,42,3 | – | – | 42,0,78,36 |
| b | 120x40 focus St | shared | the same six rectangles as case a | – | – | 42,0,78,36 |
| c | 120x40 focus Sh | shared | St 0,0,42,3 · Ag 0,3,42,5 · Fi 0,8,42,5 · Br 0,13,42,5 · Co 0,18,42,5 · Sh 0,23,42,13 | – | – | 42,0,78,36 |
| d | 200x50 focus Fi, log on | shared | St 0,0,56,3 · Ag 0,3,56,5 · Fi 0,8,56,20 · Br 0,28,56,5 · Co 0,33,56,5 · Sh 0,38,56,3 | – | 0,41,56,5 | 56,0,144,46 |
| e | 80x24 focus Fi | collapsed | St 0,0,30,1 · Ag 0,1,30,1 · Fi 0,2,30,15 · Br 0,17,30,1 · Co 0,18,30,1 · Sh 0,19,30,1 | – | – | 30,0,50,20 |
| f | 80x24 focus St | collapsed | St 0,0,30,3 · Ag 0,3,30,13 · Fi 0,16,30,1 · Br 0,17,30,1 · Co 0,18,30,1 · Sh 0,19,30,1 | – | – | 30,0,50,20 |
| g | 30x12 focus St | – | none | 0,0,30,1 | – | 0,1,30,7 |
| h | 60x20 focus Ag | collapsed | St 0,0,60,1 · Ag 0,1,60,6 · Fi 0,7,60,1 · Br 0,8,60,1 · Co 0,9,60,1 · Sh 0,10,60,1 | – | – | 0,11,60,5 |
| i | 45x18 focus Co | collapsed | St 0,0,45,1 · Ag 0,1,45,1 · Fi 0,2,45,1 · Br 0,3,45,1 · Co 0,4,45,9 · Sh 0,13,45,1 | – | – | – |
| j | 60x20 focus St | collapsed | St 0,0,60,3 · Ag 0,3,60,4 · Fi 0,7,60,1 · Br 0,8,60,1 · Co 0,9,60,1 · Sh 0,10,60,1 | – | – | 0,11,60,5 |
| k | 120x40 full, focus St | – | none | 0,0,120,1 | – | 0,1,120,35 |

`TestLayoutInvariants` runs over both fixtures. Its last rule becomes: with
`sideShared`, no panel is taller than the grow panel; and it gains: an open
fixed panel that is not alone under a strip has `h == smallH`.

- [x] **Step 2: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestArrangement|TestLayoutRects|TestLayoutInvariants'`
Expected: build failure (`kinds`, `kindFixed` undefined).

- [x] **Step 3: Implement the kinds** in `computeLayout`, and switch `view.go`
to `panelKinds`.

- [x] **Step 4: Run them and see them pass**, then the whole package (nothing
on screen changes in this task), then the task gate.

---

### Task 2: The Status panel and the panel order

**Files:**
- Create: `internal/tui/status.go`, `internal/tui/status_test.go`
- Modify: `internal/tui/model.go`, `view.go`, `keys.go`, `custom.go`,
  `mainview.go`, `home.go`
- Modify tests: every test file that jumps to a panel by its number or names a
  panel in an expected string

**Interfaces:**
- Consumes: `kindFixed` from Task 1.
- Produces:

```go
// model.go
const (
	pStatus panelID = iota
	pAgent
	pFiles
	pBranches
	pCommits
	pStash
	numPanels
)

var panelNames = [numPanels]string{"Status", "Agents", "Files", "Branches", "Commits", "Stash"}

// view.go
var panelKinds = [numPanels]panelKind{pStatus: kindFixed, pStash: kindSmall}
// groupColor[pStatus] is ui.Accent

// mainview.go
mkStatus // mainKind: the dashboard of the Status panel

// status.go
func (m *Model) statusRow() string            // "decsr-tui → main ↑1 ↓2 · REBASING"
func (m *Model) statusBody(w, h int) []string // the dashboard: at most h rows of at most w cells
func renderLogo(w, h int, pinDark bool) []string // moved from home.go; gains pinDark

// model_test.go
func pk(p panelID) string // the key that jumps to panel p: "1" for the first
func pn(p panelID) string // "<number> <Name>" of panel p, as a panel title shows it
```

**Behaviour:**

- **Order and keys.** The panels are Status, Agents, Files, Branches, Commits,
  Stash, top to bottom. `1` to `6` jump to them; `tab` and `shift+tab` follow
  the order. `globalBindings` says `jump to panel 1-6`. The strip lists six.
- **The Status panel** is one row, drawn by `statusRow`, and is not a list: it
  has no cursor and no selected-row background. With Status focused, `j`, `k`,
  `enter`, `space` and `/` do nothing (`/` opens no filter). It has no bindings
  of its own, so its footer is the general hints only.
  - `statusRow`: the repository name bold, ` → ` dim, the branch (or
    `(detached)`), ahead and behind in `ui.Warn` (` ↑1 ↓2`, each only when not
    zero), and ` · <STATE>` in `ui.Fail` while a merge or rebase is under way.
  - Title `1 Status`. Its title-row summary is `<repo> → <branch>`.
  - Focus colour `ui.Accent`. Custom command context: `global`.
- **The dashboard.** While Status has focus the main pane has the title
  `Status`, kind `mkStatus`, and draws `statusBody`, display only:
  1. the logo block, `renderLogo(w, h, false)`: the stars and the block logo
     when the pane is at least 62 x 24, the one-line wordmark when it is at
     least 12 rows, nothing below;
  2. `Repo` (a `ui.PaneLabel`) and the rows of `repoRows` (branch, state, file
     counts);
  3. `Sessions · <n> live · <m> idle` and one row per session in store order,
     as many as fit: live dot, runner badge, title, and at the right
     `<k> nodes · <age>` when its nodes are loaded, else the age. Without
     sessions, the row of `emptyText(pAgent)`;
  4. `Keys` and two rows of tips:
     `2 agents  3 files  4 branches  5 commits  6 stash` and
     `enter deeper  esc back  + _ screen mode  ? help  q quit`.
  One blank row separates the blocks. When the rows do not fit `h`: the Keys
  block goes first, then session rows from the bottom, then the logo block;
  what is left is cut to `h`.
- **Home** keeps working in this task. It calls the moved `renderLogo` with
  `pinDark` true, and `repoRows` from `status.go`.
- Everything indexed by a panel follows the new constants: `listOf`, `items`,
  `panelKey`, `bindings`, `context`, `panelTitle`, `panelSummary`,
  `emptyText`, `want`, the mouse.

- [x] **Step 1: Make the tests independent of panel numbers**, with the old
order still in place. Add `pk` and `pn` to `model_test.go`. Replace every
literal panel jump in a test (`press(m, "5")`, `"esc", "2"`, the loops over
`"1"` to `"5"`) by `pk(...)`, and every panel name in an expected string
(`"2 Branches · main"`, `"[1 Files]"`, `"5 Agents · follow"`) by `pn(...)`.
Loops run over every panel (`for p := panelID(0); p < numPanels; p++`).

Run: `go test ./internal/tui/ -count=1`
Expected: PASS, with nothing but tests changed.

- [x] **Step 2: Write the failing tests** in `status_test.go`.

`TestPanelOrder`: `pn` gives `1 Status`, `2 Agents`, `3 Files`, `4 Branches`,
`5 Commits`, `6 Stash`; pressing `"1"` to `"6"` focuses them in that order;
from Status, six `tab` presses visit the other five and come back.

`TestStatusRow`: at 120x40 with focus on Files the view contains `1 Status`
and `<repo> → main` (`repo` is `filepath.Base(m.repo.Dir)`). With
`m.head.Ahead = 2` it contains `↑2`. At 80x24 with focus on Files it contains
`1 Status · <repo> → main` (the title row).

`TestStatusDashboard` (Review Focus 2), on `workspaceModel` with
`press(m, pk(pStatus))`:
- at 200x60 the view contains `git + live agent watcher`, `Repo`, `BRANCH`,
  `Sessions · 1 live · 0 idle`, `Fix things`, `Keys` and `enter deeper`, and
  `m.main.title == "Status"`;
- at 100x30 (the pane is under 62 cells) it contains
  `git + live agent watcher` and `Repo`, and not the first star row
  (`logoStarsTop` trimmed);
- on a model without sessions it contains
  `no claude sessions for this repo yet`;
- for every size of `matrix` the view has exactly `h` lines of at most `w`
  cells;
- `m.statusBody(w, h)` for `h` from 1 to 60 and `w` in 20, 61, 62, 100 never
  returns more than `h` rows nor a row wider than `w`.

`TestStatusPanelIsNotAList`: with Status focused, each of `j`, `k`, `enter`,
`space`, `/` leaves `m.focus`, `m.mainFocus` and `m.popup` (nil) unchanged.

`TestStatusCustomContext` (Review Focus 4): with one custom command in context
`files` on `Y` and one global on `U`: from Status, `Y` runs nothing and `U`
runs its command (the command log shows it).

`TestStatusOddRepoStates` (Review Focus 5): detach HEAD in the test repo
(`git checkout -q --detach`), `press(m, "R")`, set a rebase state in
`m.state`: `ansi.Strip(m.statusRow())` contains `(detached)` and `REBASING`;
with focus on Status, every size of `matrix` gives exactly `h` lines of at
most `w` cells.

- [x] **Step 3: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestPanelOrder|TestStatus'`
Expected: build failure (`pStatus`, `statusBody` undefined).

- [x] **Step 4: Add the panel**: the constants, names, kinds, colour, keys,
context, and every function indexed by a panel.

- [x] **Step 5: Write `status.go`**: `statusRow`, the Status panel box, the
moved logo and repo functions, `statusBody`, and the `mkStatus` main pane.

- [x] **Step 6: Run the new tests and see them pass**, then the whole package
(the helpers of Step 1 carry the older tests to the new numbers), then the
task gate.

---

### Task 3: One screen and the startup rule

**Files:**
- Delete: `internal/tui/home.go`
- Create: `internal/tui/startup_test.go`
- Modify: `internal/tui/chrome.go`, `keys.go`, `view.go`, `model.go`,
  `agents.go`, `status.go`, `styles.go`
- Modify tests: `model_test.go`, `screens_test.go`, `chrome_test.go`,
  `layout_view_test.go`, `agents_test.go`

**Interfaces:**
- Consumes: Tasks 1 and 2.
- Produces:

```go
// agents.go: agentsPanel gains
pin string // the session follow is limited to; "" for every live session

// status.go
func renderLogo(w, h int) []string // pinDark is gone

// model_test.go
func newStartupModel(t *testing.T, src *fakeSource, opts Options) *Model // like newTestModelOpts, but the focus is left where startup put it
```

**Behaviour:**

- **One screen.** These are gone: `screen`, `scHome`, `scGit`, the `screen` and
  `home` fields, `screenKey`, `screenInfo`, `screenBindings`, `tabs`, the tabs
  slot of the header, everything in `home.go`, `paintBackground`, `pixelBox`,
  `panelTop` in `styles.go`, and every `m.screen` test. `Update` always syncs
  the main pane. `H` is no key any more; `G` is only the bottom of a list.
- **Header:** `◆ decsr`, then by priority the branch chip, the state chip, the
  network command, ahead and behind, the repository name; the agent strip at
  the right. The rule of phase 1 is unchanged.
- **Footer** of a focused panel: its bindings, then `+ mode`, `q quit`,
  `? help`. **Help:** title `Keybindings · <panel name>`; the sections are the
  panel's keys, Global and Custom.
- **Startup.** The focus starts on Status. When the first session list
  arrives:
  1. a `--session` prefix that matches: `openAgents` for that session, as
     today;
  2. else, when a listed session is live, the focus is still Status and no
     popup is open: the focus goes to Agents with follow on;
  3. else nothing changes.
  No later list moves the focus.
- **`--session` and follow.** `openAgents` sets `pin` to the opened session.
  While `pin` is set, `followAgents` at the tree only looks at that session.
  `toggleFollow` clears `pin`, and it is cleared when its session is no longer
  listed.
- **Tests' models.** `newTestModelOpts` sets `m.focus = pFiles` after startup,
  as the git tests expect; `newStartupModel` does not.

- [x] **Step 1: Write the failing tests** in `startup_test.go`.

`TestStartupOnStatusWhenNothingRuns`: with a source that lists only idle
sessions, and with one that lists none: `m.focus == pStatus` and the view
contains `git + live agent watcher`.

`TestStartupOnAgentsWhenASessionIsLive`: with `fakeAgent()`: `m.focus ==
pAgent` and `m.agents.follow`; after a tick the selected row is the running
subagent's.

`TestStartupWithSessionFlag`:
- `twoSessions()` and `Options{Session: "old"}`: `m.focus == pAgent`, the
  selected row is `old1`, follow off;
- `twoSessions()` plus a second live session `b` that started after `live1`,
  and `Options{Session: "live"}`: after two ticks the selected row belongs to
  `live1` and `m.agents.pin == "live1"`; after `f` and `f` again the pin is
  empty and the selected row belongs to `b`.

`TestStartupDoesNotStealFocusLater` (Review Focus 3):
- start with idle sessions only (focus Status), `press(m, pk(pFiles))`, make a
  session live in the source, `press(m, "R")` and tick twice:
  `m.focus == pFiles`;
- build a model with `New`, send it a window size and `pk(pCommits)` before
  the startup commands are drained, then drain them with `fakeAgent()` as the
  source: `m.focus == pCommits`.

`TestOldScreenKeysDoNothing` (Review Focus 1): on each of the six panels,
`H` and `W` leave `m.focus`, `m.mainFocus`, `m.popup` (nil) and the cursor of
the panel's list unchanged, and the view has exactly `m.h` lines. On Commits
with three commits, `G` puts the cursor on the last one and the focus stays
on Commits.

`TestHeaderHasNoTabs`: at 200 and at 60 columns the stripped header contains
neither `Home` nor `Git`.

Older tests: delete `homeModel`, `TestHomeOpensAgents` and the Home part of
`TestScreensFitBothThemes`; `TestTooSmall` and `TestFooterEndsWithItsAnchor`
lose their screen loops; `TestHeaderDropsWholeItems` loses the tabs item;
`TestOpenAgentsClosesTheDrill` calls `m.openAgents` directly; the start-screen
assertions of `TestSessionFlagOpensAgents` become startup assertions.

- [x] **Step 2: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestStartup|TestOldScreenKeysDoNothing|TestHeaderHasNoTabs'`
Expected: build failure (`newStartupModel`, `m.agents.pin` undefined).

- [x] **Step 3: Remove Home and the screen switch**, with everything only
they used.

- [x] **Step 4: Implement the startup rule and the pin.**

- [x] **Step 5: Run the new tests and see them pass**, then the whole package,
then the task gate.

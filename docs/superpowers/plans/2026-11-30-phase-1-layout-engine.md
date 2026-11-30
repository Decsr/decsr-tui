# Phase 1: Layout Engine Implementation Plan

Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Put today's Git screen on one layout engine with lazygit's scaling
rules, screen modes and a too-small message, and make the header, footer and
status line drop whole items instead of cutting text.

**Architecture:** A pure function, `computeLayout`, turns the terminal size, the
focus and the screen mode into rectangles. `Model.layout()` feeds it and
`gitBody` draws whatever rectangles come back, so no drawing code decides sizes.
The chrome gets its own fitting rules in `chrome.go`. Home and Watch keep their
bodies in this phase; they only get the shared chrome rules and the too-small
message.

**Tech Stack:** Go 1.26, Bubble Tea v1, Lip Gloss, `internal/ui`.

**Spec:** `docs/superpowers/specs/2026-11-30-one-workspace-design.md`, sections
2 and 3, Tests and Anti-goals. This plan is phase 1 of its Build phases.

## Global Constraints

- No new dependency. Go, Bubble Tea v1, Lip Gloss and `internal/ui` only.
- Only `internal/tui` changes in this phase. `internal/git`, `internal/agent`
  and `internal/ui` are not touched.
- No git action, key or popup of the Git screen changes, apart from the two new
  keys `+` and `_`.
- No worker runs `git add`, `git commit`, `git stash`, `git checkout`,
  `git reset` or any other command that changes the repository. The owner
  commits after the phase.
- No test starts an agent CLI or reads the real `~/.claude`, `~/.codex` or
  opencode directories. Tests use `fakeSource` and temporary repos, as today.
- Nothing written (code comments, test names, messages) names an AI tool or
  model as its author.
- Match the existing style of `internal/tui`: short doc comments on every
  function, the existing helpers (`fit`, `lenW`, `ansiTrunc`, `sDim`, `chip`,
  `keycap`) before new ones.
- Anti-goals from the spec, which every task must hold:
  - a side panel never vanishes without a title row or a place in the strip;
  - no key hint or header item is cut mid-word, and no line is wider than the
    terminal;
  - content never floats in an overlay.
- Every task ends with all three clean: `gofmt -l ./cmd ./internal` prints
  nothing, `go vet ./...` and `go test ./...` pass.

## Review Focus

Five conditions the spec implies and a user will hit. Each has its test in the
task that owns the code.

1. **Resizing with the staging view, the rebase todo or a popup open**, across
   every arrangement threshold: the view still fits and the open thing stays
   open. Test `TestResizeKeepsModalUsable`, Task 2.
2. **A long branch name or session title** (60 cells): the header still fits
   and keeps the state chip; a title row cuts the name with `…` and fits.
   Tests `TestLongBranchInTitleRow`, Task 2, and `TestHeaderWithLongBranch`,
   Task 3.
3. **A mouse click or wheel on a title row, the strip or a border**: a title
   row focuses its panel; the others change nothing and do not panic. Test
   `TestMouseOnCollapsedPanels`, Task 2.
4. **A terminal under 30 x 8 while a popup is open**: the too-small message
   shows alone; growing back shows the popup again. Test `TestTooSmall`,
   Task 2.
5. **No colour (`NO_COLOR`)**: the strip marks the focused panel with brackets,
   since bold and colour are gone. Test `TestStripWithoutColour`, Task 2.

---

### Task 1: The layout engine

**Files:**
- Create: `internal/tui/layout.go`
- Create: `internal/tui/layout_test.go`
- Modify: `internal/tui/view.go` (move `rect`, `panelRect` and `logRows` to
  `layout.go` unchanged; nothing else)

**Interfaces:**
- Consumes: `panelID`, `numPanels` from `model.go`.
- Produces, all in `layout.go`:

```go
type arrangement int

const (
	arrTooSmall arrangement = iota // under minTermW x minTermH
	arrSingle                      // only the focused window
	arrStacked                     // side panels over the main pane
	arrSide                        // side column left, main pane right
)

type screenMode int

const (
	modeNormal screenMode = iota
	modeHalf
	modeFull
)

type sideKind int

const (
	sideShared    sideKind = iota // every panel open
	sideCollapsed                 // the focused panel open, the others one-line title rows
	sideStrip                     // one strip row, then the focused panel
)

const (
	minTermW, minTermH = 30, 8  // under either: arrTooSmall
	stackBelowW        = 80     // narrower, and at least shortBelowH tall: arrStacked
	singleBelowW       = 60     // narrower, and under shortBelowH tall: arrSingle
	shortBelowH        = 20
	chromeRows         = 4      // header, notice line, status line, footer
	sideMinW, sideMaxW = 30, 56 // the side column is 35% of the width, clamped to this
	openMin            = 5      // an open panel without focus: 3 content rows
	smallH             = 3      // a small panel without focus
	focusMin           = 10     // the focused panel when every panel is open
	collapsedFocusMin  = 5      // the focused panel under title rows; with less the strip is used
	stackFocusMin      = 6      // stacked: the side section holds the title rows plus this
	logRows            = 5
	logFocusMin        = 16     // the command log shows only while the focused panel keeps this
)

type layoutIn struct {
	w, h      int     // terminal size in cells
	small     []bool  // one per side panel, in panel order: smallH rows unless focused
	focus     panelID // the focused side panel; it owns the main pane while that has focus
	mainFocus bool    // the main pane has focus (scroll mode, staging view, rebase todo)
	mode      screenMode
	wantLog   bool // the command log is switched on
}

type layoutOut struct {
	arr    arrangement
	side   sideKind    // how the side panels are drawn
	panels []panelRect // in panel order; h == 1 is a title row, h >= 3 an open panel
	strip  rect        // the one-line panel strip; h == 0 when not shown
	log    rect        // the command log; h == 0 when not shown
	main   rect        // the main pane; w == 0 when not shown
}

func computeLayout(in layoutIn) layoutOut
```

Every rectangle is in body coordinates: `(0,0)` is the first cell under the
notice line, and the body is `W x bh` with `W = in.w`, `bh = in.h - chromeRows`.
`n` is `len(in.small)`.

**The rules `computeLayout` implements:**

1. Arrangement, from the terminal size:

| Condition | Arrangement |
|---|---|
| `w < 30` or `h < 8` | `arrTooSmall`: no rectangle at all |
| `w < 80` and `h >= 20` | `arrStacked` |
| `w < 60` and `h < 20` | `arrSingle` |
| otherwise | `arrSide` |

2. Which windows show:

| Case | Result |
|---|---|
| `mainFocus` and (`arrSingle` or mode is not normal) | Main alone: `strip = {0,0,W,1}`, `main = {0,1,W,bh-1}`, no panels |
| not `mainFocus` and (`arrSingle` or `modeFull`) | Panels alone: the side section is the whole body `{0,0,W,bh}`, never shared, no main, no log |
| `arrSide` otherwise | Section `{0,0,lw,bh}`, `main = {lw,0,W-lw,bh}`, log allowed. `lw = clamp(W*35/100, 30, 56)`; in `modeHalf`, `lw = W/2` |
| `arrStacked` otherwise | Section `{0,0,W,sh}`, `main = {0,sh,W,bh-sh}`, no log. `sh = max(bh*40/100, n-1+stackFocusMin)`; in `modeHalf`, `sh = max(bh/2, n-1+stackFocusMin)` |

3. Inside a side section of height `sh`:

- `base(i)` is `smallH` for a small panel, else `openMin`.
  `need = sum of base(i) + focusMin - openMin`.
- **Log** (only where allowed): shown when `wantLog` and
  `sh - logRows >= need - focusMin + logFocusMin`. It takes the last `logRows`
  rows of the section. `rem` is `sh` minus the log.
- **Shared** (only where allowed), when `rem >= need`: an unfocused small panel
  gets `smallH`; every other unfocused panel gets
  `u = max(openMin, (rem/2 - smallH*smallOthers) / regularOthers)` with integer
  division; the focused panel gets what is left.
- **Collapsed**, else when `rem >= n-1+collapsedFocusMin`: each unfocused panel
  is one row, the focused one gets `rem-(n-1)`.
- **Strip**, else: the first row is `strip`, the focused panel gets `rem-1`
  rows, and `panels` holds only the focused panel.
- Panels are stacked top to bottom in panel order, with the section's `x` and
  width.

- [x] **Step 1: Write the failing tests** in `layout_test.go`.

Shared fixture: `small := []bool{false, false, false, true, false}` (Files,
Branches, Commits, Stash, Agent). `P(id, x, y, w, h)` builds a `panelRect`.

`TestArrangement`: `computeLayout(...).arr` for `(w,h)`:
`(29,7) (30,7) (29,8) (0,0) (-1,-1)` → `arrTooSmall`, each with no panels and
zero `main`, `strip`, `log`; `(30,8) (59,19)` → `arrSingle`;
`(60,19) (79,19) (80,8) (80,20) (200,50)` → `arrSide`;
`(30,20) (79,20)` → `arrStacked`.

`TestLayoutRects`, one row per case, comparing the whole `layoutOut`:

| Case | Input | side | panels (id: x,y,w,h) | strip | log | main |
|---|---|---|---|---|---|---|
| A | 80x24 focus Files, log on | collapsed | F 0,0,30,16 · B 0,16,30,1 · C 0,17,30,1 · S 0,18,30,1 · A 0,19,30,1 | – | – | 30,0,50,20 |
| B | 80x24 focus Commits | collapsed | F 0,0,30,1 · B 0,1,30,1 · C 0,2,30,16 · S 0,18,30,1 · A 0,19,30,1 | – | – | 30,0,50,20 |
| C | 120x40 focus Files, log on | shared | F 0,0,42,18 · B 0,18,42,5 · C 0,23,42,5 · S 0,28,42,3 · A 0,31,42,5 | – | – | 42,0,78,36 |
| D | 200x50 focus Files, log on | shared | F 0,0,56,23 · B 0,23,56,5 · C 0,28,56,5 · S 0,33,56,3 · A 0,36,56,5 | – | 0,41,56,5 | 56,0,144,46 |
| E | 200x50 focus Files, log off | shared | F 0,0,56,25 · B 0,25,56,6 · C 0,31,56,6 · S 0,37,56,3 · A 0,40,56,6 | – | – | 56,0,144,46 |
| F | 200x50 focus Stash, log off | shared | F 0,0,56,5 · B 0,5,56,5 · C 0,10,56,5 · S 0,15,56,26 · A 0,41,56,5 | – | – | 56,0,144,46 |
| G | 70x45 focus Files | collapsed | F 0,0,70,12 · B 0,12,70,1 · C 0,13,70,1 · S 0,14,70,1 · A 0,15,70,1 | – | – | 0,16,70,25 |
| H | 60x20 focus Files | collapsed | F 0,0,60,6 · B 0,6,60,1 · C 0,7,60,1 · S 0,8,60,1 · A 0,9,60,1 | – | – | 0,10,60,6 |
| I | 45x18 focus Files | collapsed | F 0,0,45,10 · B 0,10,45,1 · C 0,11,45,1 · S 0,12,45,1 · A 0,13,45,1 | – | – | – |
| J | 45x18 main focus | – | none | 0,0,45,1 | – | 0,1,45,13 |
| K | 30x10 focus Files | strip | F 0,1,30,5 | 0,0,30,1 | – | – |
| L | 120x40 half, focus Files | shared | F 0,0,60,18 · B 0,18,60,5 · C 0,23,60,5 · S 0,28,60,3 · A 0,31,60,5 | – | – | 60,0,60,36 |
| M | 120x40 half, main focus | – | none | 0,0,120,1 | – | 0,1,120,35 |
| N | 120x40 full, focus Files, log on | collapsed | F 0,0,120,32 · B 0,32,120,1 · C 0,33,120,1 · S 0,34,120,1 · A 0,35,120,1 | – | – | – |
| O | 100x10 focus Files | strip | F 0,1,35,5 | 0,0,35,1 | – | 35,0,65,6 |
| P | 70x45 half, focus Files | collapsed | F 0,0,70,16 · B 0,16,70,1 · C 0,17,70,1 · S 0,18,70,1 · A 0,19,70,1 | – | – | 0,20,70,21 |

Case M with `modeFull` gives the same result as with `modeHalf`.

`TestLayoutInvariants`: for every `w` in 30..220 step 7, `h` in 8..70, each
focus, each mode, `mainFocus` both ways, `wantLog` both ways:
- every rectangle lies inside `W x bh`;
- no two rectangles overlap;
- the areas of all rectangles add up to `W * bh`;
- an open panel has `h >= 3` and `w >= 12`, a title row has `h == 1`;
- `main`, when shown, has `h >= 3` and `w >= 12`;
- unless the result is main alone or `sideStrip`, every panel id appears exactly
  once; with `sideStrip`, `panels` is exactly the focused panel;
- with `sideShared`, no panel is taller than the focused one.

- [x] **Step 2: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestArrangement|TestLayoutRects|TestLayoutInvariants'`
Expected: build failure, `computeLayout` undefined.

- [x] **Step 3: Implement `computeLayout` in `layout.go`** from the rules above.
It reads nothing but its argument and must not panic for any size.

- [x] **Step 4: Run them and see them pass**

Run: `go test ./internal/tui/ -run 'TestArrangement|TestLayoutRects|TestLayoutInvariants' -v`
Expected: PASS.

- [x] **Step 5: Run the task gate** (Global Constraints, last item).

---

### Task 2: The Git screen on the engine

**Files:**
- Modify: `internal/tui/model.go` (the `mode` field)
- Modify: `internal/tui/view.go` (`layout`, `gitBody`, `View`, `mouse`; delete
  `layoutInfo`, `minSplitW`, `panelMinH`)
- Modify: `internal/tui/keys.go` (`+`, `_`, `globalBindings`)
- Create: `internal/tui/layout_view_test.go`

**Interfaces:**
- Consumes: everything Task 1 produces.
- Produces:

```go
// model.go: field on Model
mode screenMode // normal, half or full; kept while the program runs

// view.go
var panelSmall = [numPanels]bool{pStash: true}

func (m *Model) layout() layoutOut           // computeLayout fed from the model
func (m *Model) titleRow(id panelID, w int) string // exactly w cells
func (m *Model) panelStrip(w int) string           // exactly w cells
func tooSmallView(w, h int) string                 // exactly h lines, each at most w cells
```

`layout()` passes `mainFocus: m.mainFocus || m.modal()` and `wantLog: m.showLog`.

**Behaviour and copy:**

- **Body.** `gitBody` draws each rectangle of `layout()` at its place and
  returns exactly `bodyH()` rows of `m.w` cells: an open panel with `panelBox`,
  a title row with `titleRow`, the strip with `panelStrip`, the log with
  `logBox`, the main pane with `mainBox`.
- **Title row.** `─ <n> <Name> · <summary> ─────`, rule in `ui.Border`, text in
  `ui.Muted`, filled with `─` to exactly `w` cells. A summary longer than the
  room left is cut with `…`; with less than 6 cells of room it is dropped
  whole, with its ` · `. Summaries:

| Panel | Summary |
|---|---|
| Files | the number of changed files, or `clean` when there are none |
| Branches | the current branch, or `(detached)` |
| Commits | the short hash of the newest commit; none when the list is empty |
| Stash | the number of stashes |
| Agent | `● live` when a listed session is live, else the number of sessions; none when there are no sessions |

- **Strip.** ` 1 Files · 2 Branches · 3 Commits · 4 Stash · 5 Agent`, padded to
  exactly `w` cells. The focused panel (the owner, while the main pane has
  focus) is bold in its `groupColor`; without colour it is in brackets,
  `[1 Files]`. The others are `ui.Muted`. When that is wider than `w`, the
  unfocused panels show their number only: ` 1 Files · 2 · 3 · 4 · 5`.
- **Too small.** When `m.w < 30` or `m.h < 8`, `View` returns `tooSmallView`
  and nothing else, on every screen and over any popup:
  `Terminal too small: <w> x <h> (need 30 x 8)`, wrapped at word boundaries
  (`wrapText`), centred both ways.
- **Screen mode keys.** On the Git screen `+` goes normal, half, full, normal;
  `_` goes the other way. They work in every Git state except an open popup
  (staging view, rebase todo and scroll mode included). Home and Watch ignore
  them. Add both to `globalBindings`: `{"+", "next screen mode"}`,
  `{"_", "previous screen mode"}`.
- **Mouse.** A left click on a title row focuses that panel
  (`m.focus, m.mainFocus = id, false`). A wheel over a title row, and any click
  or wheel on the strip, does nothing. Open panels, the log and the main pane
  behave as today.

- [x] **Step 1: Write the failing tests** in `layout_view_test.go`.

Fixture `workspaceModel(t)`: `newTestModel(t, fakeAgent())`, two more commits
(`commitFile`, which commits everything), then one changed file
(`writeFile(t, m.repo.Dir, "a.txt", ...)` with one line altered),
`press(m, "R")`, `pump(m, agentTickMsg{})`.

`var matrix = [][2]int{{200, 50}, {120, 40}, {100, 30}, {80, 24}, {70, 45}, {60, 20}, {45, 18}, {30, 10}}`

`TestWorkspaceFitsEverySize`: for both themes (`useTheme`), every matrix size
and every focus `"1"`..`"5"`:
- `strings.Split(m.View(), "\n")` has exactly `h` lines, none wider than `w`;
- when `m.layout().side != sideStrip`: the stripped view contains
  `"<n> <Name>"` for all five panels;
- when it is `sideStrip`: view line `2 + lay.strip.y`, stripped, contains every
  panel number and the focused panel's `"<n> <Name>"`.

`TestTitleRows`: at 80x24 with focus on Files, the stripped view contains
`2 Branches · main`, `3 Commits · ` followed by `m.commits.commits[0].Short`,
`4 Stash · 0` and `5 Agent · ● live`. With focus on Branches it contains
`1 Files · 1`. On a clean tree (a model without the changed file), also with
focus on Branches, it contains `1 Files · clean`.

`TestScreenModes`, at 120x40:
- `press(m, "+")` → `m.mode == modeHalf` and `m.layout().panels[0].w == 60`;
- `press(m, "+")` → `modeFull`, `m.layout().main.w == 0`, and the stripped view
  still contains `2 Branches`;
- `press(m, "+")` → `modeNormal`; then `press(m, "_")` → `modeFull`;
- in `modeHalf` with the staging view open (`press(m, "1", "enter")`):
  `lay.strip.h == 1`, `len(lay.panels) == 0`, `lay.main.h == 35`;
- `press(m, "/")` then `press(m, "+")` leaves `m.mode` unchanged;
- with `m.screen = scHome`, `press(m, "+")` leaves `m.mode` unchanged.

`TestTooSmall`: for `(29,7) (30,7) (29,8)` on each of the three screens:
`strings.Join(strings.Fields(plain(m)), " ")` contains
`Terminal too small: <w> x <h> (need 30 x 8)`, the view has exactly `h` lines
and none wider than `w`. With the help popup open (`press(m, "?")`) the same
holds, and after resizing to 80x24 the view contains `Keybindings`. At 30x8 the
view does not contain `Terminal too small`.

`TestMouseOnCollapsedPanels`: at 80x24 with focus on Files, a left press at
`X: 5, Y: 2 + 17` sets `m.focus == pCommits`. A wheel-down at the same place
before the click changes neither `m.focus` nor `m.commits.list.cur`. At 30x10,
a left press and a wheel on the strip (`Y: 2`) change neither `m.focus` nor
`m.files.list.cur`, and neither does a left press on the top border of the open
panel (`Y: 3`).

`TestResizeKeepsModalUsable`: three sub-tests, each opening one thing (the
staging view with `press(m, "1", "enter")`, the rebase todo with
`press(m, "3", "i")`, the help popup with `press(m, "?")`), then for every
matrix size plus `(29,7)`: pump the size; the view has exactly `h` lines, none
wider than `w`, and the thing is still open (`m.main.stg != nil`,
`m.todo != nil`, `m.popup != nil`).

`TestStripWithoutColour`: with `lipgloss.SetColorProfile(termenv.Ascii)`
(restored in `t.Cleanup`) at 30x10 with focus on Files, view line 2 contains
`[1 Files]`.

`TestLongBranchInTitleRow`: on a branch whose name is 60 characters
(`gitIn(t, dir, "checkout", "-q", "-b", name)`, then `press(m, "R")`), at 80x24
with focus on Files: no line is wider than 80 and the line of the Branches
title row contains `…`.

- [x] **Step 2: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestWorkspaceFitsEverySize|TestTitleRows|TestScreenModes|TestTooSmall|TestMouseOnCollapsedPanels|TestResizeKeepsModalUsable|TestStripWithoutColour|TestLongBranchInTitleRow'`
Expected: build failure (`m.mode`, `sideStrip` use, `tooSmallView` undefined).

- [x] **Step 3: Add `mode` to `Model` and rewrite `Model.layout()`** as a call
to `computeLayout`. Delete the old `layoutInfo`, `minSplitW` and `panelMinH`;
keep `panelTabsH` and `panelFilter`.

- [x] **Step 4: Implement `titleRow`, `panelStrip` and `tooSmallView`**, and
rewrite `gitBody` to place rectangles. Make `View` return `tooSmallView` first
when the terminal is too small.

- [x] **Step 5: Rewrite the hit test in `mouse`** for title rows and the strip.

- [x] **Step 6: Add the `+` and `_` keys** in `key`, ahead of the staging, todo
and scroll routing and after the popup routing.

- [x] **Step 7: Run the new tests and see them pass**

Run: the command of Step 2 with `-v`. Expected: PASS.

- [x] **Step 8: Run the whole package and repair what the new layout moved**

Run: `go test ./internal/tui/`
Expected: PASS. An older test that fails because it assumed the old heights is
adjusted to the new layout; an older test that fails for any other reason is a
bug in this task.

- [x] **Step 9: Run the task gate.**

---

### Task 3: Header, footer and status line rules

**Files:**
- Modify: `internal/tui/chrome.go` (`headerLine`, `agentStrip`, `fitHints`,
  `hints`, `statusLine`)
- Modify: `internal/tui/text_util.go` (add `cutWords`)
- Create: `internal/tui/chrome_test.go`
- Modify: `internal/tui/layout_view_test.go` (two more assertions in
  `TestWorkspaceFitsEverySize`)

**Interfaces:**
- Consumes: nothing from Tasks 1 and 2 except the test fixture
  `workspaceModel` and `matrix`.
- Produces:

```go
// chrome.go
func (m *Model) hintList() []ui.Hint               // the full footer list of the current state; its last element is the anchor
func fitHints(width int, hints []ui.Hint) []ui.Hint // the anchor plus the longest run of leading hints that fits with it
func (m *Model) agentStrip(w int) string           // whole chips only; "" when not even one fits

// text_util.go
func cutWords(s string, w int) string // s in at most w cells, cut at a word boundary with "…"
```

**Rules:**

- **Header.** Items in priority order. Walking the list, an item is kept while
  it fits whole; at the first one that does not fit, it and everything after it
  are dropped. Nothing is cut, except that the branch name inside its chip is
  cut with `…` to `max(8, min(24, w/4))` cells.

| Priority | Item | Where it is drawn |
|---|---|---|
| 1 | `◆ decsr` | far left |
| 2 | screen tabs: full labels from 80 columns, the keys only below | after the repo name |
| 3 | branch chip | after the tabs |
| 4 | state chip (`REBASING`, ...) | after ahead and behind |
| 5 | running network command | after the state chip |
| 6 | ahead and behind (`↑2 ↓1`) | right after the branch chip |
| 7 | repo name (` · name`) | right after `decsr` |
| 8 | agent strip | right edge |

  The agent strip takes what the left side leaves, less a gap of two cells. Its
  chips are added in node order while each fits whole; `no agent session` shows
  only when it fits whole. Chips keep today's two forms (brackets and calls
  from 110 columns).
- **Footer.** The last hint of a list is its anchor and is always shown. The
  hints before it are added in order while they fit whole with the anchor, and
  the first one that does not fit ends the run. `pillBar` still truncates as a
  last resort, for widths under the anchor's own.
  - Home, Watch and a focused Git panel end with `q quit`, `? help`, so the
    anchor is `? help`. The Git panel list is: the panel's bindings, `H home`,
    `W watch`, `+ mode`, `q quit`, `? help`.
  - The staging view, the rebase todo, scroll mode and the Watch overlay keep
    their lists; their last hint is already the `esc` one, which becomes the
    anchor.
- **Status line.** `● state  ▸ last command-log line` as today, but the log
  line is cut with `cutWords` to the room it has, so it never ends mid-word
  without `…`. The Watch status line is not touched.
- **`cutWords`.** Returns `s` when it fits. Otherwise the longest prefix that
  ends at a word boundary and fits with `…` appended. When not even the first
  word fits, a hard cut of it plus `…`. `""` for `w <= 0`.

- [x] **Step 1: Write the failing tests** in `chrome_test.go`.

`TestCutWords`, with `s = "alpha beta gamma"`:
`(16) → "alpha beta gamma"`, `(15) → "alpha beta…"`, `(6) → "alpha…"`,
`(5) → "alph…"`, `(1) → "…"`, `(0) → ""`.

`TestFitHints`, with
`hs = {{"a","one"},{"b","two"},{"c","three"},{"?","help"}}` (pill widths 7, 7,
9, 8; a bar is one leading cell, the pills, two cells between pills):
`38 → a b c ?`, `37 → a b ?`, `26 → a ?`, `17 → ?`, `5 → ?`.

`TestFooterEndsWithItsAnchor`: for each state below and every width from 30 to
200, `ansi.Strip(m.hints(w))`, right-trimmed, is at most `w` cells and ends
with the anchor's label:

| State | Anchor label |
|---|---|
| Git, each of the five panels | `help` |
| Home, Watch | `help` |
| staging view, scroll mode | `back` |
| rebase todo | `cancel` |
| Watch overlay | `close` |

`TestHeaderDropsWholeItems`: `workspaceModel`, then `m.head.Ahead = 2`, a
rebase state in `m.state`, and `m.net = &netOp{name: "fetch", cancel: func() {}}`.
For every width from 200 down to 30, on the stripped `m.headerLine()`:
- it is at most `w` cells and contains no `…`;
- with the items in priority order (wordmark, tabs, branch chip, state chip,
  network command, ahead and behind, repo name, first strip chip), once one is
  missing every later one is missing;
- an item that was missing at a wider width is not present at a narrower one.
At 200 every item is present; at 30 the wordmark is.

`TestAgentStripWholeChips`: for every `w` from 0 to 120, the stripped
`m.agentStrip(w)` is at most `w` cells, contains no `…`, and equals the join of
the first `k` whole chips for some `k` from 0 to the number of nodes. With no
session it is `no agent session` or empty.

`TestHeaderWithLongBranch`: on a 60-character branch with a rebase state set,
at 100 columns: the stripped header is at most 100 cells, contains `REBASING`,
and its only `…` is inside the branch chip.

`TestStatusLineCutsAtAWord`: after
`m.log.add("git fetch origin --prune --tags --force extra words to fill the line")`,
at 50 columns the stripped, right-trimmed status line is at most 50 cells, ends
with `…`, and the text between `▸ ` and `…` is a prefix of the log line that is
followed there by a space. At 200 columns it contains the whole line and no
`…`.

In `TestWorkspaceFitsEverySize` add: view line 0, stripped, contains no `…`;
the last view line, stripped and right-trimmed, ends with `help`.

- [x] **Step 2: Run them and see them fail**

Run: `go test ./internal/tui/ -run 'TestCutWords|TestFitHints|TestFooterEndsWithItsAnchor|TestHeaderDropsWholeItems|TestAgentStripWholeChips|TestHeaderWithLongBranch|TestStatusLineCutsAtAWord|TestWorkspaceFitsEverySize'`
Expected: build failure (`cutWords`, `hintList` undefined).

- [x] **Step 3: Implement `cutWords`** in `text_util.go`.

- [x] **Step 4: Split `hints` into `hintList` and the fitting, and rewrite
`fitHints`** to the anchor rule. Reorder the Home, Watch and Git lists as
above.

- [x] **Step 5: Rewrite `agentStrip` and `headerLine`** to the priority rule.
`ui.Header` may still draw the line, given strings that already fit.

- [x] **Step 6: Cut the log line in `statusLine` with `cutWords`.**

- [x] **Step 7: Run the new tests and see them pass**

Run: the command of Step 2 with `-v`. Expected: PASS.

- [x] **Step 8: Run the task gate.** `TestHeaderAndStatusFit` (widths 12 to
120) must still pass: the three functions stay within any width, under 30
included.

# TUI reference

The screen of decsr-tui, panel by panel, and every key. For install and the
config file see the [README](../README.md).

## Screen

decsr-tui has one screen. Six panels sit at the side and one main pane shows
the detail of whatever is selected in the focused panel.

```text
◆ decsr · myrepo   main                                           ▝ ✳ claude 282k ▝ Explore 9.5k

─ 1 Status · myrepo → main ──────╭─ Fix the login check › Explore · follow ────────────────────╮
╭─ 2 Agents · follow ───────────╮│ ▝ claude · claude-haiku-5-5 · 22s · ↑ ~9.3k (~6.6k cached)… │
│  ▾ ● ✳ Fix the logi… 292k now ││ ctx 3.1k / 200k ░░░░░░░░░░░░░░ 2%                           │
│ ▌  └ ▝ Explore · Write … 9.5k ││                                                             │
│                               ││   ❯ write login_test.go                                     │
│                               ││   ⌕ Searched "Grep func Login"                              │
│                               ││   ✎ Added internal/auth/login_test.go                    +9 │
│                               ││   ▝ Run the new test                                     7s │
│                               ││                                                             │
│                               ││ ── /home/me/myrepo/internal/auth/login_test.go ───── +9 −0  │
│                               ││           @@ -1,0 +1,9 @@                                   │
│                               ││        1 + package auth                                     │
│                               ││        2 +                                                  │
│                               ││        3 + import "testing"                                 │
│                               ││        4 +                                                  │
│                               ││        5 + func TestLoginEmpty(t *testing.T) {              │
╰───────────────────────────────╯│        6 +     if Login("  ") == nil {                      │
─ 3 Files · 3 ───────────────────│        7 +         t.Fatal("want an error")                 │
─ 4 Branches · main ─────────────│        8 +     }                                            │
─ 5 Commits · c8d0577 ───────────│        9 + }                                                │
─ 6 Stash · 0 ───────────────────╰─────────────────────────────────────────────────────────────╯
  ✳ claude 292k tok  ·  2 nodes  ·  ▝ 2 running  ·  tokens only
  enter  steps   space  fold   f  follow   +  mode   q  quit   ?  help
```

The picture is a 96 x 30 terminal with a live session, with a few empty rows
cut. From top to bottom:

- the **header**: the program, the repository, the branch, the state of the
  repository and, at the right, the nodes of the selected agent session
  (`▝ ✳ claude 282k`, `▝ Explore 9.5k`);
- the **notice line**: a short message about something that just happened. It
  dims after 4 seconds and is gone after 7. In the picture there is none at
  that moment, so it is the empty row under the header;
- the **panels and the main pane**. The focused panel (Agents) is open and the
  others are one-line title rows;
- the **status line**: here the totals of the selected session (the runner and
  its tokens, the nodes, how many run, the cost). Without a session in Agents
  it shows the state and the last line of the command log;
- the **footer**: the keys of the focused panel as keycap pills, then
  `+ mode`, `q quit` and `? help`.

The six panels:

| Key | Panel | Lists | Main pane |
|---|---|---|---|
| `1` | Status | One row: repository, branch, ahead and behind, state | A dashboard: logo, repository summary, sessions, key tips |
| `2` | Agents | The agent sessions of every worktree of the repository, as a tree of nodes | The live view of the selected node; after `enter` its steps or its file diff |
| `3` | Files | The working tree: changed, staged and untracked files | The diff of the selected file; the staging view |
| `4` | Branches | Local branches, remote branches, tags, worktrees; the commits of a branch or tag after `enter` | The log of the branch, the tagged commit, the worktree; then the commit and its diff |
| `5` | Commits | The history as a graph, one row per commit | The commit: subject, author and age, the branches that contain it, and the diff |
| `6` | Stash | The stashes | The stash diff |

### How the program starts

The focus starts on Status. When the first list of agent sessions arrives:

- with `--session <id-prefix>`, the session whose id starts with that prefix
  opens in Agents. If it is live, follow is on and pinned to it (see
  [2 Agents](#2-agents)). When no session starts with the prefix, the notice
  line says so;
- otherwise, when a session is live and you have not left Status yet, the focus
  moves to Agents with follow on;
- otherwise the focus stays on Status.

No later list moves the focus.

## Layout

The layout follows the size of the terminal. It is the same screen at every
size. Only the arrangement of the windows changes.

| Terminal | Arrangement |
|---|---|
| Under 30 columns or under 8 rows | A centred message: `Terminal too small: 28 x 7 (need 30 x 8)`. Nothing else is drawn |
| 80 columns or more | **Side by side**: the panels in a column on the left, the main pane on the right |
| 60 to 79 columns and under 20 rows | Side by side as well |
| Under 80 columns and 20 rows or more | **Stacked**: the panels on top, the main pane below. The panels get 40% of the height between the notice line and the status line, and at least 11 rows |
| Under 60 columns and under 20 rows | **One window at a time**: the focused panel is open and the other panels are one-line title rows, or the strip when even those do not fit. The main pane is not shown beside or under them: it is reached with `enter` |

In the side by side arrangement the left column is 35% of the width, at least
30 and at most 56 columns.

### Which panels are open

- On a tall terminal (35 rows or more, side by side) every panel is open.
  Status and Stash are 3 rows high, the others at least 5. The focused panel
  takes the rest, about half of the column. Status always stays 3 rows, so
  while it has focus the next panel, Agents, is the open one and takes the
  rest.
- On a shorter terminal the focused panel is open and each other panel is a
  one-line title row with its number, its name and a short summary:
  `─ 3 Files · 3 ─────`. The focused panel then needs at least 5 rows. The
  summary is `repo → branch` in Status, the branch in Branches, the number of changed files (or
  `clean`) in Files, the short hash of `HEAD` in Commits, the number of stashes
  in Stash, and `● live` or the number of sessions in Agents. A summary that
  does not fit is cut with `…`, and with less than 6 cells of room it is left
  out.
- On a very short terminal, where even that does not fit, one **strip** row
  names the panels (`1 Status · 2 Agents · 3 Files ...`) and the focused panel
  takes the rest. The focused panel is shown by name (in brackets when colours
  are off) and the others by name, or by number only when the names do not fit.
  Clicking the strip does nothing. Press a panel's number key to reach it.
- A panel that is open without focus is dim. The focused panel takes the
  colour of the panel. The main pane takes it only while it has the focus;
  otherwise its border is dim.

### Screen modes

`+` goes to the next mode and `_` to the previous one. The mode is kept while
the program runs.

| Mode | The focused window |
|---|---|
| Normal | As described above |
| Half | Takes half of the screen: half the width when side by side, half the height when stacked. A focused main pane hides the panels and keeps the strip |
| Full | Fills the screen. A focused panel keeps the others as title rows (or the strip); a focused main pane has the strip above it |

The main pane is shown alone, with the strip above it, in these cases: it has
focus and the screen is a single window or not in Normal mode. While Status has
focus in a single window or in Full mode, the main pane shows the dashboard of
Status.

### Command log, tab bar and filter line

- The command log is on when the program starts (`@` shows or hides it). It is
  a framed box of 5 rows under the panels. It is drawn side by side, on a
  terminal 46 rows or taller, and not in the Full screen mode.
- A panel 6 rows or taller shows its tab bar (the Branches tabs, the Agents
  `Steps | Files` tabs) when the bar fits whole. A shorter or narrower panel
  names the active tab in its title instead: `4 Branches · Local`.
- A panel 5 rows or taller shows its filter line while a filter is set. A
  shorter one shows the filter in its title (` /text`).

## Header

| Part | Meaning |
|---|---|
| `◆ decsr` | The brand glyph and the wordmark |
| repo | The repository directory name |
| branch chip | The current branch, or `(detached)`. A long name is cut to a quarter of the width (8 to 24 cells) |
| `↑n ↓n` | Commits ahead of and behind the upstream |
| `MERGING`, `REBASING`, ... | A red chip while the repository is in that state (`m` continues or aborts) |
| `▘ fetch · esc cancels` | A running network command |
| agent strip | Right side. One chip per node of the session selected in Agents: status glyph (a spinner while it runs), for the session the runner glyph and name, then the tokens (`▘ ✳ claude 41k`, `▖ Explore 3.1k`). From 110 columns each chip has brackets and the number of calls: `[▖ Explore 3.1k ×4]`. Without a session it says `no agent session` |

When the width runs out whole items are dropped, never cut. The branch chip is
kept longest, then the state, the network command, ahead and behind, and last
the repository name. The agent strip gets the room that is left, a chip at a
time, and is left out as soon as one of the other items had to go.

Runner glyphs and colours: claude `✳` orange, codex `◎` green, opencode `⬡`
yellow. A subagent chip takes a colour from its role.

## Footer and status line

The **footer** lists the keys of the focused panel in its current mode as
keycap pills, then `+ mode`, `q quit` and `? help`. Hints are added from the
left while they fit whole, and `? help` is always kept at the end. In the
staging view, the rebase todo and scroll mode, where `?` does nothing, the last
hint is `esc`.

The **status line** shows `● state` and the last line of the command log. The
state is `idle`, a running network command (`fetch…`), or `merging`,
`rebasing` and so on. While Agents has focus and a row is selected, it shows
the session instead: the runner and its tokens, the number of nodes, how many
are running, and the cost. The cost shows as `~$0.12 est.` only when a price
for the model is set under `pricing:` in the config (`~≥` when some model has
no price), and as `tokens only` otherwise when the session has tokens. With no tokens it
shows nothing.

## Panels

### 1 Status

One row: `repo → branch ↑n ↓n`, and the state (`REBASING` and so on) when there
is one. In a narrow column the repository name and the branch are always kept. Ahead
and behind go first, then the state (it is dropped when fewer than 12 cells
would be left beside it), and a long branch is cut with `…`.

Status is not a list. It has no cursor, and `j`, `k`, `enter` and `space` do
nothing. `x` and `/` do nothing either, unless a custom command applies.

The main pane shows a dashboard while Status has focus:

- the logo with its starfield, when the main pane has at least 62 columns and
  24 rows inside its frame; a one-line wordmark when it has at least 12 rows
  inside its frame; no logo below that;
- **Repo**: the branch with ahead and behind, the state (`✓ clean` or the
  state of a merge or rebase), and the number of staged, unstaged and
  untracked files;
- **Sessions**: the number of live and idle sessions (per runner when sessions
  come from more than one), then at most five sessions with a live dot, the
  runner, the title, the number of nodes and the age, and `+ n more`;
- **Keys**: a few key tips, as many as fit whole.

When the pane is short, the key tips go first, then session rows from the
bottom, then the logo.

### 2 Agents

The sessions of the agent CLIs (claude, codex, opencode) that were run in this
repository, **in every worktree of it**. decsr-tui only reads their session
files. It never starts an agent.

**The tree.** One row per session. Under a session that is unfolded sit its
subagents, with tree lines and deeper for nested ones. Together a session and
its subagents are the **nodes** of that session.

| Row | Parts |
|---|---|
| Session | Fold mark (`▾` unfolded, `▸` folded), `●` live or `○` idle, runner glyph, title, tokens, age |
| Subagent | Tree line, status glyph (a spinner while it runs), label, a dim description when there is room, tokens |

A session that runs in another worktree than the open one shows the branch of
that worktree as a chip after its title: `[feat/tests]`. The title gives way to
the chip, never the other way round. A worktree on no branch shows its short
head, or the name of its folder.

Live sessions come first, the one that started last on top. The others follow,
most recently updated first. A live session starts unfolded when it first
appears and an idle one starts folded. A fold you made stays.

Sessions that were started in a sub-folder of the repository are not listed.

| Key | Action |
|---|---|
| `j` `k`, `↑` `↓`, `home` `end`, `G` | Move. Turns follow off |
| `space` | Fold or unfold the session. Turns follow off |
| `enter` | Open the selected node: its Steps and Files |
| `f` | Follow on or off |
| `w` | Switch the screen to the worktree of the session. Shown only for a session that runs in another worktree |

**Follow.** With follow on, the selection stays on the newest running node of
every live session (of the pinned one only, see below) and unfolds its session.
The title then says `2 Agents · follow`. Any move you make turns follow off.
Follow never moves the focus to another panel: only the selection in Agents and
the header move.

When the program is started with `--session`, follow is pinned to that session:
the title says `follow · pinned`, and other live sessions are ignored until you
press `f`.

**The main pane** shows the live view of the selected node, titled with the
session and the node (`fix login › Explore`):

- the running line: runner, model, duration, tokens in and out and the cached
  part (a `~` marks the counts of a running node as estimates);
- `ctx 18k / 200k` with a meter, when the window of the model is known;
- the cost, labelled `est.`, when a price is set under `pricing:`;
- `no activity for 1m` for a running node that has been silent for a minute;
- the newest steps, with live text and an animated `thinking…`;
- when the main pane has 14 rows or more inside its frame, the diff of the node's
  newest edit.

Until the session has been read, the pane shows the facts of the session
instead: the running line, the title, the id, the branch, the model, when it
started and was updated, and its directory.

**The drill: one node.** `enter` on a row opens that node in the panel. The
title becomes `2 Agents › <name>`, and the tabs are `Steps | Files` (switched
with `[` and `]`).

- **Steps** is the node's own thread, the newest at the bottom, with the
  cursor on the newest. A glyph per kind: `▸` command, `✎` edit or write, `◦`
  read, `⌕` search, `⚙` tool, `◈` subagent, `❯` you, `›` message, `!` error.
  The text follows, and a dim meta at the right (`+3 −1` for edits, `✓ 1.2s`
  for commands). A running step shows the spinner.
- **Files** lists the files the node edited, newest first, with `+n −n`. This
  is what the session recorded: it needs not match the state of the working
  tree. A session covers its subagents, and a subagent lists only its own.

| Key | Action |
|---|---|
| `j` `k`, `↑` `↓`, `home` `end`, `G` | Move. Turns follow off |
| `[` `]` | Previous or next tab |
| `enter` | On a subagent step: open that node. On any other step or file: focus the main pane to scroll it |
| `f` | Follow on or off. In a node, follow keeps the newest step selected and shows the live view |
| `Y` | Go to the file or the commit this step made (see [Links](#links-between-agent-steps-and-git)). Shown only when it can land |
| `w` | Switch to the worktree of the session (only for a session of another worktree) |
| `esc` | Back to the tree |

The main pane of a drill, with follow off: for a step, the step in full (a
message as Markdown, a command with its output, an edit as a diff, a subagent
with its steps); for a file, the diff of what the node wrote to it. With follow
on in Steps, the live view stays.

**`w` and worktrees.** The git panels (Files, Branches, Commits, Stash) always
describe the worktree that is open. `w` on a session of another worktree opens
that worktree, as `space` does on the Worktrees tab of Branches, and opens the
session again there.

A session that starts in another worktree can take about 20 seconds to appear:
the other worktrees are listed every fifth time the sessions are refreshed, and
at once at startup, after a switch and on `R`.

### 3 Files

The working tree as a tree (folders `▾`/`▸`) or a flat list (`` ` ``), two
status letters per file (index, worktree): staged letters green, unstaged and
conflicts red, `??` untracked. While a filter is set the list is flat. The main
pane shows the unstaged and the staged diff of the selected file, or the
conflict markers of a conflicted file. A folder shows its path.

A file that a step of a watched agent session changed carries that session's
runner glyph at the right of its row (`◈` when a subagent made the change). See
[Links between agent steps and git](#links-between-agent-steps-and-git).

| Key | Action |
|---|---|
| `space` | Stage or unstage the file (a folder: everything under it) |
| `a` | Stage or unstage all |
| `enter` | Staging view (a folder: collapse or expand; a conflicted file: scroll it in the main pane) |
| `d` | Discard menu: unstaged changes only, or all changes (with a confirm) |
| `c` | Commit |
| `A` | Amend the last commit (a confirm, then its message) |
| `s` | Stash with a message (untracked files too) |
| `S` | Stash menu: tracked files only, or untracked files as well |
| `e` | Open the file in the editor (`$EDITOR`, then `$VISUAL`, then `nano`, `vi` or `vim`) |
| `` ` `` | Tree or flat list |
| `Y` | Go to the agent step that made the change. Shown only on a marked file |

**Staging view.** The main pane becomes a diff with a cursor `▌`. The tabs
`Unstaged | Staged` show which side you are on (`tab` switches). `a` toggles
hunk mode (the whole hunk under the cursor is the selection) and line mode
(only the line under the cursor); `v` in line mode starts a range, which then
runs to the cursor. The selection is marked with `▏` and the highlighted line
numbers. `space` stages (or unstages on the Staged tab) the selection, `d`
discards it after a confirm, `j` and `k` move the cursor, `esc` leaves.

### 4 Branches

The tabs are `Local | Remotes | Tags | Worktrees` (`[` and `]`). Local and
Remotes show ahead and behind per branch (`↑2 ↓1`), and the current branch is
marked `*`. Tags shows the name, the short hash and the subject. Worktrees
shows the folder and the branch, and marks the open worktree `*`.

The main pane shows the log of the selected branch (200 commits), the tagged
commit for a tag, and for a worktree its path, branch and head.

| Tab | Keys |
|---|---|
| Local | `space` check out, `n` new branch from it, `d` delete (a branch that is not merged asks again to force it), `R` rename, `M` merge into the current branch, `r` rebase the current branch onto it, `u` set upstream, `enter` its commits |
| Remotes | `space` check out, `n` new branch from it, `d` delete on the remote, `M` merge, `r` rebase onto, `enter` its commits |
| Tags | `n` new tag (asks for a name, then for a message: empty makes a lightweight tag), `d` delete (local only, or local and remote), `P` push the tag, `space` check out (HEAD is detached), `enter` its commits |
| Worktrees | `n` add (path, then branch: create it or use an existing one), `d` remove (a worktree git will not remove asks again to force it), `space` switch the whole screen to that worktree, `p` prune, `enter` focus its facts in the main pane |

A new tag points at the commit that is selected in Commits.

After you switch worktree everything is read again for the new worktree, the
focus is on Files, and follow in Agents is on.

**The commits of a branch or tag.** `enter` on a local or remote branch, or on
a tag, lists its commits in the panel. The title shows where you are:
`4 Branches › feat/tests`. The rows are those of
[5 Commits](#5-commits): graph, hash, chips, subject, and a mark on a commit an
agent made. The list is read again with the other panels, so it follows a branch
that moves. If the branch or tag is gone, the list closes and the notice line
says so.

| Key | Action |
|---|---|
| `j` `k`, `↑` `↓`, `home` `end`, `G` | Move |
| `enter` | The files of the selected commit (title `4 Branches › feat/tests › a1b2c3d`) |
| `C` | Copy the commit for cherry-pick. Paste in Commits with `V` |
| `Y` | Go to the agent step that made the commit. Shown only on a marked commit |
| `esc` | Back one level |

On a commit's files, `enter` focuses the diff of the file in the main pane (to
scroll it) and `esc` goes back. The commits are read only. The keys of the
branch or tag (`d`, `P` and the others) do nothing inside the list, and `R`
refreshes. For custom commands the context inside the list is `commits`.

### 5 Commits

The history as a graph, 300 commits at most, one row per commit, newest first
in topological order. A row is: the graph, the short hash, the branch and tag
names of the commit as chips, the subject, and at the right a mark when an
agent made the commit. The title says `5 Commits · all` while all branches are
shown and `5 Commits · 2 copied` while commits are copied.

**The graph.** Glyphs: `◯` a commit, `│` a branch line that passes, `─` `╮`
`╯` a branch that starts or ends, `┬` `┴` `┤` `├` `┼` a merge of more than two
parents or a line that ends in a line that goes on. A line takes the colour of
its column, and the colours cycle through the panel colours. The graph column
has one width for the whole list: that of the widest row, up to a limit. For
the limit, 8 cells of the row are set aside and the graph may take a third of
the rest, but never less than 3 cells. A wider row is cut and ends with `…`;
the Full screen mode shows more lines. While a filter is set the rows have no
graph. A line whose next commit lies beyond the 300 listed commits runs to the
bottom.

**Chips.** `[*main]` is the checked-out branch (`[*HEAD]` when detached),
`[name]` another branch (a remote branch is dim), `(name)` a tag. A name is cut
at 20 cells. The first chip is cut to the room when it does not
fit, but only when the room is at least 6 cells; with less it is left out.
Further chips are taken only while all the chips together, the first included,
stay within half of the room after the hash, and the rest are counted as `+2`.

**All branches.** The list shows the current branch by default. `ctrl+g`
shows `HEAD`, every local branch, every remote branch and every tag (the stash
is left out), and the next `ctrl+g` goes back. The selection is kept. In the
all-branches view the checked-out commit is not always the first row.

| Key | Action |
|---|---|
| `j` `k`, `↑` `↓`, `home` `end`, `G` | Move |
| `enter` | The files of the commit, and its diff per file |
| `ctrl+g` | All branches, or only the current branch |
| `g` | Reset to the commit: a menu (`s` soft, `m` mixed, `h` hard; hard asks again) |
| `r` | Reword (a prefilled message box) |
| `s`, `f` | Squash or fixup into the commit below (with a confirm) |
| `d` | Drop (with a confirm) |
| `ctrl+j`, `ctrl+k` | Move down or up |
| `e` | Edit: rebase and stop at the commit |
| `i` | Interactive rebase todo from this commit |
| `A` | Amend the last commit with the staged changes (with a confirm) |
| `F` | Fixup commit for this one |
| `t` | Revert (a merge commit asks which parent to keep) |
| `C` | Copy to the cherry-pick clipboard (`+` marks copied commits) |
| `V` | Paste the clipboard onto the current branch, oldest first (with a confirm) |
| `esc` | Clear the clipboard |
| `Y` | Go to the agent step that made the commit. Shown only on a marked commit |

**A commit outside the current branch.** With all branches shown, a commit may
not be in the history of the current branch. The keys that rewrite history
(`r`, `s`, `f`, `d`, `ctrl+j`, `ctrl+k`, `e`, `i`, `A` and `F`) are refused for
such a commit with a notice (`a1b2c3d is not in the history of main`), and
they are left out of the footer, the help and the action menu. Reset, revert,
copy and paste work on every commit.

After `ctrl+j` or `ctrl+k` the cursor stays on the moved commit. A second move
waits for the first. With merge commits in between, the cursor can land one row
off.

On a commit's files, `enter` focuses the diff of the file in the main pane and
`esc` goes back to the commits.

The main pane shows the commit: the subject, the author and age, the
branches that contain it, and the diff.

**Rebase todo.** Replaces the main pane. Rows are listed newest first; `p`
pick, `r` reword, `s` squash, `f` fixup, `d` drop, `e` edit, `ctrl+j`/`ctrl+k`
reorder, `j`/`k` move, `enter` or `m` starts, `esc` cancels. A reword asks for its
message first. The oldest commit cannot be squashed or fixed up.

### 6 Stash

| Key | Action |
|---|---|
| `space` | Apply |
| `g` | Pop |
| `d` | Drop (with a confirm) |
| `enter` | Focus the stash diff in the main pane to scroll it |

The main pane shows the stash diff.

## Links between agent steps and git

decsr-tui connects the steps of the agent sessions it watches with the files
and the commits in the git panels. It does this only from what the session
files record. It never guesses from times or authors.

Only sessions that are tracked make marks: every live session, every session
that is unfolded in Agents, and the selected one. A mark goes away when its
session is no longer one of these.

### The marks

A **mark** is a glyph at the right edge of a row: the runner glyph of the
session (`✳` claude, `◎` codex, `⬡` opencode), or `◈` when a subagent made the
change, in the colour of the runner.

**A changed file gets a mark** in one of two cases. In both, the step belongs
to a watched session of the open worktree and succeeded; when several steps
touched the file, the one that finished last counts.

- The step changed or wrote the file, and both of these hold:
  - the file has a change that is not committed yet;
  - that change holds text the step wrote or removed: a line the step added
    (not empty, spaces at both ends ignored) is in the file now and was not in
    the file at `HEAD`, or a line the step removed is in the file at `HEAD` and
    is no longer in the file now. Lines that are the same in the old and the
    new text of the step, and empty lines, do not count.
- The step deleted the file: the file is at `HEAD` and not in the working
  tree.

**A file gets no mark** when:

- it was changed by a shell command or by hand;
- the agent's edit is already committed;
- the change in the file does not hold text of the step (for example, you
  edited the line again, or only empty lines changed);
- the file is larger than 4 MiB or cannot be read;
- the step names a relative path and the session did not record the folder it
  was run from exactly.

**A commit gets a mark** when a command step of a watched session ran
`git commit`, its recorded output holds the line git prints (`[main eb3ae7a]
subject`), and that hash is the start of the full hash of exactly one commit of
the repository. All worktrees share one set of commits, so every tracked
session counts here. A line that appears only in the command itself, such as a
commit message that quotes one, is never read as a commit.

### Y, in both directions

`Y` is the same key everywhere. It lands, or the notice line tells you why it
can not, and then nothing else changes. The footer lists `Y` only when it lands.

| From | To |
|---|---|
| A marked file in Files | The step that made it: Agents, in that node, on Steps, the step selected, follow off |
| A marked commit in Commits, or in the commit list of a branch | The step that made it |
| A finished edit step, or a file on the Files tab of a node | The file in Files, when it is among the changes of the working tree. The folders above it open and a filter of the list is cleared |
| A `git commit` step | The commit in Commits (the last commit line of the step that is listed) |

Messages you may see: the file has no change in the working tree; the file is
not in this worktree; the hash is not a commit of this repository; the hash is
still being looked up; the commit is not listed (`ctrl+g` shows all branches); `<hash> is not among
the listed commits`, for a commit that resolves but is not listed while all
branches are shown;
the commit is older than the commits listed.

### Limits

- A change made by a shell command or by hand has no mark.
- An edit whose text `HEAD` already holds somewhere, or that changes only empty
  lines, gives no mark. Several part-of-line edits of one multi-edit call can
  prove nothing either.
- A file that a step wrote whole keeps its mark while any line of what the
  step wrote, that `HEAD` does not have, is still in the file. That can be a
  line that was already uncommitted before the step.
- A relative path gives no mark when the folder is not recorded exactly, for
  example for a codex patch run through a shell line other than `apply_patch`
  or `cd <path> && apply_patch`.
- Two codex patches of the same relative file name in different folders share
  one row on a node's Files tab. `Y` there goes to the file of the later one.
- On macOS and Windows a session whose folder differs from the worktree's only
  in the case of its letters gets no file marks.
- A commit has no mark when the recorded output was cut before the commit line,
  or when it was made in a way that prints no such line. `git cherry-pick`,
  `revert` and `merge` run by a step are not read as commits made.
- A commit that is rewritten later (amended, rebased) has a new hash and no
  mark.
- A jump to a commit that is not listed does not change the view.
- Marks on files describe the open worktree. The git panels and the marks
  never describe the worktree of a session that runs elsewhere, though its
  steps and its own files do show in Agents.

## Main pane

The main pane shows what the focused panel has selected (see the table under
[Screen](#screen)). Its title names it: `Diff path`, `Commit a1b2c3d`,
`Log main`, `Stash stash@{0}`.

`enter` on a row that has nothing to open (a stash, a worktree, a conflicted
file, a step) puts the focus in the main pane (scroll mode): `j`/`k` scroll, `G`/`end` go to the bottom, `home` to the top,
and `esc` or `enter` returns. `ctrl+d`, `ctrl+u`, `pgdn` and `pgup` scroll it
from anywhere, and the mouse wheel over it. The main pane shows a live view
(Agents, Status) as it is and has nothing to scroll.

## Popups

| Kind | Look |
|---|---|
| Confirm | Amber box, `y`/`enter` yes, `n`/`esc`/`q` no |
| Input | Accent box with one line (branch name, stash message, filter); `enter` accepts, `esc` cancels |
| Commit message | Multi-line box; the first line is the summary; `enter` commits, `ctrl+j` or `alt+enter` adds a line |
| Menu | Violet box, rows with a key, `j`/`k` and `enter`, or the row's key; `esc` or `q` closes |
| Error | Red box, any key closes |
| Help | The keys of the focused panel, the global ones and the custom ones, in a framed list. `j`/`k` scroll, `pgdn` (or `space`, `ctrl+d`) and `pgup` (or `ctrl+u`) page; any other key closes |

`x` opens the keys of the focused panel, and its custom commands, as a menu.
Choosing a row does what its key does.

## Mouse

The mouse works on every panel. A click on a panel row focuses the panel and
selects the row. A click on a title row, or on Status, focuses that panel. The
wheel over a panel moves its selection and over the main pane scrolls it. Moving
the selection in Agents with the mouse turns follow off. A click on the strip
does nothing, and so does a click on the main pane.

## Global keys

These work in every panel unless the panel uses the key itself (the keys of the
panel are in its section above).

| Key | Action |
|---|---|
| `tab`, `l`, `→` / `shift+tab`, `h`, `←` | Next / previous panel |
| `1`-`6` | Jump to a panel |
| `+` / `_` | Next / previous screen mode |
| `/` | Filter the focused list; the filter shows in the panel and `esc` clears it. Not on Status |
| `f`, `p`, `P` | Fetch, pull, push; a rejected push offers force with lease; a branch without an upstream offers to set it. `f` is follow in Agents and fixup in Commits; `p` is prune on the Worktrees tab; `P` pushes a tag on the Tags tab |
| `z`, `Z` | Undo, redo through the reflog (with a confirm; a dirty tree is refused) |
| `m` | Continue or abort the merge or rebase in progress (a menu; nothing otherwise) |
| `R` | Refresh git and the agent sessions. `R` renames a branch on the Local tab |
| `@` | Show or hide the command log |
| `x` | The keys of the focused panel and its custom commands as a menu |
| `ctrl+d`, `ctrl+u`, `pgdn`, `pgup` | Scroll the main pane |
| `esc` | Back one level; cancels a running network command; clears the filter of the focused list |
| `?` | Help |
| `q`, `ctrl+c` | Quit |

In a list, `j` `k`, `↑` `↓`, `home` and `end` move, `J` and `K` move ten rows
and `G` goes to the bottom.

Custom commands bind extra keys in a context (`files`, `branches`, `commits`,
`stash`, `tags`, `worktrees`, `agent`, `global`); see the README. `agent` is
the Agents panel. Inside the commit list of a branch the context is `commits`.
Status has no context of its own: only `global` commands apply there. A custom
command on a key wins over the key of the focused panel. Two keys of the
screen, `+` and `_`, are built in, and a custom command bound to one of them
still wins on a focused panel.

## Theme

The look comes from `internal/ui`: `Text`, `Muted`, `Border`, `Accent`, `OK`,
`Warn`, `Fail` and `Sel` tokens, each with a dark and a light value, plus the
runner and group colours. The panel colours when focused: Status accent,
Agents pink, Files teal, Branches violet, Commits cyan, Stash amber.
`theme: auto` asks the terminal for its background once at startup (falling
back to dark inside tmux, over a pipe or when the terminal does not answer);
`dark` and `light` (config or `--theme`) force it. Colour output follows
`NO_COLOR`.

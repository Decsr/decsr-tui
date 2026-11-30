<p align="center">
  <img src="doc/assets/banner.svg" alt="decsr-tui: git + live agent watcher" width="720">
</p>

<p align="center"><b>A git client and a live coding-agent watcher in one terminal UI.</b></p>

<p align="center">
  <a href="https://github.com/Decsr/decsr-tui/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/Decsr/decsr-tui/ci.yml?branch=main&label=CI"></a>
  <a href="https://github.com/Decsr/decsr-tui/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/Decsr/decsr-tui?label=release"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/Decsr/decsr-tui"></a>
  <a href="LICENSE"><img alt="Licence" src="https://img.shields.io/github/license/Decsr/decsr-tui"></a>
</p>


<p align="center">
  <a href="#why-decsr-tui">Why</a> ·
  <a href="#install">Install</a> ·
  <a href="#get-started-in-a-minute">Get started</a> ·
  <a href="#the-screen">Screen</a> ·
  <a href="#features">Features</a> ·
  <a href="#keys">Keys</a> ·
  <a href="#configuration">Configuration</a> ·
  <a href="#supported-agents">Agents</a> ·
  <a href="#privacy-and-safety">Privacy</a> ·
  <a href="#troubleshooting">FAQ</a>
</p>


decsr-tui is a terminal program for people who run coding agents (claude,
opencode or codex) in a terminal. It shows what the agent is doing, live, and
lets you review, stage and commit its changes, all on one screen.

## Why decsr-tui

- **Watch an agent live.** See the session and every subagent as a tree of
  nodes, with tokens, context use and the files each one changed.
- **Review and commit in the same place.** Stage files, hunks or single lines,
  browse the history as a graph, then commit, without switching tools.
- **See what a step changed.** A file or a commit made by a step of a watched
  session carries a mark, and one key jumps between the step and the file or
  commit.
- **Safe to leave open.** It is read-only: it never starts or talks to an agent,
  and it has no network use of its own.
- **One binary for Ubuntu and Windows**, set up with a plain YAML config file.

## Install

You need `git` on your `PATH`. The one-line installers download a published
release and check its SHA-256 against the release `checksums.txt`.

**Ubuntu**

```bash
sudo apt update && sudo apt install -y git curl    # prerequisites
curl -fsSL https://raw.githubusercontent.com/Decsr/decsr-tui/main/scripts/install.sh | sh
```

It installs to `~/.local/bin`. Set `DECSR_INSTALL_DIR` or `DECSR_VERSION` to
change the directory or the release. If it says `~/.local/bin` is not on your
`PATH`:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc && source ~/.bashrc
```

**Windows** (PowerShell; install [Git for Windows](https://git-scm.com/download/win)
first, for example `winget install --id Git.Git -e`, and use Windows Terminal)

```powershell
irm https://raw.githubusercontent.com/Decsr/decsr-tui/main/scripts/install.ps1 | iex
```

It installs to `%LOCALAPPDATA%\Programs\decsr-tui`, adds that folder to your user
`PATH` if missing, and needs no admin rights. Set `$env:DECSR_INSTALL_DIR` or
`$env:DECSR_VERSION` first to change the directory or the release. Open a new
terminal afterwards so the `PATH` change takes effect.

<details>
<summary><b>Install with <code>go install</code></b> (needs Go 1.26 or newer)</summary>

Ubuntu (get Go from <https://go.dev/dl/>; the apt package is usually older):

```bash
go install github.com/Decsr/decsr-tui/cmd/decsr-tui@latest
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.bashrc && source ~/.bashrc   # once
```

Windows (Go: `winget install --id GoLang.Go -e`):

```powershell
go install github.com/Decsr/decsr-tui/cmd/decsr-tui@latest
# once, add %USERPROFILE%\go\bin to your user PATH, then open a new terminal:
[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path','User') + ";$env:USERPROFILE\go\bin", 'User')
```

</details>

<details>
<summary><b>Build from source</b> (needs Go 1.26 or newer)</summary>

Ubuntu:

```bash
git clone https://github.com/Decsr/decsr-tui.git && cd decsr-tui
go build -o decsr-tui ./cmd/decsr-tui     # then: sudo install decsr-tui /usr/local/bin/
# or run without building:  go run ./cmd/decsr-tui
```

Windows (PowerShell):

```powershell
git clone https://github.com/Decsr/decsr-tui.git; cd decsr-tui
go build -o decsr-tui.exe ./cmd/decsr-tui
# or run without building:  go run ./cmd/decsr-tui
```

</details>

Release archives for other platforms (macOS, arm64) are also attached to each
GitHub release. They are not a tested target.

Check that it works:

```sh
decsr-tui --version
```


## Get started in a minute

1. Open a terminal and `cd` into a git repository.
2. Run `decsr-tui`. It opens on one screen with six panels at the side. The
   focus starts on Status. When a session of this repository is live, the focus
   moves to Agents and follow is on.
3. Press `1` to `6` or `tab` to move between the panels. `enter` opens the
   selected row.
4. Press `?` for the keys of the focused panel. Press `q` to quit.

Options:

```text
decsr-tui [--session <id-prefix>] [--config <file>] [--theme auto|dark|light] [--version] [repo-dir]
```

| Option | Meaning |
|---|---|
| `repo-dir` | The repository to open. Default: the current directory. |
| `--session <id>` | Open the session whose id starts with this in the Agents panel. |
| `--config <file>` | Config file. Default: `$DECSR_TUI_CONFIG`, else `<user config dir>/decsr-tui/config.yml`. |
| `--theme <mode>` | `auto` (ask the terminal), `dark` or `light`. Overrides the config. |
| `--version` | Print the version and exit. |

```sh
decsr-tui /path/to/repo                 # another repository (Windows: C:\src\repo)
decsr-tui --session 3f2a                # open the session whose id starts with 3f2a in Agents
```

## The screen

decsr-tui has one screen, in the style of lazygit. Six panels sit at the side
and one main pane shows the detail of what is selected in the focused panel. The
previews below are text renderings of the real screen.

| Key | Panel | Main pane |
|---|---|---|
| `1` | Status: repository, branch, ahead and behind, state | A dashboard: logo, repository summary, sessions, key tips |
| `2` | Agents: the sessions of every worktree of the repository, as a tree of nodes | The live view of the selected node; after `enter` its steps or its file diff |
| `3` | Files: changed, staged and untracked files | The diff of the selected file; the staging view |
| `4` | Branches: local, remote, tags, worktrees | The log of the branch, the tagged commit, the worktree |
| `5` | Commits: the history as a graph | The commit: subject, author, branches that contain it, and the diff |
| `6` | Stash: the stashes | The stash diff |

`tab` and `shift+tab` move between the panels. On a tall terminal (35 rows or
more, side by side) every panel is open. On a shorter one the focused panel is
open and the others are one-line title rows. The mouse works on every panel.

### Agents, with a live session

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

A session is a row; under it sit its subagents. `enter` opens a node's steps and
files, `f` follows the newest running node, `space` folds a session. A session
that runs in another worktree shows that branch as a chip, and `w` switches to
that worktree.

### Files, with marks

```text
◆ decsr · myrepo   main                                           ▘ ✳ claude 282k ▘ Explore 9.5k

─ 1 Status · myrepo → main ──────╭─ Diff internal/auth/login.go ───────────────────────────────╮
─ 2 Agents · ● live ─────────────│ Unstaged changes                                            │
╭─ 3 Files · 3 ─────────────────╮│           @@ -1,7 +1,7 @@                                   │
│  ▾ internal/                  ││    1   1   package auth                                     │
│    ▾ auth/                    ││    2   2                                                    │
│ ▌     M login.go            ✳ ││    3   3   func Login(token string) error {                 │
│      ?? login_test.go       ◈ ││    4     -     if token == "" {                             │
│  ?? notes.txt                 ││        4 +     if strings.TrimSpace(token) == "" {          │
│                               ││    5   5           return errEmpty                          │
│                               ││    6   6       }                                            │
│                               ││    7   7       return check(token)                          │
│                               ││                                                             │
╰───────────────────────────────╯│                                                             │
─ 4 Branches · main ─────────────│                                                             │
─ 5 Commits · c8d0577 ───────────│                                                             │
─ 6 Stash · 0 ───────────────────╰─────────────────────────────────────────────────────────────╯
 ● idle
  space  stage/unstage   Y  agent step   a  stage/unstage all   d  discard   ?  help
```

A file carries the runner glyph of the session that changed it (`✳` claude, `◎`
codex, `⬡` opencode), or `◈` when a subagent made the change. `Y` jumps to the
step that made it.

### Commits, with the graph

```text
◆ decsr · myrepo   main                                           ▝ ✳ claude 282k ▝ Explore 9.5k

─ 1 Status · myrepo → main ──────╭─ Commit c8d0577 ────────────────────────────────────────────╮
─ 2 Agents · ● live ─────────────│ fix(auth): trim the token before the check                  │
─ 3 Files · 3 ───────────────────│ Dev <dev@example.com> 1m ago                                │
─ 4 Branches · main ─────────────│ Branches: main                                              │
╭─ 5 Commits · all ─────────────╮│                                                             │
│ ▌◯     c8d0577 [*main] fix… ✳ ││ ── internal/auth/token.go ────────────────────────── +1 −1  │
│  │ ◯   9d2944b [feat/tests] … ││           @@ -1,5 +1,5 @@                                   │
│  ◯─┴─╮ 2981dad (v0.1.0) +1 M… ││    1   1   package auth                                     │
│  │   ◯ 02de279 [feat/retry] … ││    2   2                                                    │
│  ◯   │ 6737eb5 docs: explain… ││    3   3   func check(token string) error {                 │
│  ◯───╯ ce47c53 feat: start t… ││    4     -     return verify(token)                         │
│                               ││        4 +     return verify(strings.TrimSpace(token))      │
│                               ││    5   5   }                                                │
│                               ││                                                             │
╰───────────────────────────────╯│                                                             │
─ 6 Stash · 0 ───────────────────╰─────────────────────────────────────────────────────────────╯
 ● idle
  enter  files   Y  agent step   ctrl+g  current branch   g  reset   ?  help
```

Each commit shows its branch and tag names. `ctrl+g` shows every branch, remote
branch and tag, and the next `ctrl+g` goes back to the current branch. In
Branches, `enter` on a branch or tag lists its commits.

### A narrow pane

```text
◆ decsr · myrepo   main      ▗ ✳ claude 282k

─ 1 Status · myrepo → main ─────────────────
╭─ 2 Agents · follow ──────────────────────╮
│  ▾ ● ✳ Fix the login check      292k now │
│ ▌  └ ▗ Explore · Write a test for … 9.5k │
│                                          │
╰──────────────────────────────────────────╯
─ 3 Files · 3 ──────────────────────────────
─ 4 Branches · main ────────────────────────
─ 5 Commits · c8d0577 ──────────────────────
─ 6 Stash · 0 ──────────────────────────────
╭─ Fix the login check › Explore · fol… ───╮
│ ▗ claude · claude-haiku-5-5 · 30s · ↑ ~… │
│ ctx 3.1k / 200k ░░░░░░ 2%                │
│                                          │
│   ✎ Added internal/auth/login_test.go +9 │
│   ▗ Run the new test                 15s │
╰──────────────────────────────────────────╯
  ✳ claude 292k tok  ·  2 nodes
  enter  steps   space  fold   ?  help
```

It is the same screen at every size. Below 80 columns the main pane goes under
the panels (on 20 rows or more); under 60 columns and 20 rows one window shows
at a time. `+` and `_`
change the screen mode (normal, half, full). Under 30 columns or 8 rows it says
the terminal is too small.

## Features

**Agents**

- The sessions of every worktree of the repository, each as a tree of nodes: the
  session and its subagents (nested ones too), with status glyphs.
- A live view of the selected node: tokens in, out and cached, the newest steps,
  live text and an animated `thinking…` line.
- Context meter (`ctx 18k / 200k`) when the model's window is known.
- Estimated cost (labelled `est.`) for models you price in the config.
- Stall warning (`no activity for 1m`) on a running node that has been silent
  for a minute.
- Steps and Files of a node: every step with its detail, and the files it
  edited with their diffs.
- Follow mode keeps the newest running node selected. `w` switches to the
  worktree of a session that runs elsewhere.
- Reads claude, opencode and codex sessions side by side.

**Git**

- Files panel with a tree or flat list; stage files, hunks and single lines
  (with ranges); discard; commit, amend; edit in your editor.
- Branches, remotes, tags and worktrees: check out, create, rename, delete,
  merge, rebase, set upstream, push a tag, prune. `enter` on a branch or tag
  lists its commits.
- Commits: the history as a graph with branch and tag names on their commits,
  all branches on `ctrl+g`, reword, squash, fixup, drop, move, edit, an
  interactive rebase todo, amend, fixup commit, reset, revert, cherry-pick
  (copy and paste).
- Stash: apply, pop, drop. Fetch, pull and push (cancellable, with force with
  lease on a rejected push). Merge and rebase continue or abort.
- Undo and redo through the reflog. Filter any list with `/`. Syntax-coloured
  diffs and a command log.

**Links between agent steps and git**

- A changed file and a commit carry a mark when a step of a watched session made
  them.
- `Y` jumps from the mark to the step, and from the step to the file or commit.
- A mark is never a guess. A file gets one only when its uncommitted change
  holds text the step wrote or removed. A commit gets one only when a step ran
  `git commit` and its recorded output names that commit.
- A change made by a shell command or by hand has no mark.

**General**

- Themes: `auto` (asks the terminal), `dark` or `light`; `NO_COLOR` is honoured.
- Custom commands bound to keys in any panel, with prompts and a confirm, using
  templates such as `{{.SelectedCommit}}`.
- Mouse wheel and click support on every panel.
- Ubuntu and Windows: one-line installers, `go install`, or build from source.

## Keys

From any panel: `1`-`6` jump to a panel, `tab` and `shift+tab` move between
panels, `+` and `_` change the screen mode, `?` help for the focused panel, `x`
the keys of the panel as a menu, `q` quit. In a list, `G` jumps to the bottom.

| Where | Key | Action |
|---|---|---|
| Any | `tab`, `1`-`6` | Next panel, jump to a panel |
| Any | `+` / `_` | Next / previous screen mode |
| Agents | `↑` `↓`, `enter` | Move; open the node's steps and files |
| Agents | `space`, `f` | Fold a session; follow the newest running node |
| Agents | `w` | Switch to the worktree of a session that runs elsewhere |
| Files | `space`, `a` | Stage or unstage the selection, or everything |
| Files | `enter` | Staging view (hunks and lines) |
| Files, Commits | `Y` | Jump between a step and the file or commit it made |
| Commits | `ctrl+g` | All branches, or only the current one |
| Files | `c`, `A` | Commit, amend |
| Any | `f`, `p`, `P` | Fetch, pull, push (`f` is follow in Agents and fixup in Commits; `p` prunes on Worktrees; `P` pushes the tag on Tags) |
| Any | `z`, `Z` | Undo, redo through the reflog |
| Any | `/` | Filter the focused list |

The full reference is in [`doc/tui.md`](doc/tui.md).

<details>
<summary><b>More keys by panel</b></summary>

**All panels**

| Key | Action |
|---|---|
| `tab`, `l`, `→` / `shift+tab`, `h`, `←` | Next / previous panel |
| `1`-`6` | Jump to a panel |
| `+` / `_` | Next / previous screen mode |
| `j` `k`, `↑` `↓`, `home` `end`, `G` | Move, top, bottom (`J` `K` move ten rows) |
| `ctrl+d`, `ctrl+u`, `pgdn`, `pgup` | Scroll the main pane |
| `/` | Filter the focused list (not on Status) |
| `f`, `p`, `P` | Fetch, pull, push (`esc` cancels a running one) |
| `z`, `Z` | Undo, redo through the reflog |
| `m` | Continue or abort a merge or rebase |
| `R` | Refresh git and the agent sessions |
| `@` | Show or hide the command log |
| `x`, `?`, `q` | Action menu, help, quit |
| `esc` | Back one level |

**1 Status**

Status is not a list: `j`, `k`, `enter` and `space` do nothing there.

**2 Agents**

| Key | Action |
|---|---|
| `j` `k`, `↑` `↓`, `home` `end`, `G` | Move (turns follow off) |
| `space` | Fold or unfold the session |
| `enter` | Open the selected node: its Steps and Files |
| `f` | Follow on or off |
| `w` | Switch to the worktree of the session (only for a session of another worktree) |

Inside a node:

| Key | Action |
|---|---|
| `[` `]` | Previous or next tab (Steps, Files) |
| `enter` | On a subagent step: open that node. On any other step or file: focus the main pane to scroll it |
| `f` | Follow on or off |
| `Y` | Go to the file or the commit this step made |
| `w` | Switch to the worktree of the session |
| `esc` | Back to the tree |

**3 Files**

| Key | Action |
|---|---|
| `space` | Stage or unstage the file or folder |
| `a` | Stage or unstage everything |
| `enter` | Open the staging view (folder: collapse or expand) |
| `d` | Discard (menu: unstaged only, or everything) |
| `c`, `A` | Commit, amend |
| `s`, `S` | Stash, stash options |
| `e` | Edit in your editor |
| `` ` `` | Tree or flat list |
| `Y` | Go to the agent step that made the change (marked file) |

Staging view: `j`/`k` move the cursor, `space` stages or unstages the
selection, `a` switches between hunk and line mode, `v` starts a line range,
`tab` switches between the unstaged and the staged diff, `d` discards, `esc`
leaves.

**4 Branches**

| Key | Action |
|---|---|
| `[` / `]` | Previous / next tab (Local, Remotes, Tags, Worktrees) |
| `space` | Check out (tag: detached; worktree: switch to it) |
| `n`, `d`, `R` | New, delete, rename |
| `M`, `r`, `u` | Merge into current, rebase onto, set upstream |
| `P` (Tags) | Push the tag |
| `p` (Worktrees) | Prune |
| `enter` (Worktrees) | The facts of the worktree in the main pane |
| `enter` | The commits of the branch or tag; then the files of a commit |
| `C` (in the commit list) | Copy the commit for cherry-pick |
| `Y` (in the commit list) | Go to the agent step that made the commit |
| `esc` | Back one level |

**5 Commits**

| Key | Action |
|---|---|
| `enter` | Files of the commit (`esc` back) |
| `ctrl+g` | All branches, or only the current branch |
| `r`, `s`, `f`, `d` | Reword, squash into the one below, fixup, drop |
| `ctrl+j`, `ctrl+k` | Move the commit down or up |
| `e`, `i` | Edit (stop at it), interactive rebase todo |
| `A`, `F` | Amend with staged changes, fixup commit |
| `g`, `t` | Reset, revert |
| `C`, `V` | Copy for cherry-pick, paste |
| `Y` | Go to the agent step that made the commit (marked commit) |

Rebase todo: `p r s f d e` set the action, `ctrl+j`/`ctrl+k` move the row,
`enter` starts, `esc` cancels.

**6 Stash**

`space` apply, `g` pop, `d` drop, `enter` the stash diff in the main pane.

</details>

## Configuration

The config is a YAML file. A missing file means the defaults; an unknown key or
a bad value is an error at startup.

```yaml
theme: auto            # auto | dark | light
refresh:
  gitSeconds: 2        # git status poll, seconds (> 0)
  agentMillis: 500     # session file poll, milliseconds (> 0)
agents: [claude, codex, opencode]   # which agents to watch

pricing:               # optional: a cost shows (labelled est.) only for a model with a price
  "claude-*":          # a model id or a glob; USD per million tokens
    input_per_mtok: 3
    output_per_mtok: 15
    cache_read_per_mtok: 0.3   # optional; cached input uses input_per_mtok when 0

customCommands:
  - key: "X"
    context: files          # files | branches | commits | stash | tags | worktrees | agent (the Agents panel) | global
    description: "Run tests"
    command: "go test ./..."
    output: popup           # log (default) | popup | terminal
  - key: "U"
    context: commits
    description: "Show a commit"
    command: "git show {{.SelectedCommit}} --stat"
    confirm: true           # show the command and ask first
    prompts:
      - { name: "msg", title: "Message" }   # read as {{index .Form "msg"}}
```

- **`theme`**: `auto` asks the terminal for its background once at startup
  (dark in tmux, over a pipe, or when it does not answer). `--theme` overrides it.
- **`refresh`**: how often git status and the agent session files are polled.
- **`agents`**: the watchers to enable. Leave a name out to stop reading that
  agent's files.
- **`pricing`**: there are no built-in prices. A model without an entry shows no
  cost. The cost is an estimate from token counts.
- **`customCommands`**: a command bound to `key` in a `context`. It shows up in
  `?` and in the `x` menu. `output: log` writes to the command log, `popup`
  shows the output, `terminal` runs it in the terminal. Templates can use
  `.SelectedFile`, `.SelectedCommit`, `.SelectedBranch`, `.SelectedTag`,
  `.SelectedWorktree`, `.CheckedOutBranch`, `.RepoDir` and `.Form`, and the
  `quote` function for shell quoting.

**Where it reads and writes**

| | Ubuntu | Windows |
|---|---|---|
| Config file | `~/.config/decsr-tui/config.yml` | `%AppData%\decsr-tui\config.yml` |
| claude sessions | `$CLAUDE_CONFIG_DIR/projects`, else `~/.claude/projects` | `%CLAUDE_CONFIG_DIR%\projects`, else `%USERPROFILE%\.claude\projects` |
| codex sessions | `$CODEX_HOME/sessions`, else `~/.codex/sessions` | `%CODEX_HOME%\sessions`, else `%USERPROFILE%\.codex\sessions` |
| opencode data | `$XDG_DATA_HOME/opencode`, else `~/.local/share/opencode` | `%XDG_DATA_HOME%\opencode`, else `%USERPROFILE%\.local\share\opencode` |
| Editor (`e` key) | `$EDITOR`, `$VISUAL`, then `nano`, `vi` or `vim` | `%EDITOR%`, `%VISUAL%`, then `notepad` |
| Custom commands | run with `sh -c` | run with `cmd /C` |

`$DECSR_TUI_CONFIG` or `--config` override the config path. Paths on Linux are
case-sensitive; on Windows they compare case-insensitively.

## Supported agents

| Agent | Sessions are read from (Ubuntu / Windows) | Status |
|---|---|---|
| claude | `$CLAUDE_CONFIG_DIR/projects` or `~/.claude/projects` / `%USERPROFILE%\.claude\projects` | Verified on real session files |
| opencode | `$XDG_DATA_HOME/opencode` or `~/.local/share/opencode` / `%USERPROFILE%\.local\share\opencode` (`opencode.db` opened read-only, and the older `storage/` JSON) | Verified on a real run (1.19.x) |
| codex | `$CODEX_HOME/sessions` or `~/.codex/sessions` / `%USERPROFILE%\.codex\sessions` | Built from the upstream rollout format; not yet verified on a real run |

Sessions are matched to the repository by their working directory. The sessions
of every worktree of the repository are listed.

## Privacy and safety

- **Read-only.** decsr-tui never starts, drives or talks to an agent, and
  writes nothing to an agent's directories.
- **Files it reads:** the sessions of every worktree of the repository:
  claude's session transcripts under `projects/`, codex's rollout files under
  `sessions/`, and opencode's `opencode.db` (opened read-only) or its `storage/`
  JSON. It also reads your repository through `git`, the changed files of the working
  tree themselves (to check that a mark is right), and its own config file.
- **Files it never reads:** login or credential files such as claude's
  `.credentials.json`, codex's `auth.json` and `config.toml`, or opencode's
  `auth.json`.
- **No network** of its own. The only network traffic is what git does when you
  ask for it: fetch, pull and push (`f`, `p`, `P`), pushing a tag (`P` on
  Tags), deleting a tag on the remote, and deleting a remote branch (`d` on
  Remotes). A custom command of yours may do more.
- It runs `git` and, for `e`, your editor, in your repository. Custom commands
  run whatever you put in the config.

See [`doc/provider-policy.md`](doc/provider-policy.md) for the provider policy
checks this project follows.

## Troubleshooting

**The Agents panel says "no agent sessions for this repo yet".** With one agent
enabled it names it instead, for example `no claude sessions for this repo yet`;
the text `no agent sessions for this repo yet` is for several.
Sessions are matched by working directory, so the repository path must be the
directory the agent ran in. The match ignores case on Windows and macOS, but not
on Linux. Start decsr-tui from that directory, or pass it as `repo-dir`. Check
that the agent is enabled under `agents:` and that its directory in the table
above exists (claude sessions are stored in a folder named after the path, with
every character that is not a letter, digit or `-` turned into `-`).

**The colours look wrong.**
Use a truecolor terminal. If the background guess is wrong, force
`--theme dark` or `--theme light`. `NO_COLOR` turns colour off.

**Some glyphs show as boxes.**
The UI uses box drawing, block and a few symbol characters, and the commit graph
uses `◯ │ ─ ╮ ╯ ┬ ┴ ┤ ├ ┼`. A Nerd Font is
optional and not needed. decsr recommends
[Monaspace](https://monaspace.githubnext.com/). Switch the terminal font if
glyphs are missing.

**It looks poor on Windows.**
Use Windows Terminal. The old console host (a plain `cmd.exe` or PowerShell
window) has limited colour and glyph support.

**`decsr-tui: command not found` after `go install`.**
Add Go's bin directory to your `PATH`: `~/go/bin` on Ubuntu,
`%USERPROFILE%\go\bin` on Windows (see [Install](#install)), then open a new
terminal. `go env GOBIN GOPATH` shows where it went.

**The installer cannot find a release.**
Set `DECSR_VERSION` to a tag such as `v0.5.0`, or use `go install`.

## Upgrade and uninstall

<details>
<summary><b>Upgrade</b></summary>

Re-run the installer. It installs the latest release over the old binary; close
a running `decsr-tui` first on Windows. Or run
`go install github.com/Decsr/decsr-tui/cmd/decsr-tui@latest` again. To pin a
release with the installer, set `DECSR_VERSION` (for example `v0.5.0`).

</details>

<details>
<summary><b>Uninstall</b></summary>

| | Ubuntu | Windows |
|---|---|---|
| Binary (installer) | `rm ~/.local/bin/decsr-tui` | delete `%LOCALAPPDATA%\Programs\decsr-tui` and remove it from your user `PATH` |
| Binary (`go install`) | `rm ~/go/bin/decsr-tui` | delete `%USERPROFILE%\go\bin\decsr-tui.exe` |
| Config (optional) | `rm -r ~/.config/decsr-tui` | delete `%AppData%\decsr-tui` |

If you set `DECSR_INSTALL_DIR`, `GOBIN` or `GOPATH`, the binary is there
instead. decsr-tui writes nothing else.

</details>

## Roadmap

See [`doc/roadmap.md`](doc/roadmap.md): verifying codex on a real run, an
Antigravity watcher, built-in prices, listing sessions of several directories in
one pass, sessions started in a subdirectory, submodules, bisect, a command
palette and packaging.

## Contributing

Issues and pull requests are welcome. Please keep a change small and focused.

```sh
gofmt -l .                              # must print nothing
go vet ./...
go test -count=1 ./...
go build -o decsr-tui ./cmd/decsr-tui   # decsr-tui.exe on Windows
```

Tests use fakes and temporary git repositories; none starts an agent or reads
the real agent directories. The UI is built from `internal/ui` (theme tokens and
components) and `internal/tui` (the one screen). See [`doc/tui.md`](doc/tui.md).
Add a line to [`CHANGELOG.md`](CHANGELOG.md) for a user-visible change.

## Licence

MIT. See [`LICENSE`](LICENSE).

## Credits

decsr-tui is a fork of [decsr](https://github.com/Decsr/Decsr-Code) with the
orchestrator removed. Its git workflow is inspired by
[lazygit](https://github.com/jesseduffield/lazygit). It is built with
[Bubble Tea](https://github.com/charmbracelet/bubbletea),
[Lip Gloss](https://github.com/charmbracelet/lipgloss) and
[Chroma](https://github.com/alecthomas/chroma).

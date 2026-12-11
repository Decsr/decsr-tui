<p align="center">
  <img src="assets/readme/hero.svg" width="100%" alt="decsr-tui — Git client and live coding-agent watcher in one terminal UI for claude, codex, opencode, and agy">
</p>

<p align="center">
  <a href="https://github.com/Decsr/decsr-tui/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/Decsr/decsr-tui?label=release&style=flat-square&labelColor=0b1426&color=7c9cff"></a>
  <a href="https://github.com/Decsr/decsr-tui/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/Decsr/decsr-tui/ci.yml?branch=main&label=CI&style=flat-square&labelColor=0b1426"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/Decsr/decsr-tui?style=flat-square&labelColor=0b1426&color=7c9cff"></a>
  <a href="LICENSE"><img alt="Licence" src="https://img.shields.io/github/license/Decsr/decsr-tui?style=flat-square&labelColor=0b1426&color=7c9cff"></a>
  <img alt="Platforms: Ubuntu and Windows" src="https://img.shields.io/badge/platform-Ubuntu%20%7C%20Windows-7c9cff?style=flat-square&labelColor=0b1426">
</p>

<p align="center">
  <a href="#why-decsr-tui">Why decsr-tui</a> ·
  <a href="#install">Install</a> ·
  <a href="#guide-to-use">Guide to Use</a> ·
  <a href="#dock-mode-flight-deck--cli-flags">Dock Mode</a> ·
  <a href="#keys">Keys</a> ·
  <a href="#supported-agents--how-it-works">Agents</a> ·
  <a href="#configuration">Configuration</a> ·
  <a href="#privacy-and-safety">Privacy</a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="doc/assets/screen-workspace-dark.png">
    <source media="(prefers-color-scheme: light)" srcset="doc/assets/screen-workspace-light.png">
    <img src="doc/assets/screen-workspace-dark.png" alt="The decsr-tui workspace: six panels on the left (Status, Agents, Files, Branches, Commits, Stash) and the live view of a running agent node on the right" width="100%">
  </picture>
</p>

<p align="center">
  <sub>One screen: a live coding-agent session with its subagents, the files it changed, the commit graph, and the stash.</sub>
</p>

**decsr-tui** is a single-binary terminal UI for developers who run AI coding agents (`claude`, `codex`, `opencode`, or `agy`) in a terminal. It pairs a **live, read-only agent watcher** with a **full lazygit-style git client** — so you can supervise every node, trace exact file and commit provenance, and review, stage, and commit changes without leaving one screen.

> [!NOTE]
> **Release Highlights (`v0.5.0` + Latest)**
> - **One-screen workspace:** Six side panels (`Status`, `Agents`, `Files`, `Branches`, `Commits`, `Stash`) and one detail pane that scales down to 30×8.
> - **Exact step ↔ git provenance:** Files and commits created by an agent step carry a runner mark (`✳`, `◎`, `⬡`, `✦`, `◈`); press `Y` to jump directly between a step and its file or commit.
> - **Multi-worktree sessions & commit graph:** Watch sessions across every worktree in one `Agents` panel (`w` switches worktrees) and browse all branches on a row-by-row commit graph (`ctrl+g`).
> - **Antigravity CLI (`agy`) & `--dock` Flight Deck:** Read-only `agy` watcher (`✦`), compact right-rail `--dock` layout, and `--session-file` for 1:1 per-pane session scoping.
>
> Full release history: [CHANGELOG.md](CHANGELOG.md) · [Latest Release](https://github.com/Decsr/decsr-tui/releases/latest)

---

## Why decsr-tui?

<p align="center">
  <img src="assets/readme/why-decsr.svg" width="100%" alt="Comparison showing why decsr-tui beats juggling raw agent terminal logs and separate git commands">
</p>

| Advantage | What it gives you in practice |
| --- | --- |
| **Live multi-agent visibility** | Inspect the main session and every nested subagent as a live tree — with token counts, context window meter (`ctx 18k / 200k`), estimated cost, stall warnings, and live step output. |
| **Zero-guess provenance (`Y`)** | Changed files and commits carry a mark **only** when verified against recorded step edits or `git commit` output. Press `Y` to jump from any marked file or commit straight to the agent step that produced it, and back. |
| **Full git client in the same pane** | Stage files, hunks, or individual lines; commit, amend, interactive-rebase, squash, cherry-pick, stash, and undo/redo via reflog — no switching to another git tool. |
| **Side-by-side `--dock` Flight Deck** | Dock `decsr-tui --dock` in a narrow terminal split right next to your agent CLI to watch its live steps and file diffs as it works. |
| **Strictly read-only & private** | Never spawns, drives, or messages an agent CLI. Never reads login/credential files. Makes **zero network calls** of its own (only git remote commands you explicitly trigger). |
| **One binary, any terminal size** | Native Go binary for Ubuntu and Windows, adaptive dark/light themes (`NO_COLOR` supported), mouse support, and responsive layouts down to 30 columns × 8 rows. |

---

## Install

Requires `git` on your `PATH`. The one-line installers download the published release binary and verify its SHA-256 checksum against `checksums.txt`.

### Ubuntu / Linux

```bash
sudo apt update && sudo apt install -y git curl    # prerequisites
curl -fsSL https://raw.githubusercontent.com/Decsr/decsr-tui/main/scripts/install.sh | sh
```

### Windows (PowerShell)

Install [Git for Windows](https://git-scm.com/download/win) first (e.g. `winget install --id Git.Git -e`) and use **Windows Terminal**:

```powershell
irm https://raw.githubusercontent.com/Decsr/decsr-tui/main/scripts/install.ps1 | iex
```

Verify the installation:

```sh
decsr-tui --version
```

<details>
<summary><b>Installer options (custom directory or version)</b></summary>

- **Ubuntu:** Installs to `~/.local/bin`. Set `DECSR_INSTALL_DIR` or `DECSR_VERSION` (e.g. `v0.5.0`) to override. If `~/.local/bin` is not on your `PATH`:
  ```bash
  echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc && source ~/.bashrc
  ```
- **Windows:** Installs to `%LOCALAPPDATA%\Programs\decsr-tui` and updates your user `PATH` (no admin rights needed). Set `$env:DECSR_INSTALL_DIR` or `$env:DECSR_VERSION` before running, then open a new terminal.

</details>

<details>
<summary><b>Install with <code>go install</code></b> (requires Go 1.26+)</summary>

Ubuntu:
```bash
go install github.com/Decsr/decsr-tui/cmd/decsr-tui@latest
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.bashrc && source ~/.bashrc   # once
```

Windows (PowerShell):
```powershell
go install github.com/Decsr/decsr-tui/cmd/decsr-tui@latest
# once, add %USERPROFILE%\go\bin to your user PATH, then open a new terminal:
[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path','User') + ";$env:USERPROFILE\go\bin", 'User')
```

</details>

<details>
<summary><b>Build from source</b> (requires Go 1.26+)</summary>

Ubuntu:
```bash
git clone https://github.com/Decsr/decsr-tui.git && cd decsr-tui
go build -o decsr-tui ./cmd/decsr-tui     # then: sudo install decsr-tui /usr/local/bin/
# or run directly: go run ./cmd/decsr-tui
```

Windows (PowerShell):
```powershell
git clone https://github.com/Decsr/decsr-tui.git; cd decsr-tui
go build -o decsr-tui.exe ./cmd/decsr-tui
# or run directly: go run ./cmd/decsr-tui
```

</details>

> Release archives for additional platforms (macOS, arm64) are attached to each GitHub release as untested community targets.

---

## Guide to Use

### 1. Start in any git repository

```sh
cd /path/to/your/repo
decsr-tui
```

- Opens on **Status** (`1`), or automatically focuses **Agents** (`2`) with **follow mode on** if a live session is already running in this repository.
- Press `1`–`6` or `tab` / `shift+tab` to switch panels; `enter` drills into the selected item.
- Press `?` for the keybindings of the focused panel, `x` for an interactive action menu, and `q` to quit.

### 2. Navigate the 6 panels

| Key | Panel | What you see in the Main Pane |
| :---: | --- | --- |
| `1` | **Status** | Dashboard: logo, repo branch & ahead/behind state, active sessions, key tips |
| `2` | **Agents** | Live view of the selected session/subagent node; press `enter` for its step timeline and edited file diffs |
| `3` | **Files** | Syntax-highlighted diff of the selected file; press `enter` to open hunk/line staging |
| `4` | **Branches** | Branch commit log, tagged commit, or worktree details (`enter` drills into commits) |
| `5` | **Commits** | Full commit metadata, containing branches, and diff (`ctrl+g` toggles all-branches graph) |
| `6` | **Stash** | Diff of the selected stash (`enter` inspects, `space`/`g`/`d` apply/pop/drop) |

Layouts adapt automatically: side-by-side on wide terminals, stacked below 80 columns, single-pane below 60×20. Use `+` and `_` to cycle screen modes (normal, half, full). Mouse click and scroll work in every panel. See [`doc/tui.md#layout`](doc/tui.md#layout).

### 3. Watch an agent session, node by node

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="doc/assets/screen-agent-steps-dark.png">
    <source media="(prefers-color-scheme: light)" srcset="doc/assets/screen-agent-steps-light.png">
    <img src="doc/assets/screen-agent-steps-dark.png" alt="The Agents panel inside a session node with its steps listed, and the diff of the selected step in the main pane" width="100%">
  </picture>
</p>

1. Focus **Agents** (`2`). Each session is a tree with nested subagents underneath.
2. Press `f` to toggle **follow mode** (locks onto the newest active node), `space` to fold/unfold a session, and `enter` to inspect every step and edited file.
3. Sessions running in another git worktree show a branch chip — press `w` to switch directly to that worktree.

### 4. Review provenance and stage only what you trust

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="doc/assets/screen-staging-dark.png">
    <source media="(prefers-color-scheme: light)" srcset="doc/assets/screen-staging-light.png">
    <img src="doc/assets/screen-staging-dark.png" alt="The Files panel with marks on two files, and the staging view of one file in the main pane" width="100%">
  </picture>
</p>

1. Focus **Files** (`3`). Files modified by a watched agent carry its runner glyph (`✳` claude, `◎` codex, `⬡` opencode, `✦` agy, or `◈` for a subagent).
2. Press **`Y`** on a marked file to jump straight to the exact agent step that changed it — and `Y` again to jump back.
3. Press `enter` to open the **staging view**, stage individual hunks or line ranges with `space`, then press `c` to commit (or `A` to amend).

### 5. Inspect history on the commit graph

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="doc/assets/screen-commits-dark.png">
    <source media="(prefers-color-scheme: light)" srcset="doc/assets/screen-commits-light.png">
    <img src="doc/assets/screen-commits-dark.png" alt="The Commits panel listing every branch as a graph with branch and tag names, and the selected commit in the main pane" width="100%">
  </picture>
</p>

- Focus **Commits** (`5`) to view branch and tag badges inline on the commit graph.
- Press `ctrl+g` to switch between the current branch and **all branches, remotes, and tags**.
- Commits created by a watched agent step also carry a runner mark and support `Y` jump-to-step.

---

## Dock Mode (Flight Deck) & CLI Flags

Run `decsr-tui` in a narrow side pane (e.g. tmux, Zellij, or Windows Terminal split) right beside your coding agent:

```sh
# Compact right-rail Flight Deck layout starting on Agents with follow on
decsr-tui --dock

# Pin to a specific session prefix
decsr-tui --session 3f2a

# 1:1 per-pane session scoping (tracks only the active session ID written to a file)
decsr-tui --dock --session-file /tmp/active-session-id
```

<details>
<summary><b>All command-line options</b></summary>

```text
decsr-tui [--dock] [--session <id-prefix>] [--session-file <file>] [--config <file>] [--theme auto|dark|light] [--version] [repo-dir]
```

| Flag | Description |
| --- | --- |
| `repo-dir` | Repository to open (default: current directory). |
| `--dock` | Compact right-rail Flight Deck layout starting on Agents with follow enabled. |
| `--session <id>` | Open and follow the session whose ID starts with `<id>`. |
| `--session-file <file>` | Track only the single active session ID (and its subagents) written to `<file>`. |
| `--config <file>` | Config file path (default: `$DECSR_TUI_CONFIG` or `<user config dir>/decsr-tui/config.yml`). |
| `--theme <mode>` | `auto` (detect terminal background), `dark`, or `light`. Overrides config. |
| `--version` | Print version and exit. |

</details>

---

## Keys

| Where | Key | Action |
| --- | --- | --- |
| Any | `1`–`6`, `tab` / `shift+tab` | Jump to a panel / cycle panels |
| Any | `+` / `_` | Cycle screen mode (normal, half, full) |
| Any | `?` / `x` / `q` | Panel help / panel action menu / quit |
| Any | `/` | Filter the focused list |
| Any | `z` / `Z` | Undo / redo through the git reflog |
| Agents | `↑` `↓`, `enter`, `space` | Move; open node steps & files; fold session |
| Agents | `f`, `w` | Toggle follow mode; switch to session's worktree |
| Files | `space`, `a`, `enter` | Stage/unstage file, stage all, open hunk/line staging |
| Files, Commits | `Y` | Jump between an agent step and the file or commit it made |
| Files | `c`, `A`, `e` | Commit, amend, edit in `$EDITOR` |
| Commits | `ctrl+g` | Toggle all branches vs. current branch graph |
| Any | `f`, `p`, `P` | Fetch, pull, push (`f` = follow in Agents / fixup in Commits; `p` = prune in Worktrees; `P` = push tag in Tags) |

Full keybinding reference: [`doc/tui.md`](doc/tui.md) ([panels](doc/tui.md#panels) · [global keys](doc/tui.md#global-keys)).

---

## Supported Agents & How It Works

<p align="center">
  <img src="assets/readme/architecture.svg" width="100%" alt="Read-only architecture diagram showing local agent session files and git repositories flowing into decsr-tui with zero network access">
</p>

| Agent | Glyph | Session source (Ubuntu / Windows) | Status |
| --- | :---: | --- | --- |
| **claude** | `✳` | `$CLAUDE_CONFIG_DIR/projects` or `~/.claude/projects` / `%USERPROFILE%\.claude\projects` | Verified on real sessions |
| **opencode** | `⬡` | `$XDG_DATA_HOME/opencode` or `~/.local/share/opencode` / `%USERPROFILE%\.local\share\opencode` (`opencode.db` opened read-only + legacy `storage/` JSON) | Verified on real run (1.19.x) |
| **agy** *(Antigravity CLI)* | `✦` | `$AGY_DATA_DIR` or `~/.gemini/antigravity-cli` (`conversation_summaries.db` opened read-only + `brain/*/transcript.jsonl`) | Verified on real sessions |
| **codex** | `◎` | `$CODEX_HOME/sessions` or `~/.codex/sessions` / `%USERPROFILE%\.codex\sessions` | Built from upstream rollout format |

Sessions are matched to the repository by working directory across **every worktree** of the repository.

---

## Privacy and Safety

- **Strictly read-only on agents:** `decsr-tui` never starts, drives, retries, or messages any agent CLI, and never writes to an agent's data directory. SQLite databases (`opencode.db`, `conversation_summaries.db`) are opened with `mode=ro` and `query_only(1)`.
- **Zero credential access:** Never reads login or token files (such as `.credentials.json`, `auth.json`, `config.toml`, or OS keychains).
- **Zero background network traffic:** Makes no network calls of its own. The only network activity is standard `git` commands you explicitly trigger (`f` fetch, `p` pull, `P` push, remote tag/branch delete) or custom commands you define.
- **Terminal-safe rendering:** Strips escape sequences and control characters from session transcripts and git output before drawing.

See [`doc/provider-policy.md`](doc/provider-policy.md) for the full provider policy checklist this project enforces.

---

## Configuration

Optional YAML config at `~/.config/decsr-tui/config.yml` (Ubuntu) or `%AppData%\decsr-tui\config.yml` (Windows). A missing file uses defaults; unknown keys or invalid values fail fast at startup.

```yaml
theme: auto                               # auto | dark | light
refresh:
  gitSeconds: 2                           # git status poll interval (> 0)
  agentMillis: 500                        # session file poll interval (> 0)
agents: [claude, codex, opencode, agy]    # watchers to enable

pricing:                                  # optional: shows "est." cost only for priced models
  "claude-*":                             # exact model id or glob; USD per million tokens
    input_per_mtok: 3
    output_per_mtok: 15
    cache_read_per_mtok: 0.3              # optional; defaults to input_per_mtok when 0

customCommands:
  - key: "X"
    context: files                        # files | branches | commits | stash | tags | worktrees | agent | global
    description: "Run tests"
    command: "go test ./..."
    output: popup                         # log (default) | popup | terminal
  - key: "U"
    context: commits
    description: "Show commit stats"
    command: "git show {{.SelectedCommit}} --stat"
    confirm: true
    prompts:
      - { name: "msg", title: "Note" }    # template variable: {{index .Form "msg"}}
```

<details>
<summary><b>Config fields, template variables &amp; file paths</b></summary>

- **Template variables** for `customCommands`: `.SelectedFile`, `.SelectedCommit`, `.SelectedBranch`, `.SelectedTag`, `.SelectedWorktree`, `.CheckedOutBranch`, `.RepoDir`, `.Form`, plus the `quote` shell-quoting helper.
- **Editor (`e` key):** Uses `$EDITOR`, `$VISUAL`, then `nano` / `vi` / `vim` (Ubuntu) or `notepad` (Windows).
- **Shell:** Custom commands run via `sh -c` (Ubuntu) or `cmd /C` (Windows).
- Override config path with `--config` or `$DECSR_TUI_CONFIG`. Paths compare case-sensitively on Linux and case-insensitively on Windows.

</details>

---

## Troubleshooting & Maintenance

<details>
<summary><b>The Agents panel says "no agent sessions for this repo yet"</b></summary>

Sessions are matched by working directory (case-sensitive on Linux, case-insensitive on Windows/macOS). Start `decsr-tui` from the same directory the agent ran in (or pass it as `repo-dir`), verify the agent is listed under `agents:` in your config, and confirm its session directory exists (see [Supported agents](#supported-agents--how-it-works)).

</details>

<details>
<summary><b>Colours look wrong or glyphs show as boxes</b></summary>

- Use a truecolor terminal (on Windows, use **Windows Terminal** rather than legacy `cmd.exe`). Force `--theme dark` or `--theme light` if auto-detection guesses wrong; set `NO_COLOR=1` to disable colour.
- No Nerd Font is required (the UI uses standard box-drawing and symbol characters). [Monaspace](https://monaspace.githubnext.com/) is recommended if any glyph is missing.

</details>

<details>
<summary><b><code>decsr-tui: command not found</code> or installer cannot find a release</b></summary>

- After `go install`, add `~/go/bin` (Ubuntu) or `%USERPROFILE%\go\bin` (Windows) to your `PATH` and open a new terminal (`go env GOBIN GOPATH` shows the exact folder).
- If the release lookup fails, pin a tag with `DECSR_VERSION=v0.5.0` or install via `go install`.

</details>

<details>
<summary><b>Upgrade and uninstall</b></summary>

- **Upgrade:** Re-run the one-line installer (close running `decsr-tui` first on Windows) or re-run `go install github.com/Decsr/decsr-tui/cmd/decsr-tui@latest`.
- **Uninstall (Ubuntu):** `rm ~/.local/bin/decsr-tui` (or `rm ~/go/bin/decsr-tui`) and optionally `rm -r ~/.config/decsr-tui`.
- **Uninstall (Windows):** Delete `%LOCALAPPDATA%\Programs\decsr-tui` (or `%USERPROFILE%\go\bin\decsr-tui.exe`), remove it from user `PATH`, and optionally delete `%AppData%\decsr-tui`.

</details>

---

## Documentation & Contributing

| Document | Purpose |
| --- | --- |
| [`doc/tui.md`](doc/tui.md) | Full reference: every panel, keybinding, and layout rule |
| [`CHANGELOG.md`](CHANGELOG.md) | Release history and breaking changes |
| [`doc/roadmap.md`](doc/roadmap.md) | Upcoming work and known rough edges |
| [`doc/provider-policy.md`](doc/provider-policy.md) | Read-only & provider compliance checklist |

Issues and pull requests are welcome. Before opening a PR, run:

```sh
gofmt -l .                              # must print nothing
go vet ./...
go test -count=1 ./...
go build -o decsr-tui ./cmd/decsr-tui   # decsr-tui.exe on Windows
```

Tests use fakes and temporary git repos — no test spawns an agent CLI or reads real agent directories.

## Licence & Credits

MIT — see [`LICENSE`](LICENSE).

`decsr-tui` forked from [decsr](https://github.com/Decsr/Decsr-Code) with the orchestrator removed. Its git workflow is inspired by [lazygit](https://github.com/jesseduffield/lazygit), and it is built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss), and [Chroma](https://github.com/alecthomas/chroma).

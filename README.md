<p align="center">
  <img src="assets/readme/hero.svg" width="100%" alt="decsr-tui — VS Code Right-Sidebar Git &amp; Coding-Agent Workspace for claude, codex, opencode, and agy">
</p>

<p align="center">
  <a href="https://github.com/Decsr/decsr-tui/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/Decsr/decsr-tui?label=release&style=flat-square&labelColor=0b1426&color=4a86ff"></a>
  <a href="https://github.com/Decsr/decsr-tui/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/Decsr/decsr-tui/ci.yml?branch=main&label=CI&style=flat-square&labelColor=0b1426"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/Decsr/decsr-tui?style=flat-square&labelColor=0b1426&color=4a86ff"></a>
  <a href="LICENSE"><img alt="Licence" src="https://img.shields.io/github/license/Decsr/decsr-tui?style=flat-square&labelColor=0b1426&color=4a86ff"></a>
  <img alt="Platforms: Ubuntu, macOS, and Windows" src="https://img.shields.io/badge/platform-Ubuntu%20%7C%20macOS%20%7C%20Windows-4a86ff?style=flat-square&labelColor=0b1426">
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

**decsr-tui** is a single-binary terminal UI for developers working alongside AI coding agents (`claude`, `codex`, `opencode`, or `agy`). It pairs a **live, read-only coding-agent watcher** with a **VS Code Right-Sidebar workspace** — giving you a syntax-highlighted Explorer, `git grep` Search, collapsible Source Control accordions, ref-to-ref Compare, live Agent supervision, and a secret-redacted Skills/Plugins/MCP inspector in one calm screen.

> [!NOTE]
> **Highlights**
> - **VS Code Right-Sidebar Workspace:** Wide preview/diff pane on the left, collapsible sidebar on the right (`Ctrl+B` to toggle), and a 6-view vertical Activity Bar (`1`–`6`) on the far right that collapses cleanly into the top bar on narrow splits.
> - **6 First-Class Views:** `1 Explorer` (workfolder tree + `chroma` preview), `2 Search` (live `git grep`), `3 Source Control` (`STAGED`, `CHANGES`, `COMMITS`, `BRANCHES`, `STASH` accordions), `4 Compare` (ref-to-ref diff), `5 Agents`, and `6 Plugins` (Skills, Plugins, MCP servers, Watchers, Custom Commands).
> - **Exact Step ↔ Git Provenance (`Y`):** Files and commits touched by a watched agent carry its runner mark (`✳`, `◎`, `⬡`, `✦`, `◈`); press `Y` to jump directly between any changed item and the exact agent step that created it.
> - **Fuzzy Command Palette & Live Filter:** Press `Ctrl+P` (or `:`) to search any command cleanly, or `/` to filter rows inline without leaving your context.
>
> Full release history: [`CHANGELOG.md`](CHANGELOG.md) · [Latest Release](https://github.com/Decsr/decsr-tui/releases/latest)

<p align="center"><img src="assets/readme/divider.svg" width="100%" alt=""></p>

## Why decsr-tui?

<p align="center">
  <img src="assets/readme/why-decsr.svg" width="100%" alt="Comparison showing why decsr-tui beats juggling raw agent terminal logs and separate git commands">
</p>

| Advantage | What it gives you in practice |
| --- | --- |
| **Familiar VS Code ergonomics** | Wide editor/diff preview on the left, collapsible sidebar on the right (`Ctrl+B`), 6 clickable Activity Bar views (`1`–`6`), hover-scroll, and a fuzzy Command Palette (`Ctrl+P`). |
| **Live multi-agent tree** | Watch main sessions and nested subagents with token counts, context meter (`ctx 18k / 200k`), optional USD estimates, stall detection, and live streaming step output. |
| **Zero-guess provenance (`Y`)** | Changed files and commits carry a mark **only** when verified against recorded step edits or `git commit` output. Press `Y` to jump straight between a file/commit and its agent step. |
| **Complete git & compare workflow** | Stage files, hunks, or single lines; commit, amend, interactive-rebase, squash, cherry-pick, stash, undo/redo via reflog, and compare any two refs or working tree (`4`). |
| **Skills, Plugins & MCP inspector (`6`)** | Browse repository/user `SKILL.md` docs, Antigravity plugins, agent watchers, custom commands (`Enter` to run), and MCP server configs with all env secrets automatically redacted. |
| **Strictly read-only & private** | Never spawns, drives, or messages an agent CLI. Never reads auth/login credentials. Zero background network calls. Responsive from wide desktops down to `30×8` splits. |

<p align="center"><img src="assets/readme/divider.svg" width="100%" alt=""></p>

## Install

Requires `git` on your `PATH`. The one-line installers download the published release binary and verify its SHA-256 checksum against `checksums.txt`.

### Ubuntu / Linux & macOS

```bash
# Ubuntu / Debian:
sudo apt update && sudo apt install -y git curl
# Install (Linux & macOS):
curl -fsSL https://raw.githubusercontent.com/Decsr/decsr-tui/main/scripts/install.sh | sh
```

### Windows (PowerShell)

Install [Git for Windows](https://git-scm.com/download/win) first (e.g. `winget install --id Git.Git -e`) and run inside **Windows Terminal**:

```powershell
irm https://raw.githubusercontent.com/Decsr/decsr-tui/main/scripts/install.ps1 | iex
```

Verify the installation:

```sh
decsr-tui --version
```

<details>
<summary><b>Installer options (custom directory or version)</b></summary>

- **Linux / macOS:** Installs to `~/.local/bin`. Set `DECSR_INSTALL_DIR` or `DECSR_VERSION` (e.g. `v0.5.0`) to override. Add `~/.local/bin` to `PATH` if needed:
  ```bash
  echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc && source ~/.bashrc
  ```
- **Windows:** Installs to `%LOCALAPPDATA%\Programs\decsr-tui` and updates your user `PATH`. Override with `$env:DECSR_INSTALL_DIR` or `$env:DECSR_VERSION`.

</details>

<details>
<summary><b>Install with <code>go install</code> or build from source</b> (requires Go 1.26+)</summary>

```bash
go install github.com/Decsr/decsr-tui/cmd/decsr-tui@latest
```

Or build locally from source:

```bash
git clone https://github.com/Decsr/decsr-tui.git && cd decsr-tui
go build -o decsr-tui ./cmd/decsr-tui
```

</details>

<p align="center"><img src="assets/readme/divider.svg" width="100%" alt=""></p>

## Guide to Use

### 1. Start in any git repository

```sh
cd /path/to/your/repo
decsr-tui
```

- Opens on **Source Control** (`3`), or automatically focuses **Agents** (`5`) with **follow mode on** if a live session is running in the repo.
- You can start it before any agent runs: a session that starts later, in this or another terminal window, appears within about a second. Without an agent pane in the tmux window, or outside tmux, a session that starts after startup is followed, whether follow was on or off.
- The Agents icon shows how many sessions are live; the number is highlighted when a session has started since you last opened Agents.
- Press `1`–`6` (or click the far-right Activity Bar) to switch views; press `Ctrl+B` to collapse/expand the right sidebar; press `Tab` / `←` / `→` to move focus between the Left Preview and Right Sidebar.
- Press `Ctrl+P` (or `:`) for the fuzzy Command Palette, `?` for keybindings, and `q` to quit.

### 2. Tour the 6 Activity Bar views

| Key | Icon | View | Right Sidebar | Left Preview Pane |
| :---: | :---: | --- | --- | --- |
| `1` | `≡` (`E`) | **Explorer** | Full workfolder file/dir tree + git status badges (`.` toggles dotfiles) | Syntax-highlighted file viewer (`chroma`) with line numbers (`e` opens `$EDITOR`) |
| `2` | `◉` (`S`) | **Search** | Live `git grep` input + grouped `path:line` matches | File preview jumped and marked (`▶`) at the selected match line |
| `3` | `±` (`G`) | **Source Control** | Collapsible VS Code accordions (`STAGED`, `CHANGES`, `COMMITS`, `BRANCHES`, `STASH`) | Unified diff, interactive hunk/line staging, commit diff, rebase todo, or Workspace Summary when clean |
| `4` | `⇄` (`C`) | **Compare** | Base (`b`) ↔ Target (`t`) ref picker (`s` to swap) + changed files | Syntax-highlighted diff for the selected file between refs |
| `5` | `⊚` (`A`) | **Agents** | Live session & subagent tree across all worktrees (`space` fold, `f` follow) | Streaming agent steps, tool output, token/context meter, and file diffs |
| `6` | `⊞` (`P`) | **Plugins** | Collapsible `SKILLS`, `PLUGINS`, `MCP SERVERS`, `WATCHERS`, `CUSTOM COMMANDS` | Rendered `SKILL.md` / plugin README, redacted MCP config card, or runnable command (`Enter`) |

Layouts adapt cleanly: wide terminals (`≥ 80` cols) place the 3-column Activity Bar on the far right; narrow panes (`60`–`79` cols) tuck the icons into the top bar and stack Sidebar above Preview; `< 60` cols switch to a single focused pane. See [`doc/tui.md#layout`](doc/tui.md#layout).

### 3. Inspect agent steps & file provenance

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="doc/assets/screen-agent-steps-dark.png">
    <source media="(prefers-color-scheme: light)" srcset="doc/assets/screen-agent-steps-light.png">
    <img src="doc/assets/screen-agent-steps-dark.png" alt="Live agent step timeline and diff preview in decsr-tui" width="100%">
  </picture>
</p>

1. Switch to **Agents** (`5`). Press `f` to toggle **follow mode**, `space` to fold/unfold subagents, and `enter` to drill into a node's **Steps** and **Files**.
2. Sessions in another git worktree show a branch badge — press `w` to jump straight to that worktree.

### 4. Review diffs, trace provenance (`Y`), and stage selectively

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="doc/assets/screen-staging-dark.png">
    <source media="(prefers-color-scheme: light)" srcset="doc/assets/screen-staging-light.png">
    <img src="doc/assets/screen-staging-dark.png" alt="Hunk and line staging view with agent provenance marks in decsr-tui" width="100%">
  </picture>
</p>

1. In **Source Control** (`3`), modified files carry an agent glyph (`✳` claude, `◎` codex, `⬡` opencode, `✦` agy, `◈` subagent) when traced to a watched step.
2. Press **`Y`** on a marked file or commit to jump directly to the step that made it — and `Y` again to jump back.
3. Press `space` to stage/unstage a file (moving smoothly between `CHANGES` and `STAGED`), `enter` to open hunk/line staging, and `c` to commit.

### 5. Browse commit history across branches

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="doc/assets/screen-commits-dark.png">
    <source media="(prefers-color-scheme: light)" srcset="doc/assets/screen-commits-light.png">
    <img src="doc/assets/screen-commits-dark.png" alt="Multi-branch commit graph and commit diff preview in decsr-tui" width="100%">
  </picture>
</p>

- Expand `COMMITS` inside **Source Control** (`3`) and press `ctrl+g` to toggle all branches, remotes, and tags on the commit graph.
- Use `i` for interactive rebase, `g` to reset, `C`/`V` to cherry-pick, or `z`/`Z` to undo/redo via git reflog.

<p align="center"><img src="assets/readme/divider.svg" width="100%" alt=""></p>

## Dock Mode (Flight Deck) & CLI Flags

Dock `decsr-tui` in a narrow tmux, Zellij, or Windows Terminal split beside your coding agent:

```sh
# Compact Flight Deck layout starting on Agents with follow on
decsr-tui --dock

# Pin to a session prefix
decsr-tui --session 3f2a

# 1:1 per-pane scoping tracking a session ID written to a file
decsr-tui --dock --session-file /tmp/active-session-id
```

A dock opened with `--session-file` lists every session of the repo: the bound session first, tagged `· bound`, and the others dimmed but still selectable. Press `f` to return to following.

Inside tmux (not on Windows), decsr-tui also follows the pane you focus, in any mode: switching to a pane that runs `claude`, `codex`, `opencode`, or `agy` shows that pane's session (a new session in the same pane, for example after `/clear`, is followed too). Browsing the list pauses following; it resumes when you focus a different agent pane, when that pane's session changes, or when you press `f`. The `claude` and `agy` hooks from [`integrations`](integrations/claude/README.md) make this exact; without them decsr-tui guesses from the pane's command and folder.

**Claude Code:** the `/decsr-tui` slash command opens the dock in a tmux pane beside Claude, bound to that Claude session (it follows `/clear` and `/resume`, and closes when Claude exits). Setup: [`integrations/claude`](integrations/claude/README.md).

**Antigravity CLI (`agy`):** typing `/decsr-tui` opens the dock in a tmux pane beside `agy`, bound to that conversation, with zero model tokens (it closes when `agy` exits). Setup: [`integrations/agy`](integrations/agy/README.md).

<details>
<summary><b>All command-line options</b></summary>

```text
decsr-tui [--dock] [--session <id-prefix>] [--session-file <file>] [--config <file>] [--theme auto|galaxy|dark|light] [--icons unicode|nerd|ascii] [--version] [repo-dir]
```

| Flag | Description |
| --- | --- |
| `repo-dir` | Repository to open (default: current directory). |
| `--dock` | Compact Flight Deck layout starting on **Agents** (`5`) with follow enabled. |
| `--session <id>` | Open and follow the session whose ID starts with `<id>`. |
| `--session-file <file>` | Bind the dock to the session ID written to `<file>` (shown first); other sessions of the repo are listed below it. |
| `--config <file>` | Config path (default: `$DECSR_TUI_CONFIG` or `<user config dir>/decsr-tui/config.yml`). |
| `--theme <mode>` | `auto`, `galaxy`, `dark`, or `light`. Overrides `config.yml`. |
| `--icons <set>` | `unicode` (default), `nerd` or `ascii`. Overrides `config.yml`. `nerd` needs a Nerd Font such as "MonaspiceKr Nerd Font Mono". |
| `--version` | Print version and exit. |

</details>

<p align="center"><img src="assets/readme/divider.svg" width="100%" alt=""></p>

## Keys

| Context | Key | Action |
| --- | --- | --- |
| Global | `1`–`6` | Switch Activity Bar view (`Explorer`, `Search`, `Source Control`, `Compare`, `Agents`, `Plugins`) |
| Global | `ctrl+b` | Toggle Right Sidebar open/closed |
| Global | `tab` / `←` / `→` | Switch focus Left Preview ↔ Right Sidebar (or collapse/expand folders & accordions) |
| Global | `ctrl+p` / `:` | Open fuzzy Command Palette |
| Global | `ctrl+p` / `:` / `B` | Open fuzzy Command Palette / global Checkout Branch picker |
| Global | `/` | Live inline filter (or edit Search query in `2 Search`) |
| Global | `+` / `_` / `@` | Cycle zoom mode (`Normal` / `Half` / `Full`); toggle Command Log drawer |
| Global | `z` / `Z` / `?` / `q` | Reflog undo / redo / keybindings help / quit |
| Explorer | `.` / `enter` / `e` | Toggle hidden dotfiles / expand or preview / open in `$EDITOR` |
| Source Control | `space` / `a` / `enter` | Stage/unstage file or fold section / stage all / open staging or drill |
| Source Control | `c` / `A` / `ctrl+g` / `Y` | Commit / amend / all-branches graph / jump step ↔ file or commit |
| Compare | `b` / `t` / `s` | Pick Base ref / pick Target ref / swap Base ↔ Target |
| Agents | `f` / `w` / `enter` | Toggle follow / switch worktree / inspect steps & edited files |
| Plugins | `enter` / `e` | Fold section or run Custom Command / open `SKILL.md` or README in `$EDITOR` |

Full keybinding reference: [`doc/tui.md`](doc/tui.md).

<p align="center"><img src="assets/readme/divider.svg" width="100%" alt=""></p>

## Supported Agents & How It Works

<p align="center">
  <img src="assets/readme/architecture.svg" width="100%" alt="Read-only architecture diagram showing local agent session files, git repo, and skills/MCP metadata flowing into decsr-tui with zero network access">
</p>

| Agent | Glyph | Session source (Linux / macOS / Windows) | Status |
| --- | :---: | --- | --- |
| **claude** | `✳` | `$CLAUDE_CONFIG_DIR/projects` or `~/.claude/projects` / `%USERPROFILE%\.claude\projects` | Verified on real sessions |
| **opencode** | `⬡` | `$XDG_DATA_HOME/opencode` or `~/.local/share/opencode` (`opencode.db` RO + `storage/`) | Verified on real run (1.19.x) |
| **agy** *(Antigravity CLI)* | `✦` | `$AGY_DATA_DIR` or `~/.gemini/antigravity-cli` (`conversation_summaries.db` RO + `brain/*/transcript.jsonl`) | Verified on real sessions |
| **codex** | `◎` | `$CODEX_HOME/sessions` or `~/.codex/sessions` / `%USERPROFILE%\.codex\sessions` | Built from upstream rollout format |

Sessions are matched by working directory across **every worktree** of the repository, including sessions started in a subdirectory of the repo or of a worktree. Ended sessions with no activity for 24 hours are hidden.

<p align="center"><img src="assets/readme/divider.svg" width="100%" alt=""></p>

## Privacy and Safety

- **Strictly read-only on agents & extensions:** Never starts, drives, retries, or messages any agent CLI. SQLite databases (`opencode.db`, `conversation_summaries.db`) open with `mode=ro` and `query_only(1)`.
- **Zero credential access & automatic MCP secret redaction:** Never opens `.credentials.json`, `auth.json`, or keychains. In the **Plugins** view (`6`), `mcp_config.json` exposes server names, commands, URLs (query strings stripped), and sorted `env` **key names only** — secret values, tokens, and headers are always replaced with `<redacted>`.
- **tmux and hook files:** Inside tmux, decsr-tui runs `tmux list-panes` for its own window only (pane id, active flag, running command, folder, tmux server start time; nothing is sent to a pane). In any mode inside tmux (not on Windows) it also reads the session id from `/tmp/claude-deck-<n>.session` and `/tmp/agy-deck-<n>.session` for the panes of that window that run `claude` or `agy`; these files are written by the hook scripts of [`integrations`](integrations/claude/README.md). Claude sessions are found by listing the names under `~/.claude/projects`; the transcripts of project folders whose name shares the repo's prefix (for example `/a/b-c` for `/a/b`) are read too, only to check the folder, and then dropped.
- **Zero background network traffic:** Only standard `git` remote commands explicitly triggered by you (`f` fetch, `p` pull, `P` push, remote delete) touch the network.
- **Terminal-safe rendering:** Strips control sequences and ANSI escapes from untrusted text before drawing.

See [`doc/provider-policy.md`](doc/provider-policy.md) for the full compliance checklist.

<p align="center"><img src="assets/readme/divider.svg" width="100%" alt=""></p>

## Configuration

Optional YAML config at `~/.config/decsr-tui/config.yml` (Linux), `~/Library/Application Support/decsr-tui/config.yml` (macOS), or `%AppData%\decsr-tui\config.yml` (Windows):

```yaml
theme: auto                               # auto | galaxy | dark | light
icons: unicode                            # unicode | nerd | ascii
refresh:
  gitSeconds: 2                           # git status poll interval (> 0)
  agentMillis: 500                        # session file poll interval (> 0)
agents: [claude, codex, opencode, agy]    # watchers to enable

pricing:                                  # optional USD per million tokens
  "claude-*":
    input_per_mtok: 3
    output_per_mtok: 15
    cache_read_per_mtok: 0.3

customCommands:
  - key: "X"
    context: files                        # files | branches | commits | stash | tags | worktrees | agent | global
    description: "Run tests"
    command: "go test ./..."
    output: popup                         # log (default) | popup | terminal
```

<p align="center"><img src="assets/readme/divider.svg" width="100%" alt=""></p>

## Troubleshooting & Contributing

<details>
<summary><b>Common questions &amp; fixes (empty sessions, colours, PATH, uninstall)</b></summary>

- **Empty Agents panel:** Sessions match your repository working directory (including linked worktrees and subdirectories). Ensure `decsr-tui` opened the matching repo directory and your runner is enabled under `agents:`.
- **Colours or glyphs:** Use a truecolor terminal (on Windows, prefer **Windows Terminal**). Set `--theme galaxy` / `--theme dark` / `--theme light`, `--icons nerd` (with a Nerd Font) / `--icons ascii`, or `NO_COLOR=1` (switches Activity Bar icons to clean ASCII `E S G C A P`).
- **`command not found`:** Add `~/.local/bin` (Linux/macOS) or `%LOCALAPPDATA%\Programs\decsr-tui` (Windows) to your `PATH`.
- **Uninstall:** Remove `~/.local/bin/decsr-tui` (Linux/macOS) or `%LOCALAPPDATA%\Programs\decsr-tui\decsr-tui.exe` (Windows), or `rm -f "$(go env GOPATH)/bin/decsr-tui"` if installed with `go install`. Optional config lives at `~/.config/decsr-tui` / `~/Library/Application Support/decsr-tui` / `%AppData%\decsr-tui`.

</details>

Run checks locally before opening a PR (all tests use fakes and `t.TempDir()` — zero real home directory or agent CLI reads):

```sh
gofmt -l .
go vet ./...
go test -race -count=1 ./...
go build -o decsr-tui ./cmd/decsr-tui
```

## Licence & Credits

MIT — see [`LICENSE`](LICENSE). Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss), and [Chroma](https://github.com/alecthomas/chroma); git workflow inspired by [lazygit](https://github.com/jesseduffield/lazygit).

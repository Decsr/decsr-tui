# decsr-tui Guide

`decsr-tui` is a single-binary Git TUI paired with a read-only coding-agent
watcher (`claude`, `codex`, `opencode`, and `agy`).

## CLI Flags

```sh
decsr-tui [--dock] [--session <id-prefix>] [--session-file <file>] [--config <file>] [--theme auto|galaxy|dark|light] [--icons unicode|nerd|ascii] [--version] [repo-dir]
```

- `--dock`: Start in compact right-rail Flight Deck mode focused on **Agents** with follow enabled.
- `--session <id-prefix>`: Open the first matching agent session and pin follow to it.
- `--session-file <file>`: Poll a file containing the active session ID and focus it automatically when changed.
- `--config <file>`: Explicit YAML config path (default: `$DECSR_TUI_CONFIG` or user config dir).
- `--theme <mode>`: `auto`, `galaxy`, `dark`, or `light`.
- `--icons <set>`: `unicode` (default), `nerd` or `ascii`. Overrides `icons:` in `config.yml`.
- `--version`: Print version and exit.

## Layout

`decsr-tui` uses a VS Code Right-Sidebar layout:

- **Wide terminals (`>= 80` cols):** `[Left Preview Pane]` + `[Collapsible Right Sidebar]` + `[3-column Activity Bar]`.
- **Stacked (`60–79` cols, height `>= 14`):** Activity icons move to the top bar, with Right Sidebar stacked above Left Preview.
- **Single pane (`< 60` cols, short terminals, or Full zoom):** Shows the focused pane only.
- **Top bar:** Brand mark, active view, repository name, current branch chip, ahead/behind counts, repo state (`MERGING`/`REBASING`), running network op, and live agent summary.
- **Bottom bar:** Contextual key hints (or transient status notice / inline filter input).
- **Zoom modes:** `+` / `_` cycles `Normal` → `Half` → `Full`.
- **Command log drawer:** `@` toggles the bottom command log drawer.

## The 6 Activity Views

| Key | Icon | View | Right Sidebar | Left Preview |
| :---: | :---: | --- | --- | --- |
| `1` | `≡` (`E`) | **Explorer** | Workfolder tree + git status badges (`.` toggles dotfiles) | Syntax-highlighted file viewer (`chroma`, `e` opens `$EDITOR`) |
| `2` | `◉` (`S`) | **Search** | Live `git grep` input + `path:line` hits | File preview centered & marked (`▶`) at match line |
| `3` | `±` (`G`) | **Source Control** | Collapsible accordions (`STAGED`, `CHANGES`, `COMMITS`, `BRANCHES`, `STASH`) | Diff, hunk/line staging view, commit diff, rebase todo, or Workspace Summary |
| `4` | `⇄` (`C`) | **Compare** | Base (`b`) ↔ Target (`t`) refs (`s` swaps) + changed files | File diff between the selected refs |
| `5` | `⊚` (`A`) | **Agents** | Live sessions & subagents across all worktrees (`space` fold, `f` follow) | Streaming steps, tool output, token/context meter, diffs |
| `6` | `⊞` (`P`) | **Plugins** | `SKILLS`, `PLUGINS`, `MCP SERVERS`, `WATCHERS`, `CUSTOM COMMANDS` | Rendered markdown/config cards (secrets redacted), `Enter` runs custom command |

## Keybindings

### Global

- `1`–`6`: Switch Activity view (also clickable on Activity Bar / narrow top bar).
- `ctrl+b`: Toggle Right Sidebar open/closed.
- `tab` / `←` / `→`: Switch focus between Left Preview and Right Sidebar (or collapse/expand drill views).
- `ctrl+p` or `:`: Open fuzzy Command Palette.
- `B`: Open global fuzzy **Checkout Branch** picker (local branches, untracked remote branches, `+ Create new branch...`).
- `/`: Live inline filter (or edit Search query in `2 Search`).
- `f` / `p` / `P`: Fetch / Pull / Push.
- `z` / `Z`: Undo / Redo via git reflog.
- `R`: Refresh repository & agent sessions.
- `m`: Merge / Rebase / Cherry-pick / Revert continue-or-abort menu (when in progress).
- `?` / `q` / `ctrl+c`: Help popup (`j`/`k` scrolls) / Quit.

### Source Control (`3`)

- **Files (`STAGED` / `CHANGES`):** `space` stage/unstage, `a` stage/unstage all, `d` discard menu, `enter` interactive hunk/line staging view, `c` commit, `A` amend, `s`/`S` stash, `e` `$EDITOR`, `` ` `` tree/flat toggle, `Y` jump to agent step.
- **Commits (`COMMITS`):** `enter` commit files drill, `ctrl+g` toggle current/all branches, `g` reset menu, `A` amend with staged, `s` squash, `f` fixup, `d` drop, `r` reword, `ctrl+j`/`ctrl+k` move commit, `e` edit, `F` fixup-into, `C`/`V` copy/cherry-pick, `t` revert, `i` interactive rebase todo, `Y` jump to agent step.
- **Branches (`BRANCHES`):** `[` / `]` cycle `Local` / `Remotes` / `Tags` / `Worktrees`, `space` checkout/switch, `n` new, `d` delete, `R` rename, `M` merge, `r` rebase onto, `u` set upstream, `enter` commit drill.
- **Stash (`STASH`):** `space` apply, `g` pop, `d` drop, `enter` focus diff preview.

## Themes & Environment

- Themes (`--theme` or `theme:` in `config.yml`):
  - `auto` (default): detects terminal light/dark when safe (outside `tmux`/`screen`), keeping terminal background transparent.
  - `galaxy`: deep Galaxy navy surface (`#0b1426` / `#101c36`).
  - `dark` / `light`: transparent background with adaptive dark/light palette.
- Icon sets (`--icons` or `icons:` in `config.yml`) pick the Activity Bar icons and the agent glyphs: `unicode` (default), `nerd` (needs a Nerd Font such as "MonaspiceKr Nerd Font Mono") or `ascii`.
- `NO_COLOR=1`: Disables ANSI colour output and switches Activity Bar icons to ASCII (`E S G C A P`), whatever the icon set.
- `AGY_DATA_DIR`, `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `XDG_DATA_HOME`, `DECSR_TUI_CONFIG`: Override default agent/config paths.

# Roadmap

What may come after 0.5.0. Nothing here is a promise or has a date. decsr-tui
stays a read-only watcher next to a git client: it will not start or drive an
agent.

## Next

- **Verify codex on a real run.** The codex watcher is built from the upstream
  rollout format and is only tested on fixtures. Check it against a real codex
  session and fix what differs.
- **An Antigravity (`agy`) watcher.** Read its session files the same way as the
  other watchers: read-only, matched to the repository by working directory.
- **Built-in prices.** Today a cost shows only for a model priced under
  `pricing:` in the config. Ship a default price list that the config can
  override.
- **One pass for several directories.** List the sessions of several
  directories in one pass. Today every worktree costs one pass of each watcher.
- **Sessions started in a subdirectory.** List sessions that were started in a
  subdirectory of the repository.

## Git

- **Submodules.** List them, show their state and update them.
- **Bisect.** Start, mark good or bad, and follow a bisect from the Commits
  panel.
- **A command palette.** Search every action and custom command by name instead
  of remembering its key.
- **Diffing mode.** Compare any two commits or branches.
- **Search in the main pane.** Find text in a diff or a log.
- **Range select.** Select several rows and act on them together.
- **Copy to clipboard.** Copy a hash, a path or a diff.
- **The reflog as a list.** Browse it and act on its entries.
- **Custom patches.** Build a patch from parts of several commits.

## Known rough edges

- File, branch, tag and stash names are drawn as git gives them, without
  removing control characters.
- A session started in a subdirectory of the repository is not listed.

## Packaging

- **Homebrew, winget and apt.** Install and upgrade without the one-line
  installer. Releases already ship archives for Linux, Windows and macOS.

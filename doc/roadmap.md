# Roadmap

Ideas for future releases. Nothing here is a promise or has a date. `decsr-tui`
stays a read-only watcher next to a git client: it will not start or drive an
agent.

## Watchers & Pricing

- **Verify `codex` on real sessions.** Validate the `codex` watcher against live
  rollout files and fix any field drift.
- **Built-in prices.** Ship optional default model prices that `pricing:` in
  `config.yml` can override.
- **One pass for several directories.** List sessions across multiple
  worktrees in one pass per watcher.
- **Sessions started in a subdirectory.** Match sessions whose `cwd` is a
  subdirectory of the repository.

## Git & TUI

- **Submodules.** List them, show their state, and update them.
- **Bisect.** Start, mark good or bad, and follow a bisect from Commits.
- **Search in the main pane.** Find text inside a diff or commit log.
- **Range select.** Select several rows and act on them together.
- **Reflog browser.** Browse reflog entries and reset/checkout directly.
- **Custom patches.** Build a patch across multiple commits.

## Packaging

- **Homebrew, winget, and apt.** Native package distribution alongside the
  existing GitHub release installers for Linux, macOS, and Windows.

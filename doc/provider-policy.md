# Provider policy check

`decsr-tui` reads session files and extension metadata from coding-agent tools on
the user's machine; each feature must stay inside the vendors' terms and the
strictest case today is the `claude` CLI on a Pro or Max subscription login. Run
every check below on a new feature; mark each one pass, or fail with the guard
that fixes it.

## Sources

Re-read these when a check is unclear or a rule may have changed:

- Claude Code legal and compliance: https://code.claude.com/docs/en/legal-and-compliance
- Anthropic Consumer Terms (section 2 accounts, section 3 automated access): https://www.anthropic.com/legal/consumer-terms
- Claude Code with a Pro or Max plan: https://support.claude.com/en/articles/11145838
- Usage limits: https://support.claude.com/en/articles/11647753
- For other runners (`codex`, `opencode`, `agy`), the vendor's own terms.

## Checks

1. **Person present.** Never start, schedule, retry, or message an agent CLI or
   provider API automatically without the user driving it directly.
2. **Official binary only.** `decsr-tui` starts no agent CLI binary and calls no
   model endpoint as the user.
3. **Login tokens untouched.** Never read, copy, store, or send
   `~/.claude/.credentials.json`, `auth.json`, keychain entries, or OAuth tokens,
   and never call private account endpoints such as `/api/oauth/usage`. Usage
   and limits come only from local session files the CLIs already write.
4. **Limits respected.** Nothing polls remote provider endpoints or retries on
   rate limits.
5. **Ordinary, individual usage.** All session watching and metadata discovery
   reads local files belonging to the user's own account on the user's machine.
6. **No account sharing.** Nothing exposes local session data or credentials as
   a hosted service.
7. **Visible and documented.** Document every agent/extension directory read in
   the **Known state** section below and in `README.md`.

## Known state

`decsr-tui` is a git TUI that watches agent sessions. It starts no agent CLI,
calls no provider API, and sends nothing over the network except what `git`
itself does when the user presses fetch, pull, or push, pushes a tag, deletes a
tag on the remote, or deletes a remote branch. Each of these runs on an
explicit key press of the user.

- **Session watcher: pass.** Only reads the session files the agent CLIs write
  for themselves (`claude` `~/.claude/projects`, `codex` `~/.codex/sessions`,
  `opencode` `storage/` JSON and `opencode.db`, `agy` `~/.gemini/antigravity-cli`
  `conversation_summaries.db` and `brain/*/transcript.jsonl`, all SQLite files
  opened read-only with `mode=ro` and `query_only(1)`), and starts nothing.
  Sessions of every worktree of the repository are listed (open worktree ~4s,
  others ~20s), and only live, unfolded, or selected sessions are polled.
  Every agent tick it also compares a stamp of session file names or database
  row ids and their folder (never contents) and lists in full only when the stamp changes (codex
  reads the date folders of yesterday, today, and tomorrow only). Sessions in a
  subdirectory of the repo or a worktree are matched; for `claude` it lists the
  names under `~/.claude/projects` and reads the transcripts of the project
  folders whose name starts with the repo's (sibling repos included) only to
  check their working directory.
- **Focus following (`internal/panes`, `internal/tui`): pass.** Inside tmux it runs the
  read-only `tmux list-panes -t $TMUX_PANE` for its own window about every
  agent tick (pane id, active flag, running command, folder, server start time;
  no keys sent, no pane content read). It reads `/tmp/claude-deck-<n>.session`
  and `/tmp/agy-deck-<n>.session` of the panes that run that agent, the session
  id only, and starts nothing.
- **Plugins, Skills & MCP inspector (`internal/plugins`): pass.** Reads
  local `SKILL.md` files (`~/.gemini/config/skills`, `~/.claude/skills`,
  `<repo>/.claude/skills`), plugin directories (`~/.gemini/config/plugins`),
  and `~/.gemini/config/mcp_config.json` read-only. Secret values, tokens, URL
  credentials/queries/fragments, and `env` values in MCP configs are redacted
  before display.
- **Links between steps and git: pass.** Marks and jumps use what the session
  files already record, local read-only git commands (`git log`, `git cat-file`,
  `git merge-base`), and the working tree files themselves.
- **Login tokens: pass.** Never opens `~/.claude/.credentials.json`,
  `codex` `auth.json`, `opencode` `auth.json`, keychain entries, or OAuth
  tokens, and calls no account or usage endpoint.
- **Limits and automation: pass.** Nothing schedules, retries, or waits for an
  agent run. Only local file/git polls and the local `tmux list-panes` poll run while the TUI is open.
- **Claude Code dock (`integrations/claude`): pass.** `/decsr-tui` opens
  `decsr-tui --dock` in a tmux pane only when the user runs the command. The
  `claude-deck` hook receives the hook input that Claude Code sends to it and
  writes only its `session_id` to `/tmp/claude-deck-<pane>.session` (mode 600);
  it starts no agent, reads no other agent file, and sends nothing. The main
  TUI also reads this file for focus following (see above).
- **Antigravity dock (`integrations/agy`): pass.** `/decsr-tui` opens
  `decsr-tui --dock` in a tmux pane only when the user types the command. The
  `agy-deck` hook reads only the hook input that agy sends to it and writes only
  its `conversationId` to `/tmp/agy-deck-<pane>.session` (mode 600); the watcher
  reads only tmux pane state. It starts no agent, reads no agent file, and sends
  nothing. The main TUI also reads this file for focus following (see above).
- **Custom commands (`customCommands` in the config): pass.** User-written shell
  commands run only by explicit key press or `Enter` in the Plugins view.
- **Tests: pass.** `go test` uses fake sources and temporary git repos; no test
  starts an agent CLI or reads the real `~/.claude`, `~/.codex`, `opencode`, or
  `~/.gemini` directories.

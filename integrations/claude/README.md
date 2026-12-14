# Dock decsr-tui beside Claude Code

`/decsr-tui` opens `decsr-tui --dock` in a slim tmux pane on the right of the
Claude Code pane, bound to that Claude session: the dock follows the session
after `/clear` and `/resume`, and closes when Claude exits. It lists the other
sessions of the repo too, with the bound one on top.

```
┌──────────────────────────────┬──────────────┐
│ claude                       │ decsr-tui    │
│                              │ --dock       │
│ > /decsr-tui                 │ (Agents,     │
│                              │  follow on)  │
└──────────────────────────────┴──────────────┘
```

## Files

| File | What it does |
| --- | --- |
| `claude-deck` | Opens, closes, or toggles the dock pane; as a Claude hook, writes the active session id to the session file and closes the dock at the end of the session. |
| `decsr-tui.md` | The `/decsr-tui` slash command (`/decsr-tui`, `/decsr-tui close`, `/decsr-tui toggle`). |

## How it works

- The dock runs `decsr-tui --dock --session-file /tmp/claude-deck-<pane>.session <repo>`.
  `<pane>` is the `$TMUX_PANE` of the Claude pane, which Claude, its hooks, and
  its slash-command shells all inherit, so each Claude pane has its own dock.
- The `SessionStart` and `UserPromptSubmit` hooks write the `session_id` of the
  hook input to that file (the id is the name of the transcript in
  `~/.claude/projects`, which decsr-tui already reads). decsr-tui keeps that
  session first in the list, tagged `bound`, and switches when the id changes;
  the other sessions of the repo are listed below it, dimmed.
- The hooks are recommended: decsr-tui also reads this file to follow the
  session of the focused tmux pane exactly. Without them it guesses from the
  pane's command and folder.
- The `SessionEnd` hook closes the dock and removes the files, except after
  `/clear`, which starts the next session in the same pane.
- The dock opens only when you run `/decsr-tui`. Nothing starts Claude or talks
  to it.

## Install

Needs `tmux`, `jq`, `git`, and `decsr-tui` on `PATH`. Run Claude inside tmux.

```sh
install -m 755 integrations/claude/claude-deck ~/.local/bin/claude-deck
install -D -m 644 integrations/claude/decsr-tui.md ~/.claude/commands/decsr-tui.md
```

Add the hooks to `~/.claude/settings.json` (merge them with your own `hooks`):

```json
{
  "hooks": {
    "SessionStart":     [{ "hooks": [{ "type": "command", "command": "$HOME/.local/bin/claude-deck hook", "timeout": 5 }] }],
    "UserPromptSubmit": [{ "hooks": [{ "type": "command", "command": "$HOME/.local/bin/claude-deck hook", "timeout": 5 }] }],
    "SessionEnd":       [{ "hooks": [{ "type": "command", "command": "$HOME/.local/bin/claude-deck hook", "timeout": 5 }] }]
  }
}
```

Start a new Claude session so it loads the hooks, then run `/decsr-tui`.

## Options

| Variable | Default | Meaning |
| --- | --- | --- |
| `CLAUDE_DECK_WIDTH` | `30%` | Width of the dock pane (`tmux split-window -l`). |

## Not implemented

- Outside tmux the command only prints a message; it does not start tmux.
- No Windows support (tmux only).

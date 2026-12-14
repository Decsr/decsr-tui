# Dock decsr-tui beside Antigravity CLI

`/decsr-tui` opens `decsr-tui --dock` in a slim tmux pane on the right of the
`agy` pane, bound 1:1 to that agy conversation, and closes when `agy` exits.

```
┌──────────────────────────────┬──────────────┐
│ agy                          │ decsr-tui    │
│                              │ --dock       │
│ > /decsr-tui                 │ (Agents,     │
│                              │  follow on)  │
└──────────────────────────────┴──────────────┘
```

## Files

| File | What it does |
| --- | --- |
| `agy-deck` | Opens, closes, or toggles the dock pane; as an agy hook, writes the active conversation id to the session file and answers a typed `/decsr-tui` without calling the model. |
| `skills/decsr-tui/SKILL.md` | Fallback skill that runs `agy-deck` when the hook is not installed. |

## How it works

- The dock runs `decsr-tui --dock --session-file /tmp/agy-deck-<pane>.session <repo>`.
  `<pane>` is the `$TMUX_PANE` of the agy pane, which agy and its hooks inherit,
  so each agy pane has its own dock.
- The `SessionStart` and `PreInvocation` hooks write the `conversationId` of the
  hook input to that file (the id decsr-tui already uses for agy conversations).
  decsr-tui keeps that conversation first in the list, tagged `bound`, and
  switches when the id changes; the other sessions of the repo are listed below
  it, dimmed.
- The hooks are recommended: decsr-tui also reads this file to follow the
  session of the focused tmux pane exactly. Without them it guesses from the
  pane's command and folder.
- The `PreInvocation` hook answers a typed `/decsr-tui`, `/decsr-tui close` or
  `/decsr-tui toggle` itself and ends the turn, so the command costs zero model
  tokens. Without the hook, the `decsr-tui` skill runs `agy-deck` instead.
- agy has no `SessionEnd` event. When the dock opens, a small watcher started by
  the tmux server checks the agy pane every 2 seconds and closes the dock and
  removes the files once the pane is gone or its command changes. So `/restart`
  (which relaunches `agy`) closes the dock too: run `/decsr-tui` again after it.
- The dock opens only when you run `/decsr-tui`. Nothing starts agy or talks to
  it.

## Install

Needs `tmux`, `jq`, `git`, and `decsr-tui` on `PATH`. Run `agy` inside tmux.

```sh
install -m 755 integrations/agy/agy-deck ~/.gemini/config/scripts/agy-deck
install -D -m 644 integrations/agy/skills/decsr-tui/SKILL.md ~/.gemini/config/skills/decsr-tui/SKILL.md
```

Add this entry to `~/.gemini/config/hooks.json` (merge it with your own hooks):

```json
"decsr-tui-dock": {
  "SessionStart":  [{ "type": "command", "command": "./scripts/agy-deck hook", "timeout": 5 }],
  "PreInvocation": [{ "type": "command", "command": "./scripts/agy-deck hook", "timeout": 5 }]
}
```

Start a new agy session so it loads the hooks, then run `/decsr-tui`.

## Options

| Variable | Default | Meaning |
| --- | --- | --- |
| `AGY_DECK_WIDTH` | `30%` | Width of the dock pane (`tmux split-window -l`). |

## Not implemented

- Outside tmux the command only prints a message; it does not start tmux.
- No Windows support (tmux only).

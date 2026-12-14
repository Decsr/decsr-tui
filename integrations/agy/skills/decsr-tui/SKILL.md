---
name: decsr-tui
description: >-
  Open decsr-tui as a docked right-side tmux pane bound to this agy
  conversation (args: close or toggle). Use when the user runs /decsr-tui or
  asks to open, close or toggle the decsr-tui dock.
---

# Dock decsr-tui

Typing `/decsr-tui` directly is normally answered by the `decsr-tui-dock` `PreInvocation` hook (`~/.gemini/config/scripts/agy-deck hook`) with 0 tokens.

If triggered as a skill (the hook is not installed, or a natural-language request), run with your shell tool:

```bash
~/.gemini/config/scripts/agy-deck <args>
```

`<args>` is empty to open, `close`, or `toggle`. Report the line it prints in one short sentence. Do nothing else.

# Taskbar Flash

Taskbar Flash makes the Claude desktop app's Windows taskbar button blink when a
Code session needs you, the same moments the sidebar shows a blue dot. The
button keeps blinking until you switch to Claude, and nothing happens while
Claude is already the active window.

It is a Claude Code plugin only. Codex does not load it.

## When it fires

- `Stop`: a session finished its turn.
- `Notification` with `permission_prompt` or `elicitation_dialog`: Claude Code
  asks for a permission or an MCP elicitation. The desktop app may answer some
  permission requests through its own UI without this event.
- `PreToolUse` on `AskUserQuestion`: a session shows a question card.

Every hook exits at once unless `CLAUDE_CODE_ENTRYPOINT` is `claude-desktop`
and the OS is Windows, so terminal sessions, `claude -p` runs, and other
platforms are unaffected. The hooks set `"shell": "bash"`, so Windows needs
Git Bash, which the Claude desktop app already uses; Git Bash starts
`powershell.exe` with [`scripts/flash-claude.ps1`](scripts/flash-claude.ps1).
The script calls the Win32 `FlashWindowEx` function on the `claude` process
that owns the main window. Each run takes about one second, and the hooks are
`async`, so they never delay the session.

## Install

```text
claude plugin marketplace add sjunepark/agent-scripts
claude plugin install taskbar-flash@personal
```

Skip the first command when the `personal` marketplace is already registered.

Restart running sessions to load it. Apply a published change with
`claude plugin marketplace update personal` and
`claude plugin update taskbar-flash@personal`; remove it with
`claude plugin uninstall taskbar-flash@personal`.

## Check

Run the script by hand and switch to another window within five seconds; the
Claude taskbar button should start blinking:

```powershell
Start-Sleep 5; powershell.exe -NoProfile -ExecutionPolicy Bypass -File plugins/taskbar-flash/scripts/flash-claude.ps1
```

Validate the package with `claude plugin validate plugins/taskbar-flash` and
`claude plugin validate .`.

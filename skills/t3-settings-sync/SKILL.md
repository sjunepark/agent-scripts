---
name: t3-settings-sync
description: "Compare and selectively sync T3 Code desktop preferences, shortcuts and themes across machines, including macOS and Windows. Excludes account, session and project migration. Explicit invocation only."
disable-model-invocation: true
---

# Sync T3 Code settings

Treat sync as a one-time merge. For advice or a comparison, leave both machines
unchanged. For a requested transfer, establish which machine supplies each
preference and which should change. If both have edits and the user hasn't
chosen a winner, show the conflicting choices and leave those keys alone.

## Identify the two sides

Check each installation's version, active data directory and connected
environment. Start at `~/.t3/userdata/` on macOS or
`%USERPROFILE%\.t3\userdata\` on Windows. Check for overrides before assuming
a missing file means defaults. If only one side is available, prepare a list
of the requested portable values and identify what still needs checking.
Request only the relevant redacted fields from the other side if needed.

[Device preferences and environment settings](https://t3.codes/docs/project-settings)
have different owners. Two clients connected to the same environment already
share its server settings. Editing those settings affects other clients too.

## Decide what to carry over

- **Desktop preferences** — Compare the requested fields in
  `client-settings.json`, such as interface font size, contrast or sidebar
  layout. Look inside `settings` if present, otherwise use the flat object.
  Keep the destination's format. Check that named fonts exist there. Leave
  browser profiles, project IDs and local change timestamps in place.
- **[Shortcuts](https://t3.codes/docs/keybindings)** — Compare rules in the
  environment's `keybindings.json` by command, key and optional `when` condition.
  Preserve unrelated rules and their order. Check for overlapping shortcuts
  in the same context. Use `mod` for Command on Mac and Ctrl on Windows when
  that is the intended mapping. Keep deliberate physical modifier choices.
- **[Themes](https://t3.codes/docs/appearance)** — Export the selected custom
  theme as JSON and import it under Settings > Appearance. Check for a name
  collision and select the imported theme. The environment's `themes/`
  directory holds published themes and can be empty even with a custom
  client theme.
- **Environment preferences** — In `settings.json`, transfer only requested
  options supported by the destination. Keep machine paths, provider
  configuration, secret references, project overrides and migration markers
  local. For example, carry over a worktree cleanup preference independently
  of the directory where worktrees live.

Keep `desktop-settings.json` local for window state. Never mirror the data
directory. Exclude credentials, databases, sessions, logs and device identity
from transfers, diffs and reports.

## Apply and verify

Prefer the destination's Settings UI when it exposes the option. For file
edits, avoid racing a running writer or interrupting an active session.
Back up the affected destination files privately, reread them for intervening
edits and merge only the chosen fields. Preserve unknown keys and local
defaults. A missing source key alone is no reason to delete a destination
value. If versions differ, verify the effective setting on each side before
translating it.

Check the resulting diff for unrelated changes and validate the file format.
After reload, confirm the effective values in T3 Code and try changed shortcuts
in their intended context. If T3 Code rejects an edit, revert just that edit
using the backup. Report what changed, what stayed local and any checks that
still require access to the other machine.

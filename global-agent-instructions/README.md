# Global Agent Instructions

[instructions.md](instructions.md) holds the user-level instructions for both
agents. Each agent reads it through a symlink:

| Agent | Symlink path |
| --- | --- |
| Claude Code | `~/.claude/CLAUDE.md` |
| Codex | `~/.codex/AGENTS.md` |

Edit the file directly and keep it to durable personal defaults that both agents
follow. Keep this repository's maintenance rules in its
[root AGENTS.md](../AGENTS.md), and keep multi-step procedures in skills.

Do not assume an already-running session reloads changed instructions; verify
its loaded instructions before relying on the new behavior.

Run `python3 scripts/setup-agents.py` from the repository root to check both
links and the Claude status line. For installation and project settings, see
[settings synchronization](../docs/settings-sync.md#global-agent-instructions).

## Browser and desktop handoff

If this session lacks a required capability, offer to transfer only the
unfinished step. In T3 Code, try a Claude thread for Chrome or a Codex thread
for desktop control. Otherwise prepare a self-contained prompt for the
ChatGPT or Claude desktop app. Include the task, relevant profile, current
state and completion check. Leave website sign-in to the user and omit
credentials and session data.

## Reconnecting a share

On macOS, reconnect the needed KICPA volume with the saved Keychain
credentials. Substitute `Audit` or `Learning` for `<volume>` and confirm
the expected folder appears under `/Volumes` before using it.

```sh
open -g 'smb://macshare@100.101.192.39/Users/user/Documents/<volume>'
```

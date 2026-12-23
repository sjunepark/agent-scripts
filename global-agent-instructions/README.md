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

For machine-specific pointer ownership, verification and the settings that load
project instruction files, see
[settings synchronization](../docs/settings-sync.md#global-agent-instructions).

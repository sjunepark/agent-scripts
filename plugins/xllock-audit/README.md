# xllock Audit

xllock Audit runs `xllock hook` after every shell command a session runs, so the
session learns at once when it saved a new version of a timestamp-versioned
Excel workbook without going through `xllock`. It ships for Claude Code and
Codex from one [`hooks/hooks.json`](hooks/hooks.json), works on Windows only,
and needs [xllock](https://github.com/cpaikr/xllock) 0.1.2 or later on `PATH`.

The hook only checks and reports. It reads the session's current directory
through `xllock hook`, which uses that directory as the project root and keeps
only its own small cache file in the temp directory. The plugin writes nothing
itself.

## When it fires

After each shell call, matched as `Bash|PowerShell`, which both hosts treat as
an exact list of tool names. Reads, edits, and searches do not trigger it.

- Claude Code: `PostToolUse` after a Bash or PowerShell call succeeds, and
  `PostToolUseFailure` after one fails, such as a command that exits nonzero.
- Codex: `PostToolUse`, which covers shell commands, reported as `Bash`,
  including those that exit nonzero. Codex has no `PostToolUseFailure` event
  and ignores that key.

## What the session sees

| xllock on `PATH` | Model | User |
| --- | --- | --- |
| 0.1.2 or later, nothing new | Nothing | Nothing |
| 0.1.2 or later, a version saved outside xllock | xllock's paragraph | The host's hook error or feedback entry |
| Missing | Nothing useful | A hook failure notice after every shell command |
| 0.1.0 or 0.1.1 (no `hook` subcommand) | An empty hook error | A hook failure notice after every shell command |

`xllock hook` prints nothing and exits 0 when there is nothing to report, and
on any internal problem. It reports on stderr with exit 2. In Claude Code,
exit 2 from either event shows the stderr to Claude next to the tool result. In
Codex, exit 2 replaces that shell call's result with the report, so the model
does not see the command's own output for that call.

## How it runs, and its cost

Claude Code starts `xllock.exe hook` directly, in exec form. Codex on Windows
runs `xllock hook` through `%COMSPEC% /C`. There is no wrapper and no guard for
a missing or old xllock: on the owner's Windows 11 machine a guard that kept
those cases silent cost about 131 ms per shell command, against about 26 ms for
the direct call (20 runs each, PowerShell `Measure-Command`, medians), and the
hook runs after every shell command. Of the direct call's time about 10 ms is
xllock's own work with a warm cache; the rest is process start. Once per ten
minutes per project one call walks the tree instead, which took 0.1 to 0.4
seconds on a folder of about 19,000 files. The hook timeout is 5 seconds.

So install xllock 0.1.2 or later first, and upgrade an older one with
`xllock upgrade`. The failure notices in the table above are the cost of
skipping that.

## Install

Claude Code:

```text
claude plugin marketplace add sjunepark/agent-scripts
claude plugin install xllock-audit@personal
```

Codex:

```text
codex plugin marketplace add https://github.com/sjunepark/agent-scripts.git --ref main
codex plugin add xllock-audit@personal
```

Skip the marketplace command when `personal` is already registered. Restart
running sessions. Codex asks you to review and trust the new hook in `/hooks`
before it runs.

Install it only on Windows machines that have xllock 0.1.2 or later on `PATH`.
Elsewhere each shell command would end with a hook failure notice.

## Turn it off

- Claude Code: `claude plugin disable xllock-audit@personal`, or
  `claude plugin uninstall xllock-audit@personal`.
- Codex: disable the hook in `/hooks`, or
  `codex plugin remove xllock-audit@personal`.

## Limits

- Under Codex, if the session directory is a UNC path (`\\server\share\...`),
  `cmd` starts in the Windows directory instead, so xllock checks the wrong
  folder. Use a mapped drive letter.
- Both hosts run this hook once per shell call, in parallel when the agent runs
  shell calls in parallel.

## Check

Validate with `claude plugin validate plugins/xllock-audit` and
`claude plugin validate .`. From a directory containing a stamped series, run
`xllock hook` and read the exit code: 0 with no output, or 2 with a paragraph
on stderr.

The earlier guarded form was exercised with stand-in executables. The direct
call, and the report's presentation in a live Claude Code or Codex session,
have not been observed yet.

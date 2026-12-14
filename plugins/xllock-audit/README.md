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

Install xllock 0.1.2 or later before enabling the plugin. Codex on Windows
also needs Node.js on PATH. Both hosts stay quiet when xllock returns 0,
including when xllock encounters an internal problem.

When a new version appears outside xllock, the CLI writes one paragraph to
stderr and exits with code 2. The hosts deliver that report differently.

- Claude Code launches `xllock.exe hook` directly with an argument vector.
  The report appears next to the tool result on either success or failure.
- Codex runs a [Node adapter](scripts/codex-hook.cjs) through the Windows
  command override. It returns the paragraph as `PostToolUse`
  `additionalContext` with exit 0. This keeps the original tool result
  available, including for a nonzero shell exit. Passing through exit 2
  would [replace the result or reject a nested tool call](https://learn.chatgpt.com/docs/hooks#posttooluse).

Budget for an extra Node process per Codex shell command. The adapter
limits xllock to four seconds within the five-second hook timeout. Claude
retains the direct call. Missing or outdated executables can produce a
notice after every shell command. The Codex adapter reports an unavailable
check if it catches a process failure or an unrecognized exit-2 message.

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

Run `node --test scripts/plugin-hooks.test.js` from the repository root
for the command and output checks with a stand-in executable. Both command
paths also ran with xllock 0.1.2 and synthetic series on Windows. Confirm
presentation separately in fresh sessions after installation.

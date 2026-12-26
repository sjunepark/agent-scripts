# Codex Pushover Notify

Codex Pushover Notify sends a Pushover notification when a Codex turn stops.
The `UserPromptSubmit` hook records a start timestamp, and the `Stop` hook
sends a fixed completion notice by default.
Both hooks need Node.js on PATH. The Windows commands use the installed
plugin directory supplied by Codex. This plugin is Codex-only.

It also exposes a Pushover MCP server so Codex can proactively notify you or
request a decision while it is working.

## Install

This plugin is published through the repository's `personal` marketplace. From
a machine where that remote-backed marketplace is registered, install it with:

```sh
codex plugin add codex-pushover-notify@personal
```

Repository maintainers should follow the plugin publication and reinstall
workflow in [Settings Sync](../../docs/settings-sync.md#desktop-plugins) after
changing the plugin.

## Configuration

Set these environment variables where Codex can read them:

```sh
export PUSHOVER_APP_TOKEN="..."
export PUSHOVER_USER_KEY="..."
```

Optional settings:

```sh
export PUSHOVER_DEVICE="iphone"
export PUSHOVER_SOUND="pushover"
export CODEX_PUSHOVER_MIN_MS="0"
export CODEX_PUSHOVER_DEBOUNCE_MS="3000"
export CODEX_PUSHOVER_TIMEOUT_MS="8000"
```

By default the phone receives "Codex finished" and "Ready for your next
prompt". Leave this default for client work, mixed-use directories and
uncertain scope. The hook keeps only turn identifiers and timing for
duration and duplicate checks.

For a directory used **exclusively** for non-engagement work, you can
opt into a custom title, message and duration. The directory must exactly
match the absolute working directory in the Stop event. Child folders,
missing paths and paths under `Audit` keep the fixed notice. Folder names
and assistant previews each require a separate opt-in. A preview can
include anything from the reply, so enable it only where every reply is
safe to send to Pushover.

```sh
export CODEX_PUSHOVER_NON_ENGAGEMENT_DIR="/absolute/path/to/personal-project"
export CODEX_PUSHOVER_TITLE="Codex finished"
export CODEX_PUSHOVER_MESSAGE="Ready for your next prompt"
export CODEX_PUSHOVER_INCLUDE_CWD="0"
export CODEX_PUSHOVER_INCLUDE_PREVIEW="0"
```

Set either inclusion flag to `1` to enable it for that directory.

Runtime state is written to `$PLUGIN_DATA/state.json` when Codex provides the
plugin data directory. Outside an installed plugin, it defaults to
`~/.codex/codex-pushover-notify/state.json`. Set `CODEX_PUSHOVER_DATA_DIR` to
change the fallback directory or `CODEX_PUSHOVER_STATE_FILE` to set the exact
path.

If the Pushover credentials are absent, completion hooks continue without
sending a notification. Set `CODEX_PUSHOVER_VERBOSE=1` to surface hook errors
as Codex system messages.

## MCP Tools

The two sending tools default to fixed notices. Keep questions, client
details and links in Codex. Custom content requires both `non_engagement: true`
on the call and a server working directory that exactly matches the configured
non-engagement directory. An unavailable or different directory keeps the
notice neutral. The server uses its own working directory, which can differ
from the conversation's project. Never opt in for client or mixed-use work.

The bundled MCP server exposes:

- `pushover_notify`: send a one-way notification for material status or attention.
- `pushover_request_decision`: call the user for non-obvious judgment, risky tradeoffs, or real blockers.
- `pushover_status`: check configuration without exposing secrets.

`pushover_request_decision` is intentionally one-way. Codex should send the
notification, then wait for the user to answer in the Codex thread.

Use emergency urgency only when the phone should repeatedly alert until the
notification is acknowledged.

## Manual Commands

From the repository root, run the script directly for local checks or to toggle
completion-hook notifications:

```sh
node plugins/codex-pushover-notify/scripts/pushover-notify.mjs status
node plugins/codex-pushover-notify/scripts/pushover-notify.mjs test
node plugins/codex-pushover-notify/scripts/pushover-notify.mjs off
node plugins/codex-pushover-notify/scripts/pushover-notify.mjs on
```

Use `CODEX_PUSHOVER_DRY_RUN=1` to test without calling Pushover.

You can also dry-run the MCP server through an MCP client with
`CODEX_PUSHOVER_DRY_RUN=1`.

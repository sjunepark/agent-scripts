# Settings Sync Strategy

## Decision

This repo owns reusable agent assets and their home links. Chezmoi manages
the personal Zsh configuration. Do not put live
runtime state, credentials, histories, caches, logs, or SQLite state into
either this repo or public skill installs.

## Ownership Boundaries

| Layer | Owner | Examples | Sync method |
| --- | --- | --- | --- |
| Reusable agent assets | `agent-scripts` | `skills/`, `bin/`, docs, validation scripts, optional hooks | Git commit and push |
| Desktop plugins | `agent-scripts` | `plugins/` and both marketplace manifests | Install and update per host from the remote marketplace |
| Shared skill installs | `sjskills` | Global and project selections | Review the registry plan before applying |
| Agent links | `agent-scripts` | Codex and Claude instructions, Claude status line | [Setup command](#global-agent-instructions) |
| Personal shell | chezmoi | `~/.zshrc` | Review `chezmoi diff` |
| Runtime state | local machine only | auth, sessions, logs, caches, memories, SQLite files | Do not sync |

## Machine Inspection

Do not treat a dated machine snapshot as configuration authority. Inspect the
current host before applying chezmoi or changing a pointer:

```bash
chezmoi source-path
chezmoi status
readlink ~/.codex/AGENTS.md
readlink ~/.claude/CLAUDE.md
```

The intended instruction target for both agents is
`global-agent-instructions/instructions.md` in this repository. Keep both agents’ runtime
directories outside chezmoi.

## Codex Settings

Do not manage the entire live `~/.codex` directory. It contains mutable runtime
files such as auth, history, logs, goals, memories, model caches, plugin state,
and SQLite databases.

For `~/.codex/config.toml`, avoid blindly replacing the file because Codex also
writes plugin, marketplace, trust, and UI state there. The safe path is:

1. Keep an audited list of desired stable keys.
2. Edit only those keys in the local configuration.
3. Preserve Codex-managed sections unless intentionally resetting the machine.

Stable candidates:

```toml
model = "gpt-5.5"
model_reasoning_effort = "medium"
approval_policy = "on-request"
sandbox_mode = "workspace-write"
web_search = "cached"
```

Machine-local or Codex-managed sections to preserve:

- `[projects.*]` trust entries.
- `[marketplaces.*]` local cache paths.
- `[plugins.*]` installed plugin state.
- UI onboarding and keymap state unless intentionally standardized.

## Desktop plugins

Choose from the [plugin table](../README.md#desktop-plugins-and-hooks).
Codex reads `.agents/plugins/marketplace.json` and Claude Code reads
`.claude-plugin/marketplace.json`. The [packaging decisions](../tasks/claude-code-plugin-evaluation.md)
explain which hooks share code and how to test them.

### chezmoi-sync

Both hosts run the installed [startup check](../plugins/chezmoi-sync/scripts/chezmoi-check.sh)
on startup and resume. It reads `chezmoi status` and checks the source
repository against existing local Git refs. It stays silent when clean or
when chezmoi is absent. The hook reports counts, a Git drift flag or a
short status failure. Paths, Git details and error text stay out of
startup context.

Put `chezmoi` on the hook's PATH. The check uses Bash on macOS and Linux,
Git Bash for Claude on Windows and `%ProgramFiles%\Git\bin\bash.exe` for
Codex on Windows. It uses the installed plugin root, so the session can
start outside this checkout.

From this repository, inspect details with
`bash plugins/chezmoi-sync/scripts/chezmoi-review.sh`. Add `--diff` for
content or `--fetch` to update remote refs as part of an explicit review.
Keep sync operations separate from the check.

### Installation and updates

Use the remote marketplace for ongoing use. Register it once per host,
then install only the plugins needed there. For example, to use the
chezmoi check in both apps, run the corresponding commands in each.

```sh
codex plugin marketplace add https://github.com/sjunepark/agent-scripts.git --ref main
codex plugin add chezmoi-sync@personal
codex plugin list --marketplace personal --available --json

claude plugin marketplace add sjunepark/agent-scripts
claude plugin install chezmoi-sync@personal
```

For a shared plugin change, bump the Codex manifest cachebuster, validate
the package in both hosts, then publish through a PR. Claude manifests
omit the version so updates follow the published commit. Test local
marketplaces only in isolated configurations. After the change is on
`main`, refresh the installed copies on each applicable machine.

```sh
codex plugin marketplace upgrade personal
codex plugin add chezmoi-sync@personal

claude plugin marketplace update personal
claude plugin update chezmoi-sync@personal
```

Review changed hook trust in `/hooks` and restart sessions. Keep plugin
caches, settings and trust records local to each host.

### Standalone Codex hooks

Machine-specific lifecycle repairs use the standalone hook module in
`codex-hooks/` instead of a plugin. This repository owns the canonical manifest
and scripts; `bin/install-codex-hooks` copies the scripts and merges the owned
registrations into `~/.codex` without replacing unrelated hooks. Codex remains
the owner of hook trust state. The repair boundaries and upstream removal tests
are in
[codex-lifecycle-workarounds.md](codex-lifecycle-workarounds.md).

## Plugin maintenance checks

- Keep one plugin directory in `plugins/<plugin-name>/` with a manifest
  and marketplace entry for each supported host. Shared plugins use one
  `hooks/hooks.json`. See [hook support and checks](../tasks/claude-code-plugin-evaluation.md).
  Keep plugin skills under the plugin's own `skills/` directory and add them
  only when the agent needs persistent instructions.
- Validate Claude packages with `claude plugin validate plugins/<plugin-name>`
  and `claude plugin validate .`.
- Keep plugin lifecycle hooks read-only unless the user explicitly asks for a
  mutating hook. The `chezmoi-sync` startup hook must only check and report.
- Validate a Codex plugin with
  `python3 ~/.codex/skills/.system/plugin-creator/scripts/validate_plugin.py plugins/<plugin-name>`.
  If it reports missing `yaml`, run it from a temporary virtualenv with
  `PyYAML` installed. If the validator is absent, use an isolated
  `CODEX_HOME` to register a temporary local marketplace, install the
  affected plugins and verify the installed files against the source.
  In that fallback, also parse the leading `---`-delimited YAML block of
  every bundled `SKILL.md` with a safe parser such as `yaml.safe_load`.
  Block publication if the block is missing, fails to parse or lacks a
  mapping with nonblank strings for both
  [required fields](https://learn.chatgpt.com/docs/build-skills), `name`
  and `description`.
- Bump the Codex cachebuster for changes to a Codex plugin. Validate before
  publication and follow [the per-host update procedure](#installation-and-updates)
  after the change lands on `main`. Keep ongoing installs on the remote
  marketplace. Update that guide when plugin behavior changes.

## Skills

Keep `~/.agents/skills` as a generated user-scope skill install location, not
as a chezmoi-managed directory. Codex discovers user skills there, and other
harnesses may also report skills from that shared location. It also holds
external/manual skills classified in `skill-registry.json`, so do not replace
it with a symlink to this repo.

Treat this repo's `skills/` directory as the published catalog. A skill being
published here means it can be installed from the GitHub `skills/` subpath; it
does not mean it belongs in every global agent install. Use
`skill-registry.json` for the authoritative scope, provenance, installation
targets, and installation manager. Select project profiles or direct
declarations in the project's committed `sjskills.toml`; catalog publication
or registry membership alone does not install a skill.

Run `bin/sjskills plan --global` from this repo to inspect exact managed-root
state against the one fixed baseline. `sjskills`, not chezmoi, owns
reconciliation. Machine profiles and host inference are retired; manual and
workflow entries remain with their recorded manager.

Do not reproduce the reconciler's placement work in chezmoi. It maps the
registry's `.agents` target to `~/.agents/skills` and `.claude` to
`~/.claude/skills`, and creates no Pi-specific copy. Read-only inspection is:

```bash
bin/sjskills plan --global
```

Global apply uses trusted provenance only; it does not adopt or replace a
preexisting desired-path tree merely because the bytes happen to match.
Verified global updates preserve prior content in manifest-backed quarantine
under `~/.agents/.sjskills-global/`. Verifiable non-baseline placements inside
managed roots, including former-profile copies, also move into quarantine.
Legacy Pi and protected locations remain outside reconciliation. Restore uses
the reported identifier and refuses to overwrite:

```bash
bin/sjskills restore --global <quarantine-id>
```

Do not put `bin/sjskills apply --global` or global restore into chezmoi bootstrap.
A requested sjskills sync supplies authority for its configured scopes; the
agent reviews and binds global plan evidence under the
[sjskills workflow](../skills/sjskills/SKILL.md). Chezmoi may run the read-only
global plan after this repo is cloned, but it must not own or copy the generated skill
roots. `scripts/audit-global-skills` is only a read-only transition wrapper
for that plan; its former profile and mutation arguments are retired.

## Global Agent Instructions

From your personal checkout, check the links first. Run the second command
only after reviewing any proposed changes.

```sh
python3 scripts/setup-agents.py
python3 scripts/setup-agents.py --install
```

The [installer](../scripts/setup-agents.py) links both instruction files to
[the shared instructions](../global-agent-instructions/instructions.md) and
links `~/.claude/statusline-command.sh` to the
[status line](../global-agent-instructions/statusline-command.sh). A missing
link makes the check exit nonzero. Installation accepts identical regular
files and stops on differing files or unexpected links. Windows needs
Developer Mode or permission to create symlinks.

The installer leaves both agents' runtime settings alone. On a new Mac,
install `jq` and ensure `bc` is available. Set the Claude Code status line
command in `~/.claude/settings.json` to `sh "$HOME/.claude/statusline-command.sh"`
with type `command`. Existing setups can keep their absolute command path.
Keep this checkout available since edits and branch changes affect the links.

Set two user-level options so that neither agent skips a project's instructions:

- `~/.claude/settings.json`: set
  `pluginConfigs["cc-plugin-agents-md@builtin"].options.instructionFiles` to
  `"claude-md-and-agents-md"`. By default, a `CLAUDE.md` in or above the working
  folder hides every `AGENTS.md` from Claude Code.
- `~/.codex/config.toml`: set the top-level key
  `project_doc_fallback_filenames = ["CLAUDE.md"]`. Codex then reads `CLAUDE.md`
  in a folder that has no `AGENTS.md`.

Published skill copies follow the separate installation workflow above; they
are not updated by editing global instruction sources.

## Bootstrap Order For A New Machine

1. Install Codex, Claude Code, Node.js, Bun, Git, chezmoi, and the 1Password CLI.
2. Apply chezmoi only after resolving any pending managed-file diffs.
3. Clone or update this repo and [set up the agent links](#global-agent-instructions).
4. Provision `op-agent` using [the 1Password host setup](1password.md).
5. Run `scripts/validate-skills`.
6. Register the remote-backed repo Codex marketplace and install the desired
   repo plugins. Configure Pushover credentials locally if installing
   `codex-pushover-notify`. Keep its [fixed status](../plugins/codex-pushover-notify/README.md#configuration)
   for engagement work. Never enable reply previews in a mixed-use directory.
7. Run `bin/sjskills plan --global` to inspect managed-root state without
   changing it. Use [the global procedure](../skills/sjskills/references/global-rollout.md)
   for requested global reconciliation; inspection alone does not authorize apply.
8. Apply or verify Codex stable config keys.
9. Re-authenticate other tools locally; do not copy auth files from another
   machine.

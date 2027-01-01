# Agent Scripts

Shared agent instructions, reusable skills, hooks, and migration notes for local
coding agents.

Start with the [personal T3 Code playbook](docs/t3-code-playbook.md) for
daily work, parallel changes, machine handoffs and CPA deliverables.
See the [workflow decisions](docs/t3-workflow-review.md) for evidence and limits.

This repository treats `skills/` as the distributable source. Repo-local
`.agents/` and `.claude/` directories are working configuration for this repo,
not the published package layout.

Bundled directory names describe their contents; `references/` has no special
loading behavior. Progressive disclosure comes from explicit, conditional
links in each `SKILL.md` to focused resources such as workflows, guides,
rubrics, recipes, or factual references.

## Layout

- `AGENTS.md`: maintenance instructions for this repository.
- `bin/` when present: stable user-facing commands intended to be on `PATH` or
  symlinked into `~/.local/bin`.
- [global-agent-instructions/](global-agent-instructions/README.md): the
  personal instruction file symlinked from each agent's user-level configuration.
- `plugins/`: plugin source for [both desktops](#desktop-plugins-and-hooks).
- `.agents/plugins/marketplace.json`: repo-local Codex plugin marketplace.
- `.claude-plugin/marketplace.json`: Claude Code plugin marketplace.
- `codex-hooks/`: canonical standalone Codex hook definitions and scripts.
- `bin/install-codex-hooks`: installer for lifecycle repair hooks.
- `skills/`: published reusable skills.
- `docs/`: migration and setup decisions.
- `skill-registry.json`: authoritative classification and installation policy
  for published and deliberately recommended external skills.
- `scripts/`: repository maintenance scripts.
- `hooks/`: optional Git hooks.

Runtime state, auth files, sessions, logs, caches, and machine-local Codex or Pi
data do not belong in this repository.

## Working on cpaikr projects

The [organization development policy](https://github.com/cpaikr/.github/blob/main/docs/development-policy.md)
owns shared delivery and review decisions. Edit contributor guidance and the
default PR template in [cpaikr/.github](https://github.com/cpaikr/.github).
Keep personal defaults in the [global instructions](global-agent-instructions/README.md)
and the steps for preparing and landing PRs in [github-pr](skills/github-pr/SKILL.md).
GitHub serves shared templates separately from project checkouts.

For a read-only [monthly dependency review](skills/github-pr/workflows/dependencies.md),
ask `$github-pr` to triage cpaikr dependency PRs and flag uncovered alerts.
Specify which updates to merge when requesting delivery.

## Shared Commands

Only `bin/` belongs on PATH. Give its stable cross-repository commands
extensionless names. Keep maintenance helpers in `scripts/`. Prefer skills
for agent workflows that do not need a stable executable.

`bin/op-agent` provides non-interactive 1Password CLI access for any agent
harness. It keeps the service-account token in the host's secret store rather
than agent configuration. See [docs/1password.md](docs/1password.md) for setup
and migration from the former `op-codex` wrapper.

Use [`$harmonize-docs`](skills/harmonize-docs/SKILL.md) for a repository-wide
documentation review or specify `changes` to reconcile docs for the current
change set. Invoke it explicitly in the `dev` profile.

Use [`$triage-threads`](skills/triage-threads/SKILL.md) in Codex or
`/triage-threads` in Claude Code to [choose what needs your attention](docs/t3-code-playbook.md#what-should-i-handle-first)
across T3 projects. It checks Waiting, Snoozed and Working, then walks
through one decision at a time. Add a focus or time budget, or use
`preview` for a read-only ranking. Both apps get it in the global baseline.

Use [`$catch-up`](skills/catch-up/SKILL.md) in Codex or `/catch-up` in
Claude Code to check whether an interrupted task still needs work. On a
verified **DROP**, it automatically requests settlement of the current T3
owner thread if nothing else needs it. Use `$catch-up preview` or
`/catch-up preview` for read-only advice. The global baseline selects it
for both apps.

To keep working, type [`$proceed`](skills/proceed/SKILL.md) in the owner
thread or `/proceed` in Claude Code. This manual skill in `dev` checks the
current result, chooses how to continue and verifies the authorized work.
Add `preview` for advice only. See [when to use it](docs/t3-code-playbook.md#let-the-owner-choose).

For concurrent T3 development, the [global instructions](global-agent-instructions/instructions.md)
give owners routine overlap checks. Delegates reuse those checks and flag
new conflicts. [Lineage and the optional Pulse panel](docs/t3-code-playbook.md#finding-related-work)
help locate work. After a global sync, even in scratch sessions, use
[`$coordinate`](skills/coordinate/SKILL.md) or `/coordinate` for a read-only
[cleanup review](docs/t3-code-playbook.md#review-unsettled-threads) of every
unsettled thread in the project.
Approve actions separately. With an explicit work request the skill can
coordinate dependencies. Add `preview` to keep that request read-only.

Use [`$long-run`](skills/long-run/SKILL.md) in Codex or `/long-run` in
Claude Code to start development that should continue for hours or days.
It opens two T3 threads. The Lead builds on its own branch. The Monitor
checks each milestone without editing and decides in your place, including
merges into `main` in a private repo, so the work doesn't stop to ask you.
Go to the Monitor for the final assessment and follow-ups. It can wake
the same Lead for more work.
Add `preview` to read both briefs before anything starts. The global
baseline installs it for both apps. See [long runs](docs/t3-code-playbook.md#long-runs)
for the models, the limits and what to expect.

Use [`$agent-readiness`](skills/agent-readiness/SKILL.md) in Codex or
`/agent-readiness` in Claude Code to see what a fresh agent can do in a
project and where it would need help. This manual skill in `dev` inspects
first, then [runs useful checks in isolation](docs/t3-code-playbook.md#can-a-fresh-session-run-this-project)
when practical. Add `inspect` or ask for a read-only assessment to prevent
execution. Request fixes separately.

For new titles try T3's [Thread title instructions](docs/t3-code-playbook.md#skill-shortcuts).
For a batch, run [`$rename-threads`](skills/rename-threads/SKILL.md) in Codex
or `/rename-threads` in Claude Code. The global baseline installs it for
both apps on each synced machine, including projects without a manifest.
It uses Haiku 5.5 Low to give Working and Waiting threads short English
titles across projects. Settled threads stay untouched. Confidential projects
are skipped unless their rules allow the selected provider to review them.

| Command | Threads read | Clear titles |
| --- | --- | --- |
| `$rename-threads` or `$rename-threads changed` | New or updated since review | Keep |
| `$rename-threads review` | All eligible | Keep |
| `$rename-threads rewrite` | All eligible | Draft again |

Add `preview` to any command to leave titles and history untouched.
The first pass reviews all eligible threads. Python 3.8+ stores only
metadata fingerprints in `~/.local/state/t3-rename-threads/reviews.sqlite3`
on this machine. Specify Sonnet Low, Opus Low or Astra Low to switch models.

Recurring skill runs get a local creation timestamp, as in
`Rename threads · 12/27 13:43`. Other threads get one only if the topic
doesn't distinguish them. Use `review` to revisit previously checked titles.
Rename reports show the original text beside a link to the renamed thread.

Use [`$teach-project`](skills/teach-project/SKILL.md) in Codex or
`/teach-project` in Claude Code for an English HTML guide to a project.
It teaches the architecture, technology stack, data structures and algorithms
through diagrams and worked examples. Name a Git revision or use the default,
`HEAD`. The lesson in `docs/learning/architecture.html` records that commit
and stays separate from ongoing documentation updates.
Invoke it explicitly in the `dev` profile.

[`$cleanup-branches`](skills/cleanup-branches/SKILL.md) in the `dev` profile
can delete **both local and remote branches by default**. Specify local only
to limit deletion, or preview to inspect without fetching or changing refs.
It uses Git and PR evidence and preserves active and retained work.

Use [`$storage-cleanup`](skills/storage-cleanup/SKILL.md) in Codex or
`/storage-cleanup` in Claude Code to reclaim disk space on macOS or Windows. It
ranks build output, dependency folders and shared developer caches by size,
checks for active work and protects local-only files. On macOS review the
Mole dry runs separately and approve the selected targets together. The
fixed global baseline installs it for both apps. It runs only when invoked. `$windows-cleanup` covers slow PCs, and
`$codex-cleanup` covers Codex data.

[T3 Code settings sync](skills/t3-settings-sync/SKILL.md) guides a one-time
merge of selected preferences, shortcuts and themes across machines. It is
catalog-only. No `sjskills` profile or global baseline installs it.

Use [`$which-model`](skills/which-model/SKILL.md) in Codex or
`/which-model` in Claude Code with a prompt or job description. It compares
Claude Opus 5.6 and GPT-6.3 Astra by default, recommends a reasoning
level and gives you a refined prompt to copy. Name a specific model to
compare effort levels. Where supported, it asks before starting a new
session with the exact prompt and recommended settings. Say “recommendation
only” to skip the draft and the offer.
The fixed global baseline installs it for both apps. It runs only when invoked.

In the `kicpa` profile, use [`$tone`](skills/tone/SKILL.md) in Codex or
`/tone` in Claude Code to see all available Korean writing styles with
examples. Reply with a number from that list or a style name. To skip the
menu, use `$tone 서술식` for short workpaper paragraphs (서술식 조서체) or
`$tone 개조식` for bullets (개조식 조서체). You can also mix styles, as in
`$tone 현황은 개조식으로, 검토 의견은 서술식으로 써 주세요.`

## Validation

T3 Code can import the optional [project actions](t3.json) from Settings >
Projects > Actions. Run them from the project root after the setup below.
Use the Windows Python launcher where applicable. Neither runs automatically.

Validate the published skills before committing:

```bash
scripts/validate-skills
```

This checks the repository's strict, dependency-free frontmatter subset, local
links from `SKILL.md`, direct `SKILL.md` pointers for every bundled runtime
file, and complete classification of the published catalog in
`skill-registry.json`; `agents/` metadata and `evals/` fixtures are excluded
from runtime-pointer checks. Runtime Markdown pointers use inline links; wrap
destinations containing whitespace or parentheses in angle brackets.

Run the portable CI checks from the repository root with Git, Node, npm,
Go (for manifest checks and hook fixtures) and Python 3.12. Install the locked tokenizer once
and repeat the install when its lockfile changes.

```bash
npm ci --prefix scripts/skill-docs --ignore-scripts --no-audit
python3.12 scripts/quick-check.py HEAD
```

On Windows use `py -3.12` or a later installed version in place of
`python3.12`. The hook tests invoke Git Bash directly at `%ProgramFiles%\Git\bin\bash.exe`.

Use `HEAD` for working changes, pass a base commit for a branch diff or
omit the argument for the full inventory. The runner checks document
structure, the registry, consumer manifests, audit wrapper, plugin hooks
and catalog. It exercises branch and tag safety in disposable Git repositories
and runs the offline GitHub feedback, storage cleanup and PDF conversion tests.
For registry changes, add each affected checkout with
`--consumer ../project/sjskills.toml`. See
[consumer validation](docs/skill-registry.md#validation-and-consumers).
Those suites use synthetic inputs and stand-ins for GitHub and the converter.
The hook tests need local loopback access.

The Checks workflow runs this command for PRs, merge groups and main pushes using the
PR base, merge group base and previous tip respectively. Manual runs and
all-zero bases report the full inventory. The size report warns when a new
or growing entry body reaches 500 lines
or any instruction document reaches 5,000 o200k_base tokens. For supporting
files over 100 lines, check the contents list or section links. Size alone
never blocks a change. Keep the optional pre-commit hook dependency-free.
For routing changes, [exercise both desktops](docs/desktop-skills.md#cross-host-pilot)
and compare the instructions actually read as well as the result.

Inspect the baseline and any profiles selected globally on this machine:

```bash
bin/sjskills plan --global
```

The plan materializes remote expected content in isolated temporary storage,
then reads the selected scope's managed roots and explicitly modeled migration
locations. Automatic notices also inspect the other configured scope as described
below. Planning never changes managed roots. Do not run `apply --global` against
a real home as repository validation. A configured sync request authorizes real-machine
reconciliation; the agent reviews and retains the evidence using the
[global procedure](skills/sjskills/references/global-rollout.md). Global apply
requires the exact reviewed JSON plan artifact and its SHA-256; it fails before
mutation when either the artifact digest or a fresh plan recheck differs.

Enable the optional pre-commit hook:

```bash
git config core.hooksPath hooks
```

## Skill Installs

### Install the command

Standalone releases are available for macOS (Intel and Apple silicon) and
Windows x64. See [installation and release details](docs/sjskills-releases.md)
for downloads and the verified installer contract.

For development, `bin/sjskills` builds the checked-out Go command into a temporary
directory on each invocation. It requires Go 1.23 or newer; call it explicitly
when testing checkout changes. If a native executable is installed, put its
directory before this checkout's `bin/` on PATH to avoid rebuilding during
everyday use. Fast-forwarding the checkout updates the development wrapper's
source; an installed native executable needs a separate rebuild or update.

Inspect the local source while developing:

```bash
bunx skills add ./skills --list
```

Install published skills from GitHub after committing and pushing. Treat
`skills/` as the available catalog, not as a list that must all be installed
globally.

The published `skill-registry.json` defines the baseline and profiles.
It records each skill's manager, source and installation targets. See
[docs/skill-registry.md](docs/skill-registry.md) for the version 5 contract.

For a project, commit only the intent file and treat reconciled placements and
state as generated machine-local data:

```bash
sjskills init dev go
sjskills plan
sjskills apply
```

`sjskills.toml` may combine named profiles with direct third-party
declarations. `sjskills profiles` reports their access requirements. `kicpa`
stays public; add `kicpa-private` for the enrolled private catalog. A direct
entry can set `access = "github-authenticated"` to use an existing gh login
for a GitHub.com source. See the [access contract](docs/skill-registry.md#skill-and-source-records)
for dependencies, supported configuration, and failure handling. Use a build
that supports these fields; this source change does not publish a new release.

In a project that adopts this ownership model, ignore
`.sjskills/`, `.agents/skills/`, and `.claude/skills/`; do not add those
patterns until any preexisting committed content has been reviewed and
migrated. Review every plan before apply.

The updated CLI gives global skills and selected profiles precedence over
duplicate direct declarations. It quarantines verified conflicting copies
before replacement, even when unowned, and leaves unrelated local project
skills active. It verifies the global copy in the same host before retiring
a project duplicate. Manifests stay intact. See
[exceptions and overrides](docs/skill-registry.md#local-exceptions-and-one-time-overrides)
for project `preserve`, machine-local exclusions and one-time `--override`
for direct-only conflicts or extra links. Global changes still require the
reviewed plan and digest below.

Check `sjskills plan --help` for “Central skills already take precedence”.
Older binaries can quarantine unrelated project skills, reject overlapping
declarations or block central replacements. Updating a skill alone does
not update the CLI.

Run `sjskills` (or `sjskills status`) for CLI version, project, and global status.
The CLI check compares the running version against the latest stable published
`sjskills` release and links to available updates. It reports absent releases or
unavailable evidence explicitly and never installs an update.
It shows the nearest configured project root, or setup guidance when no manifest
exists, without creating anything. Both scopes visibly report no drift, findings,
or unavailable evidence. Review findings with `sjskills plan` or
`sjskills plan --global` before changing anything.

Status reports go to stdout and exit 0 even for drift, missing setup, stale
sources, or unavailable inspection; they are advisory, not a synchronization gate.
`--json` emits one `operation: "status"` envelope with setup metadata and full
`advisories`, plus independent version evidence in `cliAdvisory`. Argument errors exit 64; cancellation exits nonzero. Successful
`init`, `profiles`, `plan`, `apply`, and `restore` retain incidental notices on
stderr (or the advisory fields in JSON), with silence for fresh scopes without
findings and fresh CLI comparisons without updates or problems.

Local drift is checked each time. Matching skill selections share upstream hashes
across projects, so changing directories does not repeat the fetch. Upstream
hashes and CLI release metadata refresh daily within one shared budget; a cold
or expired check can add up to 30 seconds plus
bounded process cleanup. Failed refreshes use
clearly labeled stale evidence when available and wait 15 minutes before retrying.
Use `--no-status-check` to skip status inspection, fetching, and cache writes;
the status command reports that checks are disabled. Other commands retain their
own verification and network requirements. Help, exact version requests, invalid
invocations, and unsuccessful commands skip these checks. See the
[status evidence contract](docs/skill-registry.md#automatic-status-evidence)
for JSON, cache, and approval boundaries.

Plans and applies can reuse [verified GitHub skill files](docs/skill-registry.md#verified-source-cache)
across projects after checking upstream revisions. The cache is local to each
OS user. Set `SJSKILLS_CACHE_DIR` to an absolute private directory to relocate
the caches. `--no-status-check` also bypasses source reuse.

When apply prints a quarantine identifier, retain it until the replacement or
removal has completed a normal work cycle. Restore refuses to overwrite an
active destination:

```bash
sjskills restore <quarantine-id>
```

### Use a profile in every project on this machine

To make `dev` available in Codex and Claude Code, including in new Git
repositories without a manifest, put this at the top of
`~/.config/sjskills/local.toml`, before any `[[preserve]]` entries.

```toml
profiles = ["dev"]
```

Check that `sjskills plan --help` mentions `local.toml` before opting in.
Keep existing profiles in the same sorted list. The default is still the
fixed baseline. Run `sjskills plan --global`, review the changes and use
the approval procedure below. Check `sjskills status` afterwards. No parent
manifest or per-repository initialization is needed. See
[global profiles](docs/skill-registry.md#machine-local-global-profiles)
for overlap, exceptions and removal.

A request to `$sjskills` to sync configured state covers global skills
and the current project's committed manifest when present;
explicit scope or inspection limits take precedence. The agent reviews each
plan and can apply with `--yes` without another approval turn. For multiple projects, use
[batch sync](docs/skill-registry.md#batch-sync) with sjskills 1.9.0 or later.

Use the same verified executable through global plan and apply:

```bash
sjskills --json plan --global > plan.json
plan_sha256=$(shasum -a 256 plan.json | awk '{print $1}')
# Review the plan, then apply within the requested sync scope:
sjskills apply --global \
  --approved-plan plan.json \
  --approved-plan-sha256 "$plan_sha256"
sjskills restore --global <quarantine-id>
```

The two approval flags are mandatory for global apply and unavailable for
project apply. They bind execution to the reviewed artifact bytes and to a
fresh, complete global plan built from one retained verified materialization
session. The sync request supplies authority; the agent prepares and reviews
the evidence. See the [global procedure](skills/sjskills/references/global-rollout.md)
for executable verification and recovery.

The global state file is `~/.agents/.global-skill-state.json`; private locks,
journals, recovery data, and quarantine live under
`~/.agents/.sjskills-global/`. Both scopes strictly reconcile their
`.agents/skills` and `.claude/skills` roots. Built-in skills, plugin caches,
and legacy Pi copies remain outside that boundary.
`scripts/audit-global-skills` is now only a read-only transition
wrapper for `sjskills plan --global`; its profile and mutation arguments are
retired.

## Desktop plugins and hooks

Use the same hook for both apps when they need the same check. Choose the
plugin by task and install it separately in each app that needs it.

| Plugin | Codex | Claude Code | What it does |
| --- | --- | --- | --- |
| [sjskills-maintenance](docs/sjskills-startup-hook.md) | Yes | Yes | Checks the CLI and skills on startup and resume. Codex also checks the plugin version. |
| [chezmoi-sync](docs/settings-sync.md#chezmoi-sync) | Yes | Yes | Reports configuration drift without syncing. |
| [xllock-audit](plugins/xllock-audit/README.md) | Windows | Windows | Reports new workbook versions saved outside xllock after shell commands. |
| [codex-pushover-notify](plugins/codex-pushover-notify/README.md) | Yes | No | Sends completion notices and exposes Pushover MCP tools. |
| [taskbar-flash](plugins/taskbar-flash/README.md) | No | Windows desktop | Flashes the Claude window when a session needs you. |

See [plugin setup and updates](docs/settings-sync.md#desktop-plugins) for
marketplace commands. Registering a plugin in this repository leaves local
installations and hook trust unchanged. The [startup-check plan](plans/sjskills-startup-check.md)
tracks activation of the sjskills check.

The [standalone lifecycle repairs](docs/codex-lifecycle-workarounds.md)
target Codex processes and the Chrome plugin link. Install or check them
with `bin/install-codex-hooks` or `bin/install-codex-hooks --check`.
The optional [pre-commit hook](hooks/pre-commit) runs under Git.

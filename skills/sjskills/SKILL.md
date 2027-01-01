---
name: sjskills
description: "Configure, inspect, or reconcile sjskills-managed project and global skills; restore named quarantines. Explicit invocation only."
disable-model-invocation: true
---

# sjskills

Reading this procedure as a reference does not start a sync. Keep the skill
manual in both hosts. Establish the requested scope and authority below
before changing a manifest, applying a plan or restoring a quarantine.

Use `sjskills` to reconcile the exact skill state selected by a project's
committed `sjskills.toml` or by this machine's global selection. The tool owns
verified placement, provenance, quarantine, and restore; it does not publish
source changes or perform ad hoc catalog installs.

Manage only the selected global or project `.agents/skills` and
`.claude/skills` roots. Leave unrelated unowned project skills in place.
Quarantine former managed copies and unprotected global extras when safe.
Built-in skills, plugin caches,
legacy Pi copies, and Claude's own `~/.claude/skills/synced` and
`~/.claude/skills/.trash` are outside this boundary. If a plan would quarantine
`synced` or is blocked by `.trash`, the installed `sjskills` predates that
exception: stop the global scope and report that it needs an update.

Previously managed desired copies with local edits are also preserved in
quarantine, then replaced with verified published content. Plans report these
as updates with reason `local-modification`. This requires trusted provenance
for the same source and a verifiable current tree. Restoring edited bytes
grants no ownership.
A source the registry declares renamed (its `formerIdentities`) counts as the
same source: identical copies show as `unchanged` with reason
`former-source-identity`, and apply re-records their provenance under the
current identity.

Keep these sources of intent distinct:

1. A source repository's local catalog is editable but not yet published.
2. The registry published on the source repository's `main` identifies the
   remote content reconciliation can consume. `sjskills` reads it at run time
   and installs that repository's skills from the same commit.
3. A project's committed `sjskills.toml` selects project profiles and direct
   declarations.
4. The registry defines one fixed, machine-independent global baseline.
5. The optional `~/.config/sjskills/local.toml` adds registry profiles to that
   baseline on this machine and records local exceptions.

Prefer `sjskills` on `PATH`. In the tool's source repository, use
`bin/sjskills` when the command is not installed. Do not install the command or
change `PATH` unless the user asks.

Read [status inspection](references/status.md) for status commands, freshness,
advisories, and JSON interpretation. Read
[project selections](references/project-selection.md) when creating or changing
profiles or direct declarations, or resolving authenticated-source requirements.
Neither status nor configuration alone authorizes reconciliation.

## Classify the request

- **Sync configured state:** An unqualified request to sync or reconcile with
  this skill authorizes both the global selection and the current project's
  committed `sjskills.toml`, when present. Honor an explicit project-only,
  global-only, machine, or preservation limit. If no project manifest exists,
  reconcile only global skills and report that the project is unconfigured;
  do not initialize it or infer profiles from installed copies.
- **Sync all machines:** Include each global selection and every configured project
  under each machine's trusted roots. Follow [all-project sync](#sync-all-projects).
  A narrower request stays narrow. Never infer a project from installed files.
- **Explain or inspect:** Use `status` for both scopes, `profiles` for available
  selections, or `plan` / `plan --global` for a full selected-scope review. These
  preserve managed roots but may fetch expected content temporarily. A bare
  invocation without an action defaults to status inspection.
- **Configure global profiles:** Follow [global selection](#global-selection)
  when the user wants a profile in all current and future projects on a
  machine. Configuration alone does not authorize apply.
- **Configure a project:** Create or edit `sjskills.toml` when the user asks to
  adopt managed project skills or change the selection. Use selected profiles,
  direct declarations, or both using the project-selection reference. Preserve unrelated entries;
  configuration alone does not authorize apply or global changes.
- **Reconcile a project:** Review `plan`, run `apply` only when the user asked
  to install, bootstrap, reconcile, or sync the project, then run `plan` again.
- **Recover project state:** Restore only the exact quarantine identifier the
  user named, and only after confirming every modeled destination is absent.
- **Global reconciliation or restore:** Read
  [references/global-rollout.md](references/global-rollout.md) before global
  mutation. A sync request supplies reconciliation authority; prepare and review
  the required evidence yourself instead of asking the user to approve hashes.
  Restore still requires a request identifying the quarantine.

Use the ordinary Skills CLI workflow to discover source skill names or perform
requested ad hoc installs. Never pass `--all` there: it also selects every agent
and can recreate shared `~/.agents/skills` installs. For a project managed by `sjskills`, record external
skills in `[[direct]]` and reconcile through `sjskills`. A skill the project
develops in its own tree is also a `[[direct]]` entry with a local path source;
never copy or symlink it into a managed root by hand. Use the repository's
plugin workflow for Codex plugins. Local catalog validation and publication are
not reconciliation.

## Use configured authority

For an authorized sync, prefer the baseline and machine-selected global
profiles, then project profiles, then remaining direct entries. Review
`profile-shadowed` and `direct-shadowed` warnings.
The CLI ignores duplicates without editing manifests or fetching displaced
sources. Verify the global copy for the same host before quarantining a
project shadow. A project-only request can check global state read-only.

Apply verified managed updates and preserve local edits in quarantine.
At centrally selected paths, also quarantine a verifiable unowned directory
or readable unowned top-level link before installing the verified copy.
Move only the link. Even identical bytes grant no ownership. Inspect
`override-unmanaged` and `override-extra-symlink` in ordinary plans.
Keep unrelated project skills and recorded exceptions active.

Summarize the reviewed operations before applying, without requiring another
user turn. Use `--yes` for an already-authorized apply unless the user requests
an interactive checkpoint. A flag or plan artifact does not create authority.

Honor an explicit request to keep local edits active or preserve particular
paths: stop the affected scope if its plan would replace or quarantine them.
Ordinary sync already authorizes preserving local edits in quarantine before
replacement; no override flag or additional confirmation is needed.

### Local exceptions and override

Look for “Central skills already take precedence” in `sjskills plan --help`.
On older builds review the actual plans. A sync covers a matching
`--override` plan limited to verified central conflicts if the binary
supports it. Never apply a legacy plan that would also remove unrelated
project skills, ignore exceptions or retire a shadow before verification.
Use a compatible verified build where authorized. Otherwise identify the
affected scope and required upgrade.

For a requested persistent project exception use the top-level `preserve`
list in [project selections](references/project-selection.md). Verify a
`project-preserved` warning and no operations for each name. Never introduce
an exception simply to make a failing plan pass.

When asked to keep an unmanaged global skill on this machine, add its exact
placement to `~/.config/sjskills/local.toml`. Preserve other entries. For
example, to exclude a local tool from both apps, use

```toml
[[preserve]]
name = "my-local-tool"
targets = [".agents", ".claude"]
```

Verify a `global-protected` warning per target and no operations on those
paths. This neither creates missing skills nor changes the registry or project
manifest. Selected global placements and trusted installation records cannot
be excluded. Configuration alone does not authorize a sync.

Beyond central conflicts, require explicit authority for replacing unowned
direct-only copies or quarantining unrelated links. For that one run add
`--override` to plan and apply, including the reviewed global artifact.
If it broadens the request, stop that scope. Report every quarantine ID
and verify with a normal plan.

Stop on remaining blockers, including source mismatch, unsafe boundaries,
untrusted provenance or failed materialization. Never adopt a copy or
manually replace roots. Complete any independent unblocked scope unless the
user required an all-or-nothing result.

## Sync all projects

For each requested machine, pass any worker the full configured scope,
central precedence, exceptions, existing approval and limits, published
revision, required checks and recovery reporting. Never narrow an all-machine
sync to the newly published skill. Keep one writer per destination.

For all-project sync with sjskills 1.9.0 or newer, review
`sjskills sync --all --dry-run --json` using the trusted roots in
`~/.config/sjskills/roots.txt` or repeated absolute `--root` overrides.
This includes nested manifests even outside Git. Check the discovered scope
and any local manifest edits against the request before proceeding.
Use the global rollout procedure for global changes, passing its two
approval flags to `sjskills sync --all --yes --json` with the same roots.
Review each scope in `sync.scopes`, including failures, quarantine IDs and
verification. Compare the results with the original machine and project
list, including undiscovered or offline destinations. The initiating owner
checks every exception, completes independent scopes and retries recoverable
failures after fresh review. Reuse applicable approval. Never bypass a
rejection, skip a selected source or retry an uncertain transaction blindly.
Report any unresolved destination with its specific blocker and next step.
An ordinary single-project request keeps the project workflow.

## Project workflow

1. Resolve the command and project root. If no `sjskills.toml` exists, stop
   unless the user requested adoption or initialization. Treat a
   `manifest-outside-repository` warning the same way: the manifest belongs to
   a parent folder, and neither app loads its skills in this repository.
2. For a new manifest with profiles, run `sjskills profiles`, use the user's
   selected profiles, and run `sjskills init <profile> ...`; then add requested
   direct declarations. For direct-only adoption or an existing manifest, use
   the project-selection reference. Do not infer profiles from installed
   copies or overwrite an existing manifest with `init`.
3. Read the manifest and run `sjskills plan`. Summarize installs, updates,
   quarantines, unchanged placements, manual or workflow-managed entries,
   warnings, and blocks.
   Distinguish desired-state drift or conflict from a failed command, network
   request, or materialization; an operational failure is not a valid plan.
4. Review `local-modification` updates as preservation-and-replacement operations,
   including when the current tree already matches the published tree but
   differs from its recorded installation. Placements listed as `unchanged`
   with reason `former-source-identity` still need `apply` to rewrite their
   provenance; no bytes change. Stop before apply for any remaining blocked operation or failed materialization.
5. For authorized project reconciliation, run `sjskills apply --yes` after the
   plan passes review. Honor any explicit request to stop at a preview or keep
   interactive confirmation.
6. Run `sjskills plan` again. Do not claim exact state while changes or blocks
   remain. Retain every reported quarantine identifier through a normal work
   cycle.

When intended content or the registry changed, reconciliation can only
consume the published remote content. Do not apply a local-only change; a
registry change needs no new `sjskills` release once it reaches `main`. The
exception is a project `[[direct]]` entry with a local path source, which
installs the working tree's current content.
If publication is requested, follow the source repository's instructions for
validation, review, commit, and publication; those mechanics are outside this
skill. Before reconciling, verify that the commit named by the plan's
`registry` evidence contains each intended registry entry and skill tree. A
local or feature-branch commit is insufficient.

## Restore

Treat restore as a separate mutation. Require the user to name the quarantine
identifier, inspect its current state, and confirm that all destinations are
absent. Run:

```text
sjskills restore <quarantine-id>
```

Do not move, delete, or overwrite active destinations to make restore succeed.
If content or provenance changed, preserve both sides and report the conflict.
Restore does not grant ownership to unknown or locally modified copies. An
edited backup replaces the new installation's provenance with no ownership
record. Run `sjskills plan` afterward and report how the next sync would
treat each restored path.

## Global selection

Use `sjskills profiles` to check the requested names and access. Confirm
`sjskills plan --help` mentions `local.toml`. If the executable lacks support,
report that it needs an upgrade before configuring or syncing global profiles.
Never use an older binary that could remove them as extras.

For example, to select `dev` for Codex and Claude Code across projects on
one machine, put this at the top of `~/.config/sjskills/local.toml`, before
any `[[preserve]]` tables.

```toml
profiles = ["dev"]
```

Edit only the requested names. Keep a single sorted, unique list and preserve
other settings. Use a regular file under real directories. Do not infer
profiles, add direct sources, edit the central baseline or create a parent
manifest. Without a list, only the baseline applies. Verify
`plan.desired.globalProfiles` and registry targets in the global JSON plan.
The home copies cover future and independent Git repositories without
manifests. A running session may need a restart to discover them.

For removal, delete only the requested names from the list. Review the
proposed global quarantines. If project sync is also authorized, reconcile
projects still selecting those profiles first to avoid an availability gap.
Leave the manifests intact. For a global-only request, report the effect
on project copies and keep the scope global.

An inspection request runs only `sjskills plan --global`. An authorized
sync follows [global rollout](references/global-rollout.md).

The `--approved-plan` and `--approved-plan-sha256` flags bind global apply to
the agent-reviewed evidence. Their names do not require a separate human
approval ceremony: create the artifact, inspect every operation and warning,
compute its digest, and use the same verified executable through apply and the
final plan. A sync request covers this work; an audit, repository validation,
or unrelated setup request does not. Restore remains a separate request.

## Completion

Report:

- project or global scope and whether work was read-only or mutating;
- the selected profiles or direct manifest declarations when relevant;
- plan and final-plan results, including remaining extras, blocks, and
  out-of-scope legacy state;
- published-ref evidence when remote-backed local changes were involved;
- every quarantine identifier retained or restored; and
- any mutation still awaiting explicit authority.

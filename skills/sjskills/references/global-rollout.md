# Global reconciliation

Read this reference for global apply or restore. Planning alone does not need
this procedure. Use the entry point's request classification to resolve scope.

## Authority and evidence

A request to sync configured state or reconcile global skills
supplies authority for reconciliation on the requested machine. The agent owns
plan review and evidence preparation; do not require the user to approve a
machine/commit/hash/count packet or repeat an already-applicable request.
Inspection and repository validation remain read-only. A restore request must
identify its quarantine and does not authorize overwriting active destinations.

Retain the machine identity, executable version or published build commit,
executable SHA-256, complete before/after JSON plans, reviewed plan SHA-256, and
reported quarantine identifiers through a normal work cycle. These are
execution evidence, not extra user decisions.

Explicit `status` reports and automatic project/global notices are advisory.
Status JSON cannot serve as a reviewed plan. Review the global plan's operations
and evidence even when status reports no drift or notices are silent. Preserve the full JSON artifact when
hashing it: its digest includes `advisories`, although the fresh-plan semantic
comparison excludes that field. `--no-status-check` may suppress ancillary checks
without weakening the explicit plan or apply verification.

## Prepare and review

Use one verified installed executable for plan, apply, and final inspection.
If the command is a wrapper that rebuilds on every invocation, build one binary
from a dedicated clean checkout of the intended published commit and reuse that
file. Do not install a new command or change PATH to perform reconciliation.

Compare the baseline and `plan.desired.globalProfiles` with the requested
scope and this machine's `~/.config/sjskills/local.toml`. An omitted list
means baseline only. A request limited to the baseline does not authorize
changes to extra profiles. Never hide selections to narrow a plan. If
the selection changes after review, prepare new evidence.

Check that every configured local exception appears as a `global-protected`
warning with no placement operation. Ordinary sync covers verified unowned
global skill conflicts. Add `--override` to both plan and apply only for the
authorized cases in the entry point. Review each `override-unmanaged`
replacement and `override-extra-symlink` removal against the requested scope.
Keep the final plan free of the flag.

Create a complete JSON plan:

```text
<reviewed-sjskills> --json plan --global > plan.json
```

Compute SHA-256 values for the executable and `plan.json`. Review every
operation, warning, current-state fact, the `registry` commit and digest,
expected-content hash, and materialization result, including quarantine of undeclared skills regardless of
ownership or local edits and `local-modification` updates that quarantine edited
managed desired copies before replacement. Stop on blocked placements, untrusted
provenance, source mismatches, unsafe filesystem boundaries,
unverifiable extras, or placement operations outside the two managed skill
roots. Honor preservation limits in the user's request even if strict sync
would otherwise quarantine those entries.

## Apply and verify

Before mutation, verify the executable and artifact still match the reviewed
hashes. Apply uses the complete reviewed artifact, reloads the registry at its
recorded commit even if `main` has moved, and recomputes the plan before
mutation; `--yes` only skips the redundant interactive prompt. A plan without
`registry` commit evidence, from an older release, must be recreated:

```text
<reviewed-sjskills> apply --global --yes \
  --approved-plan plan.json \
  --approved-plan-sha256 <reviewed-sha256>
<reviewed-sjskills> --json plan --global > plan.after.json
```

Omit `--yes` when the user requested an interactive checkpoint. Do not substitute
a rebuilding wrapper, direct Skills CLI installs, `--all`, or manual root copies.

Success requires the final plan to contain no install, update, quarantine, or
blocked operation. Retain the evidence and every reported quarantine identifier.
Built-in skills, plugin caches, vendor metadata, backups outside managed roots,
legacy Pi copies, `~/.claude/skills/synced`, and `~/.claude/skills/.trash`
remain outside this reconciliation.

## Drift and recovery

An evidence mismatch prevents mutation; it does not erase the user's task
request. Inspect fresh evidence and prepare a new reviewed artifact when the
changes remain within the configured scope and authority. Stop on repeated
drift, conflict, recovery-required state, or partial failure instead of retrying
blindly. Never weaken provenance or filesystem checks to force completion.

For an explicitly requested restore, inspect the named quarantine and verify
that every modeled destination is absent, then run:

```text
<reviewed-sjskills> restore --global <quarantine-id> --yes
```

Use the user's interactive preference when supplied. Moving an active
replacement aside is a separate mutation needing its own applicable authority;
do not infer it from sync or restore. Run a final plan and report any resulting
drift, including restored entries outside the current global selection.

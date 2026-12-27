# Integration Mode

Integrate the requested source behavior into the destination's current structure,
including intentional removals, and verify the intended Git history shape.

[Prepare](#establish-the-integration) · [Rebase](#rebase-an-updated-base) ·
[Merge](#preserve-history-and-behavior) · [Verify](#verify-and-finish)

## Establish the integration

Identify the destination, source tip, merge base, whole-branch or partial scope,
and authorized committed or uncommitted endpoint. Useful initial evidence:

```bash
git status --short --branch
git worktree list
git merge-base HEAD <source>
git log --oneline --decorate --left-right --cherry-pick HEAD...<source>
```

Inspect an operation already in progress. Continue a requested merge resolution
when `MERGE_HEAD` matches the intended source; do not start another merge or turn
an existing rebase into one. Resolve an unrelated or ambiguous operation before
mutation. Isolate unrelated uncommitted work without overwriting, staging, or
committing it; ask only when safe separation cannot be established.

For parallel work, confirm the handed-off commit is reachable here and
matches the reviewed change. Account for edits left in the worker's checkout.
Agree on one writer for the destination, including shared plans and generated
files. If the base moved, inspect the intervening changes before choosing
what to reuse. Do not have every worker rebase and race to publish.

Inspect source history and the net diff to account for behavior added, changed,
and removed, including tests, docs, configuration, and follow-up reversals.
Use `git log --reverse --oneline <base>..<source>` and individual commit patches
where the net diff does not establish intent. Keep a concise intent record for
material adaptations, omissions, and decisions; a row for every mechanical
commit is unnecessary. Map renamed or split paths when needed so integration
does not resurrect obsolete files.

## Rebase an updated base

For a requested rebase the feature branch receives the updated base.
Verify the branch, upstream, old tip and fork point. Use an immutable
upstream SHA and confirm the replay range before starting. For a rebase
already underway, use `git status` and `git rebase --show-current-patch` to
check the operation and current conflict. Never start a second operation.
If only conflict resolution was requested, stop at that endpoint.

Start a new authorized rebase with `git rebase <upstream>` on the feature
branch when the replay range matches the request. Preserve intentional merge
topology where required. Resolve conflicts using both branches' intent,
stage only the resolutions and use `git rebase --continue` when authorized.
Do not skip commits or force-push by default.

Use the behavior and validation checks below. Skip merge-only commands,
`MERGE_HEAD` checks and the merge commit step. After completion verify the
upstream is an ancestor of the new tip and compare the replayed changes with
`git range-diff <fork>..<old-tip> <upstream>..HEAD`. Inspect merges separately.
Report the old and new tips and account for any dropped or changed patches.

## Preserve history and behavior

For a new whole-branch merge, default to
`git merge --no-commit --no-ff <source>`. Treat the merge as a draft until
conflicts, residual differences, and validation are resolved. If the source is
already an ancestor of `HEAD`, verify the requested behavior and report that no
new merge is needed. Otherwise, for a new or resumed merge, require `MERGE_HEAD`
to match the intended source tip before editing conflicts or committing.

Use a manual transplant only for authorized partial adoption or intentionally
non-convergent history; explain the choice. Broad unrelated source history may
justify proposing a transplant, but does not itself authorize replacing an
intended whole-branch merge with cherry-picks, copied patches, squash, or an
ordinary independent commit.

Preserve source behavior and intentional deletions in the destination's current
architecture. Preserve destination behavior unless the source intentionally
changes it. Resolve duplicate paths and owners introduced by the integration.
Use evidence and delegated judgment for routine adaptations; ask about unresolved
product or compatibility choices. Record reasons for intentionally rejected
source behavior; keeping behavior the source deliberately removed requires the
user's approval.

## Verify and finish

Compare the result with the source, focusing on meaningful residual differences:

```bash
git diff --stat <source>
git diff --name-status <source>
git diff <source> -- <relevant-or-mapped-files>
```

Account for each material difference as preserved destination structure, source
behavior adapted elsewhere, an intentional rejection, or an omission to fix.
Check removed names, labels, fields, helpers, tests, and distinctive strings with
targeted searches where they can reveal missed deletions. Exact patch equality
is not required when behavior has moved into the destination's structure.

Run required checks on the combined result. Confirm that scripts, fixtures,
build output and any running service use this result, including uncommitted
resolutions. Check changes to expected results against the original requirements.
Reuse valid evidence and retest affected interactions. If the destination moves before
delivery, reassess what changed and which checks it invalidates.
Separate pre-existing failures from integration failures and resolve
actionable review findings. Do not declare integration complete with unaccounted
source behavior or meaningful residual differences.

When committing is authorized, stage only integration changes and inspect the
full index before committing. Unrelated staged work must be isolated with the
user's authority, not silently unstaged or included. Preserve explicitly
uncommitted and conflict-resolution-only endpoints; publish only when authorized.

For an uncommitted whole-branch merge, report ancestry convergence as pending and
verify `MERGE_HEAD`. After committing a whole-branch merge, verify
`git merge-base --is-ancestor <source> HEAD`. For an authorized transplant, report
adopted behavior without requiring ancestry.

Report source, destination, merge base, method, material adaptations or rejections,
deletion and residual-difference evidence, validation, and the resulting commit
or uncommitted state. Include detailed intent records only where they explain
the result or an unresolved decision.

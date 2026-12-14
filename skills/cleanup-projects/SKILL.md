---
name: cleanup-projects
description: "Reclaim disk space in a folder of local code projects by deleting regenerable build and dependency output and retiring projects recoverable from their remotes. Explicit invocation only; excludes Git branch cleanup and Windows system cleanup."
disable-model-invocation: true
---

# Cleanup Projects

Reclaim storage under a projects root, the folder holding many repositories
(the one the user names, else the parent of the current project), without
losing work that exists only on this machine. Regenerable output is routine;
removing a project is a decision made from Git evidence.

## Inventory

1. Record the drive's exact free space (`df -m` on the root, or
   `Get-PSDrive` on Windows).
2. Run `scripts/inventory.sh <root>` from this skill with bash. It is
   read-only and needs bash, Git, and find. On Windows use Git Bash; from
   PowerShell, plain `bash` may resolve to WSL instead. It prints tab-separated
   `ARTIFACT`, `PROJECT`, and `LOOSE` rows; its header comment defines the
   columns and states. It took from 1.5 to over 8 minutes for about 80 projects
   on Windows, depending on disk load, so run it in the background.
3. Add `--sizes` only when sizes will change a decision or the report. Do not
   recursively measure the whole root, which is far slower; measure the space
   freed by the drive's free-space change instead.

## Delete regenerable output

A request to clean build artifacts or packages authorizes deleting the script's
non-`review:` `ARTIFACT` rows without asking per item.

- Trust the script's verification: a `target` counts only with Cargo markers,
  a venv only with `pyvenv.cfg`, `bin`/`obj` only beside a .NET project file.
- Leave `review:` rows. Rollback and backup folders are preserved copies even
  though they contain `node_modules`; deploy output such as `.vercel` may be
  what a deployment was built from. Mention them in the report.
- Do not delete `dist`, `build`, `out`, `bin`, or `vendor` by name alone; in
  some projects they are source or vendored code. Include one only when
  `git check-ignore` confirms it is ignored and the project's build produces it.
- Apply the same checks to artifacts in agent worktrees under the requested
  root. Keep worktrees outside that root out of scope. Removing a worktree
  itself is a project decision.
- Recheck each absolute path against the inventory and intended root just
  before removal. Skip paths that escape the root, including through linked
  ancestors. Use one shell for path checks and deletion. On Windows, use
  native literal paths in PowerShell or stay in Git Bash throughout. Never
  follow links or junctions into source folders. Report failures and locked
  paths without taking ownership, changing ACLs or killing processes.

## Decide on projects

Judge each `PROJECT` row by what deletion would lose, not by name or age.
Only `clean-pushed` means nothing local was found; every other state names
what to inspect.

- `real_changes` excludes line-ending churn; raw `git status` counts on
  Windows clones are often hundreds of CRLF-only entries.
- `untracked` and `ignored_other` count files only the folder holds. List
  them before proposing deletion: ignored `input/`, `outputs/`, `testdata/`,
  `.env`, or local settings are often the only copy of real data.
- `unpushed` counts commits reachable from any branch, tag, HEAD, or worktree
  but from no qualifying off-machine remote's tracking refs.
- `has-worktrees`: deleting the main repository breaks its linked worktrees;
  inspect each. `has-submodules`: check each submodule the same way.
  `contains-repos`: inventory that folder as its own root. `local-remote`: no
  remote can be verified live: each is a local path or set to `skipFetchAll`
  or `skipDefaultUpdate`, or any remote has a non-default fetch refspec
  (such as a single-branch clone) or a name nested in another's. `bare`:
  other clones may push here.
  `unknown`: Git failed, so treat it as local-only work.
- A third-party remote is re-clonable; local edits to it still count.
- Exclude active projects: the current working directory, recent commits or
  edits, worktrees in use, and anything the user is working on now.

Act in tiers:

1. **Recoverable**: `clean-pushed` and inactive. The row is judged from
   local remote-tracking refs and a scan that may be minutes old, so
   immediately before deleting each one, run `git fetch --prune <remote>`
   for every name `git remote` lists and require each to succeed (an
   explicit fetch, unlike `--all`, honors no skip settings), then rerun the
   inventory with `--only <project>` and require `clean-pushed` again. That
   catches a
   deleted remote or remote branch and files written since the scan;
   otherwise leave the project and list it for the user. A request to remove
   old pushed projects authorizes these once verified; present the list with
   total size in one confirmation when inactivity is inferred rather than
   stated.
2. **Local-only work**: every other state, plus `LOOSE` files such as backup
   bundles. Delete only with an item-specific yes. Ask in grouped multi-select
   questions by size, each option naming what would be lost (commit count,
   edited or ignored files, last activity). State that deletion is
   unrecoverable; offer pushing or archiving when the work looks worth keeping.
3. **Active**: skip and name in the report.

## Verify and report

Confirm each deleted path is absent, then read free space again. Report the
observed change as the drive's delta: other processes write too, and free space
once fell by 33 GB from unrelated activity between two cleanup rounds. Do not
attribute unexplained changes to the cleanup.

Report removed counts by kind and project, failures, `review:` and tier 2 items
left with their reasons, and anything still awaiting the user's decision.

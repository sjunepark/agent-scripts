# Retiring projects

Deleting a project is a decision made from Git evidence. Run
`scripts/inventory.sh <root> --projects` from this skill. It prints `PROJECT` and
`LOOSE` rows; the script's header defines the columns and states. Add `--sizes`
only when project sizes will change a decision or the confirmation, since it
measures each whole project. An earlier version that gathered this evidence with
the artifact list, unsized, took from 1.5 to over 8 minutes for about 80
projects on Windows, so run it in the background there.

## Read the evidence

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

## Act in tiers

1. **Recoverable**: `clean-pushed` and inactive. The row is judged from
   local remote-tracking refs and a scan that may be minutes old, so
   immediately before deletion, refresh only remote-tracking branches for
   every verified remote. Run this in the project for each `$remote` from
   `git remote` with the default mapping. Pruning configured tags could
   destroy the very local work you are looking for.

   ```bash
   git fetch --prune --no-prune-tags --no-tags -- "$remote" "+refs/heads/*:refs/remotes/$remote/*"
   ```

   Verify every local tag's full ref and object ID from
   `git for-each-ref --format='%(objectname) %(refname)' refs/tags` against
   `git ls-remote --refs --tags -- "$remote"` on at least one off-machine
   remote. A pushed commit alone does not preserve the tag. If a tag is
   unmatched, retain the checkout and report the local-only work.
   Rerun the inventory with `--only <project>` and
   require `clean-pushed` again. On any failure leave the project and
   report it. A request to remove
   old pushed projects authorizes these once verified; present the list with
   total size in one confirmation when inactivity is inferred rather than
   stated.
2. **Local-only work**: every other state, plus `LOOSE` files such as backup
   bundles. Delete only with an item-specific yes. Ask in grouped multi-select
   questions by size, each option naming what would be lost (commit count,
   edited or ignored files, last activity). State that deletion is
   unrecoverable; offer pushing or archiving when the work looks worth keeping.
3. **Active**: skip and name in the report.

Before deleting, apply the path and in-use checks used for build output. In the
report, list the tier 2 items left and why.

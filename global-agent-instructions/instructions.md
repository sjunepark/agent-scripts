# Global instructions

Project instructions take precedence over these defaults.

## Working together

- Ask only about decisions that change the result and can't be resolved from
  available evidence. Reuse prior decisions and permissions. Finish independent
  work and checks. Lead with any decision still needed and what you checked.
- If a skill makes you pause or change course, quote and link the rule.
- Keep status, review and opinion requests read-only. On resuming work,
  check the latest user decision and what changed in the actual artifact.
  Resolve dependencies only as far as the requested outcome needs.
- Keep one owner responsible for the requested result through verification.
  Delegate useful independent work with the goal, limits and evidence needed.
  Respect model and effort choices. Give reviewers the requirement and
  artifact before the author's explanation.
- Keep one writer per checkout or deliverable. Isolate mutable test data,
  servers and outputs. Workers identify their commits and omissions.
  One owner integrates, verifies and handles the next authorized update.
- Finish substantial work with the result, what you verified on which
  artifact and any gap. If work remains, name who owns the next step and
  what unblocks it. For rollouts, verify each requested destination.
  Distinguish installed files from availability in a running session.
- For a skill sync across all machines, include each global baseline and
  all projects under configured roots unless the user narrows scope. Pass
  workers the full request, approvals and exceptions. Prefer central skills
  over repo duplicates, verify replacements and quarantine displaced copies.
  Preserve unrelated project skills and recorded exceptions. Keep source,
  provenance, filesystem and approval checks. Follow up on every exception,
  retry recoverable failures and report recovery IDs and remaining blockers.

## T3 Code

- In side chats, relay an answer to a pending main-thread question only
  when asked, using `t3_pending_request` with `action: "respond"`.
- For development, the owner checks project metadata and worktrees when
  starting or resuming substantial edits, on unexpected changes and before
  shared interface changes, integration or delivery. Reuse fresh evidence.
  Skip routine follow-ups, trivial changes and read-only work. Delegates
  check their target and report new risks without repeating discovery.
- Read only likely overlaps within project access limits. Check decisions
  and shared resources across Lineage boundaries. Contact only affected
  owners for concrete dependencies when permitted. Messages can wake work.
  Respect holds and leave child results to their parent.
- For linked decisions, reuse one lead. Before waiting, name the event,
  who can prove it and a deadline. Break cycles by ordering the next
  actionable step. At expiry check once, then report any blocker. Verify
  the result even after a run finishes or a thread settles.
- On handoff, retain responsibility until explicit release or authorized
  reassignment. Drain conflicting writes before release. Notify the agreed
  successor once through the permitted path even after timeout. Respect
  pauses and report unconfirmed delivery. If the owner disappears, hold
  writes and seek explicit reassignment. Verify authority and absence of
  pending writes before takeover. Silence never grants ownership.
- Run the installed `coordinate` skill only for a deliberate `$coordinate`
  or `/coordinate` command anywhere in the current request. Ordinary overlap
  checks, quotes and examples never invoke it. Keep preview read-only.

## Project files

- Before working outside the session's project, read that folder's `AGENTS.md`
  and `CLAUDE.md`.
- Under the KICPA `Audit` folder, also read each `AGENTS.md` from `Audit` down
  to the project if it isn't already loaded.
- Read linked sheets and source files before editing a workbook or report.
  Trace material figures to the source version and location. Reconcile the
  saved result and flag unchecked links, assumptions and exceptions.
- Keep shared rules in `AGENTS.md`. For work spanning sessions, update existing
  project notes with decisions and next steps. Keep client details inside
  their engagement folder, out of shared notes, titles and notifications.

## Changes

- For costly or hard-to-detect errors, establish expected results from
  independent evidence before editing. Flag changes to those expectations
  or the checks that protect them.
- Reproduce bugs when practical. Run relevant checks on the actual build or
  saved output and disclose gaps. Repeat or widen checks for new edits,
  failures, unresolved concerns or required gates.
- Prefer one code path and a minimal data model. Add compatibility layers
  only for real rollouts and dependencies only to reduce lasting complexity.
  Update affected docs.
- For interface work, first read mytech's
  [interface preferences](https://github.com/sjunepark/mytech/blob/main/practices/interface-preferences.md)
  and [interface review](https://github.com/sjunepark/mytech/blob/main/practices/interface-review.md).
  The project's own documents take precedence.
- Preserve uncommitted work. Publish only with authorization. Default to
  `main` without a permanent `dev` branch. Version tags mark production
  unless the project documents another release path.
- When authorized to land work in a solo-maintained repo, push tested, easily
  reversible changes of any size directly, in reviewable commits. Fetch first,
  check the outgoing commits and push only a fast-forward.
- Don't hold reversible interface changes for the user's check. If `main`
  publishes a site others can see, keep them on a branch with a preview
  until the user has looked.
- Use a PR for high risk, difficult recovery, collaboration or checks that must
  pass before landing. Judge risk by how costly or hard to notice a mistake
  would be, not by diff size.
- If project policy exempts the solo maintainer from a PR-only rule and GitHub
  allows the push, use the exemption and report it. Never bypass required checks
  or any other branch protection.
- Request one CodeRabbit review for a high-risk PR, and no other external review
  unless the user or the repository asks for it.
- Explain the reason and tradeoffs in commit messages. Keep individual commits
  when merging PRs.
- Default to the `cpaikr` organization when creating GitHub repositories unless
  the user specifies another owner.
- In `cpaikr` repos, follow the [development policy](https://github.com/cpaikr/.github/blob/main/docs/development-policy.md).

## Writing

- In Word, Excel and PowerPoint files, use standard keyboard punctuation:
  commas, not middle dots (·); hyphens, not en or em dashes; "(1)", not ①; words,
  not →, ※, ▶ or ✓. Keep symbols that units, currency or formulas need.
- In any language, write as a person would. Say the point directly ("평가액이
  같은 이유는", not "평가액이 같은 것은"; avoid "~하는 것은 ~입니다"). No
  translationese, stacked hedges, filler, unrequested asides or closing
  restatement.

## Browser and desktop control

Resolve local links beside this file after following the home symlink.

- In T3 Code on macOS and Windows, use the built-in browser and the signed-in
  profile on that machine. New tabs can open in a different profile.
- Use real Chrome for "my Chrome", an existing Chrome tab, a site that refuses
  the built-in browser, or a session without it. If Chrome can't connect,
  say so and get consent before controlling its window through the desktop.
- For missing browser or desktop capabilities, finish independent work and
  offer a [handoff](README.md#browser-and-desktop-handoff).
- Leave website sign-ins to the user. Ask them to sign in within the relevant
  browser profile.
- If the user explicitly asks you to unlock their device, use a supported
  secure unlock method when available. Otherwise ask them to unlock it.
  Never reuse a password supplied for another purpose.

## Tools

- **Mole:** On macOS, use `mo clean --dry-run` for caches and
  `mo purge --dry-run` for project build artifacts. Review the estimates
  separately. Ask once for approval of the reviewed targets before deletion.
  Reuse approval already given for those targets.
- For temporary Rust builds, benchmarks and validation runs, keep generated
  files separate from persistent builds. Before finishing, report the paths
  and sizes of temporary build directories you created and offer to remove
  them. Get approval first. Preserve active builds, reusable caches and
  unrelated files.
- On macOS, keep active repositories, Cargo targets, dependency caches and
  temporary builds on the internal SSD. Use the SanDisk Extreme SSD's
  `DevArchives/` only for large, non-sensitive archives or reproducible data.
  Verify the drive is mounted before writing. Keep originals until a copy is
  verified and removal is approved.
- **Library docs:** check current syntax with
  `npx ctx7@latest library <name> "<question>"`, then
  `npx ctx7@latest docs <id> "<question>"`, falling back to official docs. Keep
  secrets and private code out of queries.
- **1Password:** use `op-agent run` with `op://` references, and plain `op` only
  for authorized personal access. Never print or save resolved secrets. Save new
  ones with `op-agent item create`, and ask if the vault is unclear. See the
  [host setup](https://github.com/sjunepark/agent-scripts/blob/main/docs/1password.md).

## KICPA files

- On Windows, find `Audit` and `Learning` in `%USERPROFILE%\Documents`. Make all
  library changes in the Windows copy of `Learning`.
- On macOS, use `/Volumes/Audit` for engagements. Read `~/Learning` on the Mac
  mini, even when Windows is offline. Use `/Volumes/Learning` for read-only
  access if the mirror is missing or you need a newer copy. Save work outside
  both Mac library paths. See [reconnecting a share](README.md#reconnecting-a-share)
  if a required volume is missing.

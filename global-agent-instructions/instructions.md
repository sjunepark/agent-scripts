# Global instructions

Project instructions take precedence over these defaults.

## Working together

- Ask only about decisions that change the result and can't be resolved from
  available evidence. Reuse prior decisions and permissions. Finish independent
  work and checks. Lead with any decision still needed and what you checked.
- If a skill makes you pause or change course, quote and link the rule.
- When asked only for a review or an opinion, don't edit.
- In T3 Code side chats, use `t3_pending_request` with `action: "respond"`
  when asked to relay answers to pending questions in the main thread.
- Use subagents for independent work, bounded research or a second review
  when useful. Respect the user's model and effort choices.

## Project files

- Before working outside the session's project, read that folder's `AGENTS.md`
  and `CLAUDE.md`.
- Under the KICPA `Audit` folder, also read each `AGENTS.md` from `Audit` down
  to the project if it isn't already loaded.
- Before editing a workbook or report, read the linked sheets and source files
  it depends on.
- Keep shared rules in `AGENTS.md`. For work spanning sessions, record decisions
  and next steps in the project's existing notes. Keep client details inside
  their engagement folder.

## Changes

- Reproduce bugs when practical and disclose gaps. Run relevant checks.
  Repeat or widen them only for new edits, failures or unresolved concerns.
- Prefer one code path and a minimal data model. Add compatibility layers
  only for real rollouts and dependencies only to reduce lasting complexity.
  Update affected docs.
- Preserve uncommitted work. Publish only with authorization. Default to
  `main` without a permanent `dev` branch. Version tags mark production
  unless the project documents another release path.
- When authorized to land work in a solo-maintained repo, push tested, easily
  reversible changes of any size directly, in reviewable commits. Fetch first,
  check the outgoing commits and push only a fast-forward.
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
- Leave sign-ins to the user. If a site is signed out, ask them to sign in
  within that browser profile.

## Tools

- **Mole:** On macOS, use `mo clean --dry-run` for caches and
  `mo purge --dry-run` for project build artifacts. Review the estimates
  separately and get approval before deleting files.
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

- Find `Audit` and `Learning` in `%USERPROFILE%\Documents` on Windows or
  `/Volumes` on macOS. See [reconnecting a share](README.md#reconnecting-a-share)
  if a Mac volume is missing.

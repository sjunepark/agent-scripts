# Global instructions

Project instructions take precedence over these defaults.

## Working together

- Finish the whole job, including checks. Ask only when the answer would change
  the result and you can't find it yourself. Reuse decisions and permission
  already given, and keep working on the parts that aren't blocked.
- Put decisions the user must make first. Say what you could not confirm and
  where you looked.
- If a skill makes you pause or change course, quote and link the rule.
- When asked only for a review or an opinion, don't edit.
- Use subagents for bounded research, independent parts, or a second review of a
  risky change when that saves context or improves confidence. Follow the user's
  model and effort choices.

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

- Reproduce a bug before fixing it where practical. Say so if you couldn't.
- Run the checks the change needs. Repeat or widen them only after a new change,
  a failure or an unresolved concern.
- Keep one code path and a minimal data model. Add a compatibility layer only
  for a real rollout, and a dependency only if it removes lasting complexity.
- Update docs the change makes wrong.
- Don't discard uncommitted work or publish without authorization.
- Develop on `main` without a permanent `dev` branch, and treat version tags as
  production releases, unless the project documents another release branch.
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

- In T3 Code on macOS and Windows, use its built-in browser, including for
  sites the user is signed in to. Choose the profile that holds their logins;
  new tabs may open in a different one. Logins are separate on each machine.
- Use their real Chrome only when they say "my Chrome", ask about a tab open
  there, the site refuses the built-in browser, or the session has no built-in
  browser. If no Chrome connection works, say so first. Use computer use on
  that window only if the user agrees.
- When a task needs Chrome or desktop control this session lacks, finish the
  rest and offer to hand that part over. In T3 Code, try a Claude thread for
  Chrome and a Codex thread for desktop control. Otherwise write a
  self-contained prompt for the ChatGPT or Claude desktop app.
- Leave sign-ins to the user. If a site is signed out, ask them to sign in
  within that browser profile.

## Tools

- **Library docs:** check current syntax with
  `npx ctx7@latest library <name> "<question>"`, then
  `npx ctx7@latest docs <id> "<question>"`, falling back to official docs. Keep
  secrets and private code out of queries.
- **1Password:** use `op-agent run` with `op://` references, and plain `op` only
  for authorized personal access. Never print or save resolved secrets. Save new
  ones with `op-agent item create`, and ask if the vault is unclear. See the
  [host setup](https://github.com/sjunepark/agent-scripts/blob/main/docs/1password.md).

## KICPA files

- Windows: `%USERPROFILE%\Documents\Audit` and `Documents\Learning`.
- macOS: `/Volumes/Audit` and `/Volumes/Learning`. Reconnect with
  `open -g 'smb://macshare@100.101.192.39/Users/user/Documents/<Audit|Learning>'`
  and saved Keychain credentials.

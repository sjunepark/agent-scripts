# Create or Update a PR

Create a reviewable PR from the intended diff and validation evidence.

## Scope

A request to create or update a PR authorizes the scoped commits and push needed
to publish its intended changes, unless the user limits the task to drafting or
inspection. Preserve unrelated changes. If the intended diff or target base is
materially unclear, validate the candidate diff and prepare the draft before
asking about that boundary. If a PR already exists for the branch, update it
instead of creating a duplicate.

## Review decision

Before creating a PR, inspect `.coderabbit.yaml`, `.coderabbit.yml`, and
`greptile.json` if present. Apply the user's and repository's existing review
policy. Without a more specific policy, request the initial CodeRabbit review
with the `coderabbit-review` label and let configuration or service defaults
govern later reviews. Suppress a review only when the selected policy calls for
it; draft status or incomplete validation alone does not override that policy.
Some controls must be in the initial body or labels, so settle this first.

Do not edit review-bot config just to open a PR unless the user asked for a
config change or no PR-level control achieves the requested behavior; say so
before making such an edit. Do not turn the default policy into a mandatory
choice prompt; ask only about a material gap existing instructions leave open.

## Create

- Use the repository's PR template when present, removing irrelevant prompts.
  State skipped validation plainly.
- Use issue-closing keywords only when the user clearly wants the issue closed
  on merge.
- Use `gh pr create --base <base> --head <branch> --title <title> --body-file <file>`
  so multiline bodies and bot commands are preserved exactly.
- Create a ready-for-review PR by default. Use `--draft` only when the user asks
  for a draft or calls the work WIP, repository instructions require it, or the
  PR is explicitly for early visibility. Incomplete validation alone does not
  justify a draft.
- Add reviewers, labels, assignees, or milestones only when requested or
  established by repository convention.
- Verify with
  `gh pr view --json url,number,title,state,baseRefName,headRefName,isDraft,labels`.
- Post requested bot trigger comments with
  `gh pr comment <number-or-url> --body '<command>'` only after the PR exists.

## Report

Report the PR URL, base/head, draft status, and any reviewer or label
assignments; for a stacked PR, its position, dependency, and integration branch.
State exactly what happened with CodeRabbit, Codex, and Greptile: defaulted,
disabled, opt-in label or body keyword used, manual trigger posted or withheld,
or config change needed but not made.

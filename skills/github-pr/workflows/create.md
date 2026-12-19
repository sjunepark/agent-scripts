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

Honor explicit PR requests, even for work eligible for a direct push.
Before creating or updating a PR, check repository and inherited policy,
including `.coderabbit.yaml`, `.coderabbit.yml` and `greptile.json` when
present. Apply the skill's review policy to the intended diff.

When no review is selected, omit review labels and commands. If CodeRabbit
would otherwise run automatically and policy calls for skipping it, use its
PR-level opt-out. For a selected review, check existing triggers and activity
before requesting it once. Set any required labels or description controls at
creation. Draft status or incomplete validation alone does not change the
review decision.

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

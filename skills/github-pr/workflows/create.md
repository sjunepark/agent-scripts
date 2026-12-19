# Create or Update a PR

Create a reviewable PR from the intended diff and validation evidence.

## Scope

For metadata alone, edit only the requested fields. Preserve existing review
controls unless asked to change them. Verify the update and stop without a
push or new trigger.

If the intended diff or target base is
materially unclear, validate the candidate diff and prepare the draft before
asking about that boundary. If a PR already exists for the branch, update it
instead of creating a duplicate.

## Review decision

Honor explicit PR requests, even for work eligible for a direct push.
Before publishing changes or managing reviews, check local and inherited policy,
including `.coderabbit.yaml`, `.coderabbit.yml` and `greptile.json` when
present. Apply the skill's review policy to the intended diff.

When no review is selected, omit review labels and commands. If CodeRabbit
would otherwise run automatically and policy calls for skipping it, use its
PR-level opt-out. For a selected review, check existing triggers and activity
before requesting it once. Keep risk and timing separate. When drafts are
excluded, defer the opt-in label until ready and report it as pending.
Recheck eligibility on updates and before merging. Do not mark a draft ready
just to trigger a review.

Change bot configuration only when requested. Report any limitation of
PR-level controls. Do not turn the default policy into a mandatory
choice prompt; ask only about a material gap existing instructions leave open.

## Create

- Use the repository's PR template when present, removing irrelevant prompts.
  State skipped validation plainly.
- Use issue-closing keywords only when the user clearly wants the issue closed
  on merge.
- Use `gh pr create --base <base> --head <branch> --title <title> --body-file <file>`
  so multiline bodies and bot commands are preserved exactly.
- Honor explicit draft or ready instructions and repository requirements.
  Otherwise follow the host's default. Pass `--draft` for drafts, including
  work in progress. With no default, open finished work ready for review.
- Add reviewers, labels, assignees, or milestones only when requested or
  established by repository convention.
- Verify with
  `gh pr view --json url,number,title,state,baseRefName,headRefName,isDraft,labels`.
- Post requested bot trigger comments with
  `gh pr comment <number-or-url> --body '<command>'` only after the PR exists.

## Report

Report the PR URL, base/head, draft status, and any reviewer or label
assignments; for a stacked PR, its position, dependency, and integration branch.
Mention requested or deferred reviews, unexpected activity and blockers.
Omit inactive services.

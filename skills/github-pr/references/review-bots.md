# Review Bot Controls

Use after the review decision in the create workflow, or before posting,
withholding, or interpreting a bot trigger. Every trigger comment, opt-in label,
or description keyword spends review quota: add one only for the selected
policy, a user request, or a trusted repository workflow that authorizes it for
this PR. Manual requests are one-time PR-level requests, not per-push
requirements.

## CodeRabbit

- When CodeRabbit is selected and the repository uses the `coderabbit-review`
  label, pass `--label coderabbit-review` during creation or use
  `gh pr edit --add-label coderabbit-review` on an existing PR. Use one
  trigger only. Leave opt-in PRs unlabeled when no review is needed.
- Disable CodeRabbit for one PR by placing `@coderabbitai ignore` in the PR
  description before creation.
- Trigger after creation with `@coderabbitai review` for an incremental review
  or `@coderabbitai full review` for a fresh full review.
- Pause or resume automatic reviews on an open PR with `@coderabbitai pause` or
  `@coderabbitai resume`.
- When auto-review is disabled, opt in with a configured
  `reviews.auto_review.labels` label or the exact
  `reviews.auto_review.description_keyword` in the PR body. Label triggers can
  run even when `reviews.auto_review.enabled` is `false`.
- Honor configured skip signals such as `ignore_title_keywords` or negative
  labels in `reviews.auto_review.labels`. Treat opt-in labels as execution
  controls, not ordinary metadata.
- State: a processing or status message or a pending CodeRabbit check means in
  progress; a completed review, final summary, or concluded check proves
  completion.

## Codex

- Request a review after creation with an `@codex review` comment, optionally
  followed by a focus such as `@codex review for security issues`.
  `@codex security review` requests a Security Review.
- Codex documents no per-PR way to prevent an automatic review: no label, body
  or title keyword, draft exemption, or pause command. Do not invent one or rely
  on draft status. To suppress Codex, post no trigger and report that an
  automatic review may still run.
- Automatic reviews come from **Automatic review** and **Review trigger** in the
  account's personal preferences and the repository's settings at
  `https://chatgpt.com/settings/code-review`. Those span every PR in scope, so
  leave them to the user. `## Code Review Rules` sections in `AGENTS.md` steer
  what Codex reviews, not whether it runs.
- State: only `chatgpt-codex-connector[bot]` or a verified replacement
  establishes Codex reaction state; aggregate counts or other actors do not.
  `eyes` on the PR body or an `@codex review` comment means accepted or in
  progress. `+1` means completed with no findings, even without a review body;
  record target, actor, and timestamp. A Codex-authored review with findings
  also proves completion.

## Greptile

- Trigger a review after creation with a PR comment containing `@greptileai`.
  Draft PRs are skipped by default, but `@greptileai` can trigger a draft review.
- Use configured `labels`, `disabledLabels`, `includeKeywords`,
  `ignoreKeywords`, `includeBranches`, `excludeBranches`, `includeAuthors`, or
  `excludeAuthors` when they already exist.
- To disable automatic review while preserving manual triggers, set
  `"skipReview": "AUTOMATIC"` in `greptile.json` on the PR source branch.
- Greptile reads `greptile.json` from the PR source branch, so a branch-local
  change affects the PR being opened. With `triggerOnUpdates: true` it reviews
  each new commit; otherwise it reviews the initial PR by default.

## Failures

An explicit failure, such as a Codex summary reporting a failed review, ends
that service's wait and is not an active review. Report it, do not retrigger,
and continue with the existing feedback.

---
name: github-pr
description: "Create and update GitHub PRs, address their review feedback, and land PR stacks with CodeRabbit, Codex, or Greptile review controls. Use when asked to open, raise, or submit a PR, change a PR's base, title, or body, address, fix, or reply to review comments or bot findings, run monthly dependency PR maintenance, merge a PR, or land a PR stack."
---

# GitHub PR

Carry a GitHub PR from creation through review feedback and, when authorized,
landing. Use the host's PR, check and watch tools when available and follow
its transport rules. The `gh` commands in these workflows are examples for
missing operations where the host permits an authenticated CLI. Never
substitute a less restrictive operation for a required check.

## Choose the route

Read only the routes the request needs:

- [Create or update](workflows/create.md) when opening a PR or changing an
  existing PR's base, title, body, labels, or review controls.
- [Address feedback](workflows/address-feedback.md) when handling review
  comments, requested changes or bot findings, and before an authorized merge.
  Read [Review bots](references/review-bots.md) for the state signals its
  required-review check depends on. If the host lacks feedback details and
  permits `gh`, use `scripts/collect_pr_feedback.py` with Python 3.
- [Monthly dependency maintenance](workflows/dependencies.md) for a sweep of
  Renovate and Dependabot PRs. Use the feedback and review-bot routes before
  each authorized merge.
- [Stacked PRs](workflows/stacks.md) when building a stack, addressing feedback
  across one, or landing one; read it together with the create or feedback
  route for the per-PR work and with the review-bot reference.
- [Review bots](references/review-bots.md) when choosing, applying, posting, or
  withholding CodeRabbit, Codex, or Greptile controls, or when classifying
  whether a bot review is in progress, complete, or failed.

## Authority

A fresh review is a read-only assessment. For an inspection, draft reply or
metadata-only request, stay within the requested action. Creating or updating
a PR authorizes scoped commits and a push needed to publish its intended
changes. Addressing feedback authorizes fixes, pushes and replies on that PR.
Retargeting, history rewrites and merging need separate authority. Landing
a stack needs an explicit request, and promoting an integration branch
to the default branch is a separate request. Before each authorized merge,
confirm required reviews, feedback handling, approvals and checks. Use the
repository's merge method and require the server to match the reviewed SHA
(e.g. `expectedHeadSha` or `gh pr merge --match-head-commit <verified-sha>`).
If no permitted tool can enforce that condition, leave the merge pending.
If the tip moves, reassess the changed diff and checks. Preserve unrelated work.

## Review policy

Follow the user's instructions and repository requirements. For a PR targeting
`cpaikr`, apply the [organization policy](https://github.com/cpaikr/.github/blob/main/docs/development-policy.md)
with the target project's specific rules.

By default request CodeRabbit once for high-risk changes only. Consider the
cost of failure and how hard errors are to detect or undo, including silent
calculation errors, data loss, security regressions, broken public contracts
and unsafe releases.
A PR required for CI alone needs no external reviewer.

Apply this decision to each PR, including each slice of a stack. Request Codex
or another service only when explicitly asked or required by the repository.
Handle automatic reviews. Count a prior trigger, active review or completed
review toward the one request per service. Never retrigger for a new push
alone.

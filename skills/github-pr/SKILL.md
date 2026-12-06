---
name: github-pr
description: "Create and update GitHub PRs, address their review feedback, and land PR stacks with gh and CodeRabbit, Codex, or Greptile review controls. Use when asked to open, raise, or submit a PR, change a PR's base, title, or body, address, fix, or reply to review comments or bot findings, or land a PR stack."
---

# GitHub PR

Carry a GitHub PR from creation through review feedback and, when authorized,
landing. Requires Git and authenticated `gh`; the feedback collector also
requires Python 3.

## Choose the route

Read only the routes the request needs:

- [Create or update](workflows/create.md) when opening a PR or changing an
  existing PR's base, title, body, labels, or review controls.
- [Address feedback](workflows/address-feedback.md) when handling review
  comments, requested changes, or bot findings on an existing PR, always with
  [Review bots](references/review-bots.md) for the state signals its
  active-review gate depends on. Prefer `scripts/collect_pr_feedback.py` to
  collect the complete feedback surface.
- [Stacked PRs](workflows/stacks.md) when building a stack, addressing feedback
  across one, or landing one; read it together with the create or feedback
  route for the per-PR work and with the review-bot reference.
- [Review bots](references/review-bots.md) when choosing, applying, posting, or
  withholding CodeRabbit, Codex, or Greptile controls, or when classifying
  whether a bot review is in progress, complete, or failed.

## Authority

Creating or updating a PR authorizes the scoped commits and push that publish
its intended changes. Addressing feedback authorizes fixes, pushes, and replies
on that PR. Neither authorizes retargeting, history rewrites, or merging;
landing a stack needs an explicit request, and promoting an integration branch
to the default branch is a separate request. A request to merge a single PR
means `gh pr merge` with the repository's merge method after the feedback
completion checks pass. Preserve unrelated work.

Spend at most one manual trigger per review service per PR. An existing
completed or in-progress review counts, and incremental pushes never justify a
retrigger. Handle reviews that start automatically as feedback. An authorized
stack landing requires a completed CodeRabbit and Codex review on each PR and
authorizes the one trigger per service that gets it.

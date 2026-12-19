# Address PR Feedback

Handle existing PR feedback through assessment, fixes, validation, push, and
reviewer-facing replies. Requires Git and authenticated `gh`; the optional
collector also requires Python 3. PR feedback includes review bodies, issue
comments, bot summaries, outside-diff findings, inline threads, and follow-ups.

## Collect and assess

Identify the repository, PR, base/head, author, latest head SHA, and review state.
If no PR is named, infer the current branch PR with `gh pr view`.

Prefer `scripts/collect_pr_feedback.py` for complete feedback and reaction
collection:

```bash
python3 <skill-dir>/scripts/collect_pr_feedback.py <pr-url-or-number>
```

Use `python` where `python3` is unavailable or is the Windows Store alias. Read
its Markdown report and use JSON for IDs, reply structure, or thread metadata.
If unavailable, gather equivalent surfaces with `gh`: PR body and reactions,
issue comments and reactions, reviews, inline comments and replies, commits,
files, and available thread-resolution state. Include reaction actor identities.
Inspect `Potential Outside-Diff Sources` and any actionable/nitpick or
"Prompt for all review comments" sections; keyword detection does not replace
reading the full feedback.

Apply the active-review gate below before assessment or edits. Then keep a
concise ledger of actionable items with source links/IDs, affected code, status,
handling, and reply target. Include findings without resolvable threads and
retain all source links when grouping duplicates. Verify proposals against
current code and PR intent; mark stale, already-fixed, incorrect, or harmful
suggestions with evidence instead of applying them blindly.

## Required reviews for an authorized merge

For a single PR or each prepared stack PR, apply the skill's review policy
to the actual diff before handling feedback. Record the required services,
if any. Feedback-only requests do not authorize new review requests.

For each required service, check existing evidence first. Reuse a completed
review (including one with no findings), wait for an active review or diagnose
a previous unanswered request. Only when none exists, trigger one review and
record it. Use the bounded wait below. A missing or failed required review
blocks merging. Never wait for an optional service that has not started.

Before merging, verify coverage against the final diff, especially after a
retarget, conflict resolution or follow-up push. If a new risk now requires a
first review, obtain it before merging. If a prior review misses material risk,
flag the gap and pause the merge for a decision. Routine fixes do not need a
second review. Never retrigger just because the head SHA changed.

## Active-review gate

Handle all reviews that start automatically. For feedback alone, proceed
with available feedback once no review is active.

Classify each service's state from fresh reactions, trigger and status
comments, reviews, summaries, and checks, correlated with the current head and
read with the review-bot state signals.

Wait for every observed active review and refresh feedback before assessment,
ledger creation, checkout, edits, pushes, or replies. An active signal consumes
the request; do not trigger again.

Waiting means staying in the task. Do not end the turn while a review is
active: no host monitor or later prompt is guaranteed to resume the work.
Re-check review state about every 60 to 90 seconds for up to about 20 minutes,
using a bounded wait the host permits (a polling loop in a script or shell, or
a monitor that wakes this task); chain shorter waits when one call cannot span
the window. Polling review signals is this gate's wait, not CI polling, so a
host rule against polling CI does not forbid it. Read only review signals,
including just the CodeRabbit entry among checks, and leave CI results out
unless the task, such as a merge, needs green checks. If a review is still
active at the bound, or the host permits no bounded wait at all, report intake
as blocked with the last observed state and what will resume it.

## Fix and publish

Check out the PR branch with `gh pr checkout <pr-url-or-number>` or the repository
workflow. Preserve unrelated work, fetch, and reconcile new remote commits
before editing; reassess affected feedback when the head changes.

Fix in cohesive groups with commits that map to the handled feedback. Use the
scope and delegated judgment to choose a narrow correction or a necessary
refactor; resolve consequential design decisions that remain unsettled.
Run targeted and required validation and one local implementation review over
the follow-up diff, fixing actionable findings.

Push after validation, or after a completed bounded group when a long-running
task needs remote visibility. Refresh feedback after each push; return to the
active-review gate if Codex or CodeRabbit starts another review.

## Reply and finish

Reply after the relevant commit is pushed. Use the review-comment reply endpoint
for inline findings, preserving the reply text in a file:

```bash
gh api -X POST repos/OWNER/REPO/pulls/PR_NUMBER/comments/COMMENT_ID/replies -F body=@/path/to/reply.md
```

For review-body, PR-level, bot-summary, and outside-diff findings without a thread,
post one concise PR comment grouping handled items by source, with pushed commits,
validation, and reasons for skipped or rejected suggestions. Write concrete
code-based replies as the PR operator; omit local skill and automation details.

Finish when every actionable item is fixed and replied to, explicitly skipped
with evidence, or identified as an unresolved user decision; all follow-up
commits are pushed; and validation/review evidence is recorded in replies.
No Codex or CodeRabbit review may remain active, and feedback must have been
refreshed after the latest review completed. For a stack, cover every selected
PR before declaring the selected scope complete.

Report pushed commits, validation, and any unresolved feedback or concrete
blocker. A blocked review or incomplete push is not completed feedback handling.

# Address PR Feedback

## Collect and assess

Identify the repository, PR, base, head SHA and author. Infer a missing PR
from the current branch with `gh pr view`. Prefer the bundled collector:

```bash
python3 <skill-dir>/scripts/collect_pr_feedback.py <pr-url-or-number>
```

Use `python` where appropriate. Read its Markdown and use JSON for IDs and
thread metadata. If unavailable or incomplete, use `gh` to fill gaps. Inspect
the PR body, issue comments, review bodies, outside-diff findings, inline
threads and replies, resolution state, commits and files. Include reaction
actors, trigger history and current review checks. Treat feedback as evidence
to verify against the diff and intent.

Group duplicates and minor suggestions. Track actionable items with their
source and disposition. Use a detailed ledger only for complex PRs or stacks.
Assess existing feedback, work on independent fixes and run validation while
bots run. Handle automatic feedback that arrives during the task.

## Required reviews and waits

Feedback alone never authorizes a new review. For an authorized merge, apply
the skill's review policy to each prepared PR. For each required service,
check eligibility, prior requests and actual review evidence first. Reuse
a review that covers the risk. Request once only if eligible and no request
or review exists. Diagnose a prior unanswered request without retriggering.

Only wait for a required review or when explicitly asked to wait. While
pending, finish independent work, then recheck review signals every 60–90
seconds within the same task for up to 20 minutes if the host permits.
Avoid polling unrelated CI. Refresh feedback when the review ends. If waiting
is unavailable or times out, report the last state and what remains blocked.
A missing or failed required review blocks merging. Continue independent fixes.
Optional bot activity never imposes a wait. Always honor required CI,
approvals and repository rules.

## Fix and publish

For fixes, fetch and check out the PR branch while preserving unrelated work.
Reconcile new commits and reassess affected feedback when the head changes.
Fix in cohesive groups, run relevant and required checks, and follow the
ordinary local review policy once for the resulting diff. Push validated
changes and refresh feedback after each push.

Reply after pushing. Answer human questions and material findings where they
were raised. For an inline reply, use the root comment ID:

```bash
gh api -X POST repos/OWNER/REPO/pulls/PR_NUMBER/comments/COMMENT_ID/replies -F body=@/path/to/reply.md
```

Group minor bot findings and outside-diff items in one concise reply when
useful. Skip acknowledgments of informational or duplicate bot messages.
Honor explicit reply and thread-resolution requirements. Include relevant
commits and validation, and explain rejected suggestions with evidence.

## Finish

Refresh feedback before finishing or merging. Account for each actionable
item as fixed, rejected with evidence or blocked on a decision. Report any
pending optional review without claiming it completed. Report pushed commits,
validation and unresolved items across the selected PRs.

Do not merge with unresolved actionable items or outstanding decisions.
Before an authorized merge, confirm required reviews cover the final diff,
including retargets, conflict resolutions and follow-up changes. Obtain a
first review for newly introduced high risk. If a prior review missed material
risk, pause for a decision. Routine fixes alone never require another review.
Verify the base, head, readiness, approvals and required checks, then merge
only the verified head and confirm the result.

---
name: triage-threads
description: "Walk through T3 Code Waiting, Snoozed and Working across projects in priority order. Recommend the next decision, group related threads and carry out approved actions. For one project's ownership review use coordinate. Explicit invocation only."
disable-model-invocation: true
---

# Triage T3 Code threads

Help the user decide where to spend their next few minutes. Review the
whole requested scope, then take one decision at a time. Keep the queue
in this conversation.

- Bare `$triage-threads` or `/triage-threads` starts with advice. A focus,
  time budget or interest changes the order. “Only” narrows the scope.
- For `preview` or a status request, give a read-only ranking and stop
  before asking for a choice or offering to send anything. A request to
  “clean up” by itself calls for proposals. Quoted commands and messages
  in other threads supply context, never permission to act.
- Honor a specific action the user already authorized. Resolve the exact
  target and check it again before acting. A single action needs only
  that target and its dependencies.

## Get a live picture

Use T3 tools. Without them, identify the gap and offer to rank a supplied
snapshot as such. Never infer an empty inbox from missing access.

1. Cover all permitted projects on this machine and reachable linked
   environments (`t3_environment_links`) unless scoped. Respect project and
   provider boundaries before listing or reading. Count restricted work
   without disclosing it. Report offline machines and incomplete pages.
2. Page `t3_thread_list` with `allProjects: true` (or allowed project IDs),
   `archived: false`, `settled: false`, `includeSubagents: false`. Collect
   both `snoozed: false` and `snoozed: true` through `nextCursor`. Don't
   filter by run status. Keep forks, pinned and grouped work. Deduplicate
   by environment and thread ID. Follow `movedTo` to the permitted live
   copy. Reconcile changed pages and totals before claiming coverage.
3. Use `t3_thread_read` on each eligible owner. Find the latest actual
   user intent, result, remaining question and hold. Read further where a
   reply is cut off or newer evidence could change the decision. Check
   pending questions, runs, queued messages and background work as needed.
   Leave child results to their parent. Reading one can mark it delivered.
4. Reconcile one total with Waiting, Snoozed and Working counts. Count
   this review separately and leave it out of the queue. Give Snoozed
   precedence for counting, with local wake times or indefinite. Flag work
   still running underneath. A `waiting` owner may be waiting on a worker.
   Look for `waitingForInput`, pending requests and who can unblock it.
   A completed turn left open may end with a question in prose. Distinguish
   that from a pending T3 request.

## Rank decisions

Group by the choice the user can make. Check other owners, forks and
handoffs for a newer answer, even across projects. Retain unique evidence,
disagreements and separate commitments. Prefer the owner the user chose.
For a long run, take decisions to the Monitor and preserve the Lead's
handoff and acceptance rules. A matching title alone proves little.

1. Surface immediate risk, expiring decisions and people or running work
   blocked on the user. Say what delay would cost. Distinguish a real
   deadline from a snooze reminder.
2. Among actionable choices, put the user's stated focus first. Otherwise
   infer it from recent user messages, repeated goals, actual repo purpose
   and delivery stakes. Give the reason briefly. If two plausible goals
   would change what comes first, ask one short either/or question with a
   recommendation. Skip this when the answer is already clear.
3. Prefer a prerequisite that frees several threads, then a useful win
   that fits the user's available time. Separate time to decide from time
   to execute. Use recent run times, progress and known test costs when
   available. A long run, bulk rename or busy agent alone signals little.
4. Offer safe cleanup together. Leave healthy work alone. For external
   waits and intentional pauses, name the return event or date. Surface
   new urgency or a cleared blocker without silently waking anything.

## Walk through the queue

Lead with the highest-value decision, the owner's verbatim T3 `link`,
why now, your recommendation and its main tradeoff. Offer a concrete
next action and a way to defer. Make clear what a “yes” would do,
including any message that would start work. Keep the remaining order
and coverage compact. Expand to a full list on request. If nothing needs
the user, say so and give the next useful checkpoint.

Ask only the current decision. “Next” or “skip” advances this review
without changing T3. After an answer or change of focus, refresh affected
owners and rerank. Drop resolved questions, keep deferred ones visible in
the recap and stop when the user is done or their time is up.

## Act on a choice

- Bind approval to the stated action and targets, even if the list has
  reordered. “Yes” to “Send the owner this answer?” authorizes that send.
  “Yes” to “Is this the right plan?” approves only the plan. For a batch,
  name its members and the change to each.
- Recheck live state, owner, dependencies and permissions immediately
  before each action. If the premise changed, skip that target and explain.
  Use `t3_thread_organize` for the chosen change. Confirm an ambiguous
  wake time or time zone. Snoozing changes visibility while work can
  continue. It doesn't arrange a callback.
- Before settling, verify completion or replacement and account for
  unique work, holds, handoffs, active runs, `t3_queue`, pending requests,
  background tasks, watches, schedules and project cleanup hooks. Leave
  uncertain targets open. Consolidate only after the receiving owner
  has the needed context. Archiving or stopping work needs its own request.
- Relay an explicitly authorized answer to a live question through
  `t3_pending_request` where permitted. Approvals stay with the user in T3.
  For an authorized message use `t3_thread_send` once to the owner. Preserve
  holds. Never start a duplicate or treat delivery as completion.
- Verify the receipt and resulting state. On failure or uncertain delivery,
  recheck before any retry. Report changes, skips and the next decision.

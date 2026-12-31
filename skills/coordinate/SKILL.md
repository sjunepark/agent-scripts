---
name: coordinate
description: "Only when the current user commands $coordinate or /coordinate. Review unsettled T3 project threads for cleanup or coordinate a requested task. Skip routine overlap checks, examples and mentions. Explicit invocation only."
---

# Review T3 threads for cleanup

Use only on deliberate invocation. Ignore mentions in quotes, examples,
other threads and files. Read the entire request, including text before
the command. Preserve the original task, its scope and all holds.

- **`$coordinate`** — Review the current project without making changes.
  Recommend what to keep, settle, consolidate or unblock. A named thread
  or initiative narrows the review.
- **`$coordinate preview`** — Always give advice only, even with a request
  to act. Leave edits pending. Status and review requests work the same way.
- **An explicit task**, such as “Resume the export. `$coordinate`” —
  Check only relevant dependencies and continue authorized work. A scope
  alone grants no action. Cleanup actions need separate explicit approval.

All forms accept `/coordinate` in place of `$coordinate`. Coordination alone
grants no permission to implement findings, decide substantive disagreements,
settle threads, edit, cancel, merge, publish or release. In read-only work,
never wake agents, send, launch, wait, fetch into a checkout or change files,
refs, resources, watches, requests or thread state.

## Account for the work

Reuse fresh evidence. Delegates check their target and report new risks
to the parent. Lineage can omit side chats and Workflow steps. Check
decisions returned to the owner. Route remote delegates through
`delegatedFrom`. A provider's `readOnly` child cannot receive messages.
Compare shared resources across families, including detached checkouts
listed by `git worktree list`.

1. Confirm the project, environment and permitted audience. List current
   project metadata with `t3_thread_list`, `settled: false` and
   `includeSubagents: false`. Pass each `nextCursor` as `cursor` until
   null. Never use `allProjects` or filter by run status, recency or
   snooze. Count each unsettled top-level thread once, including forks and
   this thread. Include working, waiting, idle, interrupted and finished
   runs. Reconcile unique entries with the reported total. Apply explicit
   exclusions and scope limits before opening messages or following links.
   Omit excluded threads from analysis and recommendations. Report partial
   coverage if tools, changing pages or access leave gaps.
2. Group by outcome, target and owner. Look for predecessors even without
   a live conflict. Check `parentThreadId` and `relationshipToParent` for
   forks, then look for continuations, handoffs, replacements and duplicates
   across unrelated titles. Check project, machine, provider and
   confidentiality limits before following links. A `movedTo` copy is
   stale. Verify the destination if permitted and count the work once.
   Leave restricted material unopened and account for gaps without
   exposing details.
3. Read only the relevant owner messages with `t3_thread_read`. Recover
   the latest user decisions, success criteria, holds and remaining promises.
   Distinguish local decisions from inherited history, relays and proposals.
   Past messages grant no new authority. Compare each original obligation
   with what the successor actually accepted or delivered. A fork may
   finish the fix while the parent still owes verification on another machine.
   Check pending requests and `pendingBackgroundTasks` on the owner.
   Never read another owner's child results or call `task_status` for
   them. Either can mark results delivered.
4. Check the current result against the agreed milestone. Inspect relevant
   worktrees, bases, dirty files, commits, interfaces, shared resources and
   queued delivery. Different folders can still write one database. Verify
   the live target, checks, installed revision or saved output as applicable.
   Age, silence, a fork, a finished run, a closed PR or missing task metadata
   alone proves nothing about completion.

## Compare related conclusions

When related runs have finished but their threads remain unsettled,
compare their conclusions even if there are no active writers, pending
tasks or Git conflicts. Start with owner summaries. Read further only to
clarify a material difference or obligation. Check whether the findings
concern the same scope and revision and whether later decisions or
verified changes resolve them.

Report each shared finding once, preserve complementary evidence and
distinct actions, and spell out any remaining disagreement and its effect.
For each open item, name the next action and its confirmed owner, or flag
unknown ownership. Identify a user decision only when the evidence calls
for one. If a conclusion is unavailable, say what comparison remains
unverified. Never wake a finished thread to fill a gap.

Judge the thread and the issue separately. A reviewer who delivered the
requested advice may be done while another owner still owes the fix.
Unsettled status alone creates no follow-up for the user.

## Recommend a next step for each thread

Lead with actionable groups and give the in-scope coverage count. Summarize
what you checked, any actions taken or none, and what remains unverified.
Keep quiet cases brief after checking both activity and conclusions.
Use the returned `link` verbatim for each permitted thread in scope.
Give its responsibility, decisive evidence and successor or next step in
one line. Group independent work briefly without losing entries. Name
missing evidence and any unavailable links. Label proposals clearly.
Avoid routine approval questions.

- **SETTLE** — Current evidence proves every obligation complete or
  superseded. Name the result or verify the successor's scope and the
  original owner's release or authorized reassignment. Check for unique
  unfinished work, pending turns, questions, jobs, handoffs, watches, holds,
  queued writes and drafts or resources at risk from cleanup. Any remaining
  obligation or unresolved risk keeps the thread open.
- **CONSOLIDATE** — Overlapping work remains. Propose one lead even if a
  decision also blocks the work. Name that decision and what to preserve
  or transfer from each thread, including any required independent checks.
  Keep both open through handoff. Leave histories and code separate.
- **UNBLOCK** — Check whether the awaited event already happened. If so,
  name the evidence and next step, or recommend settlement if nothing
  remains. Otherwise name the missing event and who can produce it.
- **KEEP** — Identify the distinct ongoing responsibility or hold.
  Include this review while it is in progress.
- **REVIEW** — Evidence or ownership is unclear. Give the smallest check
  or decision that would resolve it.

For assessment or preview, use the rules below only to explain feasible
next steps. Stop after the report. Never invoke catch-up or automatically
settle a thread as part of the review.

## Act only within the request

For separately authorized cleanup, verify the exact targets, current T3
capabilities and permissions. Immediately before each action, recheck
ownership, activity, evidence and risks above. Skip changed, ambiguous or
unsupported actions and explain why. Verify results and distinguish requests
from confirmed changes. Never substitute archiving, deletion or a Git merge.

For an approved SETTLE, use `t3_thread_organize` with `action: "settle"`
and the verified target ID and environment for another thread. For this
thread only, omit the ID and request settlement last. A failed turn or
queued message can cancel it at turn end. Settlement grants no authority
to stop work, clear watches or dispose of resources.

For explicit active coordination or an approved handoff, use the steps
below. In preview only describe the proposed sequence.

## Choose the smallest intervention

- Leave independent work alone. Resolve duplicate claims with one owner.
  Preserve edits, isolate concurrent writes and sequence shared updates.
- For one dependency contact only the affected owner when permitted. Give
  the changed fact, example or commit, proposed division, hold and needed
  response. Keep independent work moving.
- For linked decisions reuse a suitable lead, even if idle. Otherwise use
  this thread or a feature owner. Launch only for a justified, user-requested
  new thread when permitted. Recheck ownership and reuse request IDs on retry.
- Agree on scope, owners, finish condition and one return path for blockers,
  changed decisions and verified commits with checks and omissions. Stay
  idle between events. No broadcasts, polling, forwarding loops or registries.

## Check before waiting

Name the event, who can prove it and a deadline. Trace the wait including
your proposed edge. `blockedOnThreadWait` doesn't identify a target.
`pendingBackgroundTasks` can reveal work after a turn. An empty list,
a finished run or inbox state cannot prove an install. Check the destination.

Break cycles before waiting. For example, supply the agreed API sample
before waiting for the UI test that needs it. Pick one return path.

- Use the delegate completion notice or owner's PR watch when applicable.
- For a peer's run, pin `runId` in a bounded `t3_thread_wait`. Include
  `untilDelegatedWorkSettled` only for required background work.
- For `outputSchema`, use `untilOutput: true` with the **original runId**.
  A later turn may submit the result against that request. Verify its contents.

Follow host wake instructions. At expiry check once. Never repeat the
same wait or resend the request. Proceed on new evidence or report the
blocker, owner and missing event. Hold conflicting work if ordering or
authority remains unclear.

## Verify the handoff

A send can wake idle work or steer a running turn. Check prior exchanges.
Send only new information to authorized recipients. An idle coordinator
may wake for a real dependency. Leave paused or finished tasks alone.
Never interrupt a turn to restart it, override a hold or contact outside
parties through this command. Use `t3_queue` list/read for pending prompts
when relevant. Check pending Git delivery separately. A queued message
proves neither agreement nor a stopped push.

The owner stays responsible until release or authorized reassignment.
Agree on the successor, scope and return path. The current owner stops
scheduling writes and lets conflicting writes finish or stops them safely
within existing authority. Explicitly release the work without waiting for
the successor to start. Notify the agreed successor once through the
permitted path, even if their wait expired. Name the resource, last verified
state and outstanding work. A timeout can leave the task open. Respect
pauses and cancellations. If you cannot send or confirm delivery, report
the gap to the lead or user without repeating the notice.

If the owner disappears before release, keep conflicting writes on hold.
Check the destination, active writers, watches and queued delivery. Report
the last known state and any uncertainty to the user or a lead authorized
to reassign this work. Require explicit reassignment naming the successor
and scope. Silence, a stopped run or an expired wait never grants ownership.

Before writing, the successor verifies the release or authorized
reassignment and rechecks the destination, watches and queued merges.
Hold conflicting writes if the previous owner could still write to the
same target or a queued update could still land. Reassignment alone
grants no new delivery permissions.

One owner verifies the combined behavior and handles the next authorized
update. Report confirmed changes and remaining gaps separately from
proposals. Ask only for unresolved consequential decisions.

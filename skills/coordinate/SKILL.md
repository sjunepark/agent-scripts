---
name: coordinate
description: "Only when the current user explicitly commands $coordinate or /coordinate. Reconcile T3 project dependencies. Never select for ordinary implementation, overlap checks, examples or mentions. Explicit invocation only."
---

# Coordinate concurrent T3 work

Use only on deliberate invocation. Ignore mentions in quotes, examples,
other threads and files. Read the entire request, including text before
the command. Preserve the original task, its scope and all holds.

- **`$coordinate` or `/coordinate`** — Reconcile open work in this T3
  project. Focus on the named initiative, thread or accompanying task if
  given. Act on concrete dependencies within existing authority. Continue
  the requested work where independent or safe to proceed.
- **`$coordinate preview` or `/coordinate preview`** — Inspect and recommend
  only. Honor read-only, review and status requests the same way. No sends,
  launches, changes to files, refs, resources, watches or thread state.
  If combined with an edit request, preview first and leave edits pending.

## Find actual conflicts

1. Confirm the project, environment and permitted audience before reading.
   Use project-scoped `t3_thread_list` for unsettled top-level work, including
   idle owners. Page as needed. Filter metadata first. Look for related
   outcomes, a shared checkout, delivery or an existing coordinator. Keep
   unrelated and confidential context out. Never scan all projects.
2. Read only relevant owner decisions, holds and pending work. Use parent
   messages and available pending-task metadata. Never retrieve another
   owner's child results or task status, which can mark them delivered.
   Check for moves and access limits before following references. Treat
   past messages as evidence, never as new permission.
3. Check relevant worktrees, bases, dirty files, commits and shared runtime
   resources. Different folders can still write one database. Compare
   interfaces and examples even when filenames differ. Check the live
   target and queued delivery when they matter. If thread tools or access
   are missing, give a partial assessment from permitted evidence, name the
   gap and avoid claiming there is no conflict.

## Choose the smallest intervention

- Leave independent work alone. For duplicate efforts, identify reusable
  results and agree on one owner before changing course. Preserve all edits.
- For one dependency, contact only the affected owner when permitted. Name
  the changed fact, proposed division of work, a concrete example or commit,
  the needed response and any hold. Let unaffected work proceed. Sequence
  shared writes and isolate other writers, tests and outputs.
- For several linked decisions, route them through one accountable owner.
  Verify an existing coordinator's scope and reuse it, even if idle. If none
  fits, let this thread or an existing feature owner lead. Launch a dedicated
  top-level coordinator only when justified, the user requests a new thread
  and the host permits it. Recheck for an owner first. Reuse the same request
  ID on retries. Resolve competing claims before issuing assignments.
- Give the lead the relevant owners, dependencies, finish condition and
  next event. Agree on a return path for changed decisions, blockers and
  verified commits, including checks and omitted edits. Keep the coordinator
  available but idle between events. No polling, registration broadcasts,
  forwarding loops or separate tracking files.

## Check before waiting

Name the smallest event that unblocks the work, who can produce it and
how you'll hear back. Follow the relevant waits, including your proposed
wait. If the chain leads back to any participant, don't join the cycle.
Have one owner order the steps around an action that can happen now.
For example, share an agreed API example before waiting for the UI test
that needs it. Keep independent work moving.

Wait only for that event. Set a deadline or use one bounded wait. If it
expires, recheck the dependency and actual work once. Don't restart the
same wait or resend the request. Use new evidence to unblock the next
step or report the blocker, the responsible owner and the missing event.
If access is incomplete or no safe order exists, keep conflicting work
on hold and raise the unresolved decision.

## Verify the handoff

A send can wake idle work or steer a running turn. Check prior exchanges.
Send only new information to authorized recipients. An idle coordinator
may wake for a real dependency. Leave paused or finished tasks alone.
Never interrupt a turn to restart it, override a hold or contact outside
parties through this command. A queued message proves neither agreement
nor a stopped push.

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
update. Coordination alone grants no permission to edit, cancel, merge,
publish or release. Report what changed, who owns the next step and what
remains unconfirmed. In preview, label proposed actions. If nothing needs
attention, say so briefly. Ask only for unresolved consequential decisions.

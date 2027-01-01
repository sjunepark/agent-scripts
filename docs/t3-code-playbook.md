# My T3 Code playbook

**Describe the outcome in one thread.** Its owner checks for conflicts,
handles the work and verifies the result. No workflow command is needed.

## In 30 seconds

| My question | What to do |
| --- | --- |
| [Where do I start?](#starting-work) | Say what should work, how to tell and where to stop. Use the mini for development. [Reconnect from the MacBook](#changing-machines). |
| [What should I handle first?](#what-should-i-handle-first) | Use `$triage-threads` to work through decisions across projects. Add what I'm focused on or how much time I have. |
| [Continue, delegate, fork or start fresh?](#which-thread) | Keep the owner for the same result. Let it choose with [`$proceed`](#let-the-owner-choose) in `dev`. Use `/side` for a question, a fork for an alternative and a new thread for independent delivery. |
| [What if tasks overlap?](#when-threads-overlap) | Let the owner check [Lineage and shared resources](#finding-related-work). Isolate writers. Ask for `$coordinate preview` only when several owners need untangling. |
| [Can it build for days without me?](#long-runs) | Use `$long-run` with a goal and what finished means. A Lead builds on its own branch. A Monitor checks each milestone and decides for me, so they don't stop to ask. |
| [How do I know it worked?](#reviewing-the-result) | Look for an example checked on the actual artifact, any gap and [how far it went](#how-far-should-it-go). A local fix can be complete. A rollout needs evidence at the destination. |
| [Finish or resume later?](#when-i-come-back) | Settle finished work. Snooze after arranging a return. Continue when clear, or use `$catch-up preview` for a read-only decision. Plain `$catch-up` can settle a verified DROP. |
| [What changes for CPA work?](#engagement-work) | Use Windows for Office and engagement files. Keep sources and decisions inside the engagement, reconcile the saved output and retain sign-off. |

[Review unsettled threads](#review-unsettled-threads) with `$coordinate` (read-only) ·
[Pulse](#what-pulse-can-tell-me) · [Waiting](#what-am-i-waiting-for) ·
[Project setup](#can-a-fresh-session-run-this-project) ·
[Skill shortcuts](#skill-shortcuts) · [Troubleshooting](#when-to-step-in)

## Starting work

For routine work, one sentence is enough.

> Fix the empty CSV export so the headers survive, show me the resulting
> file and keep the change local.

For a decision that could be expensive to undo, add **what must stay true**
and an example that would expose a plausible mistake. Let the agent inspect
the project first and recommend an answer to any open design question.
I only need to decide what would materially change the result.

> Preserve zeroes, blanks, dates, formulas and Korean labels in the Excel
> export. Use a synthetic row with all five. Compare the saved file with
> the agreed example, reopen it in Excel and flag anything you can't verify.
> Keep the old import format working. Leave a local commit for review.

For a design choice, give a relevant reference and a task I can try.

> Show me two interactive ways to find the next lesson using the same
> sample course. Include a missing prerequisite. Keep keyboard navigation
> and let me choose before changing the production UI.

Try the difficult case in both versions. Send feedback while the design is
still cheap to change. For an important interface, ask for one critique of
the rendered result and a focused refinement pass on the chosen option.
Before I look, agents follow [interface review](https://github.com/sjunepark/mytech/blob/main/practices/interface-review.md).
They try the build as a newcomer, fix what's clearly wrong and send one
message with a replay, a link and what to try.

## Which thread?

| What I want | What I do |
| --- | --- |
| Finish the same outcome, correct a decision or verify a fix | Continue the owner, even after a pause. Search Settled first. |
| Ask why, compare options or check a claim while it works | Use `/side` for a read-only question. It shares the folder. Send a decision back with **Add to chat** or a direct correction. |
| Try a different direction from a specific reply | Fork there, or use `/fork` through the last completed reply. Keep the alternative read-only until it has its own workspace. |
| Get a bounded result that serves this task | Ask the owner to delegate. It handles the answer, integration and follow-up. |
| Start work with its own finish line | Start a new thread in the right project. Reference just the relevant `@thread` or file and state what carries over. |
| Ask a disposable general question | Use **No project**. Move recurring personal work into the appropriate private project. |

If a choice affects every downstream task, decide it first. A side chat
doesn't pause the main thread. Tell the owner immediately if it needs to
hold work. Use a small experiment when the answer depends on behavior.

Use **Steer** for a correction during work when supported. **Queue** leaves
it for the next turn. A stopped run or server restart can leave messages
paused. Check the queue before sending again. If the owner is waiting on
a question card, answer the card. From a side chat I can ask the agent to
relay my answer to that pending question. A permission request still
needs my approval in T3.

For an experiment, fork at the undecided point and give it a way to end.
For example, ask whether a streaming parser reduces peak memory on the same
large input while preserving every output row. Prototype in a free worktree.
Bring the measurement back to the owner. Settle the experiment once the
decision is made and account for any unpublished work before cleanup.

If the fork is still in the shared project checkout, I can say “Move this
thread to a new worktree from the agreed commit before editing.” The agent
can check `t3_worktree_status` and use `t3_worktree_handoff` to continue
the same thread there. Check the base, setup and resumed turn. Setup can
be skipped or fail. Assume dirty files stayed behind until verified.

### Let the owner choose

Type [`$proceed`](../skills/proceed/SKILL.md) in the owner thread, or
`/proceed` in Claude Code. It checks what changed and finishes the work
I authorized. It can delegate a useful independent check and bring the
result back. After a discussion, it can test the leading idea against
available evidence. A list of ideas doesn't approve a new build.

> Two side chats suggested checking only rows where two readers disagree.
> A note says review is pending. The saved reviews and predictions exist
> only in this checkout.

The owner can check the saved decisions and count how often both readers
agreed on a wrong value. If both read 30 as 3, the rule misses it. Stay
in the current checkout because a new worktree would omit the inputs.

Use `/compact` if context is tight. Keep the decision, its reason, the
local inputs, any holds and the next check with the owner. A long thread
alone is no reason to move.

Use `$proceed preview` for a recommendation without action. To allow a
separate owner when useful, say “`$proceed` Start a new thread if the
manual can ship independently.” T3 requires a request for a new thread.
Without one the agent can prepare the brief and ask for that permission.
Use [catch-up](#when-i-come-back) to decide whether the task is still
needed and [coordinate](#when-threads-overlap) for several owners.

### Finding related work

On desktop or web open **Thread details**. **Lineage** shows the immediate
parent, forks, agents and context transfers. Check **Side chats** separately.
The **Subagents** panel helps follow active work. A provider-native agent
is read-only here. Send corrections through its parent. A T3 delegate has
its own composer, but keep shared decisions with the owner.

| What I see | What to check |
| --- | --- |
| A fork of my feature | It can still share the original checkout. **Merge back** passes context to the direct parent's next turn. The parent must be idle with an empty queue and no pending merge from another fork. Use Git for code and verify it separately. |
| A side chat with a useful answer | Return the decision explicitly. Closing the panel doesn't tell the owner. A side chat shares the folder and permissions, so keep it read-only for questions. |
| A thread group, linked PR or `@thread` | These help me find work. Check who agreed to write, which checkout they have and who will integrate. |
| An unrelated thread touching the same schema, service or build machine | Agree on the shared change or reserve an exclusive window. This dependency can cross projects and have no family connection. |

For example, give one owner the dashboard and two export formats if all
three must agree on the same filter. It can delegate both exports. A
separate database migration may affect all three even if it appears
nowhere in Lineage. Have the two owners agree on a sample row first.

## Several tasks in one repo

**A thread holds context. A branch names commits. A worktree isolates files
and the index. A PR adds a review and delivery step.** Choose them separately.

| Situation | Setup |
| --- | --- |
| One writer, a reviewer and a researcher | One checkout. Give readers a fixed revision or the actual diff, including new files. Avoid tests that rewrite files under the writer. |
| I want to pause a change or show someone a commit | A short branch in the free checkout is enough. Avoid switching a checkout another task is using. |
| Two independent edits need to progress now | One writer per worktree. Give one thread the next update to the destination. |
| Both edits touch the same contract, generated output or plan | Sequence the shared edit. Parallelize investigation, fixtures or review. Have one owner update shared files. |
| B requires A | Finish the smallest stable part of A first. Give B that exact commit, or keep both in one thread as ordered commits. |

### What should I handle first?

In any T3 project or scratch session, use [`$triage-threads`](../skills/triage-threads/SKILL.md)
in Codex or `/triage-threads` in Claude Code. It reviews Waiting, Snoozed
and Working across projects and reachable machines. It puts shared
decisions together, points to the owner and recommends one next step.

> $triage-threads I have ten minutes. I'm preparing tomorrow's demo.

That puts the demo first unless something else genuinely needs attention
now. Without a focus, it uses recent requests, project goals and what a
decision would unblock. Ask for `preview` for a ranked list without actions.

Suppose two threads ask which dataset to show. A third already has my
answer but still needs a presenter. The skill should ask about the
presenter once. I can name one, ask it to send the decision to the demo
owner, or say “next” to leave the threads as they are. To tidy up, I can
say “Settle just the completed sample review.” The skill checks again
before changing it and moves on to the next decision.

### Review unsettled threads

After a global sync, use [`$coordinate`](../skills/coordinate/SKILL.md)
in a T3 project or scratch session. In Claude Code use `/coordinate`.
The review covers every
unsettled top-level thread, including finished runs, interrupted work and
idle owners. It reports coverage and gaps without waking anyone or
changing thread state. Name an initiative to narrow the review.

Two finished reviews can still leave a decision open. If both found
dropped zeroes and only one found a missing header, expect two fixes.
If they disagree on whether to reject empty rows, expect the open choice
and who can decide it. The report names known owners, checks later
decisions and flags anything it couldn't verify. A review can be ready
to settle while another thread still owns the fix.

Look for the linked original and its successor. If I reassigned the whole
CSV fix to a fork and verified the result, the original may be ready to
**SETTLE**. If it also owes a Windows install the fork never took on,
**KEEP** it open. For duplicates, **CONSOLIDATE** proposes one owner and
identifies what to preserve from each. History and code stay separate.
**UNBLOCK** shows which wait has cleared or who can supply the missing
input. **REVIEW** flags missing evidence or unclear ownership.

Approve specific actions separately, for example “`$coordinate` Settle
only the original CSV thread from that review.” The agent checks current
evidence, permissions and tool support again and reports what changed.
Use [catch-up](#when-i-come-back) for a single interrupted outcome.

### When threads overlap

**Start with the task.** I can ask one thread to change dashboard filters,
another to export filtered rows and a third to fix login. Give each writer
its own worktree. I don't need to register them or paste their conversations.
If I know about a decision that might be hard to find, I can mention the
owner with `@` and say what matters.

With my global instructions, agents check project thread metadata and
relevant worktrees when starting or resuming substantial changes, when
unexpected edits appear and before changing shared interfaces, integrating
or delivering. Routine follow-ups and explanations skip this. Agents read
only likely overlaps. Delegates reuse their parent's checks, verify the
assigned target and flag surprises back to that parent. The export owner
can ask the dashboard owner whether “filtered rows” includes every page,
agree on an example and keep working on formatting. Login can proceed independently.

**Give an explicit task to coordinate active work.** The whole prompt
matters. Use `preview` to keep even an action request read-only.

| What I type | What to expect |
| --- | --- |
| `$coordinate preview Fix the filtered export.` | Show the dependencies and proposed actions. No messages, edits or launches. |
| `$coordinate the reporting changes` | Review just the reporting threads for cleanup. No changes. |
| `Export filtered rows. $coordinate Keep it local.` | Check the filter dependency and continue the export. No push. |
| `Add currency to reports. Keep release on hold. $coordinate` | Carry the changed requirement to affected owners. Preserve the hold. |

If a message is queued, the old owner may still be delivering. Wait for
confirmation and check the actual queue before switching owners. If a
project, machine or provider can't see the other work, treat the answer
as partial. Even a complete project listing omits side chats and Workflow
steps. A quiet check can't guarantee exclusive access. Keep separate
worktrees even when the agents agree.

**Check who can move next.** Suppose two threads are updating the same
machine. The first needs the second's verification report. The second
needs the first to stop writing. If each waits for the other's entire run,
neither can finish. Instead, the first drains its writes and explicitly
releases the machine. The second checks the queue and destination, takes
over and sends the report. The first can stay open throughout.

Trace longer chains the same way. Agree on a specific event and a wait
limit. If the limit expires, check once for progress and surface any
remaining blocker. If both waits expire together, the successor may check
just before the owner releases. The owner should send one release notice
through the agreed channel, even after that timeout. Include the resource,
verified revision and pending work. Respect any pause.

If the owner disappears without releasing, keep writes on hold. Check
active writers and queued delivery, then ask me or an authorized lead to
reassign the specific work. Before taking over, verify the release or
reassignment and check that no prior writer or queued change can still
update the destination.

### A morning with three tasks

1. **Dashboard redesign.** Keep the existing owner in the mini's project
   checkout. Ask it to show two layouts. Leave its unfinished files there.
   After choosing one, ask for the implementation and a tested local commit.
2. **CSV export.** Start a new thread with **New worktree** from the current
   remote default branch. Ask for a tested local commit. Let the dashboard
   owner keep working. If I need to decide both designs at once, defer one.
3. **Urgent production defect.** Reproduce on the affected release. Prepare
   the fix in a separate worktree based on the project's actual fix target.
   Transfer delivery using the handoff below. Check deployment effects
   before authorizing a push.
4. **After the fix lands.** Have one owner inspect the new base and integrate
   compatible work in order. Test the interaction, such as exporting the
   filtered dashboard. A change to a shared filter may invalidate both sets
   of results. An unrelated typo rarely does. Run all required checks.

**Change the order safely.** Tell the previous owner to hold delivery and
confirm it has stood down. Check for active watches, pushes in progress,
auto-merge and queued merges. A queued instruction or a stopped thread
can't recall a server action. Resolve any pending delivery within its
authorization and check the destination again before handing it over.
While that is unresolved, the urgent fix can keep progressing locally.

After the hotfix, ask the next owner to combine the finished changes.

> You own local integration in a free checkout based on the updated main.
> Inspect the verified commits from the dashboard and export threads
> and any edits they left out. Preserve the
> urgent fix. Show that the exported rows match the current filter. Stop
> after local integration and tell me what remains unverified.

### What a worktree shares

Separate folders protect files and Git indexes. Two previews can still
reach the same app, database or output. Two distinct ports can point to
the same database. Check before running tests that write.

> Give each preview its own port, disposable database and output directory.
> Confirm which checkout and local changes each running process serves.
> If they share a resource that can't be isolated, take turns from a known
> test state. Leave the other preview running.

Use project-supported access to test services. Avoid copying credentials
into every checkout. A build marker, process working directory or observable
change unique to the new build can help verify the target. A commit ID
alone misses uncommitted edits. If a test hit the wrong server, repeat that
check against the intended build before relying on it.

In **agent-scripts**, both home instruction links follow the main checkout.
Keep experiments in a separate worktree even when the main checkout looks
idle. Editing the linked defaults changes what fresh sessions read.

### Example · A parser, an exporter and a guide

The parser changes how blank values are represented. Decide the representation
and an example row first. Have one worker implement the parser. In parallel,
another can design cases for the exporter against that row. Once the parser
commit exists, start the exporter from it. Let the owner update the guide
after checking the combined output.

> You own integration. Give the parser worker its own worktree and the
> agreed row. Return a local commit, check results and anything left out.
> Don't push. Have a reader check whether the exported row loses a zero.
> You handle the shared guide and final tests.

- For a new parallel writer, choose **New worktree** and the current remote
  default for independent work, or the local default without a remote.
  An agent launching a top-level thread without choosing a workspace
  gets the project root.
- A T3 delegate gets the brief. Specify input, editable area, stop point
  and evidence. It shares the checkout by default. Its isolated worktree
  starts from the parent's commit and omits dirty edits. For the exporter,
  first bring the parser commit into the parent's history or prepare the
  exporter's free checkout at that commit. Verify the folder and base
  before editing. A thread reference alone transfers no code.
- A fork or context merge can carry an idea. Use Git to bring back code.
  Check the worker's diff, missing files, actual test directory and revision.
  Keep heavy builds from competing for memory, caches or the same output.
- Integrate compatible work together. Run required checks and test the
  interaction on that result. If the base moved, inspect what changed.
  Revisit affected proof and mandatory gates at integration. Avoid rebasing
  every worker whenever an unrelated commit lands.

### Two features share a decision

| Situation | Decide once | What can proceed together |
| --- | --- | --- |
| Search UI and API | Pick a sample response, pagination and error behavior. Commit the contract locally if authorized. | Build the UI against that example and implement the API. Check both with the real service. |
| Currency and reporting periods both affect transactions | One writer owns the schema, migration order and data preservation checks. | Others prepare examples and test calculations. Implement against the stable schema and verify an upgrade from existing data. |
| Excel and PDF depend on a refactor | Identify the smallest stable refactor commit. | Start both from that revision. For a small change, let one owner do all three as ordered commits. |

### When a coordinator earns its place

Keep the feature owner for ordinary work. If I'm relaying decisions between
several related threads, one initiative owner can be useful for weeks.

When schema, API and UI decisions keep affecting each other, let the agents
reuse an existing lead or have one feature owner coordinate. An idle lead
can wake for a changed decision. A paused task stays paused. If I want a
dedicated thread, I can say “Create a coordinator thread for reporting if
one doesn't exist.” Creating a new top-level thread requires my request.
Keep the lead available between events. There's no automatic subscription
to every new thread. Run `$coordinate` again if the picture has changed.

> Own the learning experience until a learner can follow a path, understand
> a missing prerequisite and resume after a break. Route my feedback to
> the existing navigation and lesson workers. Sequence changes to shared
> routes, integrate and show me that journey. Bring me decisions that change
> it. Keep release on hold.

Send feedback there once. Give implementers the decisions they depend on
and workers doing a broad sweep only their assigned slice. Let the owner
handle results and tell me when I can try the combined experience. Leave
unrelated work outside. Keep this arrangement only if it reduces relays,
repeated decisions or testing on constantly changing bases.

For a migration spanning repositories, let the consumer test the proposed
library commit now and publish only once the producer has landed the
verified revision. If it lands differently, compare and retest what changed.

Agree on **one way back** for each dependency. Use a delegate's completion
notification, a PR watch for pending checks or an explicitly authorized
message back to the owner. A new request to an existing top-level thread
doesn't guarantee a completion notification. If there's no return path,
keep the task with the owner or bring the result back once myself. End
coordination when the last dependency is verified or handed off. Skip
scheduled status checks and duplicate dashboards.

> Coordinate the library and app until the app passes against the landed
> library commit. Tell me if the interface must change. Leave both releases
> on hold. No periodic reports.

Optional **Settings > Labs > Thread groups** keeps related top-level work
together across projects. Forks and newly launched threads can join
automatically. Delegates, side chats and Workflow steps stay separate.
Group actions can snooze or settle several threads. Check the affected
rows first. For an inbox that separates running work, leave groups off
and pin sparingly. Pinned and grouped threads stay in place. The Boring
sidebar also disables [Working](https://t3.codes/docs/thread-sidebar).

### Long runs

For work that should go on for hours or days without me, I start a pair
with [`$long-run`](../skills/long-run/SKILL.md), or `/long-run` at the start
of a message in Claude Code. I give the goal and what finished means.

> /long-run Make the notes app work offline. It's finished when I can edit
> the same note on two disconnected devices, reconnect and lose nothing.

The **Lead** builds, tests and commits on its own branch and worktree. The
**Monitor** writes down what it would accept before any work exists. Then it
checks each milestone, chooses what comes next and decides for me, so the
Lead doesn't stop to ask. It never edits and wakes only when the Lead or I
write to it.

Both thread titles start with the T3 project name, so I can type `@maskr`
to find `maskr Monitor` and `maskr Lead`. Separate runs in the same project
get a short topic after the role, as in `maskr Monitor - import`.

| Role | Codex | Claude |
| --- | --- | --- |
| Monitor | Astra Max | Opus Max |
| Lead | Astra Persistent | Opus High |
| The Lead's workers | Astra High | Opus High |

The pair uses the app I start it from. I can mix them, for example “with
the Monitor on Claude”, so a different model checks the work.

- Starting takes a few minutes. The Lead waits until the Monitor has set its
  criteria and looked for gaps in my finish line.
- The Monitor settles the approach, whether a milestone passes, what to drop
  and what comes next. If I write to either thread, that overrules it.
- In a private repo the Lead pushes its branch as a backup, and the Monitor
  decides what gets merged into `main` if a push there doesn't deploy or
  publish anything. To choose myself, I say so when I start. In a public
  repo the commits stay on that machine and nothing is merged.
- Neither can spend money, release, publish, contact anyone, delete what the
  Lead didn't make or lift a hold I set. Those go on a “For the user” list
  in the plan, with anything I have to do in person, and the work moves on.
- I go to the Monitor for decisions, results and follow-ups. It snoozes
  between reviews unless it's answering me or needs me to do something
  in person. In that case the first line tells me what would help.
- At the end the Lead verifies delivery, sends the evidence to the Monitor
  and snoozes. The Monitor stays in my waiting list with its assessment,
  including what actually landed and anything left for me. If the Lead
  can't reach the Monitor, it stays visible with the result and the reason.
- I can ask either thread a question without restarting work. If I ask for
  more work, the Monitor coordinates it with the same Lead. When I accept
  the finished run, the Monitor checks that both threads can close and
  settles the Lead first, then itself.
- The run goes on past the finish line while the Monitor finds work worth
  doing for the goal. For an open-ended run I say that I'll pick the good
  parts later. Then nothing is merged and it stops only at the usage limit.
- On Codex the Lead starts nothing new from 97% of the weekly limit and
  finishes by 99%, because work past the limit can [use credits I already have](https://help.openai.com/en/articles/12642688)
  without asking. I can give another limit or a stop time instead.
- Runs on one machine compete for builds and tests, and runs on one provider
  share its limit.
- `$long-run preview` shows both briefs and starts nothing.

### What am I waiting for?

| I need | How to know it's ready |
| --- | --- |
| One particular run | Give the owner that run. Check whether it succeeded, failed or stopped. A newer turn may be doing different work. |
| Work the owner delegated | Use its completion notice. If the final answer depends on background work, check the owner's eventual result. A long-lived preview server can stay up. |
| A decision or a verified milestone | Ask the responsible owner to return the decision or proof. Verify the named artifact on the intended machine. |
| Required PR checks or reviews | Leave one parent watching the PR. Look at the actual gates on the current revision before landing. |

> Continue once revision B is installed and verified on both machines.
> Have the rollout owner return the installed version and exceptions per
> machine. If only one reports back, keep the other on hold and tell me
> which verification is missing.

A publication report answers a different question from an installation
report. If this becomes a recurring multi-stage process with stable checks
and approvals, consider **Workflows** in Labs. For a single thread with
measurable criteria, a supported provider's `/goal` can continue across
turns. Check for an active turn first, since setting a goal can interrupt it.
Neither choice grants delivery permission.

### What Pulse can tell me

Use T3 Code's own **Working** section and notifications day to day.
[T3 Pulse](https://github.com/cpaikr/t3kit/tree/main/pulse) is useful when
I'm in another app and want a persistent local panel with direct links,
including side chats. It reads this machine's metadata. Other machines,
hidden work and some requests can be missing. A reply I visited can still
leave a task unfinished. Check the owner in T3 for the current decision
and the actual artifact for completion.

In builds with split counts, `T3  2 · 5` means two requests and five
items to review. A lone number counts requests. Check the menu labels on
older builds. Turn on **Hide names** before sharing the screen. This
affects Pulse only. Keep one routine alert channel. Reserve `pushover`
for an explicitly requested phone alert with a safe description.

Pulse never tells agents to wait, sends answers or changes the inbox.
Use `$catch-up` for one interrupted task and `$coordinate preview` for
overlap between owners. I don't need to register dependencies in Pulse.

## Reviewing the result

The owner should tell me what changed, what passed on which version and
what remains. If another step is needed, name who owns it and what
unblocks it. A short answer is enough.

> Fixed locally. I reopened the empty export and found all six headers.
> The populated example still matches. Nothing was pushed.

> Both installed copies match the published revision on the mini. A fresh
> Codex session found it. Claude discovery is still unverified. I’ll check
> that host when it reconnects.

Start with the change I'd have the hardest time detecting or undoing.
Ask to see the behavior, what was checked on which version, any omissions
and decisions taken on my behalf. A narrow change can end with one convincing
example and the project's required checks.

| Change | What I inspect |
| --- | --- |
| Bug fix | The original failure and the same case after the fix. |
| Interface | The replay, then what the agent suggests trying in the live build. Ask whether it covered a narrow width, keyboard use and an empty or error state. |
| Calculation | Independent expected amounts, including a case where a plausible wrong answer still balances. |
| Test, fixture or CI change | Whether the original mistake would still fail. Ask why any expected result or required check changed. |

For example, allocating 10.00 equally across three rows can yield 3.33,
3.33 and 3.34. All three placements of the extra cent balance. If the rule
assigns the remainder to the last row, check that row independently.
Agreement with a previous export proves only that the two versions agree.

> Review the requirement, sample inputs and saved result first. Try to
> disprove the most important claim. Show a reproducible counterexample
> or what you checked and couldn't rule out. Read the author's reasoning
> afterward. Leave the files alone.

For a material result, repeat one decisive check myself. Treat unexplained
differences as open even when the suite passes.

## How far should it go?

| What I say | Endpoint |
| --- | --- |
| “Review this” or “Where are we?” | Evidence and advice. No changes. |
| “Implement and verify locally” | Changed files and checks. Specify a local commit if I want one. |
| “Push the verified fix to main” | In a solo repo, direct fast-forward if permitted, tested and easy to undo. Fetch and inspect all outgoing commits first. |
| “Open a PR and leave it ready for me” | Publish the intended branch and PR. Resolve authorized work, report remaining checks and leave merging to me. |
| “Assess the feedback and draft replies” | Read-only. I can review proposed responses before anything is sent. |
| “Address feedback on this PR” | Under the PR workflow, fix, test, push and reply on that PR. Merging requires separate authority. |
| “Land after required checks” | Use the authorized delivery path. Verify the actual destination and commit. Release only when requested. |

Risk sets the route. A large reversible documentation change can go direct.
A one-line sign change that can silently misstate a total deserves a PR,
an independent example and the required review. Use a PR for collaboration,
hard recovery or checks that must pass first. Follow project policy, including
[the cpaikr rules](https://github.com/cpaikr/.github/blob/main/docs/development-policy.md).
For high-risk PRs the default is one CodeRabbit request where permitted.
Keep restricted material out of external review. Check deployment effects
before publishing. A tag may be the production step.

If a check **must pass before landing**, a run triggered only by pushing to
main comes too late. Ask for a permitted way to run it on the proposed
revision. Investigate failed checks, diagnose missing triggers and use a
PR watch for pending requirements. Keep one owner watching.

**Stack only for separate reviews of dependent changes.** For one reviewer
and one release, prefer reviewable commits in order. If separate gates matter,
ask for a short stack, specify the staging destination and scope any base
changes or rewrites. The [PR workflow](../skills/github-pr/workflows/stacks.md)
lands one verified layer at a time. Promotion is separate. T3's bulk merge
can include lower layers. Its remote rebase can restart checks and leave
the local checkout behind. Revisit Graphite only if maintaining several
dependent reviews becomes a recurring cost.

## When I come back

If the next step is clear, just continue. If I have forgotten why a task
matters, use [`$catch-up`](../skills/catch-up/SKILL.md) in the owner
or `/catch-up` in Claude Code. Add `preview` for read-only advice.

- **CONTINUE** leaves the thread open and names the next step or missing
  evidence.
- **DROP** means the requested outcome is verified or superseded. If the
  current thread owns it and has no remaining obligations or cleanup risks,
  catch-up asks T3 to settle it at turn end. A queued message or failed
  turn cancels the request. A hold, pending handoff, active PR watch or
  failed action keeps the thread open.

In a fresh thread, include the handoff. Checking another owner's result
leaves both threads alone. Catch-up grants no permission to change files,
close PRs, stop watches or clean up resources.

> `$catch-up` Did the replacement on main fix the empty export? Keep the
> release hold.

A good answer might be “DROP the duplicate fix. The replacement passes
the empty-file case on main. I left this thread open because the release
is on hold. Check the next packaged build.”

**Leave just enough to resume.** Keep discussion and disposable progress in
T3. Keep the actual diff in Git, review state on the PR and decisions that
survive the session in the project's existing notes. Update a note when a
decision or next step changes. Put durable project rules in `AGENTS.md`.
Preserve the reason behind a surprising choice through compaction. For a
risky interruption, name the owner and the next event. Check the owner's
messages or permitted `pendingBackgroundTasks` in its project listing.
Leave `task_status` and unread child results for the parent. Reading them
can mark a result delivered. An empty listing alone proves little.

> Mini, export branch at `abc1234`. Keep zero distinct from blank because
> the importer treats blank as missing. Header test passed. The Windows
> sample is local only. Export owner to verify that sample when Windows
> reconnects. Release on hold.

**Snooze** defers attention while work continues. Timed or indefinite
snoozes can end early for a new question, approval, error or message.
Another thread finishing won't wake this one by itself. Arrange the
return message first or choose a time to check back. **Stop** interrupts
work and delegated children. Check what they left.

**Settle** after verifying the requested endpoint. It stays searchable and
a message reopens it. Settlement can also happen automatically after
inactivity or PR closure. Check **Settings > Threads** and the thread's
**Auto-settle behavior** for a long-lived owner. Settlement can stop PR
watches and trigger project cleanup actions. **Archive** hides the thread
from normal search and blocks new messages and scheduled sends. Neither
state proves a branch is safe to delete.

## Changing machines

1. **Changing screens** — Connect to the same mini environment and open the
   same thread. Keeping the checkout there avoids a second working copy.
2. **Needing one machine-specific check** — Delegate just that check to the
   linked machine. Give it a reachable revision or an approved local source
   and ask for the actual version tested and result. A commit ID alone won't
   transfer the files. If offline, continue independent work and label the gap.
3. **Moving execution** — Finish or stop children, inspect their edits and
   leave the hold and next check. For eligible Git work use **Continue on
   another machine** while idle, or ask for a move and confirm the card.
   A move transfers work and may transfer sensitive files. Review scope first.

On arrival, follow the moved copy and check the new worktree, head, dirty
files and prerequisites. A busy branch can leave a detached head. Ignored
fixtures, child conversations, running services and schedules stay on
the source. Preserve needed reports in the owner before moving. Check
the move report for unpushed child branches under `t3code/moved/`. Check LFS,
submodules and size limits before a large move. Verify any approved Git
handoff at the destination before retiring the source. Moving never implies
permission to push. Keep ordinary non-Git engagement folders on Windows.

Before following a handoff, check that the receiving project, machine and
provider are allowed to see the material. If unclear, reopen it where
access is approved. When switching providers, repeat critical holds and
identify the exact artifact. Long histories can be shortened and prior
attachments omitted. Use `@` for a linked reference. Dragging from an unlinked environment can
attach a transcript. Keep engagement context within its approved boundary.

## Can a fresh session run this project?

For repeated checks look in **Settings > Projects > Actions**. Import the
[project actions](https://t3.codes/docs/t3-json) you want from `t3.json`.
Agent-scripts offers catalog and portable checks. T3Kit offers Pulse tests,
formatting, Clippy and an isolated macOS package check. Run them on demand.
These definitions leave startup, settlement and installed skills alone.
See each project's setup instructions for prerequisites.

Try this when adopting a repo, adding a second writer, revisiting the build
or answering the same setup question again. Start a fresh session. In a
project synced with the `dev` profile, use [`$agent-readiness`](../skills/agent-readiness/SKILL.md)
in Codex or `/agent-readiness` in Claude Code.

| Request | What I get |
| --- | --- |
| `$agent-readiness` | The agent chooses a representative change, inspects the project and runs useful checks in isolation when practical. |
| `$agent-readiness Can two agents independently check lesson resumption?` | The agent focuses on that workflow. If the viewer requires shared staging, it can still run offline checks and explain what they leave unverified. |
| `$agent-readiness inspect` | A strictly read-only assessment from local evidence. Asking for a read-only review in plain language works too. |

The plain command is usually enough. The agent starts with cheap checks
and weighs whether a larger run would change the answer. It tells me what
I can delegate for the workflow it examined, where it needs me, what it
observed or inferred and what it skipped. It ranks up to three improvements
by benefit and effort.

Choose which improvements to implement afterward. For example, if a test
uses the exporter itself to predict the output, ask for a regression case
with an independently specified row and a demonstration that it catches
the original error.

Without the skill, ask directly.

> Follow the existing setup in a clean checkout. Use synthetic data to
> demonstrate one working case and one expected failure. Tell me exactly
> how to repeat both and which steps depended on my machine. Leave my
> existing services, credentials and personal settings alone.

- **Startup.** Put the shortest working setup, startup and check commands
  in the project's existing README or contributor guide. Point to them
  from project instructions if agents miss them. Prefer commands both
  Codex and Claude Code can run.
- **Inputs.** Keep a small deterministic example and an independent
  expected result. Make rare states reachable. For lessons, seed one
  missing prerequisite and one partly completed path. Confirm the first
  explains the block and the second resumes at the correct lesson.
- **Isolation.** Identify the resources each run writes, how to choose
  separate locations and how to stop only that run. Keep test access
  scoped. For irreversible operations, check actual permissions and
  required checks. A written instruction alone cannot enforce a boundary.
- **Proof.** Ask a fresh session to reproduce both cases. Fix the specific
  missing command, input or access prerequisite. A stable repeated
  procedure can earn a project skill later.

For **agent-scripts**, start with the [portable checks](../README.md#validation).
The [cross-host pilot](desktop-skills.md#cross-host-pilot) checks a different
question. Can both hosts find the intended version, use the right guide
and leave manual skills idle on a nearby request?

## Engagement work

**One writer per deliverable, usually on Windows.** Use the engagement's
own instructions and versioning rules. Read linked sheets and source files
first. Keep evidence, analysis, drafts and review notes inside the engagement.
Use neutral thread titles. Keep private material out of shared repos, public
searches, unrelated model sessions and notifications.

> Reconcile this period's total to the revised schedule. Preserve the
> original, trace each difference to a sheet and cell or source page, and
> prepare a review copy. Don't send it.

1. Identify the entity, period, currency, units, cutoff and source versions.
   Record the page, table or cell behind each material figure. Separate
   sourced amounts, assumptions, estimates and unresolved questions.
2. For material or high-risk figures, get an independent calculation from
   source. Use a separate reader only within the engagement's permissions.
   With a changed schedule, identify which formulas, tables and narrative
   depend on it. Avoid two agents saving the same workbook, even from
   different machines.
3. Reopen the saved copy in the target application. Check calculation and
   links, signs, rounding, totals and unexplained differences. Compare the
   saved versions and inspect affected rendered pages for clipped text,
   stale figures and unintended changes. Describe sampling limits.
4. Report the review copy, source revision, checks and open exceptions in
   the engagement. Separate prepared, reviewed and actually delivered.
   Keep unsupported conclusions on hold. I sign off on material judgments.
   Sending requires authorization.

A quiet [xllock hook](../plugins/xllock-audit/README.md#limits) is weak
evidence. It runs after shell calls. A UNC working directory can lead Codex
to check the wrong folder. Use the local Windows engagement folder or a
mapped drive and verify the actual saved version in Excel.

**Example.** The new schedule shows 1,240 in thousands. The draft says
1,240 in whole units. Check the source heading and workbook scale before
changing the number. Reconcile the corrected figure to the narrative and
reopen the output. A matching digit string alone proves little.

For research, read originals behind converted text and check the applicable
edition and date. On the mini, use `~/Learning`, then `/Volumes/Learning`
read-only if needed. Save outside both. Change the library only in Windows
`Documents/Learning`. Engagements live in Windows `Documents/Audit`, available
on Mac at `/Volumes/Audit`. If the share is offline, keep background research
separate from conclusions that need the missing source.

## Skill shortcuts

In T3 type `$` for the selected provider and environment. In Codex use
`$name`, in Claude Code `/name`. Manual skills need explicit invocation.
If one is missing, check the host, the manifest and the installed revision
in this exact worktree. Git omits generated placements. Check environment
and project visibility in [Settings > Tools](https://t3.codes/docs/tools),
including `disabledSkills`. After a change, **Restart agent session** and
check again. See [discovery](desktop-skills.md#check-discovery-first).

For future names try **Settings > Threads > Text generation > Thread title
instructions** with “Use a short English title naming the outcome and
distinguishing target. Omit status, client names and private details.”
Regenerate one title in T3. Use `rename-threads preview` only for a batch.
The inherited Rename threads action has its own launcher and model choice.
Check its installed skill version before relying on it.

| Need | What to reach for |
| --- | --- |
| Resume, choose a model, tidy the inbox | [`proceed`](#let-the-owner-choose) to continue, `catch-up` to decide whether work remains, `which-model` for a reusable prompt, `rename-threads preview` before a naming pass. All manual. |
| Keep building for hours or days | Manual [`long-run`](#long-runs) starts a Lead and a read-only Monitor that decides for me. Add `preview` to read both briefs first. |
| Understand or change code | `explore-repo` for upstream source, `modern-go` or `modern-rust` for version constraints. Ask directly for a local comparison. |
| Decide what to delegate | Manual [`agent-readiness`](#can-a-fresh-session-run-this-project) chooses useful isolated checks. Add `inspect` for a read-only review. |
| Review open threads | [`triage-threads`](#what-should-i-handle-first) ranks decisions across projects. [`coordinate`](#review-unsettled-threads) reviews one project's ownership and cleanup. Both are manual. |
| Research a dependency or explore a design | `context7-cli` for current library syntax, `impeccable` for interface alternatives. Keep private details out of queries. |
| Integrate or deliver | `merge-branch` for actual Git integration or a dry plan, `github-pr` for PRs and feedback. Explicit `cleanup-branches` covers local and remote branches by default. Add `preview` for inspection only. |
| Learn or reconcile documentation | Manual `teach-project` for a revision-specific lesson, `harmonize-docs changes` for affected docs. |
| Prepare a source or check a deliverable | `pdf-to-markdown` for a saved conversion. Ask directly for a summary. On Windows, `aitasks` reads figures from its tray app. Where installed, use `xllock` for versioned workbooks and `xldif`, `docdif` or `pptdif` to compare outputs. |
| Work inside an engagement | Check its own skills first. Examples include `kasb` for standards research, `mus-sampling` for sampling, `dcf` for a valuation and `report-prose-review` for narrative review. Availability depends on the [project profiles](skill-registry.md#desired-sets) and access. |
| Maintenance | Manual `sjskills` for managed placements. `t3-settings-sync` is a [source-only guide](../skills/t3-settings-sync/SKILL.md) for selected preferences. `storage-cleanup`, `windows-cleanup` and `codex-cleanup` separately cover space, Windows performance and Codex data. |
| An exceptional phone alert | Ask for `pushover` once. Use status alone for sensitive work. |

## When to step in

- **Two writers, repeated rebases or repeated full tests** — Freeze competing
  delivery. Ask for the commits and remaining edits. Pick one integrator.
- **An unresolved decision would invalidate several tasks** — Pause only
  the dependent work. Ask for the smallest example that separates the options.
- **A green result came from a different build, machine or period** — Ask
  which artifact was checked and repeat the missing check there.
- **The owner keeps reporting no change** — Remove the recurring check when
  authorized. Use the relevant wake or a single reminder for a real deadline.

> Identify active worktrees, commits, outstanding edits and any queued
> delivery. Recommend the simplest order that preserves all work. Keep
> this inspection read-only.

## When I keep correcting the same thing

Ask what information, access or check would have prevented the repeat.
Apply the smallest fix where the next agent will find it.

| Recurring intervention | First place to improve |
| --- | --- |
| I keep identifying the correct version | Handoff or build identification |
| The same edge case breaks again | A small fixture and regression check |
| I keep supplying the same project decision | Existing project notes or project `AGENTS.md` |
| A complicated sequence needs repeated explanation | A project command, or a skill if it requires judgment |
| An action must be impossible without approval | Enforceable tool permissions or a required gate, reviewed on each host |
| The same preference matters across unrelated projects | One short global default if the existing guidance is insufficient |

Try the fix on the next real case. Drop rituals that create extra work
without preventing a repeat. No separate tracking log is needed.

See the [design evidence and catalog decisions](t3-workflow-review.md)
for the history sample, product limits and why these defaults were chosen.

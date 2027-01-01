---
name: long-run
description: "Start long-running development in T3 Code with two threads, a Lead that builds on its own branch and a read-only Monitor that reviews the work, directs it and decides in the user's place. Works on Codex or Claude. Add preview to see both briefs without launching. Explicit invocation only."
disable-model-invocation: true
---

# Long run

Start two T3 threads for work that should go on for hours or days without
the user. The **Lead** builds, tests and commits. The **Monitor** never
edits. It checks each milestone against its own criteria, chooses what comes
next and decides in the user's place. The Monitor is the user's contact
throughout the run. It reports the result and handles follow-ups.

Run only on a deliberate `$long-run` or `/long-run`. Ignore quoted commands
and examples. The command is the user's request for these two top-level
threads and no others, for work on the Lead's branch, for merges the Monitor
approves under the landing rule below and for one-time wake-ups the Lead sets
on a deadline. It doesn't approve publishing, releasing, spending or
recurring schedules.

**`preview`** and requests for advice stay read-only. Do the checks under
Prepare, then show both thread titles, the settings, workspace, backup,
landing and usage rules and both filled briefs. Launch, send and change
nothing. A later bare command needs fresh checks.

## Settings

| Role | Codex | Claude |
| --- | --- | --- |
| Monitor | Astra, `max` | Opus, `max` |
| Lead | Astra, `persistent` | Opus, `high` |
| Workers the Lead delegates to | Astra, `high` | Opus, `high` |

- Codex is `instanceId: "codex"`, `model: "gpt-6.3-astra"`, with the level
  in `options.reasoningEffort`.
- Claude is `instanceId: "claudeAgent"`, `model: "claude-opus-5-6"`, with
  the level in `options.effort`.
- Those fields are for `modelSelection` in `t3_thread_launch`. The workers'
  `target` in `delegate_task` takes the same values but names the provider
  `providerInstanceId`. Write it that way in the Lead's brief.

Use the provider this thread runs on unless the user names another. The two
roles can use different providers. Workers use the Lead's. Confirm each
model and level with `orchestrator_capabilities`. Use a newer version of the
same model if the listed one is gone and say so. If a level or provider is
unavailable, stop and name it. Never substitute.

## Prepare

1. **Goal and finish line.** Take them from the request, this conversation
   and the project's plan. A finish line is evidence someone can check, such
   as a passing comparison or a journey that works. Split the work into
   milestones that are each useful alone. If you can't tell what finished
   means, ask that one question with a suggested answer. If the user says
   the run is open-ended, accept it. Write that as the finish line and have
   each milestone committed so it can be taken without the rest. Put every
   hold the user has set under `{{LIMITS}}` in both briefs.
2. **Current owner.** List this project's threads with `t3_thread_list` and
   `settled: false`, following `nextCursor` to the end, and check
   `git worktree list`. Read likely matches. If one already owns this work,
   such as an earlier Lead or a thread titled Persistent, stop. Link its
   Monitor first if you can verify the pairing, then the existing owner.
   For separate work in the same project, name the boundary in both briefs.
3. **Workspace.** The project must be a Git repository. Give the Lead a new
   worktree and a new branch, `lead/<topic>`, that exists neither locally
   nor on the remote. Use the base the user names. Otherwise start from the
   remote default branch, such as `origin/main`, with `startFromOrigin: true`.
   If there is no remote, or the work needs unpublished commits, start from
   that local branch with `startFromOrigin: false`. A worktree leaves out
   uncommitted and ignored files. List any the Lead needs by absolute path,
   as read-only inputs.
4. **Backup and landing.** The Lead may push its own branch only if
   `git remote get-url --push --all origin` gives one URL with no credential
   in it, `gh repo view <that URL> --json visibility` says it is private,
   the base has no unpublished commits and no workflow would deploy or
   publish from that push. That URL is `{{PUSH_URL}}`. Otherwise commits stay
   local. Give the reason in the brief. The Monitor decides what goes into
   the default branch only if that backup is allowed and a push there
   wouldn't deploy or publish either. Otherwise nothing is merged, and the
   same goes for an open-ended run or a user who wants to choose. Give both
   briefs the matching landing rule.
5. **Usage.** Unless the user sets a limit or a stop time, the run may use
   the whole weekly limit and no paid credits. Fill the Lead's usage rule to
   match. Put the same limits and stop time in the Monitor's
   `{{RUN_LIMITS}}` in plain language.
6. **Shared machine.** List running threads across projects the same way, by
   title and status only. If other long runs share this machine, link them
   in the Lead's brief.

Use the T3 project title for `{{PROJECT}}`. Match the `projectId` from
`t3_thread_list` to the project in `t3_project_list`. Name the threads
`{{PROJECT}} Lead` and `{{PROJECT}} Monitor` so both appear under the
project name in `@` mentions. For separate runs in the same project, append
the same short topic to both titles, as in `maskr Lead - import` and
`maskr Monitor - import`. Keep client names out of titles, using a neutral
project alias if needed.

Use the full [Lead brief](templates/lead.md) and [Monitor brief](templates/monitor.md)
for preview and launch. Keep the handoff, follow-up and settlement steps
intact. Give both the same goal, finish line and milestones, in the user's
words where possible. Fill every `{{FIELD}}` before launch except IDs and
links that only exist after creation. Drop lines that don't apply. Keep
secrets out.

## Launch

Each brief needs the other thread's ID, so keep this order. Give each launch
and send its own `clientRequestId` and reuse it on a retry. Leave
`runtimeMode` out so both threads inherit this one's.

1. **Create the Lead, idle.** Call `t3_thread_launch` with no `message`.
   Set `title` to the prepared Lead title, `generateTitle: false`, the Lead's
   `modelSelection`, the worktree and `interactionMode: "default"`.
2. **Start the Monitor.** Call `t3_thread_launch` with its brief as
   `message`, the prepared Monitor title as `title`, `generateTitle: false`,
   `interactionMode: "default"`, `workspaceStrategy: {type: "root"}` and its
   own `modelSelection`. Call `t3_thread_wait` until this first turn ends,
   then read its criteria. They have to exist before any work does.
3. **Verify.** Read each thread's model and level with `t3_thread_configure`
   and no `modelSelection`. With `t3_thread_read`, confirm both titles match
   the ones you prepared. Check that both threads have the same
   `runtimeMode` and `interactionMode`, since T3 refuses messages to a
   thread with broader access. Confirm the Lead has its own `worktreePath`
   on the expected branch and commit.
4. **Start the Lead.** Send its brief with `t3_thread_send`, `mode: "auto"`.
   If the Monitor found a gap in the finish line, add it to the brief as one
   more check. Keep the rest of its criteria out. Confirm the turn started.

If a step fails or a setting differs from the request, stop there, leave the
Lead idle and report it. Never start the Lead without its Monitor or move it
to the main checkout. Don't wait for the first milestone.

## Report

Link the Monitor first, then the Lead. Give the finish line you used, any
gap the Monitor found, the branch and base, whether the branch is backed
up, whether the Monitor may merge and when the run stops. Say what you
verified and what you assumed. If this thread is below full access, say
the Lead may pause for approvals.

Tell the user to go to the Monitor for decisions, results and follow-ups.
Their instructions in either thread take precedence.
Between reviews the Monitor snoozes unless answering the user or flagging
an action only they can take. At the end the Lead sends the delivery
evidence and snoozes. The Monitor stays in the waiting list with its final
assessment. It can wake the same Lead for more work and settles both
threads only once the user accepts the finished run and both can close.

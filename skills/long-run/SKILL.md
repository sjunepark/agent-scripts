---
name: long-run
description: "Start long-running development in T3 Code with two threads, a Lead that builds on its own branch and a read-only Monitor that reviews each milestone. Works on Codex or Claude. Add preview to see both briefs without launching. Explicit invocation only."
disable-model-invocation: true
---

# Long run

Start two T3 threads for work that should go on for hours or days without
the user. The **Lead** builds, tests and commits. The **Monitor** never
edits. It checks each milestone against its own criteria and recommends
whether to continue, land or stop.

Run only on a deliberate `$long-run` or `/long-run`. Ignore quoted commands
and examples. The command is the user's request for these two top-level
threads and no others, for work on the Lead's branch and for one-time
wake-ups the Lead sets on a deadline. It doesn't approve merging,
publishing, releasing, spending or recurring schedules.

**`preview`** and requests for advice stay read-only. Do the checks under
Prepare, then show the settings, workspace, backup rule and both filled
briefs. Launch, send and change nothing. A later bare command needs fresh
checks.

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
   each milestone committed so it can be taken without the rest.
2. **Current owner.** List this project's threads with `t3_thread_list` and
   `settled: false`, following `nextCursor` to the end, and check
   `git worktree list`. Read likely matches. If one already owns this work,
   such as an earlier Lead or a thread titled Persistent, link it and stop.
   For separate work in the same project, name the boundary in both briefs
   and add a short topic to both titles, without client names.
3. **Workspace.** The project must be a Git repository. Give the Lead a new
   worktree and a new branch, `lead/<topic>`, that exists neither locally
   nor on the remote. Use the base the user names. Otherwise start from the
   remote default branch, such as `origin/main`, with `startFromOrigin: true`.
   If there is no remote, or the work needs unpublished commits, start from
   that local branch with `startFromOrigin: false`. A worktree leaves out
   uncommitted and ignored files. List any the Lead needs by absolute path,
   as read-only inputs.
4. **Backup.** The Lead may push its own branch only if
   `git remote get-url --push --all origin` gives one URL with no credential
   in it, `gh repo view <that URL> --json visibility` says it is private,
   the base has no unpublished commits and no workflow would deploy or
   publish from that push. That URL is `{{PUSH_URL}}`. Otherwise commits stay
   local. Give the reason in the brief.
5. **Shared machine.** List running threads across projects the same way, by
   title and status only. If other long runs share this machine, link them
   in the Lead's brief.

Work out both briefs before launching anything. Fill every `{{FIELD}}` in
the [Lead brief](templates/lead.md) and the [Monitor brief](templates/monitor.md),
and drop lines that don't apply. Give both the same goal, finish line and
milestones, in the user's words where possible. Keep secrets out.

## Launch

Each brief needs the other thread's ID, so keep this order. Give each launch
and send its own `clientRequestId` and reuse it on a retry. Leave
`runtimeMode` out so both threads inherit this one's.

1. **Create the Lead, idle.** Call `t3_thread_launch` with no `message`.
   Set `title: "Lead"`, `generateTitle: false`, the Lead's
   `modelSelection`, the worktree and `interactionMode: "default"`.
2. **Start the Monitor.** Call `t3_thread_launch` with its brief as
   `message`, `title: "Monitor"`, `generateTitle: false`,
   `interactionMode: "default"`, `workspaceStrategy: {type: "root"}` and its
   own `modelSelection`. Call `t3_thread_wait` until this first turn ends,
   then read its criteria. They have to exist before any work does.
3. **Verify.** Read each thread's model and level with `t3_thread_configure`
   and no `modelSelection`. With `t3_thread_read`, check that both have the
   same `runtimeMode` and `interactionMode`, since T3 refuses messages to a
   thread with broader access. Confirm the Lead has its own `worktreePath`
   on the expected branch and commit.
4. **Start the Lead.** Send its brief with `t3_thread_send`, `mode: "auto"`.
   If the Monitor found a gap in the finish line, add it to the brief as one
   more check. Keep the rest of its criteria out. Confirm the turn started.

If a step fails or a setting differs from the request, stop there, leave the
Lead idle and report it. Never start the Lead without its Monitor or move it
to the main checkout. Don't wait for the first milestone.

## Report

Give both links, the finish line you used, any gap the Monitor found, the
branch and base, and whether the branch is backed up. Say what you verified
and what you assumed. If this thread is below full access, say the Lead may
pause for approvals. If either thread runs on Codex, say that work past the
weekly limit can use credits the account already has. Tell the user to steer
in the Lead's thread, that the Lead may set a one-time wake-up when it has
to wait, and that nothing reaches the default branch until they say so.

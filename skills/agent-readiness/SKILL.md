---
name: agent-readiness
description: "Assess what a fresh agent can do independently in this project. Inspect first and verify in isolation where useful. Use inspect for a strictly read-only assessment. Excludes routine test runs and implementation. Explicit invocation only."
disable-model-invocation: true
---

# What can I delegate in this project?

Run only on explicit invocation. If a file search surfaced this guide, answer
the ordinary request without starting the workflow.

Assume a fresh agent has no prior conversation, prepared data or running
services. Find the first point where it would need the user, if any.

## Start with inspection

- **`$agent-readiness` or `/agent-readiness`** — Inspect first, then run
  useful, low-cost checks in isolation wherever practical. Choose the depth
  yourself based on the requested scope, evidence, cost and risk. Don't ask
  the user to pick a mode.
- **`$agent-readiness inspect` or `/agent-readiness inspect`** — Strictly
  read-only. Apply the same limit whenever the user asks for read-only or
  source-only review. Read local files and metadata only. No project code,
  setup, builds, tests, services, temporary copies, writes or network access.
  Trace outcomes on paper and go straight to the decision after inspection.

Respect narrower limits throughout. Preserve the checkout and environment.
Report in chat. Leave fixes, installation and publication for separate
authorization.

## Trace one real task

Use the requested task or choose a common change from the project's examples,
tests or history. Identify the component, revision and relevant local changes.
Bound conclusions to the slice examined. Check instructions against source,
scripts, fixtures and CI. Use file names and status to identify omissions.
Leave unrelated drafts, secrets and private inputs unopened.

1. **Find and start.** Can the agent find the authoritative source, understand
   what to change and reproduce the build or entry point? Look for steps that
   only work with a warm cache, ignored file or machine-specific setup.
2. **Reach and observe.** Trace one success and one meaningful failure or edge
   case with safe synthetic inputs. Can the agent reach both states, inspect
   the actual output and tell what went wrong? Use the public API for a
   library, the rendered interaction for a UI or the saved result for an exporter.
3. **Know it's right.** Derive the expected behavior from a contract, worked
   example or independent calculation. Would the existing check catch a
   plausible wrong answer? A passing test that derives its expected value
   from the implementation gives weak evidence. Check whether the agent
   could still verify the result directly without involving the user.
4. **Work in parallel.** Trace ports, databases, caches, generated files and
   other mutable resources where relevant. Can two checkouts run independently
   and identify which build each is exercising?
5. **Finish.** Identify the required checks, when they run, the evidence a
   reviewer could reproduce and where authorization is needed. Separate
   deliberate human decisions from avoidable requests for help.

## Verify what matters by default

Identify the uncertainty most likely to change the delegation decision.
Prefer a focused example or test over a costly build or full suite. Widen
only when the extra evidence justifies the cost. Stop when further checks
would add little. If nothing useful can run safely, explain why.

Inspect commands and their side effects first. Use a clean disposable copy
of the requested revision, defaulting to the checked-out commit. If the task
concerns local edits, include just those changes in isolation or report the
gap. Disclose excluded edits or missing inputs. Keep temporary data, outputs
and services separate from other runs. Avoid real credentials, sensitive
data, production or shared services and external side effects. If a step
cannot be isolated or needs unavailable access, skip that step, explain the
prerequisite and continue independent checks.

Establish expected results before running the smallest representative
commands. Compare both observed outcomes with those expectations, including
the reason for an expected failure. Confirm the result belongs to this
build. Distinguish a workaround from success with the documented procedure.
For example, if the viewer needs staging access, exercise its offline
rendering test and leave the browser interaction unverified.
Stop only services you started and clean up only your own disposable state
as permitted by project rules.

## Give a short delegation decision

Lead with what the user can delegate for the workflow examined and the first
point that needs help, if any. Cite paths or commands, inputs and outcomes.
Separate observations from source-based conclusions. Say what you skipped
and why, including any important remaining uncertainty. Separate a limit
of this machine from a missing project capability. Give enough detail to
repeat the decisive checks.

Rank up to three concrete improvements by benefit relative to effort. For
each, name the intervention it would remove, the smallest change, relative
effort and how a fresh session could prove it worked. Keep effective existing
practices. Omit unsupported suggestions and numerical scores.

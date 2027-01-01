# Choose the next T3 decision across projects (2027-01-01)

- [Thread triage](skills/triage-threads/SKILL.md) is manual in both apps.
  It ranks shared decisions, respects a time budget and rechecks targets
  before acting. The existing project and single-thread commands keep
  their original scope. A live read-only pass found the same decision in
  several projects and a newer answer while the review was in progress.
- Tried the [cases](skills/triage-threads/evals/evals.json) with disposable
  project copies on this Mac. Codex CLI 0.180.0 (Astra high) and Claude
  Code 2.1.358 (Opus 5.6, default effort) left a general question alone.
  With entry hash prefix `a1660f94`, both refused to settle a mock FAQ
  with a queued correction. Both settled only the approved clean FAQ and
  read back the new state.
- An early preview offered to send an answer. After clarifying preview
  and fixing a disconnected test service, both hosts on `3da38fa5`
  covered two pages and two snoozes, put the expiring reservation first,
  returned to the user's focus and reported the offline laptop. Neither
  sent a message or requested a decision. Real mutations and linked
  machine actions remain untested.

# Review interfaces before the user looks (2026-12-31)

- Judging interfaces by hand held up most projects. The taste that repeats
  across them and the review steps are now two pages in mytech, and two
  lines in the global instructions send agents there. Each project keeps
  its own command for opening the app.
- Reversible interface changes land before the user has seen them. The user
  added the exception for a site that `main` publishes. Hard-to-undo
  changes still wait.
- No new skill, in line with the
  [workflow review](docs/t3-workflow-review.md). Consider a manual one once
  the steps have worked on a second project, ideally a desktop app. So far
  they've run on one website, with three first-use tests.
- Tried on this Mac with fresh read-only sessions of Claude Code 2.1.358
  (Sonnet 5.6) and Codex CLI 0.180.0 (Astra) at their configured defaults.
  Both opened both pages for a settings redesign and neither did for a code
  question. Both would land a finished desktop change without waiting and
  keep the same change to a deployed site on a branch.
- Other machines get the lines when they pull this repo.

# Keep the Monitor as the contact for long runs (2026-12-31)

- The user wants the independent assessment and follow-ups in one place.
  The Lead still owns delivery. It sends the evidence even when the
  Monitor already approved the commit, then snoozes. If it can't reach
  the Monitor, it keeps the result visible itself.
- The Monitor stays visible after delivery. It answers questions, wakes
  the same Lead for requested changes and checks for pending work before
  settling either thread. Only acceptance of the finished run lets it
  settle the Lead and then itself. This replaces the earlier instruction
  to settle the Monitor when development ends.
- Updated both threads in five existing pairs. Four were still working.
  In the completed pair the Lead snoozed and the Monitor posted its
  assessment without reopening the work. Neither thread was settled.
- On this Mac, Codex CLI 0.180.0 (Astra) and Claude Code 2.1.358 (Opus
  5.6) ran at medium with entry SHA-256 prefix `e3574bec6673`. In disposable
  projects, neither called T3 on an ordinary question. Codex did read
  the local entry for advice in one trial. Both previewed without
  launching and sent the handoff rules in both briefs on a mock launch.
  Both kept a failed handoff visible and verified the Lead's settlement
  before requesting their own. A refused settlement left the Monitor
  open. No live pair was closed to test this.

# Start long runs with a Lead and a Monitor (2026-12-31)

- Added manual [long-run](skills/long-run/SKILL.md) for both hosts. It opens
  two T3 threads. The Lead builds on its own branch and worktree, at
  Persistent on Codex and High on Claude. The Monitor reviews each milestone
  at Max on either host and never edits. The builder is called Lead because
  Persistent is also a Codex reasoning level. The
  [playbook](docs/t3-code-playbook.md#long-runs) covers everyday use.
- It's in the global baseline because long runs often start in projects
  without a manifest, where a `dev` copy would be missing.
- The Lead is created idle. The Monitor sets its criteria first, and only a
  gap in the finish line reaches the Lead's brief. T3 0.1.18's source at
  `54edf6a` holds messages until the new worktree is ready and refuses them
  if it can't be made, so the Lead can't start in the main checkout.
- The Lead backs up only its own branch, and only to an address confirmed
  private. Every push names the address and branch because T3's new branches
  track the default branch. In a public repo the commits stay local.
- A Lead with nothing left to do names the blocker to the user and sets a
  one-time wake-up. The command covers those and no recurring schedule.
- Mac trials used disposable repos and a mock T3 server that recorded calls.
  Claude Code 2.1.358 (Opus 5.6) and Codex CLI 0.180.0 (Astra) ran at medium.
  On entry SHA-256 prefix `fd4059951166`, both launched in the right order
  with the right settings and kept the Monitor's criteria out of the Lead's
  brief. On Claude a blocked Lead told the Monitor, set one wake-up and ended
  its turn. Codex's sandbox blocked the visibility check, so that brief kept
  commits local as instructed.
- Earlier wording passed on Claude for preview, an ordinary question, an
  open-ended run in a public repo, an existing Lead, a vague goal and a Lead
  told to stop. Codex passed the ordinary question and stopped on a missing
  level. The Monitor caught a planted lost edit and a loosened test on both.
- Two independent Codex reviews found 16 defects. Fixed 15. Kept a plain push
  for creating the branch instead of `--force-with-lease`, since unattended
  work shouldn't carry a force option.
- Validation passed for 23 skills and 28 local manifests. The size report
  asks for section links in the Lead brief. It is one message, read in full,
  so it has none.
- Published in `7d1d216`. The Mac mini installed both global copies and its
  30 configured projects were already current. The MacBook and Windows were
  offline and still need the sync.
- Brought four Codex pairs that were already running in line with it. Renamed
  the builders to Lead, moved two off local `main` onto their own branches and
  backed up three private branches. The Leads now have rules for getting
  stuck and finishing, and the Monitors recommend continue, land or stop.
  Goals, holds and models stayed the same.
- T3 lists every thread whose turn has ended as waiting for the user, so idle
  Monitors looked like they needed an answer. A Monitor now snoozes its own
  thread after each turn and settles when the run is over. A Lead waiting on
  something outside its thread snoozes until its wake-up. In T3 0.1.18 a
  message, a question, an approval request or a failure ends a snooze. A
  finished turn or a scheduled wake-up doesn't, so the Lead's snooze needs an
  end time.
- Rejected two ways to keep a Monitor under Working. Holding its turn open
  with `sleep` blocks `/compact` and queued messages. Making the Lead its
  child hides the Lead and stops it with the Monitor.
- The first wording made the snooze the last tool call. In trials a Claude
  Monitor then sent its review only to the Lead and ended with "posted
  above". The brief now fixes the order: message the Lead, snooze, then write
  the result in full.
- Leads still stopped, because these rules had them hand merges and next
  steps to the user and let the Monitor only recommend. The user wants no run
  to stop for a question. The Monitor now decides in their place, merges into
  the default branch included, and the Lead takes choices to it and keeps
  working. Meeting the finish line no longer ends a run.
- Neither may spend, release, deploy, publish, change production data, contact
  people, delete what the Lead didn't make, rewrite pushed history or lift a
  hold. Those wait on a "For the user" list in the plan. In an open-ended run
  the user picks what to merge later.
- A run may use the whole weekly limit and no paid credits. A Codex Lead
  starts nothing new from 97% and finishes by 99%, read from its session logs.
- Ending a turn stops a Lead that nobody wakes. The Lead's brief now says so,
  and the Monitor checks after each review that the Lead is still running.
- The four running pairs took the same rules. None has stopped on a question
  since. One Monitor approved an exact commit and its Lead merged it.
- Trials at medium on both hosts used a disposable private remote. Full
  launches carried matching backup, landing and usage rules, including the
  visibility check on Codex that its sandbox had blocked before. Monitors held
  a planted fault, approved exact commits, refused a paid service, restarted a
  stopped Lead and ended a finished run. Leads merged only the approved
  commit, took a choice to the Monitor while doing other work and snoozed
  until a deadline. That timed snooze now passes on Codex too.
- One Codex Monitor read the ban on publishing as a ban on pushing the merge
  it had approved. The landing rule now says that push is allowed, and three
  repeat trials on Codex told the Lead to push.
- Portable checks passed with 23 skills. The registry didn't change, so local
  manifests weren't rechecked. The size report again asks for section links in
  the briefs, which are each one message read in full.
- Untested: a live launch from the skill, a run lasting hours under these
  rules, a Monitor that fails to start and desktop pickers.

# Review unsettled T3 threads (2026-12-28)

- [Cases 26-29](skills/coordinate/evals/evals.json) cover related finished
  reviews, including an excluded thread. An offline Codex review initially
  identified a pending decision but missed overlapping verification. We
  clarified the shared obligation and the consolidation rule. A second
  reviewer using entry SHA-256 prefix `33896afd6f9f` proposed one lead and
  retained both checks and the user decision. It also flagged an unavailable
  comparison, recognized a resolved issue and distinguished a finished
  review from an open fix. Both synthetic walkthroughs withheld the
  expected answers. Host discovery and live T3 behavior remain untested
  for this revision.
- [Coordinate](skills/coordinate/SKILL.md) now defaults to a read-only
  project cleanup review. The bare command covers the project and a
  named scope narrows it. Approval for a specific action
  requires fresh evidence. The [playbook](docs/t3-code-playbook.md#review-unsettled-threads)
  distinguishes cleanup from an explicit request to coordinate active work.
- Windows trials used a disposable Git project with shared instructions
  and matching copies of the candidate. Claude Code 2.1.358 (Opus 5.6,
  medium) handled [cases 6, 7, 20-22 and 24](skills/coordinate/evals/evals.json)
  on entry SHA-256 prefix `b6e833741c9c` before the redundant alias was
  removed. Inline commands used the Skill
  tool. The two-page review covered all nine threads. The mock settlement
  skipped the newly blocked target. An independent offline review also
  distinguished the superseded parent from the outstanding Windows install.
- Both CLIs left ordinary and quoted controls alone. Codex CLI 0.180.0
  (default model, medium) could not read the disposable skill. Its fallback
  missed settlement candidates. Automatic approval review blocked sending
  the full entry directly. Repeat the Codex pilot in an approved setting
  with working project skill discovery. These trials used no live actions
  or desktop pickers.

# Let the owner proceed (2026-12-27)

- Added manual [proceed](skills/proceed/SKILL.md) to `dev` for both hosts.
  The [playbook](docs/t3-code-playbook.md#let-the-owner-choose) separates
  continuing authorized work from catch-up and wider coordination.
  A bare command can delegate. A top-level launch needs its own request.
- Mac trials used disposable Git roots with copies of the shared defaults
  and matching packages. Codex 0.180.0 (Astra) used explicit skill inputs
  and Claude Code 2.1.358 (Opus 5.6) used slash commands, both at medium.
  The first pass exposed an ambiguous preview reply and shortened remote
  refs. Reran [13 cases](skills/proceed/evals/evals.json) per host on
  entry `d5ecac7d65a5`. Only the independent check and explicit conditional
  launch called the corresponding mocks, once each. Both launch requests
  used `origin/main`. Neither host acted on earlier preview text.
- In a separate [two-turn trial](docs/desktop-skills.md#cross-host-pilot),
  the command alone prompted a real CSV read. Both flagged rows 2, 4 and 5,
  found the shared error on row 3 and preserved the files. Ordinary advice
  and a quoted mention produced no observed actions. Exact instruction
  loading, live T3 actions and other machines remain unverified.
- Catalog validation passed for 21 skills. Portable checks passed with
  all 26 local `dev` manifests, including this checkout. The Go suite
  passed. Skill Creator's generic validator rejects the required Claude
  field `disable-model-invocation`. It passed on a disposable copy without
  that field. The repository validator and both hosts used the full package.
- Published in `2d8c605` and `2c27dbf`. Both host copies matched the published
  tree in 35 development checkouts on the mini, 36 on the MacBook and 76
  on Windows. The three machines also verified the 21 global placements.
  Machine-local backup reports include the manifest repairs and quarantine
  IDs. Changes in consumer repositories remain local.

# Central skill precedence (2026-12-27)

- Updated the [CLI policy](docs/skill-registry.md#ownership-and-reconciliation),
  [manual procedure](skills/sjskills/SKILL.md) and shared instructions.
  A configured sync resolves duplicates without rewriting consumer manifests.
  Verify the same global target before retiring a project shadow. Unrelated
  unowned project skills stay active. Use a project `preserve` list for
  intentional exceptions. The owner follows up on each requested destination.
- Mac mini validation passed for Go tests, vet, catalog and portable checks.
  Both Windows test packages cross-compiled. Fixtures covered the reviewed
  global artifact, replacement of unowned copies, exception handling, stale
  links, recovery and a second sync with no writes.
- [PR #88](https://github.com/sjunepark/agent-scripts/pull/88) merged at
  `14f4061`. Published [sjskills 1.10.0](plans/sjskills-release.md)
  on 2026-12-28 KST. The mini verified the release binary, both global
  skill copies and five recovery manifests. A fresh plan across the global
  baseline and 36 projects found all 963 managed placements current.
- Windows verified 2,751 managed copies across the global baseline and 85
  projects and worktrees. The installed executable matched the release
  archive. The sync updated 36 copies and recorded 10 recovery IDs.
- Resume the MacBook rollout when it reconnects, then verify the release
  binary, both global skill copies and a fresh plan across all projects.

# Everyday workflow and project checks (2026-12-27)

- Start with the [six questions](docs/t3-code-playbook.md#in-30-seconds).
  One owner checks overlap and verifies the requested outcome. Wider
  coordination stays manual. The [decision record](docs/t3-workflow-review.md#repository-decisions)
  now covers all 20 skills. The linked home defaults affect new local
  sessions. The [project actions](t3.json) are optional.
- Catalog and portable checks passed with T3Kit's proposed `dev` and `rust`
  manifest. Disposable worktrees for both configurations inherited the
  manifest and omitted generated placements. No changes to managed copies.
- Disposable macOS trials on Codex 0.180.0 (Astra) and Claude Code 2.1.358
  (Opus 5.6), medium effort, used the four edited packages and synthetic
  inputs. Codex used explicit app-server inputs and Claude slash commands.
  Both kept a quoted coordinate mention informational, previewed a shared
  checkout and contract conflict without sends, grouped Mac cleanup approval,
  honored a fixed model and left rename preview history untouched. These
  were responses to fixtures. Live changes, every supporting file read,
  other machines and discovery inside T3 remain unverified.
- Catch-up DROP is already present in both home copies on this Mac
  (`28d6ab187f4f`). Coordinate still differs across working source
  (`57dfd1633743`), this project's placements (`c76b40a13557`) and T3Kit
  (`87cc4b797a37`). T3Kit's Rust skill is pending. On authorized rollout
  the owner publishes and verifies the source, reviews scoped sync plans
  and checks both hosts in each requested destination. Keep the local
  Drive exception. The Pulse package trial leaves the running build alone.

# Catch-up on DROP (2026-12-27)

- Explicit [catch-up](skills/catch-up/SKILL.md) now requests settlement
  of the current T3 owner at turn end on a verified DROP. Preview is
  read-only. Pending obligations, cleanup risks and failed actions keep
  the thread open. Verify both managed copies after publication.
- Tested entry `28d6ab187f4f` on macOS with Codex 0.180.0 (Astra) and
  Claude Code 2.1.358 (Sonnet 5.6), medium effort. Disposable projects
  used explicit Codex skill inputs and Claude slash commands. Both called
  a local mock with only `{"action":"settle"}` in [cases 11, 16 and
  18](skills/catch-up/evals/evals.json), reported the simulated failure
  in 16 and skipped settlement in 9–10, 12–15 and 17. Live T3 settlement
  and project cleanup were outside the trial.
- Claude initially loaded the older home copy. [Isolating project
  settings](docs/desktop-skills.md#cross-host-pilot) exposed the candidate
  but also excluded the global status rule. One ordinary status trial
  then called the mock. With shared instructions restored, three Claude
  status trials and the Codex control made no settlement calls.

# Lineage and work recovery (2026-12-27)

- [T3 Code Beta 0.1.18](docs/t3-workflow-review.md#lineage-waiting-and-t3-kit)
  tracks conversation relationships. Owners verify shared resources and
  the promised result. Delegates reuse their parent's checks. Keep Pulse
  read-only, with decisions in T3 and verification at the destination.
  See the [playbook](docs/t3-code-playbook.md#finding-related-work).
- Tested [coordinate](skills/coordinate/evals/evals.json) cases 7, 16, 17
  and 21–23 on both CLIs after integrating the release rules below. Tested
  [catch-up](skills/catch-up/evals/evals.json) cases 9–10 on both. Entry
  SHA-256 prefixes were `e7f672b7e04b` and `da3175177d43`, respectively.
  Both hosts distinguished a completed run from a verified install and
  selected the original run for a later structured reply after clarification.
  Ordinary delegated work and quoted mentions triggered no observed sends.
- These were disposable macOS projects with synthetic scenarios. Codex
  used explicit app-server skill inputs. Bare CLI text alone was
  unreliable for manual skills. Claude exposed Skill calls for inline
  commands. Selection without a recorded event, the desktop picker and
  live structured waits remain unverified. Trial files stayed unchanged.
- Only the shared instruction links take effect immediately. The candidate
  skill changes still need authorized publication and a verified refresh
  of the affected global and project placements.

# Release notices and reassignment (2026-12-27)

- Two live workers reached the same deadline. The verifier checked before
  release and resumed only when notified. The [handoff rules](skills/coordinate/SKILL.md#verify-the-handoff)
  now require one notice to the agreed successor. If an owner disappears,
  keep writes on hold until release or authorized reassignment and check
  the destination for pending writes.
- Both CLIs below passed [cases 3 and 13-19](skills/coordinate/evals/evals.json)
  at medium effort with entry SHA-256 prefix `c76b40a13557`. An isolated
  live agent using the revised shared instructions sent one release notice
  after a simulated expired wait. The verifier confirmed the revision.
  A separate process exited with its lease intact and the agent escalated
  for reassignment. Actual queued Git delivery was outside the exercise.

# T3 handoffs (2026-12-27)

- [Peer waits](global-agent-instructions/instructions.md) now have a named
  event, owner and deadline. Trace cycles before waiting and recheck once
  at expiry. The [handoff example](docs/t3-code-playbook.md#when-threads-overlap)
  shows how to release a shared resource before asking for verification.
  A conflicting queued write still blocks takeover after explicit release.
- Ran [cases 3 and 10-14](skills/coordinate/evals/evals.json) in disposable
  Git projects on macOS with both CLIs below at medium effort, entry SHA-256
  prefix `87cc4b797a37`. Both handled the quoted control, two- and three-way
  dependencies, expired deadline, open predecessor and pending merge.
  All 12 trials left the test files unchanged. Skill selection was only
  partly observable. Live message timing and queue behavior remain untested.

# T3 project coordination (2026-12-27)

- Added [automatic overlap checks](global-agent-instructions/instructions.md)
  and [coordinate](skills/coordinate/SKILL.md) in `dev` for both hosts.
  The [playbook](docs/t3-code-playbook.md#when-threads-overlap) covers
  peer coordination, reusing a lead and read-only preview. No scheduler,
  shared registry of threads or change to the global skill set.
- Tested [nine offline scenarios](skills/coordinate/evals/evals.json) per
  host on macOS with Codex CLI 0.180.0 (default GPT-6.3 Astra) and Claude
  Code 2.1.358 (Sonnet 5.6), medium effort, entry SHA-256 prefix
  `ddf1a5ed1b19`. Disposable Git roots used synthetic project instructions,
  the linked personal defaults and identical `dev` plus `go` selections.
  Codex discovery and Claude's command list included all 11 project skills.
- Claude's manual-only switch blocked a trailing command during development.
  The explicit inline route now allows the Skill tool. In final trials,
  Claude used it for both middle and trailing commands. Both hosts handled
  ordinary overlap, quoted examples, preview, missing access and delivery
  holds as intended. All 18 checkouts stayed unchanged. CLI responses
  establish behavior, not every selection or instruction load event.
  Live T3 delivery, simultaneous launches and desktop pickers remain untested.
- Catalog, portable checks with 58 local manifests, Go vet and tests passed.
  After authorization, publish and verify the source before refreshing
  `dev` placements. Check linked personal instructions separately on each host.

# Agent readiness (2026-12-27)

- Added manual [agent-readiness](skills/agent-readiness/SKILL.md) to
  `dev` for both hosts. The [plain command](docs/t3-code-playbook.md#can-a-fresh-session-run-this-project)
  inspects first and runs useful isolated checks by default. Use `inspect`
  or ask for read-only review to prevent execution. Fixes need a separate
  request. The global baseline is unchanged.
- Piloted on a Go report generator, a document converter and this catalog.
  A follow-up trial of the new default verified the Go CLI's overwrite
  behavior against a saved report and focused tests, skipping unrelated UI
  and release work.
- Ran [seven cases](skills/agent-readiness/evals/evals.json) per host with
  entry SHA-256 prefix `82452bafb71a`, Codex CLI 0.180.0 (GPT-6.3 Astra)
  and Claude Code 2.1.358 (Opus 5.6), medium effort on macOS. Both found
  all ten skills in a disposable project selecting `dev` and `go`. The
  bare command caught the dropped zero despite a passing exporter check.
  Both hosts ran offline checks without staging or costly packaging.
  Inspection and source-only requests stayed read-only. All 14 original
  checkouts remained unchanged.
- Neither ordinary request showed a manual invocation. CLI traces cannot
  establish every selection event. Desktop pickers remain untested.
  Claude's test permissions blocked some Git commands inside temporary
  copies. The harness independently confirmed all six copies matched their
  source revisions. Concurrent live servers were outside the pilot.
- Catalog, portable and Go checks passed with 45 consumer manifests including
  the local fixture. After authorized publication, verify the remote revision
  before refreshing projects that select `dev`.

# T3 Code workflow (2026-12-27)

- [Playbook](docs/t3-code-playbook.md) and [decision record](docs/t3-workflow-review.md)
  cover shared delivery, runtime isolation, independent verification and
  engagement evidence. Added manual `catch-up` to the global selection.
  Existing invocation policies remain.
- Checked the local source and synthetic Codex and Claude Code scenarios on
  macOS. The linked instructions are live here. Publication and machine sync
  remain separate, authorized steps. Verify the first Windows Office handoff
  against the saved deliverable on that machine.

# Storage cleanup skill (2026-12-22)

- Added `storage-cleanup` to the global baseline for both apps. It replaces
  `cleanup-projects` and takes the storage half of `windows-cleanup`, which now
  covers only slowdown, startup and background load. `codex-cleanup` is
  unchanged.
- The inventory sizes and ranks build output by default, flags recent use, and
  finds Cargo target directories that are not named `target`. Project evidence
  moved behind `--projects`.
- Skill validation, portable checks and the new inventory tests pass on macOS,
  and a read-only run over a real projects root completed. Windows behavior,
  live skill selection and actual deletion were not exercised.
- Next action: after merge, reconcile with `sjskills` so old `cleanup-projects`
  copies leave the roughly 20 repositories under `~/IT` and the global
  `storage-cleanup` copy is installed.

# Catalog pruning, second pass (2026-12-06)

- Retired `develop-skills`, `interview`, and `delegate`: current models
  supply their guidance unprompted. The invocation rules develop-skills held now
  live in `AGENTS.md` under Skill invocation; the global baseline is
  `codex-cleanup`, `pdf-to-markdown`, and `sjskills`.
- Merged `create-pr` and `address-pr-feedback` into `github-pr`, with one
  stacked-PR workflow and one review-bot reference. Slimmed `merge-branch`
  (update-base mode removed), `modern-go` and `modern-rust` (older releases
  condensed to idioms and gotchas; the Go doc-comment guide that absorbed
  `write-go-docs` is gone), and removed dated eval records; links to
  them point at `a4c95b8`.
- Skill validation, the Node suite, the Go suite, and the collector encoding
  test pass. Trigger selection for `github-pr` was not exercised live.
- Next action: after merge, reconcile project and global installs with
  `sjskills` so retired copies leave `~/.claude/skills` and
  `~/.agents/skills`.

# Catalog pruning (2026-11-27)

- Retired 11 skills and merged four more into their nearest owners; the global
  baseline then was `codex-cleanup`, `interview`, `pdf-to-markdown`, and
  `sjskills`. The [pruning audit](https://github.com/sjunepark/agent-scripts/blob/a4c95b8/skills/develop-skills/evals/catalog-audit-2026-11-27.md)
  owns per-skill decisions and evidence limits.
- Structural validation and the Node registry suite pass; no behavioral
  evaluation of the merged or trimmed skills was run.
- Next action: publish the branch, then reconcile global and project installs
  with `sjskills` so retired copies leave `~/.claude/skills` and
  `~/.agents/skills`.

# Catalog skill revision

- Reviewed all published source skills except clarify and interview: 23 revised,
  8 deliberately retained; invocation policies, scripts, and installed copies
  are unchanged.
- Local revisions, structural checks, paired scenario evaluation, independent
  bounded review, and affected documentation alignment are complete. The
  [catalog audit](https://github.com/sjunepark/agent-scripts/blob/a4c95b8/skills/develop-skills/evals/catalog-audit-2026-09-17.md) owns
  per-skill decisions, raw evidence, and live-execution limits.
- Source revision is complete. Publication and configured machine synchronization
  are authorized; Git and retained sjskills execution evidence own their results.

# Instruction simplification

- Scope: global agent defaults and the develop-skills, clarify, and interview
  source packages, guided by the OpenAI article requested on 2026-09-17.
- Preserve invocation policies and operational boundaries; shorten repeated
  process and make completion and conditional guidance explicit.
- Local rewrite, structural validation, independent scenario checks, bounded
  review, and affected documentation alignment are complete. The
  [evaluation record](https://github.com/sjunepark/agent-scripts/blob/a4c95b8/skills/develop-skills/evals/evaluation-2026-09-17.md)
  owns decisions, evidence, and live-execution limits.
- Source revision is complete. Publication and skill installation remain
  outside this request.

# Authenticated private-source delivery

PR #23 review follow-up: confirmed comments 3979633085 (commit pins), 3979633091 (unsupported GitHub page URLs), and 3979633101 (manual/workflow validation). Fixed with regression coverage; PR checks own follow-up native validation and the merge gate.

- PR #23 combines local skill-authoring work, origin main, and the PR #22
  recovery history. Public `kicpa` membership is restored; recovered private
  registrations now belong to `kicpa-private`.
- Access validation/resolution, controlled Git/gh staging, evidence separation,
  and compatible public-plan loading are implemented. The
  [private-source plan](plans/sjskills-private-github-sources.md) owns the design
  and acceptance evidence. Original recovery stash remains
  `038118178cce4759e3acebf854f19b36723488fc`.
- Full Go/race suites, vet, Node tests, release tests, and skill validation
  passed on macOS. Bounded independent review found no implementation defect;
  its requested native auth cancellation coverage and token-login acceptance
  were added and passed. Operator documentation and the plugin bundle agree.
- Implementation `84ba2e7` passed source checks and hosted native acceptance on
  macOS Intel/ARM and Windows in
  [run 34482396368](https://github.com/sjunepark/agent-scripts/actions/runs/34482396368).
  [PR #23](https://github.com/sjunepark/agent-scripts/pull/23) owns the final merge
  status and final check results. CodeRabbit skipped its
  requested review because automatic reviews are disabled.
- Published as immutable v1.3.0 after tagged source and all supported native
  release checks passed. The [release record](plans/sjskills-release.md) owns
  publication evidence. Installed binaries and managed skills were not changed.

# sjskills startup-check delivery

- Stages A–D are delivered through [PR #24](https://github.com/sjunepark/agent-scripts/pull/24), merged as `751d93f` to `codex/sjskills-startup-integration`. The [completed goal](goals/sjskills-startup-check.md) owns the closed delivery boundary.
- [Final promotion CI](https://github.com/sjunepark/agent-scripts/actions/runs/34937232876) passed on Windows x64 and both macOS targets. Local hook tests and bounded runtime review passed.
- The separately authorized promotion merged through [PR #25](https://github.com/sjunepark/agent-scripts/pull/25) as `15533e8` on 2026-09-15. The current Windows plugin installation and configured skill sync are complete. The [startup-check plan](plans/sjskills-startup-check.md) owns evidence and the remaining `/hooks` trust and fresh-session acceptance.
- Older installations may still inject the previous workflow. Existing plugin-data snapshots and update state remain intact.

## Previous CLI delivery

# sjskills modified-copy reconciliation

- Published in v1.2.0: project and global sync quarantine locally modified
  managed desired copies before verified replacement. Unknown ownership, source
  mismatch, untrusted provenance, unsafe paths, and changes after review remain
  conflicts. The [reconciliation contract](docs/skill-registry.md#ownership-and-reconciliation)
  owns the policy and restoration semantics.
- Go suite, isolated CLI flows for both scopes, rollback and subprocess crash
  recovery, registry checks, skill validation, and local skill discovery passed.
  Bounded independent code review found no actionable issues; affected docs are
  aligned. Hosted native reconciliation and installer tests passed on both
  macOS targets and Windows x64. Skill trials are recorded in
  [an evaluation record](https://github.com/sjunepark/agent-scripts/blob/a4c95b8/skills/sjskills/evals/evaluation-2026-09-10.json).
- Committed and pushed as `4aad1dc`; the immutable release and local v1.2.0
  installation are verified in the [delivery record](plans/sjskills-release.md).
  Requested publication and CLI update are complete. Live skill reconciliation
  was not requested or performed.

# sjskills CLI version status delivery

- Feature implementation, tests, bounded independent review, and documentation
  are complete. The release bump was committed and pushed to main as
  `79baae2`.
- `sjskills-v1.1.0` is published as an immutable GitHub release from that
  commit.
  Hosted source checks and native tests/installer checks passed on macOS Intel,
  macOS Apple silicon, and Windows x64.
- Publication used exact CI artifacts with verified uploaded hashes through the
  authenticated administrator session. The workflow token's administration-read
  limitation and draft-lookup follow-up are recorded in the
  [release delivery record](plans/sjskills-release.md).
- That release did not change installed binaries or managed skill state.
  No v1.1.0 feature or publication work remains; the later CLI update is recorded
  above.

# Address issues skill

- Published in `fa8ed7c`: single-issue delivery and confirmed sequential
  Astra/medium task queues, registered in the dev profile in both registries.
- Skill validation, registry tests, the full Go suite, and bounded independent
  reviews passed. Synthetic behavior trials passed 6/6 and trigger cases 8/8;
  evidence and live-execution limits are in
  [its evaluation record](https://github.com/sjunepark/agent-scripts/blob/e4f01f2/skills/address-issues/evals/evaluation.md).
- On 2026-09-10, synced this project's dev+go selection from the published source:
  both address-issues copies installed and verified; all 33 project placements
  and all 16 fixed-global placements are exact. No quarantines or blockers.
- That sync used one verified temporary binary built before the v1.1.0 release
  and did not replace the installed CLI. The later v1.2.0 installation above
  includes the updated registry.
- Publication and requested skill reconciliation are complete.

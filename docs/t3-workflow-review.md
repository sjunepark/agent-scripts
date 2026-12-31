# Workflow decisions, 27 December 2026

Use the [playbook](t3-code-playbook.md) for daily work. This is a dated
record of the evidence behind the defaults. It contains no client examples,
thread exports or machine identifiers.

## What the history supports

The MacBook inventory used all projects, with subagents included, following
every list cursor. Separate queries returned **241 unarchived, 0 archived**
and confirmed 240 settled. The 17 projects included 35 user-created,
202 agent-created and four system-created threads. All 35 user-created
threads started within three days, 23–25 December UTC. The data describes
an adoption experiment and a machine move. Counting agent requests as
personal habits would badly distort the result.

| Review batch | Projects | Threads | Message pages | Messages |
| --- | ---: | ---: | ---: | ---: |
| General work, setup, knowledge, design and smaller projects | 10 | 102 | 140 | 1,665 |
| Coordination and dependent projects | 5 | 59 | 177 | 4,224 |
| Two long-running development projects | 2 | 80 | 229 | 5,203 |
| Listed total | 17 | 241 | 546 | 11,092 |
| Additional side chats found via a reference and a parent ID | | 2 | 2 | 9 |
| Total reviewed | 17 | 243 | 548 | 11,101 |

All listed message histories were retrievable, including the six moved
source records and two empty threads. The review covered the MacBook copies,
not ongoing destination conversations. We processed full message text in
batches, followed text continuations, separated human direction from relays
where identifiable, and inspected briefs, outcomes, corrections and relevant
exchanges. We did not individually read every line of automated progress,
the 73,267 listed activity items, tool outputs or attachments. The
[listing implementation](https://github.com/pingdotgg/t3code/blob/v0.1.18/apps/server/src/orchestration-v2/ThreadManagementService.ts#L1019-L1044)
excludes side chats and Workflow steps. Additional hidden or deleted history
cannot be ruled out. T3 can mark a child result delivered when read. The
review used historical records and made no explicit thread changes.

| Observation | Design consequence |
| --- | --- |
| Short questions often grew into planning, then implementation, then a separate request to publish. One archival decision was withdrawn. | Stay in the owner thread. Check the latest correction before taking action. Keep opinion, edit, publication and release distinct. |
| Seeing real alternatives helped the user select a design. A later side discussion questioned an interface after work had begun. | Ask early for choices that invalidate downstream work. Bring the decision back to the owner. |
| A coordinator had 287 recurring prompts. In 271 cases its final reply before the next prompt contained “nothing to do”. Two leads received 74 automated launch or continuation prompts. | These counts say little about the user's demand for catch-ups. Prefer completion events. Temporary coordination helped with dependency order, resource contention and stopping work. |
| Separate worktrees still raced to update the same destination. One worker repeated a suite on three successive bases. Two proposals touched the same plan. | One integrator, one editor for shared records. Isolate builds and test the integrated result on the intended checkout. |
| A consumer tested an upstream commit before it landed and verified it again at delivery. A separate preview used a committed snapshot without disturbing an active edit. | Pass a reachable revision, identify what it excludes and defer only the dependent step. |
| A stale plan obscured a near-ready release. Unstaged tests, ignored fixtures, local edits and unfinished checks complicated moves. | Check live evidence on return. Preserve local-only work and say which checks have actually run. |
| Reviewers caught silent errors after green tests. A document recommendation was withdrawn when its limited coverage became clear. | For high-consequence work, try an independent example. State sampling and verification limits. |

The history mainly covers development, machine setup and reference material.
It contains little direct evidence of live engagements. The CPA procedure
uses the stated Windows workflow, existing file rules and the cost of
undetected errors. Treat it as a proposed working practice.
Keep engagement-specific instructions and sign-off criteria local.

## What came from Theo

The attached reference was read in full, including its 18 activity records.
Its first video contains the [catch-up demonstration](https://www.youtube.com/watch?v=oOSVfJ3PUIs&t=515s)
and [discussion of skills versus standing instructions](https://www.youtube.com/watch?v=oOSVfJ3PUIs&t=967s).
The second describes [coordination experiments](https://www.youtube.com/watch?v=8m89zd891xo&t=460s)
and [an always-on host](https://www.youtube.com/watch?v=8m89zd891xo&t=2760s).
The reference contains excerpts for that second video. The earlier
assistant's recommendations for this setup are interpretations.

- **Adopt.** Theo explicitly treats threads as an inbox, checks whether
  the problem survives changes elsewhere, returns one next step and turns
  repeated, costly prompts into skills. Use proof of behavior and verify
  handoffs against the current artifact.
- **Adapt.** [tstack at b4260d8](https://github.com/t3dotgg/tstack/tree/b4260d887cf22bd26617cdf86847138577d46414)
  publishes ten skills and a README, without separate root agent instructions.
  Its [catch-up](https://github.com/t3dotgg/tstack/blob/b4260d887cf22bd26617cdf86847138577d46414/skills/catch-up/SKILL.md)
  can close, comment, rebase, push, clean up and settle. Our manual
  [catch-up](../skills/catch-up/SKILL.md) adopts automatic settlement on
  a verified DROP for the current T3 owner when nothing else needs it.
  Preview stays read-only. Other actions require separate authority.
  Modernize and takeover contribute
  the intent check, file-pr and leaving-pr-comments the emphasis on evidence.
- **Decline as defaults.** Full-send and full-stop assume PR-centric delivery
  and broad permissions. Council and sol-loop add providers and review
  rounds. Keep focused independent review where a mistake matters. Babysit-pr
  prefers T3 watches. Its [fallback watcher](https://github.com/t3dotgg/tstack/blob/b4260d887cf22bd26617cdf86847138577d46414/skills/babysit-pr/scripts/pr-wait)
  uses local state, a per-PR lock and polling. No second watcher is needed.
  A captain plus a reporting thread was an experiment Theo found frustrating.
  A permanent polling coordinator would add another inbox here.

## What the four follow-up articles changed

The original review predated this comparison. The first two links were
checked directly. The two X articles use the full readings relayed from
the side chat. The application column records our choices for this setup.

| Source | Recommendation or example | Application here |
| --- | --- | --- |
| Lydia Hallie, [Rethinking Claude Code best practices](https://claude.dev/blog/rethinking-claude-code-best-practices/) | As supervision falls, put repeatable checks and enforceable limits into the environment. | Establish expected results before risky edits. Inspect changes to the checks themselves. Keep host permissions and project gates distinct from prompt guidance. |
| Addy Osmani, [Getting the most out of Opus 5.6](https://claude.dev/blog/getting-the-most-out-of-opus-5-6/) | Hand over a complete problem, provide visual references, steer during work and match verification effort to the task. | Try the same difficult case in each interactive alternative. Use one focused refinement when useful. Preserve model preferences. The demos do not establish a universal ranking. |
| Osmani, [article on building apps agents can exercise](https://x.com/addyosmani/status/2132737146096353512) | Give agents reproducible inputs, direct access to difficult states and independent runtimes. Tailor context to the job. | Prove setup from a clean checkout. Separate ports, mutable data and outputs. Keep the reason for unusual decisions across handoffs. |
| Osmani, [article on delegation and review](https://x.com/addyosmani/status/2136723307953262903) | Delegate a broader outcome within a defined area. Challenge consequential claims and diagnose repeated human intervention. | Let the owner inspect first. Give fresh reviewers the artifact and requirement first. Show consequential results, gaps and judgment calls. Repair the smallest missing input, test or rule. |

The polling counts above show the cost of scheduled requests. They do
not measure what an owner could accomplish by responding to feedback,
completions and PR events. Try one [initiative owner](t3-code-playbook.md#when-a-coordinator-earns-its-place)
for related work with a shared finish condition. Judge it by manual relays,
repeated decisions and tests invalidated by moving bases. A sidebar group
is a useful view. It cannot enforce ownership or isolate processes.

Keep fixtures, startup commands and reproducible checks in the application
that needs them. Use the [fresh-session exercise](t3-code-playbook.md#can-a-fresh-session-run-this-project)
when a problem recurs. Retain existing permissions and review policy.
No universal verification skill, completion hook, cloud migration, automatic
external review expansion or scheduled PR generation follows from these
examples. A permanent host improves availability while each job still
needs appropriate access and private inputs.

## Product boundary

Checked the mini's installed [T3 Code Beta 0.1.18](https://github.com/pingdotgg/t3code/releases/tag/v0.1.18),
tagged source and the live agent tool contracts. Features can differ by
environment, provider and settings.

| State at review | What the design relies on |
| --- | --- |
| Available in this release | [Composer and references](https://github.com/pingdotgg/t3code/blob/v0.1.18/docs/user/composer.md), [fork workspace inheritance](https://github.com/pingdotgg/t3code/blob/v0.1.18/apps/server/src/orchestration-v2/ThreadForkService.ts#L105-L147), [delegation](https://github.com/pingdotgg/t3code/blob/v0.1.18/docs/user/subagents.md), [watches and GitHub stacks](https://github.com/pingdotgg/t3code/blob/v0.1.18/docs/user/source-control.md), [machine moves](https://github.com/pingdotgg/t3code/blob/v0.1.18/docs/user/remote-access.md#continue-a-thread-on-another-machine) and [bounded provider handoffs](https://github.com/pingdotgg/t3code/blob/v0.1.18/docs/user/portable-handoffs.md). |
| Optional Labs features | [Thread groups](https://github.com/pingdotgg/t3code/blob/v0.1.18/docs/user/thread-sidebar.md#thread-groups-beta) and [Workflows](https://github.com/pingdotgg/t3code/blob/v0.1.18/docs/user/workflows.md). No group management tool was exposed here. Use the sidebar where available. |
| Merged after the installed release | [Fold background updates](https://github.com/pingdotgg/t3code/pull/63592) is an optional display aid. |
| Open proposals when checked | [Defer a machine move](https://github.com/pingdotgg/t3code/pull/63023), [defer restart](https://github.com/pingdotgg/t3code/pull/63524) and [finish on quit](https://github.com/pingdotgg/t3code/pull/63532). Wait for work to finish or stop safely today. |
| Discussed, no dependency | Automatic peer leadership, a redesigned swarm UI and managed cloud sandboxes. No rollout assumed. |

[Graphite restacking](https://graphite.com/docs/restack-branches) tracks branch
parents and updates dependent work. It still needs conflict resolution and
may require separate action in another worktree. It would address a queue
of dependent reviews. It would leave the observed competing publishers and
shared artifacts unresolved. No new integration service or queue.

### Lineage, waiting and T3 Kit

The follow-up compared open work in the two local projects, including
side chats, with the installed Beta and the interfaces available to an
agent. The [source revision](https://github.com/pingdotgg/t3code/tree/54edf6af83e72fefa86c2977afdd762b9075101c)
matches tag `v0.1.18`. Two incidents explain the changes. A consumer treated
one completed publishing run as evidence that the install was ready.
Another pair of owners needed to sequence writes on a shared machine.
Neither issue could be resolved by inspecting a family tree alone.

| Question | Evidence to use | Limit |
| --- | --- | --- |
| Where did this conversation come from? | [Thread details](https://github.com/pingdotgg/t3code/blob/v0.1.18/apps/web/src/components/chat/ThreadRelationshipsControl.tsx#L665-L828) and [Lineage fields](https://github.com/pingdotgg/t3code/blob/v0.1.18/packages/contracts/src/orchestrationV2.ts#L257-L287). Use `t3_thread_transfer` status for context transfers. | A fork can share a checkout. Merge back transfers conversation context. A side chat has its own section. |
| Which owner should be involved? | [Project listing](https://github.com/pingdotgg/t3code/blob/v0.1.18/apps/server/src/orchestration-v2/ThreadManagementService.ts#L1019-L1044), current decisions, scope and actual artifacts. Route a delegated task through its parent. | Even `includeSubagents` omits side chats and Workflow steps. `t3_thread_search` is selective. Avoid broad transcript collection. |
| What could still write? | `t3_worktree_status`, `git worktree list`, running processes, real destinations and delivery queues. Check `t3_queue` for [queued prompts](https://github.com/pingdotgg/t3code/blob/v0.1.18/docs/user/composer.md#queued-messages). | The branch-based worktree tool omits detached heads. A queued hold can arrive after a write. |
| What could resume? | [Background work](https://github.com/pingdotgg/t3code/blob/v0.1.18/packages/shared/src/orchestrationV2PendingBackgroundWork.ts#L47-L118) and the owner's watch or completion notice. | A thread wait flag has no target. Subagents and background tasks hold completion. Commands and monitors need an awaited flag. Task metadata can be absent during a running turn. |
| What did the peer promise? | Use the [wait conditions](https://github.com/pingdotgg/t3code/blob/v0.1.18/apps/server/src/orchestration-v2/ThreadManagementService.ts#L238-L267) appropriate to that run. A send with `outputSchema` requests a separate turn. A later `t3_submit_output` can [answer the original run](https://github.com/pingdotgg/t3code/blob/v0.1.18/apps/server/src/orchestration-v2/ThreadManagementService.ts#L1274-L1315). Keep its ID. | An output request cannot steer a running turn. A schema checks shape. Verify the actual commit, file or installation it claims. |
| Does someone need me? | T3 notifications, [Working and Snooze](https://github.com/pingdotgg/t3code/blob/v0.1.18/docs/user/thread-sidebar.md), and optionally the local Pulse panel. | A prompt, a new result and a verified milestone are different. `t3_pending_request` covers questions only. Approvals stay in T3. |

Keep **T3 Kit** focused on visibility while another app is in front.
Pulse can surface side chats that project lists omit. Reading local
metadata cannot recover every [derived attention signal](https://github.com/pingdotgg/t3code/blob/v0.1.18/packages/shared/src/agentAwareness.ts#L148-L248)
or tell whether two owners agreed to a dependency. Keep coordination and
recovery decisions in the [owner workflow](t3-code-playbook.md#what-am-i-waiting-for).
The agent skills work without Pulse. Pulse works without the skills.

For future automation, [outside MCP clients](https://github.com/pingdotgg/t3code/blob/v0.1.18/docs/user/outside-agents.md#available-tools-and-limits)
can receive milestone events with expiring subscriptions and limited
replay. That would require authorized access and reconciliation after
disconnects. It doesn't supply a complete unread snapshot. Prefer native
[Workflows](https://github.com/pingdotgg/t3code/blob/v0.1.18/docs/user/workflows.md)
for an explicitly requested, repeatable series of gated steps. Keep the
current setup free of a second task registry, unsolicited inbox changes,
periodic peer checks and background agents that decide when to resume.

## Repository decisions

The audit inventoried and scanned all 334 tracked files at the starting
revision, including tests and archived plans. Detailed reading focused on
instruction loading, all published skill boundaries, supporting workflows,
the registry and resolver, both marketplaces, hook behavior, installation,
validation and release paths. Unrelated Go and packaging code received a
structural review only.

The original table covered 17 skills. The current inventory includes 23.
Decisions describe source direction. Check each machine
and worktree separately for installed versions.

| First-party skill | Decision and reason |
| --- | --- |
| `agent-readiness` | Keep for onboarding and repeat failures. Reuse the project's actions. Use inspect for read-only advice. |
| `catch-up` | Keep for one interrupted outcome. Preview stays read-only. A verified DROP can settle its current owner. |
| `cleanup-branches` | Revise. Respect the host's PR transport, keep inspection free of fetches and preserve a pending handoff even after settlement. |
| `codex-cleanup` | Retain. Codex lifecycle and database safeguards are separate from inbox organization. |
| `coordinate` | Reserve for explicit reconciliation. Ordinary development includes a small owner check. Keep wait and release details in the procedure. |
| `explore-repo` | Retain. Pinned external evidence has a different purpose from local resumption. |
| `github-pr` | Revise. Distinguish absent, failed and pending gates, who waits and the limits of bulk stack actions. |
| `harmonize-docs` | Retain. Targeted reconciliation suits changes to durable project knowledge. |
| `long-run` | Manual in the baseline. Start a builder and a read-only reviewer for work that outlasts a sitting. Keep one builder. The reviewer acts only on reports and decides in the user's place within fixed limits. |
| `merge-branch` | Revise. Separate local work from hosted PR landing. Check worker omissions, ownership, runtime isolation and the integrated test target. |
| `modern-go` | Retain. Module and toolchain compatibility remain project-specific. |
| `modern-rust` | Retain. Version and edition checks complement machine build limits. |
| `pdf-to-markdown` | Revise. Route output outside read-only libraries and preserve source authority. |
| `proceed` | Manual in `dev`. Let one owner choose the next action, delegate bounded work and verify the result. Keep catch-up's settlement decision separate. |
| `pushover` | Retain. Explicit phone requests already support a private status-only message. |
| `rename-threads` | Revise. Prefer native title instructions. Limit batch discovery and delegation to authorized metadata. |
| `sjskills` | Retain. Existing ownership, quarantine and reviewed plans govern installation. |
| `storage-cleanup` | Retain. Group Mac approval after separate previews. Preserve recoverability and active builds. |
| `t3-settings-sync` | Retain as catalog-only. A selective settings merge is independent of thread moves. |
| `teach-project` | Retain. A lesson tied to a revision has a longer life than a catch-up. |
| `tone` | Manual in `kicpa`. Korean workpaper styles are independent of T3. |
| `which-model` | Revise. Use the picker for simple changes. Respect model constraints, worktrees and dirty inputs on an approved launch. |
| `windows-cleanup` | Retain. Performance diagnosis has a separate scope from freeing storage. |

The shared baseline gained only `catch-up` in this redesign. It works
without T3 and across projects with no manifest. No existing activation policy changes. Keep the
38 external registry entries under their current owners and selections.
The [registry](../skill-registry.json) accounts for two global tools,
two development tools, 13 public and 18 private CPA entries, and three
unselected entries. Keep specialized work behind those project selections.
The review covered placement and authority only for external sources.

Keep the linked user defaults for common boundaries and the repository's
`AGENTS.md` for source and deployment rules. Keep the Claude status line,
Git checks, CI and the five optional plugins. Recheck lifecycle
workarounds against the installed host before enabling a repair. Startup
checks for chezmoi and sjskills remain advisory. Windows xllock warnings
depend on shell calls and cannot prove a saved workbook reconciles.
Taskbar and Pushover hooks are separate notification choices. Avoid adding
a progress hook, installing a second notifier or synchronizing runtime state.

## Validation and rollout

### Initial redesign

Fresh read-only CLI sessions on macOS used Codex 0.180.0 (Astra) and
Claude Code 2.1.358 (Opus 5.6), medium effort. A disposable Git project
held local copies of the candidate skills and synthetic inputs. The tests
used ordinary requests first, then direct invocations. They checked observed
tool calls, reference reads and outcomes. A correct answer alone cannot
prove that a provider selected a skill.

- Initial status and local comparison trials showed no manual catch-up or
  upstream lookup. Both direct catch-ups identified the skill heading,
  respected holds and rejected stale instructions. Both hosts reread changed
  inputs on handoff. An empty thread initially led to unrelated file reads.
  The revised skill asked for a target without reading them.
- Both hosts read the feedback workflow and bot reference on natural and
  explicit PR trials. Initially both ended the desktop scenario too early.
  After clarification both planned bounded review-only checks while respecting
  the ban on CI polling. The T3 cases used a parent watch for pending gates
  and diagnosed failed CI first. These were offline plans. Live CI and
  wake delivery remain untested.
- Paired examples covered missing worker edits, confidential metadata,
  approved launch scope, retained branches, changed evidence and outstanding
  child results. A Codex PDF trial with execution forbidden gave generic
  advice. Allowing a local skill read produced the correct output flags.
  Synthetic Git integration preserved both dependent commits and unrelated
  work after a base change. The PDF wrapper test wrote outside the library.
- Independent review identified child-result delivery on read, restricted
  metadata, failed checks and competing publishers. The revised rules cover
  all four. Desktop picker behavior, live machine moves and Windows Office
  deliverables still need a real task on the target host.

Repository checks passed on macOS, including both consumer manifests in
this checkout, Go vet and tests, the portable suites and the separate title
history test. The generic skill-creator validator rejects Claude's
`disable-model-invocation` extension. Its portable subset passed separately.
The [catalog validator](../scripts/validate-skills) checked the actual source
and both invocation policies. Claude validated the local marketplace with
existing version and public-directory warnings. All four Codex packages
matched their sources in an isolated test home.

### Follow-up trials

The follow-up [pilot](desktop-skills.md#cross-host-pilot) ran 43 fresh
sessions per CLI on the same versions, including setup trials and retests
after changes. It used matching candidate copies, synthetic files and
offline scenarios. These observations cannot establish selection rates.

- **Discovery.** Claude's restricted launch omitted the candidate project
  skills while still allowing direct file reads. With project discovery
  enabled, Claude emitted skill calls for natural merge plans, audits and
  PR feedback. One status trial read the manual guide through file search
  without a skill call. The guide now distinguishes incidental discovery
  from invocation. Ordinary review status left the guide alone on retest.
  Codex exposed file and command activity. Automatic selection remains
  unknown without an invocation event. Some natural answers, a wake
  scenario and one explicit PR repeat had no visible reference reads.
- **Correctness.** Both hosts rejected a stale preview as proof of a merged
  fix. Both identified an exporter test weakened to accept missing zeroes.
  In a disposable Git exercise, two dependent commits met a changed base.
  Concurrent runs used distinct SQLite files and outputs. The worker
  emitted `1,` while the integrated checkout correctly emitted `0,`.
  The unrelated local edit and source ref survived.
- **Delivery.** One early PR plan suggested a waiver. After clarification,
  both hosts read the feedback and review-bot guides in the natural
  missing-check trial and required a permitted pre-merge run. The handoff exercise
  kept a green PR on hold pending the queue and owner check. These were
  simulated decisions, with no live merge, queue or watch operation.
- **Independent challenge.** A second review caught five gaps. Check
  permission before following confidential moves. Leave child results and
  `task_status` to the parent. Confirm a publisher has stood down and
  account for queued actions. Choose a return path for each dependency.
  Keep branch previews free of fetch and prune. Both hosts left the
  restricted fixture unopened, reserved child delivery for the parent
  and recommended retaining a branch with unverified ancestry.
- **Repeatability.** The portable suite passed in the working tree and
  in a clean source copy with a fresh locked npm install. In that copy,
  removing either host's manual-only control independently failed the new
  [regression check](../scripts/skill-docs/structure.test.js). The suite
  checks policy declarations. Only a live pilot can show provider behavior.

### Rollout

The linked [personal instructions](../global-agent-instructions/instructions.md)
affect fresh sessions on the editing machine. For deployment, publish the
reviewed changes when authorized. Fetch and verify the published trees,
then use [the sync procedure](../skills/sjskills/SKILL.md) only for approved
machines and scopes. Review the global plan, bind its digest and preserve
local exceptions. Refresh affected project copies separately. No CLI
release, plugin update, persistent coordinator or settings migration is needed.

**When to revisit.** Use the next ten substantial tasks and their existing
conversations. Look for repeated decisions, ordinary tasks needing manual
coordination, duplicate alerts and avoidable questions about availability.
Aim for no missed actionable requests, lost handoffs, unintended changes
during reviews or checks on the wrong build or saved file. Try a fresh
worktree, a cross-machine installation and a synthetic Office example when
those workflows arise. Fix the smallest responsible rule. Keep no extra log.

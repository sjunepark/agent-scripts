# Check sjskills automatically and let the agent offer a sync

## Outcome

On startup and resume, the hook runs a deterministic check of the installed
sjskills CLI and configured skill scopes. Codex also checks this plugin's
published version.
Healthy checks stay out of the conversation. Findings requiring attention produce
one short diagnostic with a next step, and the same bounded facts reach the
agent so its first reply can name the drift and offer a sync. The hook never
updates, installs, synchronizes, quarantines or restores. The agent continues
the requested task and waits for consent before performing maintenance.

The user selected **only check and report** on 2026-09-15. This replaces the
previous automatic-maintenance target. Stages A–D were delivered through the
[closed goal](../goals/sjskills-startup-check.md) and PR lifecycle. On the same
date, the user separately requested "merge to main and sync current machine,"
authorizing stage E delivery to the current Windows host and explicit configured
skill reconciliation. The startup hook's check-only boundary is unchanged.

### 2026-11-12: tell the agent, offer only

[Issue #39](https://github.com/sjunepark/agent-scripts/issues/39) reversed the
"no agent context" half of that decision. Transcripts from one Windows host
showed 119 startup notices, 103 of them `project skills differ`, with no
follow-up: the `systemMessage` reaches only the user, and it named no skills.
The hook now names affected skills (validated names, three per category) and,
for a validated `SessionStart` event, passes the same facts as
`hookSpecificOutput.additionalContext`. The context is a notice, not a task:
findings, fixed review commands, an unconfirmed-state line for incomplete
checks, and one sentence telling the agent to mention the results and offer a
sync or update, changing nothing unless the user agrees. That keeps the
`sjskills` skill's rule that the user's request supplies sync authority. The
retired injected path differed in kind: about 9.5K characters of unattended
update-and-sync instructions that assigned work instead of reporting it.

Still open from that issue: 16 of the 119 runs were incomplete after 31–40 s,
against the 35 s adapter deadline and the CLI's 30 s foreground budget. A cold
project scope returns `unavailable` with no findings, so the hook cannot report
locally detectable drift such as a missing skill. Fixing that belongs in the CLI
status service (report local findings before the upstream refresh completes),
not in this adapter, and is left for a separate change.

## Current state

- Stages A–B are implemented: native checks, strict partial-result reporting,
  read-only plugin observation, and removal of the injected maintenance path.
- Stage C: Windows shell, subprocess, cache, provenance, transport, and released
  CLI compatibility checks pass. Final hosted native acceptance passed on all three targets in
  [promotion run 34937232876](https://github.com/sjunepark/agent-scripts/actions/runs/34937232876).
- Stage D: manifest/cachebuster and operator documentation describe check-only
  behavior. Isolated install/reinstall passed: healthy packaged Windows hook exited 0
  with zero stdout bytes in 5,321 ms. Scoped documentation harmonization and
  repository source checks passed.
- The old registered installed command was reproduced under a temporary
  CODEX_HOME: exit 0, 1,147 ms, and 9,463 injected context characters. A
  no-agent-context assertion failed against that output before replacement.
- Immutable Windows v1.3.0 archive SHA-256 matched SHA256SUMS. Isolated status
  confirmed configured/unconfigured JSON compatibility. Cold checks took
  9,680–11,040 ms; warm checks took 55–91 ms. GitHub HTTP 403 and a project
  refresh failure remained incomplete while fresh global findings survived.
- A native parent-exit reproduction proved taskkill could miss a surviving
  descendant. Windows Job Object supervision now owns that lifecycle; tests
  cover ordinary cancellation and descendants outliving the native parent.
- Bounded independent code review found one mixed-validity reporting defect;
  supported findings now remain visible alongside incomplete verification.
- [PR #25](https://github.com/sjunepark/agent-scripts/pull/25) merged to `main`
  as `15533e8987502d4c67944b3f2dda6e27985493a6` on 2026-09-15, preserving
  reviewed source `da80471`. The primary checkout was fast-forwarded to it.
  Local hook regressions and bounded runtime review passed.
- On `DESKTOP-V33SCUA`, `sjskills-maintenance@personal` is installed and enabled
  at `0.1.0+codex.20260915062837` after remote marketplace upgrade and reinstall.
  The marketplace checkout matches the main merge; installed files match source
  after CRLF normalization. No legacy `~/.codex/hooks.json` duplicate exists.
- The installed command exited 0 in 11,394 ms, emitting only a `systemMessage`
  that plugin verification was incomplete, with no agent context. A separate
  diagnostic confirmed GitHub API HTTP 403 with no rate-limit allowance left;
  CLI skill-scope checks retained fresh verified results. This manual invocation
  does not establish hook trust or actual fresh-session presentation.
- Explicit skill sync on `DESKTOP-V33SCUA` completed with verified sjskills
  v1.3.0: all 16 global placements were already exact; all 35 project placements
  for this worktree's committed `dev` and `go` profiles were installed and are
  exact. Final plans contain no changes or blocked operations; no quarantines
  were created. Local before/apply/after evidence is retained under
  `.tmp/machine-sync-20260915/`. The published catalog and registry already
  matched the integration source, so this sync did not depend on plugin promotion.

## Next action

Review the changed `sjskills-maintenance` hook through `/hooks`, then verify
its presentation in a fresh trusted session. Publication, installation, duplicate
inspection, and configured skill sync are complete. Trust was not bypassed or
edited; the current tool surface cannot perform that user review.

## Selected design

### One check path

Keep the existing plugin identity and platform entry points. Replace the body of
the hook with a small executable adapter that runs the installed native
`sjskills --json status` once in the event's absolute working directory, validates
the result, and renders the supported hook response. Reuse CLI status ownership
of version selection, configured scopes, authenticated fetching, local inventory,
and cache safety. Do not duplicate reconciliation logic in JavaScript.

Do not add a new sjskills subcommand or change the public status exit contract
just to make the hook work. A Go change is warranted only if a reproduced status
gap prevents this contract; document that gap and its regression before extending
the CLI. Do not fall back to the source-building wrapper, install a missing CLI,
change PATH, or load skill instructions when the native executable is absent.

Keep plugin-version observation in the adapter because it is Codex-specific.
Compare the installed manifest with the manifest at a resolved published `main`
commit of `sjunepark/agent-scripts`, including the cachebuster. Inspect configured
marketplace provenance using read-only metadata; never refresh the marketplace
snapshot merely to check it. A custom source/ref, malformed manifest, disabled
plugin, or unavailable source must not trigger repair. Respect disabled hooks.
Fetch metadata as bounded data, never execute remote content. Cache plugin
observations for 24 hours and failed attempts for 15 minutes, separately from
CLI-owned caches; changing installed version/source invalidates that observation.

### Result and reporting contract

The adapter classifies results internally; these names do not require a new
public CLI interface. Use stable ordering and bounded text, not raw subprocess
output or remote instructions.

| Result | Meaning | Hook-visible output |
| --- | --- | --- |
| `ok` | All applicable checks have fresh evidence and no actionable findings | No conversation context or message; a short execution status label is sufficient |
| `attention` | Update available, missing/extra/changed skill, conflict, or configuration requiring intervention | One concise factual line naming affected scopes, skills, and review command; the same facts as agent context with an offer-only instruction |
| `unavailable` | Missing prerequisite, unsupported/incomplete JSON, stale/unavailable evidence, timeout, or failed inspection | Name the incomplete check and suggest a manual review. Preserve verified results from other checks. |

If some checks have findings and others fail, retain both facts in the one-line
summary; never replace known findings with a generic success or failure.
Examples: `sjskills: project skills differ (missing dart-dsd; update context7-cli). Review with sjskills plan.`
and `sjskills: check incomplete (project verification). Run sjskills status manually.`
Use fixed diagnostic templates that do not leak tokens, repository content, or
unbounded tool output. Findings are reports, never requests for the agent to run
the suggested command. Agent context carries these facts and an offer, never a
maintenance task, a mutating command, or permission to act unasked.

Missing project configuration means the project scope is inapplicable, while
global and CLI checks still run. Do not recommend initialization on every session.
Unsupported release targets receive one short skip diagnostic and no install
attempt. An installed stable version ahead of the latest release is not an update
request; an uncomparable development version must not be presented as verified.
Unknown result values, absent applicable scopes, disabled inspection, malformed
JSON, and stale empty findings never count as `ok`.

Preserve fresh findings on each invocation, including repeated actionable
findings. Do not introduce another notification database or suppress unresolved
problems across unrelated sessions. Successful checks have no narrative.

### Execution and state boundaries

- Managed skill roots, manifests, ownership records, quarantines, binaries,
  plugin installations, marketplace sources/snapshots, credentials, and trust
  settings remain unchanged. Existing temporary materialization and disposable
  status-cache writes are permitted; "check-only" is not a ban on all I/O.
- Preserve credential boundaries in the existing status service. No login,
  account switching, setup commands, or fallback to public access after a
  private-source failure. Partial scope failure does not hide another scope.
- Invoke programs using argument arrays and resolved executable paths. Treat
  event paths, names, and returned metadata as data. Preserve Windows hidden
  execution and support spaces, apostrophes, shell metacharacters, and Unicode.
- Use one bounded synchronous invocation rather than a daemon, scheduled job,
  detached updater, or agent follow-up. Target a 35-second adapter deadline and
  a 40-second hook timeout, subject to native cancellation tests and supported
  hook schema verification. Metadata checks share the adapter deadline. Cold
  checks may delay startup; warm checks reuse evidence. Measure both and document
  the observed tradeoff rather than promising instantaneous fresh remote checks.
- Bound input/output and network reads. On timeout, cancel all owned work,
  including spawned materialization descendants; verify cleanup on Windows and
  macOS. Hook failure must not block the user's task or schedule agent recovery.
- Reuse CLI cache locks. For plugin observation caching, acquire only an
  exclusive owned lock, use safe atomic writes, and never remove another run's
  lock. Contention with no usable evidence is unavailable, not success. Cache
  write denial may degrade caching but must not discard otherwise valid fresh
  read results; required read failures remain unavailable.

## Implementation stages

### A. Reproduce and pin the behavior contract

- [x] Capture the current registered hook's stdout, exit code, duration, and
  injected maintenance context using an isolated home/plugin data directory.
- [x] Extend [hook tests](../scripts/sjskills-hook.test.js) with controlled native
  CLI fixtures and result cases from the acceptance matrix. First demonstrate
  that the old implementation fails the no-agent-work requirement.
- [x] Confirm the minimum released CLI JSON fields against an actual compatible
  release. Validate required fields and scope completeness; tolerate harmless
  additive fields. Older/incompatible output gets an actionable diagnostic.
- [x] Verify current official hook output, timeout, and failure behavior before
  selecting the final response envelope. The existing `systemMessage` use is
  an implementation clue, not proof of how the target client presents it.

Exit: reproducible evidence and failing tests identify the user-visible problem
without running automatic updates or applying plans to a real home.

### B. Execute checks directly and remove the agent workflow

- [x] Implement CLI execution, JSON validation, result classification, and one-line
  reporting in the plugin, reusing the existing status engine.
- [x] Implement read-only plugin manifest observation with bounded fetching,
  provenance validation, cache freshness, and explicit unavailable results.
- [x] Update hook status text and timeout; remove the context-injection contract.
- [x] Remove the maintenance prompt, bundled sjskills workflow copies, snapshot
  creation, update-success bookkeeping, and agent update/apply lock handling.
  Search actual callers before deleting the retired `scripts/sync-sjskills-plugin` bundle generator
  and its test/CI/documentation references. Keep the canonical sjskills skill.
- [x] Replace tests for instruction delivery with tests for process execution,
  checked results, no mutating commands, and no injected agent task.

Exit: a real shell invocation performs the check itself and emits the specified
result without an agent turn, installer, `apply`, `restore`, or plugin update.

### C. Validate reliability and native behavior

- [x] Run `node --test scripts/sjskills-hook.test.js` with temporary homes,
  caches, credentials, and controlled network responses.
- [x] Exercise the registered Windows command through PowerShell and cmd.exe,
  and the macOS shell command on Intel and Apple silicon. Preserve Linux CI
  testing of supported-platform logic and the unsupported-target response.
- [x] Run a compatible real native CLI against isolated configured and
  unconfigured projects. Capture cold/warm timings, nonzero exits, cancellation,
  process cleanup, network/auth failures, and parallel startup results.
- [x] Inspect before/after filesystem and command logs to prove managed roots,
  executables, installs, credentials, and trust remain unchanged.
- [x] Run one bounded code review; fix actionable in-scope defects and run the
  relevant checks. If Go changes prove necessary, also use the Go skill and run
  focused status tests plus required Go checks.

Exit: the acceptance matrix passes, native limitations are explicit, and a
healthy check cannot be confused with stale, partial, or failed verification.

### D. Package and document the replacement

- [x] Update manifest descriptions and display text to check/report behavior,
  preserving the install identifier `sjskills-maintenance@personal`.
- [x] Refresh the plugin cachebuster and validate the manifest. Install/reinstall
  in an isolated temporary Codex configuration and invoke the packaged hook.
- [x] Update [the operator guide](../docs/sjskills-startup-hook.md),
  [settings guide](../docs/settings-sync.md), affected CI/test references, and
  progress status. Remove ongoing standing-maintenance claims from runtime
  instructions; retain manual CLI update and explicit sjskills sync workflows.
- [x] Run scoped documentation harmonization. Record source validation separately
  from publication, hook trust, and actual host activation.

Exit: packaged code and documentation describe one check-only path; no shipped
prompt still requests unattended mutation or routine agent maintenance.

### E. Publish and activate on the authorized Windows host

- [x] Publish reviewed source to the configured remote `main` before updating
  ongoing installations. If the CLI was unchanged, no new CLI release is needed.
- [x] Reinstall only this plugin from the remote-backed personal marketplace on
  each explicitly selected host. Do not use the old self-update workflow to
  deliver the replacement or silently enable a disabled hook.
- [ ] Review changed hook trust through `/hooks` as required; never write trust
  hashes. Check for a duplicate legacy standalone hook before host acceptance.
- [ ] Start a fresh trusted session and verify that a healthy check adds no
  maintenance instructions or agent tool calls. Verify an actionable fixture
  yields only the short report. Record host/plugin version and native evidence.

Exit: selected hosts actually execute the published check-only hook. Source-only
completion does not satisfy activation. If activation fails, disable the affected
hook rather than silently reverting to automatic maintenance.

## Acceptance matrix

| Scenario | Required evidence |
| --- | --- |
| Fresh CLI/global/project, no findings | Silent conversation; no agent context or agent calls |
| No project manifest | Global/CLI still checked; no initialization or repetitive setup warning |
| CLI/plugin update available | One-line attention report; zero installation/marketplace refresh calls |
| Missing, extra, modified, conflicted skills | Attention naming scope and skills for user and agent; bounded context with no mutating command; zero apply/quarantine/restore calls |
| CLI ahead or development version | Ahead is not downgraded; uncomparable is not verified healthy |
| Exit zero with unavailable/stale evidence | Incomplete check reported, never `ok` |
| Missing CLI, incompatible JSON, omitted scope, disabled status | Actionable incomplete-check report; no fallback build/install |
| Private auth failure or network outage | No login or credential output; independent results retained |
| Cache cold/warm, expiry, failed-refresh cooldown, clock rollback | Correct evidence reuse; local changes detected while upstream evidence is cached |
| Concurrent sessions or unsafe/unwritable cache | No stolen locks, corrupted state, false success, or protected-root writes |
| Timeout or cancellation | Owned child processes cleaned up; bounded hook returns without agent recovery |
| Startup/resume and ignored events | Exactly one check for each matching event; none for compact/clear/subagent events |
| Installed package and native shells | Correct quoting and stdout envelope; no visible Windows helper window |
| Fresh trusted session after rollout | Actual client presentation and absence of agent maintenance verified |

## Compatibility and removal decisions

- Retain the plugin identifier, supported native targets, existing status API,
  cache/provenance protections, and explicit manual reconciliation workflows.
- Remove the prompt-driven maintenance path and its generated source bundle.
  Its additional machinery exists to support agent-driven mutation, which is
  outside the selected target.
- Leave existing plugin-data workflow snapshots and old update locks/state
  untouched on disk. The replacement never reads them as current evidence and
  does not run an automatic migration or cleanup. Suspended old sessions can
  still reference snapshots; deleting those is a separate cleanup task.
- A fresh session is required to verify removal of already-injected instructions.
  Reinstalling code cannot retract context from an active old conversation.
- Released-CLI compatibility, read-only marketplace metadata, and native
  timing/cancellation have source acceptance evidence. Exact client presentation
  in a fresh trusted session remains stage E rollout acceptance.
